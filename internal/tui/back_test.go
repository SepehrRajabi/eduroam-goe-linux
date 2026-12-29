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
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/SepehrRajabi/eduroam-goe-linux/internal/backend"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/backend/networkmanager"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/backend/wpasupplicant"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/i18n"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/profile"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/store"
)

var (
	shiftTab  = tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	backspace = tea.KeyPressMsg{Code: tea.KeyBackspace}
)

func newBackTestModel(t *testing.T) *Model {
	p := *profile.Default
	p.Wired = "yes" // enable the wired question, which Göttingen does not use
	m := New(Options{Profile: &p, Store: &store.Store{Dir: t.TempDir() + "/x"}, Lang: i18n.EN})
	drive(m, tea.WindowSizeMsg{Width: 100, Height: 40})
	m.hasWire = true
	drive(m, probesMsg{
		{Backend: networkmanager.New(), Status: backend.Status{Available: true}},
		{Backend: wpasupplicant.Backend{}, Status: backend.Status{Available: true}},
	})
	return m
}

func TestBackNavigation(t *testing.T) {
	m := newBackTestModel(t)
	if m.canGoBack() {
		t.Fatal("cannot go back from the welcome screen")
	}
	drive(m, key("enter")) // welcome -> eligibility
	drive(m, shiftTab)
	if m.step != stepIntro {
		t.Fatalf("shift+tab from eligibility: step %d, want intro", m.step)
	}
	drive(m, key("enter"))
	drive(m, key("y")) // eligibility -> backend
	if m.step != stepBackend {
		t.Fatalf("expected backend, got %d", m.step)
	}
	drive(m, backspace)
	if m.step != stepConfirm {
		t.Fatalf("backspace from backend: step %d, want eligibility", m.step)
	}
	drive(m, key("y"))
	drive(m, key("enter")) // NetworkManager -> wired
	if m.step != stepWired {
		t.Fatalf("expected wired, got %d", m.step)
	}
	drive(m, key("y")) // wired: yes -> credentials
	if m.step != stepCreds || !m.wired {
		t.Fatalf("expected creds with wired=true, got step %d wired=%v", m.step, m.wired)
	}

	// Fill in the form, then go back from the first field.
	typeText(m, "max@uni-goettingen.de")
	drive(m, key("tab"))
	typeText(m, "pw")
	drive(m, shiftTab) // password -> username field, not back
	if m.step != stepCreds || m.focus != fieldUser {
		t.Fatalf("shift+tab in the form should move focus up, got step %d focus %d", m.step, m.focus)
	}
	drive(m, backspace) // edits the username, does not go back
	if m.step != stepCreds {
		t.Fatal("backspace in a text field must not go back")
	}
	typeText(m, "e")
	drive(m, shiftTab)
	if m.step != stepWired || !m.yes {
		t.Fatalf("back to wired should show the earlier answer (yes), got step %d yes=%v", m.step, m.yes)
	}
	drive(m, key("enter")) // keep "yes"
	if m.step != stepCreds {
		t.Fatalf("expected creds again, got %d", m.step)
	}
	if got := m.inputs[fieldUser].Value(); got != "max@uni-goettingen.de" {
		t.Errorf("username not kept: %q", got)
	}
}

func TestBackAfterFailure(t *testing.T) {
	m := newBackTestModel(t)
	m.chosen = networkmanager.New()
	m.creds.Username, m.creds.Password = "max@uni-goettingen.de", "pw"
	m.enter(stepCreds)
	m.step = stepFailed
	m.outcome = Outcome{Err: errors.New("boom")}

	drive(m, shiftTab)
	if m.step != stepCreds || m.outcome.Err != nil {
		t.Fatalf("back from failure: step %d err %v, want creds and no error", m.step, m.outcome.Err)
	}
	if m.inputs[fieldUser].Value() != "max@uni-goettingen.de" || m.inputs[fieldPass].Value() != "pw" {
		t.Error("credentials should be kept after going back from a failure")
	}

	m.step = stepDone
	if m.canGoBack() {
		t.Error("cannot go back after a successful installation")
	}
}
