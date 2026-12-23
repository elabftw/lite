/*
 * This file is part of eLabFTW Desktop.
 *
 * @author Nicolas CARPi / Deltablot
 * @author Moustapha Camara / Deltablot
 * @copyright 2026 Deltablot
 * @see https://www.elabftw.net Official website
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * preferences table. Will be filled with more options later
 */
package main

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
)

const (
	preferredEditorKey = "preferred_editor"
	preferredThemeKey  = "preferred_theme"
)

// The first value is the default until the profile saves a preference.
var (
	editors = []string{"tinymce", "markdown"}
	themes  = []string{"light", "dark", "midnight"}
)

// openPreferences opens the unlocked profile's own SQLite database.
func (a *App) openPreferences(profileUUID string) (*sql.DB, error) {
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
		return nil, fmt.Errorf("Open profile db: %w", err)
	}
	return db, nil
}

func (a *App) readPreference(profileUUID, key, fallback string) (string, error) {
	db, err := a.openPreferences(profileUUID)
	if err != nil {
		return "", err
	}
	defer db.Close()

	var value string
	err = db.QueryRow(`SELECT value FROM preferences WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return fallback, nil
	}
	if err != nil {
		return "", fmt.Errorf("Read preference %s: %w", key, err)
	}
	return value, nil
}

func (a *App) savePreference(profileUUID, key, value string) error {
	db, err := a.openPreferences(profileUUID)
	if err != nil {
		return err
	}
	defer db.Close()

	// UPSERT updates one key instead of creating duplicate preference rows
	_, err = db.Exec(`
INSERT INTO preferences (key, value) VALUES (?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value
`, key, value)
	if err != nil {
		return fmt.Errorf("Save preference %s: %w", key, err)
	}
	return nil
}

// read the preferred editor from the unlocked profile's own SQLite database
func (a *App) GetPreferredEditor(profileUUID string) (string, error) {
	editor, err := a.readPreference(profileUUID, preferredEditorKey, editors[0])
	if err != nil {
		return "", err
	}
	if !slices.Contains(editors, editor) {
		return "", fmt.Errorf("Invalid preferred editor preference")
	}
	return editor, nil
}

// save the preferred editor setting only for the unlocked profile
func (a *App) SetPreferredEditor(profileUUID string, editor string) error {
	if !slices.Contains(editors, editor) {
		return fmt.Errorf("Invalid preferred editor")
	}
	return a.savePreference(profileUUID, preferredEditorKey, editor)
}

// GetPreferredTheme reads the appearance preference of the unlocked profile.
func (a *App) GetPreferredTheme(profileUUID string) (string, error) {
	theme, err := a.readPreference(profileUUID, preferredThemeKey, themes[0])
	if err != nil {
		return "", err
	}
	// An unknown theme must not prevent the profile from opening.
	if !slices.Contains(themes, theme) {
		return themes[0], nil
	}
	return theme, nil
}

// SetPreferredTheme saves the appearance preference of the unlocked profile.
func (a *App) SetPreferredTheme(profileUUID string, theme string) error {
	if !slices.Contains(themes, theme) {
		return fmt.Errorf("Invalid preferred theme")
	}
	return a.savePreference(profileUUID, preferredThemeKey, theme)
}
