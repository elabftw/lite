// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"database/sql"
	"errors"
	"fmt"
)

const preferredThemeKey = "preferred_theme"

func validTheme(theme string) bool {
	return theme == "light" || theme == "dark" || theme == "midnight"
}

// GetPreferredTheme reads the appearance preference of the unlocked profile.
func (a *App) GetPreferredTheme(profileUUID string) (string, error) {
	profileUUID, err := a.requireUnlockedProfile(profileUUID)
	if err != nil {
		return "", err
	}
	pdir, err := profileDir(profileUUID)
	if err != nil {
		return "", err
	}
	db, err := OpenProfileDB(pdir)
	if err != nil {
		return "", fmt.Errorf("Open profile db: %w", err)
	}
	defer db.Close()

	var theme string
	err = db.QueryRow(`SELECT value FROM preferences WHERE key = ?`, preferredThemeKey).Scan(&theme)
	if errors.Is(err, sql.ErrNoRows) {
		return "light", nil
	}
	if err != nil {
		return "", fmt.Errorf("Read preferred theme: %w", err)
	}
	if !validTheme(theme) {
		return "light", nil
	}
	return theme, nil
}

// SetPreferredTheme saves the appearance preference of the unlocked profile.
func (a *App) SetPreferredTheme(profileUUID string, theme string) error {
	profileUUID, err := a.requireUnlockedProfile(profileUUID)
	if err != nil {
		return err
	}
	if !validTheme(theme) {
		return fmt.Errorf("Invalid preferred theme")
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

	_, err = db.Exec(`
INSERT INTO preferences (key, value) VALUES (?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value
`, preferredThemeKey, theme)
	if err != nil {
		return fmt.Errorf("Save preferred theme: %w", err)
	}
	return nil
}
