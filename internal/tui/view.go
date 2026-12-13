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
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/SepehrRajabi/eduroam-goe-linux/internal/i18n"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/profile"
)

// Layout constants.
const (
	sidebarWidth   = 36 // including padding and border
	minSidebarCols = 84 // below this terminal width the sidebar is hidden
	maxTextWidth   = 72
)

// stage groups steps into the entries shown in the progress sidebar.
type stage struct {
	name func(t *i18n.Strings) string
	// always is set for stages shown even when none of their steps apply.
	always bool
	steps  []step
}

var stages = []stage{
	{func(t *i18n.Strings) string { return t.StageWelcome }, false, []step{stepIntro}},
	{func(t *i18n.Strings) string { return t.StageEligibility }, false, []step{stepConfirm, stepTerms, stepDirExists}},
	{func(t *i18n.Strings) string { return t.StageBackend }, true, []step{stepBackend, stepPlaintext}},
	{func(t *i18n.Strings) string { return t.StageWired }, false, []step{stepWired}},
	{func(t *i18n.Strings) string { return t.StageCredentials }, false, []step{stepCreds, stepP12File, stepP12Pass, stepP12User}},
	{func(t *i18n.Strings) string { return t.StageInstall }, true, []step{stepInstalling, stepDone, stepFailed}},
}

// visibleStages returns the stages relevant for this run and the index of
// the current one.
func (m *Model) visibleStages() ([]stage, int) {
	var out []stage
	cur := 0
	for _, st := range stages {
		show := st.always
		isCur := false
		for _, s := range st.steps {
			if m.applicable(s) {
				show = true
			}
			if s == m.step {
				isCur = true
			}
		}
		if !show && !isCur {
			continue
		}
		if isCur {
			cur = len(out)
		}
		out = append(out, st)
	}
	return out, cur
}

func (m *Model) showSidebar() bool { return m.width >= minSidebarCols }

func (m *Model) panelWidth() int {
	w := m.width
	if m.showSidebar() {
		w -= sidebarWidth
	}
	return max(w, 20)
}

// panel returns the main panel style; it is padded less when the sidebar
// is hidden, so that narrow terminals keep more room for text.
func (m *Model) panel() lipgloss.Style {
	if m.showSidebar() {
		return panelStyle
	}
	return panelStyle.PaddingLeft(2).PaddingRight(2)
}

// panelInner is the full usable width inside the main panel.
func (m *Model) panelInner() int {
	return max(m.panelWidth()-m.panel().GetHorizontalFrameSize(), 16)
}

// textWidth is the width prose is wrapped to in the main panel.
func (m *Model) textWidth() int {
	return min(m.panelInner(), maxTextWidth)
}

// wrap wraps s to textWidth. Words longer than that (URLs, paths) are put
// on their own line unbroken if they fit in the panel.
func (m *Model) wrap(s string) string {
	return wrapText(s, m.textWidth(), m.panelInner())
}

// wrapText word-wraps s to width. A word wider than width gets a line of
// its own and is only broken if it is also wider than limit.
func wrapText(s string, width, limit int) string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if lipgloss.Width(line) <= width {
			out = append(out, line)
			continue
		}
		cur := ""
		flush := func() {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
		}
		for _, w := range strings.Fields(line) {
			ww := lipgloss.Width(w)
			switch {
			case ww > width:
				flush()
				if ww > limit {
					w = lipgloss.NewStyle().Width(limit).Render(w)
				}
				out = append(out, w)
			case cur == "":
				cur = w
			case lipgloss.Width(cur)+1+ww <= width:
				cur += " " + w
			default:
				flush()
				cur = w
			}
		}
		flush()
	}
	return strings.Join(out, "\n")
}

// View implements tea.Model.
func (m *Model) View() string {
	header := m.headerView()
	footer := m.footerView()
	bodyH := max(m.height-lipgloss.Height(header)-lipgloss.Height(footer), 1)

	panel := m.panel().Width(m.panelWidth()).Height(bodyH).MaxHeight(bodyH).Render(m.panelView())
	body := panel
	if m.showSidebar() {
		side := sidebarStyle.
			Width(sidebarWidth - sidebarStyle.GetHorizontalBorderSize()).
			Height(bodyH).MaxHeight(bodyH).
			Render(m.sidebarView(bodyH - sidebarStyle.GetVerticalPadding()))
		body = lipgloss.JoinHorizontal(lipgloss.Top, side, panel)
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (m *Model) headerView() string {
	t := m.t()
	left := headerTitleStyle.Render(" ◆ "+m.p.Title+" ") + headerDimStyle.Render(m.p.ProfileName.In(m.lang)+" ")
	st, cur := m.visibleStages()
	lang := strings.ToUpper(string(m.lang))
	right := headerDimStyle.Render(fmt.Sprintf(" %s · "+t.StepOf+" ", lang, cur+1, len(st)))
	if !m.showSidebar() {
		right = headerDimStyle.Render(fmt.Sprintf(" %s · %s · %d/%d ", lang, st[cur].name(t), cur+1, len(st)))
	}
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		return headerStyle.Width(m.width).MaxHeight(1).Render(left)
	}
	return left + headerStyle.Render(strings.Repeat(" ", gap)) + right
}

// ---------------------------------------------------------------- sidebar

func (m *Model) sidebarView(height int) string {
	t := m.t()
	inner := sidebarWidth - sidebarStyle.GetHorizontalFrameSize()
	st, cur := m.visibleStages()

	// Progress
	steps := []string{sectionStyle.Render(t.Progress)}
	for i, s := range st {
		var icon, name string
		label := truncate(s.name(t), inner-2)
		switch {
		case i < cur || m.step == stepDone:
			icon, name = okStyle.Render("✓"), textStyle.Render(label)
		case i == cur && m.step == stepFailed:
			icon, name = errorStyle.Render("✗"), errorStyle.Render(label)
		case i == cur:
			icon, name = selectedStyle.Render("▸"), selectedStyle.Render(label)
		default:
			icon, name = mutedStyle.Render("○"), mutedStyle.Render(label)
		}
		steps = append(steps, icon+" "+name)
	}

	// Summary of the choices made so far, one aligned line per entry.
	const keyW = 10
	summary := []string{sectionStyle.Render(t.Summary)}
	kv := func(k, v string) {
		summary = append(summary, mutedStyle.Width(keyW).Render(k)+textStyle.Render(truncate(v, inner-keyW)))
	}
	kv(t.KeyNetwork, strings.Join(m.p.SSIDs, ", "))
	kv(t.KeyMethod, m.p.EAPOuter+methodSuffix(m.p))
	if m.chosen != nil {
		kv(t.KeyBackend, m.chosen.Info().Name)
	}
	if m.creds.Username != "" && m.step > stepP12User {
		kv(t.KeyIdentity, m.creds.Username)
	}
	if m.step > stepWired && m.wired {
		kv(t.KeyWired, "802.1X")
	}

	upper := strings.Join(steps, "\n") + "\n\n" + strings.Join(summary, "\n")

	// Support block, anchored to the bottom.
	support := strings.Join([]string{
		ruleStyle.Render(strings.Repeat("─", inner)),
		sectionStyle.Render(t.Support),
		textStyle.Render(truncate(m.p.Email, inner)),
		lipgloss.NewStyle().Foreground(colFaint).Render(truncate(t.CreditLine, inner)),
	}, "\n")

	gap := height - lipgloss.Height(upper) - lipgloss.Height(support)
	if gap < 1 { // not enough room: drop the support block
		return upper
	}
	return upper + strings.Repeat("\n", gap) + support
}

// truncate shortens s to at most w cells, adding an ellipsis.
func truncate(s string, w int) string {
	if lipgloss.Width(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r))+1 > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

func methodSuffix(p *profile.Profile) string {
	if p.EAPInner != "" && p.EAPInner != profile.InnerSilverBullet && p.UsesPassword() {
		return "/" + p.EAPInner
	}
	return ""
}

// ---------------------------------------------------------------- footer

type binding struct{ key, desc string }

func (m *Model) footerView() string {
	var parts []string
	bs := m.bindings()
	if m.step != stepInstalling {
		// Last, so it is the first to be cut off on narrow terminals.
		bs = append(bs, binding{"ctrl+l", m.lang.Next().Name()})
	}
	sep := helpSepStyle.Render("  ·  ")
	room := m.width - footerStyle.GetHorizontalFrameSize()
	for i, b := range bs {
		part := helpKeyStyle.Render(b.key) + " " + helpDescStyle.Render(b.desc)
		// Drop hints that do not fit whole (but always keep the first).
		if i > 0 && lipgloss.Width(strings.Join(append(parts, part), sep)) > room {
			break
		}
		parts = append(parts, part)
	}
	line := strings.Join(parts, sep)
	rule := ruleStyle.Render(strings.Repeat("─", max(m.width, 1)))
	return rule + "\n" + footerStyle.Width(m.width).MaxHeight(1).Render(line)
}

func (m *Model) bindings() []binding {
	t := m.t()
	quit := binding{"esc", t.HelpQuit}
	if m.confirmQuit {
		return []binding{{"←/→", t.HelpChoose}, {"enter", t.HelpConfirm}, {"esc", t.HelpStay}}
	}
	switch m.step {
	case stepIntro:
		return []binding{{"enter", t.HelpContinue}, quit}
	case stepConfirm, stepTerms, stepDirExists, stepPlaintext, stepWired:
		return []binding{{"←/→", t.HelpChoose}, {t.HelpYesNoKeys, t.HelpAnswer}, {"enter", t.HelpConfirm}, quit}
	case stepBackend:
		if m.probes == nil {
			return []binding{quit}
		}
		return []binding{{"↑/↓", t.HelpSelect}, {"enter", t.HelpUseBackend}, quit}
	case stepCreds:
		return []binding{{"tab/↑/↓", t.HelpMove}, {"enter", t.HelpNextSubmit}, {"ctrl+r", m.revealLabel()}, quit}
	case stepP12Pass:
		return []binding{{"enter", t.HelpSubmit}, {"ctrl+r", m.revealLabel()}, quit}
	case stepP12File, stepP12User:
		return []binding{{"enter", t.HelpSubmit}, quit}
	case stepInstalling:
		return []binding{{"", t.HelpWait}}
	case stepDone, stepFailed:
		return []binding{{"enter", t.HelpExit}}
	}
	return nil
}

func (m *Model) revealLabel() string {
	if m.reveal {
		return m.t().HidePassword
	}
	return m.t().ShowPassword
}

// ---------------------------------------------------------------- panel

func (m *Model) titled(title, body string) string {
	return headingStyle.Render(title) + "\n" +
		ruleStyle.Render(strings.Repeat("─", min(lipgloss.Width(title)+2, m.textWidth()))) + "\n\n" + body
}

func (m *Model) panelView() string {
	t := m.t()
	if m.confirmQuit {
		box := calloutStyle.BorderForeground(colWarn).Width(m.calloutWidth(48)).Render(
			warnStyle.Bold(true).Render(t.Quit) + "\n\n" +
				mutedStyle.Render(t.QuitNoChanges) + "\n\n" +
				m.buttons(m.quitYes, t.QuitButton, t.StayButton))
		return m.titled(t.QuitTitle, box)
	}

	switch m.step {
	case stepIntro:
		return m.titled(t.StageWelcome, m.wrap(m.p.InitInfoText(m.lang))+"\n\n"+activeButtonStyle.Render(t.GetStarted))

	case stepConfirm:
		return m.question(t.StageEligibility, m.p.InitConfirmationText(m.lang), t.Continue)

	case stepTerms:
		return m.question(t.TermsTitle, m.p.TermsOfUse.In(m.lang), t.Continue)

	case stepDirExists:
		return m.question(t.ExistingConfig, fmt.Sprintf(t.CatDirExists, m.opts.Store.Dir), t.Continue)

	case stepPlaintext:
		warn := calloutStyle.BorderForeground(colWarn).Width(m.calloutWidth(m.textWidth())).
			Render(badgeWarn.Render(t.Warning) + "\n\n" + t.PlaintextWarning)
		return m.titled(m.chosen.Info().Name, warn+"\n\n"+boldStyle.Render(t.WriteFile)+"\n\n"+m.buttons(m.yes, t.Yes, t.No))

	case stepWired:
		return m.question(t.StageWired, t.Wired, "")

	case stepBackend:
		return m.backendView()

	case stepCreds:
		return m.credsView()

	case stepP12File:
		return m.titled(t.CertTitle,
			m.wrap(fmt.Sprintf(t.SelectYour, t.P12Title))+"\n\n"+
				m.field(t.CertFile, 0, t.TildeHint)+m.errLine())

	case stepP12Pass:
		s := m.wrap(t.CertProtected) + "\n\n" + m.field(t.ImportPassword, 0, "")
		if m.busy {
			s += "\n" + m.spinner.View() + " " + t.CheckingCert
		}
		return m.titled(t.CertPassTitle, s+m.errLine())

	case stepP12User:
		return m.titled(t.Username,
			m.wrap(t.NoIdentity)+"\n\n"+
				m.field(t.Username, 0, m.usernameHint())+m.usernameGuide()+m.errLine())

	case stepInstalling:
		name := "backend"
		if m.chosen != nil {
			name = m.chosen.Info().Name
		}
		return m.titled(t.Installing, m.spinner.View()+" "+fmt.Sprintf(t.Configuring, boldStyle.Render(name)))

	case stepDone:
		return m.doneView()

	case stepFailed:
		s := badgeError.Render("✗ "+t.Failed) + "\n\n" + errorStyle.Render(m.wrap(fmt.Sprint(m.outcome.Err))) +
			"\n\n" + mutedStyle.Render(m.wrap(fmt.Sprintf(t.FailedHint, m.p.Email)))
		return m.titled(t.FailedTitle, s)
	}
	return ""
}

// calloutWidth is the Width to give calloutStyle so that the box,
// including its border, is at most want cells wide and fits the panel.
func (m *Model) calloutWidth(want int) int {
	return min(want, m.textWidth()) - calloutStyle.GetHorizontalBorderSize()
}

func (m *Model) buttons(yes bool, yesLabel, noLabel string) string {
	y, n := buttonStyle, buttonStyle
	if yes {
		y = activeButtonStyle
	} else {
		n = activeButtonStyle
	}
	return y.Render(yesLabel) + "  " + n.Render(noLabel)
}

func (m *Model) question(title, text, prompt string) string {
	s := m.wrap(text) + "\n\n"
	if prompt != "" {
		s += boldStyle.Render(prompt) + "\n\n"
	}
	return m.titled(title, s+m.buttons(m.yes, m.t().Yes, m.t().No))
}

func (m *Model) errLine() string {
	if m.errMsg == nil {
		return ""
	}
	return "\n" + errorStyle.Render(m.wrap("✗ "+m.errMsg(m.lang)))
}

// field renders a labelled text input with a focus bar.
func (m *Model) field(label string, idx int, hint string) string {
	if idx >= len(m.inputs) {
		return ""
	}
	bar, lab := ruleStyle.Render("│ "), mutedStyle.Render(label)
	if idx == m.focus {
		bar, lab = selectedStyle.Render("┃ "), selectedStyle.Render(label)
	}
	s := lab + "\n" + bar + m.inputs[idx].View() + "\n"
	if hint != "" {
		// Hints are indented under the input and wrapped like prose, so
		// that URLs in them stay on one line where possible.
		for _, line := range strings.Split(wrapText(hint, m.textWidth()-2, m.panelInner()-2), "\n") {
			s += mutedStyle.Render("  "+line) + "\n"
		}
	}
	return s
}

// usernameHint is the example shown under username fields.
func (m *Model) usernameHint() string {
	if m.p.UserRealm == "" {
		return ""
	}
	return fmt.Sprintf(m.t().Example, "user@"+m.p.UserRealm)
}

// usernameGuide renders the link to the username format guide, if the
// profile has one, indented to sit under a field's hint.
func (m *Model) usernameGuide() string {
	u := m.p.UsernameHelp.In(m.lang)
	if u == "" {
		return ""
	}
	label := m.t().UsernameGuide
	if !m.hyperlinks {
		// No OSC 8 support: show the URL itself so it can be copied.
		var s string
		for _, line := range strings.Split(wrapText(label+": "+u, m.textWidth()-2, m.panelInner()-2), "\n") {
			s += mutedStyle.Render("  "+line) + "\n"
		}
		return s
	}
	return "  " + hyperlink(u, linkStyle.Render(label)+mutedStyle.Render(" ↗")) + "\n"
}

// hyperlink wraps text in an OSC 8 terminal hyperlink to url.
func hyperlink(url, text string) string {
	return ansi.SetHyperlink(url) + text + ansi.ResetHyperlink()
}

// supportsHyperlinks reports whether the terminal can be sent OSC 8
// hyperlinks. Terminals without support normally ignore them, but the
// Linux console prints them as text, and "dumb" terminals may too.
func supportsHyperlinks(getenv func(string) string) bool {
	switch getenv("TERM") {
	case "", "dumb", "linux":
		return false
	}
	return true
}

var termHyperlinks = supportsHyperlinks(os.Getenv)

func (m *Model) credsView() string {
	t := m.t()
	var s strings.Builder
	s.WriteString(m.wrap(t.CredentialsPrompt) + "\n\n")
	s.WriteString(m.field(t.Username, fieldUser, m.usernameHint()) + m.usernameGuide() + "\n")
	s.WriteString(m.field(t.Password, fieldPass, "") + "\n")
	s.WriteString(m.field(t.RepeatPassword, fieldRepeat, ""))
	if m.passwordsMismatch() {
		s.WriteString(warnStyle.Render("  ⚠ "+t.PasswordMismatch) + "\n")
	}
	s.WriteString(m.errLine())
	return m.titled(t.StageCredentials, s.String())
}

func (m *Model) backendView() string {
	t := m.t()
	if m.probes == nil {
		return m.titled(t.StageBackend, m.spinner.View()+" "+t.Detecting)
	}
	var s strings.Builder
	s.WriteString(m.wrap(t.ChooseBackend) + "\n\n")
	anyUsable := false
	indent := lipgloss.NewStyle().PaddingLeft(4).Width(m.textWidth())
	for i, p := range m.probes {
		info := p.Backend.Info()
		var mark, name, state, detail string
		switch {
		case p.Unsupported != nil:
			mark, name = mutedStyle.Render("⊘"), mutedStyle.Render(info.Name)
			state, detail = errorStyle.Render(t.StateUnsupported), p.Unsupported.Error()
		case !p.Status.Available:
			mark, name = mutedStyle.Render("⊘"), mutedStyle.Render(info.Name)
			state, detail = mutedStyle.Render(t.StateUnavailable), p.Status.Detail.In(m.lang)
		default:
			anyUsable = true
			mark, name = "○", textStyle.Render(info.Name)
			if i == m.cursor {
				mark, name = selectedStyle.Render("◉"), selectedStyle.Render(info.Name)
			}
			state, detail = okStyle.Render(t.StateAvailable), p.Status.Detail.In(m.lang)
		}
		cursor := "  "
		if i == m.cursor && p.Usable() {
			cursor = selectedStyle.Render("▌ ")
		}
		line := cursor + mark + " " + name
		pad := max(m.textWidth()-lipgloss.Width(line)-lipgloss.Width(state), 1)
		s.WriteString(line + strings.Repeat(" ", pad) + state + "\n")
		s.WriteString(indent.Render(mutedStyle.Render(info.Description.In(m.lang))) + "\n")
		if detail != "" {
			s.WriteString(indent.Render(lipgloss.NewStyle().Foreground(colFaint).Render(detail)) + "\n")
		}
		if i < len(m.probes)-1 {
			s.WriteString("\n")
		}
	}
	if !anyUsable {
		s.WriteString("\n" + errorStyle.Render(t.NoBackend))
	}
	return m.titled(t.StageBackend, strings.TrimRight(s.String(), "\n"))
}

func (m *Model) doneView() string {
	t := m.t()
	var s strings.Builder
	s.WriteString(badgeOK.Render("✓ "+strings.ToUpper(t.InstallFinished)) + "\n\n")

	var rows [][2]string
	if m.chosen != nil {
		rows = append(rows, [2]string{t.KeyBackend, m.chosen.Info().Name})
	}
	rows = append(rows, [2]string{t.KeyNetworks, strings.Join(m.p.SSIDs, ", ")})
	if m.creds.Username != "" {
		rows = append(rows, [2]string{t.KeyIdentity, m.creds.Username})
	}
	if m.wired {
		rows = append(rows, [2]string{t.KeyWired, t.WiredDone})
	}
	for _, r := range rows {
		s.WriteString(mutedStyle.Width(12).Render(r[0]) + textStyle.Render(r[1]) + "\n")
	}
	if m.outcome.Result != nil && len(m.outcome.Result.Notes) > 0 {
		s.WriteString("\n")
		for _, n := range m.outcome.Result.Notes {
			s.WriteString(m.wrap("• "+n.In(m.lang)) + "\n")
		}
	}
	return m.titled(t.DoneTitle, strings.TrimRight(s.String(), "\n"))
}
