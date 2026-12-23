// SPDX-License-Identifier: GPL-3.0-or-later

package main

import "testing"

func TestPreferences(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	const uuid = "test-profile"
	app := &App{activeProfileUUID: uuid, activeKey: []byte("key")}

	for _, pref := range []struct {
		name   string
		get    func(string) (string, error)
		set    func(string, string) error
		values []string
	}{
		{"editor", app.GetPreferredEditor, app.SetPreferredEditor, []string{"tinymce", "markdown"}},
		{"theme", app.GetPreferredTheme, app.SetPreferredTheme, []string{"light", "dark", "midnight"}},
	} {
		t.Run(pref.name, func(t *testing.T) {
			expect := func(want string) {
				t.Helper()
				if got, err := pref.get(uuid); err != nil || got != want {
					t.Fatalf("got %q, %v; want %q", got, err, want)
				}
			}
			expect(pref.values[0])
			for _, value := range pref.values {
				if err := pref.set(uuid, value); err != nil {
					t.Fatal(err)
				}
				expect(value)
			}
			last := pref.values[len(pref.values)-1]
			for _, value := range []string{"", "Dark", "invalid"} {
				if err := pref.set(uuid, value); err == nil {
					t.Errorf("expected %q to be rejected", value)
				}
			}
			expect(last)
			if _, err := pref.get("locked-profile"); err == nil {
				t.Error("expected a locked profile to be rejected")
			}
			if err := pref.set("locked-profile", last); err == nil {
				t.Error("expected a locked profile to be rejected")
			}
		})
	}

	if err := app.savePreference(uuid, preferredThemeKey, "removed-theme"); err != nil {
		t.Fatal(err)
	}
	if theme, err := app.GetPreferredTheme(uuid); err != nil || theme != "light" {
		t.Errorf("unknown stored theme: got %q, %v; want light", theme, err)
	}
}
