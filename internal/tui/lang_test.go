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
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SepehrRajabi/eduroam-goe-linux/internal/backend/wpasupplicant"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/i18n"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/profile"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/store"
)

var footerHint = regexp.MustCompile(`ctrl\+l\s+English`)

func TestLanguageSwitch(t *testing.T) {
	m := New(Options{Profile: profile.Default, Store: &store.Store{Dir: t.TempDir() + "/x"},
		Backend: wpasupplicant.Backend{}, Lang: i18n.DE})
	drive(m, tea.WindowSizeMsg{Width: 120, Height: 40})
	ctrlL := tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl}

	v := m.render()
	for _, want := range []string{"Willkommen", "Universität Göttingen", "de:services:network_services:eduroam:start"} {
		if !strings.Contains(v, want) {
			t.Errorf("German intro is missing %q:\n%s", want, v)
		}
	}
	if !footerHint.MatchString(ansi.Strip(v)) || !strings.Contains(v, "English") {
		t.Errorf("German footer should offer English:\n%s", v)
	}
	t.Log("\n" + v)

	drive(m, ctrlL)
	v = m.render()
	if m.lang != i18n.EN || !strings.Contains(v, "Welcome") ||
		!strings.Contains(v, "en:services:network_services:eduroam:start") || !regexp.MustCompile(`ctrl\+l\s+Deutsch`).MatchString(ansi.Strip(v)) {
		t.Fatalf("ctrl+l did not switch to English:\n%s", v)
	}
	// On an 80-column terminal (no sidebar) the URL still fits on one line.
	drive(m, tea.WindowSizeMsg{Width: 80, Height: 30})
	if v := m.render(); !strings.Contains(v, profile.Default.URL.In(i18n.EN)) {
		t.Errorf("URL is broken at 80 columns:\n%s", v)
	}
	drive(m, tea.WindowSizeMsg{Width: 120, Height: 40})

	drive(m, ctrlL)
	if m.lang != i18n.DE {
		t.Fatal("ctrl+l did not switch back to German")
	}

	// "j" (ja) answers yes, as "y" does.
	drive(m, key("enter"))
	drive(m, key("j"))
	drive(m, key("j"))
	if m.step != stepCreds {
		t.Fatalf("expected creds after answering j, got %d", m.step)
	}

	// A validation error follows a language switch.
	typeText(m, "max@")
	drive(m, key("enter"))
	drive(m, key("enter"))
	drive(m, key("enter"))
	if v := m.render(); !strings.Contains(v, "Fehler: Ihr Benutzername") {
		t.Fatalf("expected German username error:\n%s", v)
	}
	drive(m, ctrlL)
	if v := m.render(); !strings.Contains(v, "Error: Your username") {
		t.Fatalf("error did not follow the language switch:\n%s", v)
	}
	if m.Outcome().Lang != i18n.EN {
		t.Error("Outcome does not report the current language")
	}
}

func TestWrapText(t *testing.T) {
	url := "https://example.org/a/very/long/path"
	got := wrapText("see "+url+" for details", 10, 40)
	want := "see\n" + url + "\nfor\ndetails"
	if got != want {
		t.Errorf("wrapText = %q, want %q", got, want)
	}
	if got := wrapText("short line\n\nnext", 20, 20); got != "short line\n\nnext" {
		t.Errorf("wrapText changed short lines: %q", got)
	}
	for _, line := range strings.Split(wrapText(url, 10, 12), "\n") {
		if len(line) > 12 {
			t.Errorf("line %q exceeds the limit", line)
		}
	}
}

func TestUsernameGuideLink(t *testing.T) {
	m := New(Options{Profile: profile.Default, Store: &store.Store{Dir: t.TempDir() + "/x"},
		Backend: wpasupplicant.Backend{}, Lang: i18n.EN})
	drive(m, tea.WindowSizeMsg{Width: 90, Height: 40})
	m.enter(stepCreds)
	enURL := "https://docs.gwdg.de/doku.php?id=en:services:network_services:eduroam:start#username"
	deURL := "https://docs.gwdg.de/doku.php?id=de:services:network_services:eduroam:start#login_anmeldename"

	m.hyperlinks = true
	v := m.render()
	if !strings.Contains(v, "\x1b]8;;"+enURL) || !strings.Contains(ansi.Strip(v), "Username format guide") {
		t.Errorf("expected an OSC 8 link to %s labelled 'Username format guide':\n%q", enURL, v)
	}
	drive(m, tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	v = m.render()
	if !strings.Contains(v, "\x1b]8;;"+deURL) || !strings.Contains(ansi.Strip(v), "Hinweise zum Format des Benutzernamens") {
		t.Errorf("expected the German link:\n%q", v)
	}

	// Without hyperlink support the URL is shown in full instead (on one
	// line when the panel is wide enough).
	m.hyperlinks = false
	drive(m, tea.WindowSizeMsg{Width: 140, Height: 40})
	v = m.render()
	if strings.Contains(v, "\x1b]8;;") || !strings.Contains(v, "eduroam:start#login_anmeldename") {
		t.Errorf("expected a plain URL without OSC 8:\n%s", v)
	}
}

func TestSupportsHyperlinks(t *testing.T) {
	for term, want := range map[string]bool{
		"": false, "dumb": false, "linux": false,
		"xterm-256color": true, "xterm-kitty": true, "tmux-256color": true,
	} {
		if got := supportsHyperlinks(func(string) string { return term }); got != want {
			t.Errorf("TERM=%q: %v, want %v", term, got, want)
		}
	}
}
