// SPDX-License-Identifier: GPL-3.0-or-later

package main

import "testing"

func TestValidTheme(t *testing.T) {
	for _, theme := range []string{"light", "dark", "midnight"} {
		if !validTheme(theme) {
			t.Errorf("expected valid theme %q", theme)
		}
	}
	for _, theme := range []string{"", "system", "Dark", "invalid"} {
		if validTheme(theme) {
			t.Errorf("expected invalid theme %q", theme)
		}
	}
}
