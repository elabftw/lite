/*
 * This file is part of eLabFTW Desktop.
 *
 * @author Nicolas CARPi / Deltablot
 * @author Moustapha Camara / Deltablot
 * @copyright 2026 Nicolas CARPi
 * @see https://www.elabftw.net Official website
 * SPDX-License-Identifier: GPL-3.0-or-later
 */
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type App struct {
	index *ProfileIndex

	activeProfileUUID string

	// activeKey is the passphrase-derived symmetric key kept only in memory
	// while a profile is unlocked. It is cleared on LockProfile.
	activeKey []byte
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// OpenExternalURL opens an HTTP(S) link in the system browser.
func (a *App) OpenExternalURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" ||
		(u.Scheme != "https" && u.Scheme != "http") {
		return fmt.Errorf("Invalid external URL")
	}

	sanitizedURL, err := application.ValidateAndSanitizeURL(u.String())
	if err != nil {
		return err
	}
	if isMobile() {
		application.Mobile.OpenURL(sanitizedURL)
		return nil
	}

	return application.Get().Browser.OpenURL(sanitizedURL)
}

// ServiceStartup is called by Wails when the application starts.
func (a *App) ServiceStartup(_ context.Context, _ application.ServiceOptions) error {
	idx, err := loadProfileIndex()
	if err != nil {
		return err
	}

	a.index = idx

	// remove plaintext files shared during a previous run
	if isMobile() {
		clearExports()
	}
	return nil
}

// requireUnlockedProfile gates authentified actions.
// Frontend can call exported Wails methods directly, so UI checks are not
// enough. Every method that reads or writes profile data must verify that
// the requested profile is currently unlocked.
func (a *App) requireUnlockedProfile(profileUUID string) (string, error) {
	profileUUID = strings.TrimSpace(profileUUID)
	if profileUUID == "" {
		return "", fmt.Errorf("Profile uuid is empty")
	}
	if a.activeProfileUUID != profileUUID || len(a.activeKey) == 0 {
		return "", fmt.Errorf("Profile is locked")
	}
	return profileUUID, nil
}

// UnlockProfile verifies the passphrase by decrypting the profile's encrypted
// verifier. On success, the derived key is kept in memory and used to
// encrypt/decrypt entry contents for this profile only.
func (a *App) UnlockProfile(profileUUID string, passphrase string) error {
	profileUUID = strings.TrimSpace(profileUUID)
	if profileUUID == "" {
		return fmt.Errorf("Profile uuid is empty")
	}
	passphrase = strings.TrimSpace(passphrase)
	if passphrase == "" {
		return fmt.Errorf("Passphrase is empty")
	}

	if a.index == nil {
		return fmt.Errorf("Profile index is not loaded")
	}

	var selected *ProfileEntry
	for i := range a.index.Profiles {
		if a.index.Profiles[i].UUID == profileUUID {
			selected = &a.index.Profiles[i]
			break
		}
	}

	if selected == nil {
		return fmt.Errorf("Unknown profile uuid")
	}

	key, err := unlockProfileCryptoParams(selected, passphrase)
	if err != nil {
		return err
	}

	a.LockProfile()

	a.activeProfileUUID = profileUUID
	a.activeKey = key

	if err := cleanupLegacyUploadFiles(profileUUID); err != nil {
		log.Printf("cleanup legacy uploads: %v", err)
	}

	return nil
}

// LockProfile clears the in-memory session state.
// After this, profile-scoped actions reject reads/writes until UnlockProfile
// succeeds again.
func (a *App) LockProfile() {
	a.activeProfileUUID = ""

	if a.activeKey != nil {
		zeroBytes(a.activeKey)
	}
	a.activeKey = nil

	// do not leave decrypted exports behind a locked profile
	if isMobile() {
		clearExports()
	}
}

// DeleteProfile deletes a profile after verifying its passphrase.
// It does not require the profile to already be unlocked.
func (a *App) DeleteProfile(profileUUID string, passphrase string) (*ProfileIndex, error) {
	profileUUID = strings.TrimSpace(profileUUID)
	if profileUUID == "" {
		return nil, fmt.Errorf("Profile uuid is empty")
	}

	passphrase = strings.TrimSpace(passphrase)
	if passphrase == "" {
		return nil, fmt.Errorf("Passphrase is empty")
	}

	idx, err := loadProfileIndex()
	if err != nil {
		return nil, err
	}

	found := false
	filtered := make([]ProfileEntry, 0, len(idx.Profiles))

	for _, profile := range idx.Profiles {
		if profile.UUID == profileUUID {
			found = true

			key, err := unlockProfileCryptoParams(&profile, passphrase)
			if err != nil {
				return nil, err
			}
			zeroBytes(key)

			continue
		}

		filtered = append(filtered, profile)
	}

	if !found {
		return nil, fmt.Errorf("Unknown profile uuid")
	}

	dir, err := profileDir(profileUUID)
	if err != nil {
		return nil, err
	}

	if err := os.RemoveAll(dir); err != nil {
		return nil, fmt.Errorf("Delete profile dir: %w", err)
	}

	idx.Profiles = filtered

	if err := saveProfileIndex(idx); err != nil {
		return nil, err
	}

	if a.activeProfileUUID == profileUUID {
		a.LockProfile()
	}

	a.index = idx
	return a.index, nil
}

func (a *App) GetProfileIndex() *ProfileIndex {
	return a.index
}

type diskProfileIndex struct {
	Version  int           `json:"version"`
	Profiles []diskProfile `json:"profiles"`
}

type diskProfile struct {
	UUID        string `json:"uuid"`
	DisplayName string `json:"display_name"`
	CreatedAt   string `json:"createdAt"`
}

// AddProfile creates a new profile with a passphrase-derived encryption key.
func (a *App) AddProfile(displayName string, passphrase string) (*ProfileIndex, error) {
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		return nil, fmt.Errorf("Display name is empty")
	}

	passphrase = strings.TrimSpace(passphrase)
	if passphrase == "" {
		return nil, fmt.Errorf("Passphrase is empty")
	}

	newUUID := uuid.NewString()

	cryptoParams, err := createProfileCryptoParams(passphrase)
	if err != nil {
		return nil, err
	}

	idx, err := loadProfileIndex()
	if err != nil {
		return nil, err
	}

	now := time.Now().Format(time.RFC3339Nano)

	idx.Profiles = append(idx.Profiles, ProfileEntry{
		UUID:              newUUID,
		DisplayName:       displayName,
		CreatedAt:         now,
		Salt:              cryptoParams.Salt,
		EncryptedVerifier: cryptoParams.EncryptedVerifier,
	})

	if _, err := ensureProfileDir(newUUID); err != nil {
		return nil, err
	}

	if err := saveProfileIndex(idx); err != nil {
		dir, derr := profileDir(newUUID)
		if derr == nil {
			_ = os.RemoveAll(dir)
		}
		return nil, err
	}

	a.index = idx
	return a.index, nil
}

// SaveEntry stores contentType 1 for HTML and 2 for Markdown
func (a *App) SaveEntry(profileUUID string, title string, body string, contentType int) (int64, error) {
	profileUUID, err := a.requireUnlockedProfile(profileUUID)
	if err != nil {
		return 0, err
	}

	pdir, err := profileDir(profileUUID)
	if err != nil {
		return 0, err
	}

	db, err := OpenProfileDB(pdir)
	if err != nil {
		return 0, fmt.Errorf("Open profile db: %w", err)
	}
	defer db.Close()

	title = strings.TrimSpace(title)
	if title == "" {
		return 0, fmt.Errorf("Title is empty")
	}
	if contentType != 1 && contentType != 2 {
		return 0, fmt.Errorf("Invalid content type")
	}

	// Encrypt sensitive entry content before writing to SQLite.
	// The DB remains readable as SQLite, but title/body are ciphertext.
	encryptedTitle, err := encryptString(a.activeKey, title)
	if err != nil {
		return 0, fmt.Errorf("Encrypt title: %w", err)
	}

	encryptedBody, err := encryptString(a.activeKey, body)
	if err != nil {
		return 0, fmt.Errorf("Encrypt body: %w", err)
	}

	res, err := db.Exec(
		`INSERT INTO entries (title, body, content_type) VALUES (?, ?, ?)`,
		encryptedTitle,
		encryptedBody,
		contentType,
	)
	if err != nil {
		return 0, fmt.Errorf("Insert entry: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get last insert id: %w", err)
	}

	return id, nil
}

func (a *App) UpdateEntry(profileUUID string, id int64, title string, body string, contentType int) error {
	profileUUID, err := a.requireUnlockedProfile(profileUUID)
	if err != nil {
		return err
	}
	if id <= 0 {
		return fmt.Errorf("Invalid id")
	}

	pdir, err := profileDir(profileUUID)
	if err != nil {
		return err
	}

	db, err := OpenProfileDB(pdir)
	if err != nil {
		return fmt.Errorf("Open profile db: %w", err)
	}
	defer db.Close()

	title = strings.TrimSpace(title)
	if title == "" {
		return fmt.Errorf("Title is empty")
	}
	if contentType != 1 && contentType != 2 {
		return fmt.Errorf("Invalid content type")
	}

	encryptedTitle, err := encryptString(a.activeKey, title)
	if err != nil {
		return fmt.Errorf("Encrypt title: %w", err)
	}

	encryptedBody, err := encryptString(a.activeKey, body)
	if err != nil {
		return fmt.Errorf("Encrypt body: %w", err)
	}

	res, err := db.Exec(`
		UPDATE entries
		SET title = ?,
			body = ?,
			content_type = ?,
			modified_at = (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		WHERE id = ?
	`, encryptedTitle, encryptedBody, contentType, id)
	if err != nil {
		return fmt.Errorf("Update entry: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get updated rows count: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("Entry not found")
	}

	return nil
}

func (a *App) DeleteEntry(profileUUID string, id int64) error {
	profileUUID, err := a.requireUnlockedProfile(profileUUID)
	if err != nil {
		return err
	}
	if id <= 0 {
		return fmt.Errorf("Invalid id")
	}

	pdir, err := profileDir(profileUUID)
	if err != nil {
		return err
	}

	db, err := OpenProfileDB(pdir)
	if err != nil {
		return fmt.Errorf("Open profile db: %w", err)
	}
	defer db.Close()

	uploadFilesMu.Lock()
	defer uploadFilesMu.Unlock()

	uploads, err := listEntryUploadsFromDB(db, id)
	if err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin delete entry transaction: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		DELETE FROM entries
		WHERE id = ?
	`, id)
	if err != nil {
		return fmt.Errorf("delete entry: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get deleted rows count: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("Entry not found")
	}

	// local2remote has no foreign key to entries. Its remote_details cascade on delete.
	if _, err := tx.Exec(`DELETE FROM local2remote WHERE local_id = ?`, id); err != nil {
		return fmt.Errorf("delete remote mappings: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete entry transaction: %w", err)
	}

	hashes := make([]string, 0, len(uploads))
	for _, upload := range uploads {
		hashes = append(hashes, upload.Hash)
	}
	for _, warning := range cleanupUnreferencedUploadFiles(profileUUID, db, hashes) {
		log.Print(warning)
	}

	return nil
}

type EntrySummary struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	CreatedAt     string `json:"createdAt"`
	ModifiedAt    string `json:"modifiedAt"`
	RemoteType    string `json:"remoteType,omitempty"`
	RemoteDetails string `json:"remoteDetails,omitempty"`
}

// Titles are stored encrypted, so decrypt them before returning the summaries to frontend.
func (a *App) ListEntries(profileUUID string) ([]EntrySummary, error) {
	profileUUID, err := a.requireUnlockedProfile(profileUUID)
	if err != nil {
		return nil, err
	}

	pdir, err := profileDir(profileUUID)
	if err != nil {
		return nil, err
	}

	db, err := OpenProfileDB(pdir)
	if err != nil {
		return nil, fmt.Errorf("open profile db: %w", err)
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT e.id, e.title, e.created_at, e.modified_at,
			COALESCE((SELECT l.type FROM local2remote l WHERE l.local_id = e.id ORDER BY l.id LIMIT 1), ''),
			COALESCE((SELECT d.encrypted_data
			  FROM remote_details d JOIN local2remote l ON l.id = d.link_id
			  WHERE l.local_id = e.id
			  ORDER BY d.pulled_at DESC, d.link_id DESC LIMIT 1), '')
		FROM entries e
		ORDER BY e.modified_at DESC, e.id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("query entries: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]EntrySummary, 0)
	for rows.Next() {
		var e EntrySummary
		if err := rows.Scan(&e.ID, &e.Title, &e.CreatedAt, &e.ModifiedAt, &e.RemoteType, &e.RemoteDetails); err != nil {
			return nil, fmt.Errorf("scan entry: %w", err)
		}
		// The row stores encrypted title/body values.
		// Decrypt the title before returning the entry to frontend.
		title, err := decryptString(a.activeKey, e.Title)
		if err != nil {
			return nil, fmt.Errorf("Decrypt entry title: %w", err)
		}
		e.Title = title
		if e.RemoteDetails != "" {
			e.RemoteDetails, err = decryptString(a.activeKey, e.RemoteDetails)
			if err != nil {
				return nil, fmt.Errorf("Decrypt entry details: %w", err)
			}
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return out, nil
}

type Entry struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Body          string `json:"body"`
	ContentType   int    `json:"contentType"`
	CreatedAt     string `json:"createdAt"`
	ModifiedAt    string `json:"modifiedAt"`
	RemoteDetails string `json:"remoteDetails,omitempty"`
	RemoteSource  string `json:"remoteSource,omitempty"`
}

func (a *App) GetEntry(profileUUID string, id int64) (*Entry, error) {
	profileUUID, err := a.requireUnlockedProfile(profileUUID)
	if err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, fmt.Errorf("Invalid id")
	}

	pdir, err := profileDir(profileUUID)
	if err != nil {
		return nil, err
	}

	db, err := OpenProfileDB(pdir)
	if err != nil {
		return nil, fmt.Errorf("open profile db: %w", err)
	}
	defer db.Close()

	var e Entry
	err = db.QueryRow(`
		SELECT id, title, body, content_type, created_at, modified_at
		FROM entries
		WHERE id = ?
	`, id).Scan(&e.ID, &e.Title, &e.Body, &e.ContentType, &e.CreatedAt, &e.ModifiedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("Entry not found")
	}
	if err != nil {
		return nil, fmt.Errorf("query entry: %w", err)
	}

	title, err := decryptString(a.activeKey, e.Title)
	if err != nil {
		return nil, fmt.Errorf("Decrypt entry title: %w", err)
	}

	body, err := decryptString(a.activeKey, e.Body)
	if err != nil {
		return nil, fmt.Errorf("Decrypt entry body: %w", err)
	}

	e.Title = title
	e.Body = body

	// Show the latest successfully pulled read-only eLabFTW metadata when offline.
	var encryptedDetails string
	err = db.QueryRow(`
        SELECT d.encrypted_data, i.site_url
        FROM remote_details d
        JOIN local2remote l ON l.id = d.link_id
        JOIN elabftw_instances i ON i.id = l.instance
        WHERE l.local_id = ?
        ORDER BY d.pulled_at DESC, d.link_id DESC
        LIMIT 1
    `, id).Scan(&encryptedDetails, &e.RemoteSource)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("read remote details: %w", err)
	}
	if err == nil {
		e.RemoteDetails, err = decryptString(a.activeKey, encryptedDetails)
		if err != nil {
			return nil, fmt.Errorf("decrypt remote details: %w", err)
		}
	}

	return &e, nil
}
