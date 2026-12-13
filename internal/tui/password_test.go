// eduroam-goe-linux — a modified Go port of the eduroam CAT Linux installer.
//
// Based on the eduroam CAT Linux installer (https://github.com/GEANT/CAT),
// developed on behalf of the GÉANT project; copyright GEANT Association /
// GEANT Limited. Original authors: Tomasz Wolniewicz, Michał Gasewicz and
// contributors (see NOTICE).
//
// Modified by Sepehr Rajabi, 2026: ported to Go, with a Bubble Tea terminal
// UI and pluggable network backends. This is not the Original Work.
//
// Licensed under the GÉANT Standard Open Source Software Outward Licence.
// See the LICENSE and NOTICE files for the full licence text and the retained
// copyright and Attribution Notices.

package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/SepehrRajabi/eduroam-goe-linux/internal/backend/wpasupplicant"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/i18n"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/profile"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/store"
)

func TestPasswordMismatchWarning(t *testing.T) {
	m := New(Options{Profile: profile.Default, Store: &store.Store{Dir: t.TempDir() + "/x"},
		Backend: wpasupplicant.Backend{}, Username: "max@uni-goettingen.de", Lang: i18n.EN})
	drive(m, tea.WindowSizeMsg{Width: 100, Height: 40})
	m.enter(stepCreds)
	const warning = "Passwords do not match"

	// Focus starts on the password because the username is pre-filled.
	typeText(m, "secret")
	drive(m, key("tab"))
	cases := []struct {
		typed string
		warn  bool
	}{
		{"sec", false}, // still typing a prefix
		{"x", true},    // "secx" diverges
		{"\b", false},  // back to "sec"
		{"ret", false}, // "secret" matches
		{"s", true},    // "secrets" is too long
	}
	for _, c := range cases {
		if c.typed == "\b" {
			drive(m, tea.KeyMsg{Type: tea.KeyBackspace})
		} else {
			typeText(m, c.typed)
		}
		rep := m.inputs[fieldRepeat].Value()
		if got := strings.Contains(m.View(), warning); got != c.warn {
			t.Errorf("repeat %q: warning shown = %v, want %v", rep, got, c.warn)
		}
	}
	t.Log("\n" + m.View())

	// Editing the first password re-evaluates the warning.
	drive(m, key("tab")) // username field (wraps around)
	drive(m, key("tab")) // password field
	typeText(m, "s")     // password "secrets" == repeat
	if strings.Contains(m.View(), warning) {
		t.Error("warning still shown after the passwords match")
	}
}
