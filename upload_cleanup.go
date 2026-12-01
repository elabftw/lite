package main

import (
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// removeEncryptedUploadFile removes the hash directory only if it is empty.
// The caller must hold uploadFilesMu.
func removeEncryptedUploadFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_ = os.Remove(filepath.Dir(path))
	return nil
}

// Run the legacy cleanup once per profile, retrying on the next unlock if it fails.
func cleanupLegacyUploadFiles(profileUUID string) error {
	uploadFilesMu.Lock()
	defer uploadFilesMu.Unlock()

	pdir, err := profileDir(profileUUID)
	if err != nil {
		return err
	}
	// Never interpret a missing database as an empty set of upload references.
	if _, err := os.Stat(filepath.Join(pdir, "data.sqlite3")); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	db, err := OpenProfileDB(pdir)
	if err != nil {
		return err
	}
	defer db.Close()

	const key = "legacy_upload_cleanup_v1"
	var done string
	err = db.QueryRow(`SELECT value FROM preferences WHERE key = ?`, key).Scan(&done)
	if err == nil && done == "1" {
		return nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	rows, err := db.Query(`SELECT DISTINCT hash FROM uploads`)
	if err != nil {
		return err
	}
	defer rows.Close()
	referenced := make(map[string]struct{})
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return err
		}
		referenced[hash] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	root, err := profileUploadsDir(profileUUID)
	if err != nil {
		return err
	}
	if err := sweepOrphanedUploadFiles(root, referenced); err != nil {
		return err
	}
	_, err = db.Exec(`INSERT INTO preferences (key, value) VALUES (?, '1')
ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key)
	return err
}

// Only touch regular files matching the existing SHA-256 storage layout.
// Do not follow symlinks or remove unexpected files and directories.
func sweepOrphanedUploadFiles(root string, referenced map[string]struct{}) error {
	info, err := os.Lstat(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("invalid upload directory: %s", root)
	}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, dir := range dirs {
		prefix := dir.Name()
		if !dir.IsDir() || len(prefix) != 3 || prefix != strings.ToLower(prefix) {
			continue
		}
		if _, err := hex.DecodeString(prefix + "0"); err != nil {
			continue
		}
		bucket := filepath.Join(root, prefix)
		files, err := os.ReadDir(bucket)
		if err != nil {
			return err
		}
		remaining := len(files)
		for _, file := range files {
			hash := file.Name()
			if !file.Type().IsRegular() || len(hash) != 64 || !strings.HasPrefix(hash, prefix) || hash != strings.ToLower(hash) {
				continue
			}
			if _, err := hex.DecodeString(hash); err != nil {
				continue
			}
			if _, ok := referenced[hash]; ok {
				continue
			}
			if err := os.Remove(filepath.Join(bucket, hash)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			remaining--
		}
		if remaining == 0 {
			if err := os.Remove(bucket); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}
	return nil
}
