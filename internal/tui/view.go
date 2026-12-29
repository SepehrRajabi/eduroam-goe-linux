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
	"image/color"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/SepehrRajabi/eduroam-goe-linux/internal/i18n"
	"github.com/SepehrRajabi/eduroam-goe-linux/internal/profile"
)

// Layout constants.
const (
	sidebarWidth   = 36 // including padding and border
	minSidebarCols = 84 // below this terminal width the sidebar is hidden
	maxTextWidth   = 72
	maxInputWidth  = 48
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

// View implements tea.Model. The installer runs full screen.
func (m *Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.WindowTitle = m.p.Title
	return v
}

// render draws the whole screen.
func (m *Model) render() string {
	header := m.headerView()
	footer := m.footerView()
	bodyH := max(m.height-lipgloss.Height(header)-lipgloss.Height(footer), 1)

	// Render the panel; if it is too tall for the window, render it again
	// in compact form (single-line inputs).
	content := m.panelView()
	if lipgloss.Height(content) > bodyH-m.panel().GetVerticalPadding() {
		m.compact = true
		content = m.panelView()
		m.compact = false
	}
	panel := m.panel().Width(m.panelWidth()).Height(bodyH).MaxHeight(bodyH).Render(content)
	body := panel
	if m.showSidebar() {
		side := sidebarStyle.
			Width(sidebarWidth).
			Height(bodyH).MaxHeight(bodyH).
			Render(m.sidebarView(bodyH - sidebarStyle.GetVerticalPadding()))
		body = lipgloss.JoinHorizontal(lipgloss.Top, side, panel)
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

// ---------------------------------------------------------------- header

func (m *Model) headerView() string {
	left := headerTitleStyle.Render(" ◆ "+m.p.Title+" ") + headerDimStyle.Render(" "+m.p.ProfileName.In(m.lang)+" ")

	// Language switcher: the active language is highlighted.
	var langs []string
	for _, l := range i18n.All {
		code := strings.ToUpper(string(l))
		if l == m.lang {
			langs = append(langs, headerTitleStyle.Render(code))
		} else {
			langs = append(langs, headerDimStyle.Render(code))
		}
	}
	right := headerDimStyle.Render(" ") + strings.Join(langs, headerDimStyle.Render(" · ")) + headerDimStyle.Render(" ")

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

	support := strings.Join([]string{
		ruleStyle.Render(strings.Repeat("─", inner)),
		sectionStyle.Render(t.Support),
		textStyle.Render(truncate(m.p.Email, inner)),
		faintStyle.Render(truncate(t.CreditLine, inner)),
	}, "\n")
	summary := m.summaryView(inner)

	// Use the connected stepper if there is room for it, else a compact one.
	upper := m.stepperView(inner, true) + "\n\n" + summary
	if lipgloss.Height(upper)+lipgloss.Height(support)+1 > height {
		upper = m.stepperView(inner, false) + "\n\n" + summary
	}
	gap := height - lipgloss.Height(upper) - lipgloss.Height(support)
	if gap < 1 { // not enough room: drop the support block
		return upper
	}
	return upper + strings.Repeat("\n", gap) + support
}

// stepperView renders the progress as a vertical stepper. With connect,
// the steps are joined by a line.
func (m *Model) stepperView(inner int, connect bool) string {
	t := m.t()
	st, cur := m.visibleStages()
	lines := []string{sectionStyle.Render(t.Progress)}
	for i, s := range st {
		label := truncate(s.name(t), inner-2)
		done := i < cur || m.step == stepDone
		var icon, name string
		switch {
		case done:
			icon, name = okStyle.Render("✓"), textStyle.Render(label)
		case i == cur && m.step == stepFailed:
			icon, name = errorStyle.Render("✗"), errorStyle.Bold(true).Render(label)
		case i == cur:
			icon, name = selectedStyle.Render("●"), selectedStyle.Render(label)
		default:
			icon, name = faintStyle.Render("○"), mutedStyle.Render(label)
		}
		if connect && i > 0 {
			bar := faintStyle.Render("│")
			if done || i == cur {
				bar = okStyle.Render("│")
				if !done {
					bar = selectedStyle.Render("│")
				}
			}
			lines = append(lines, bar)
		}
		lines = append(lines, icon+" "+name)
	}
	return strings.Join(lines, "\n")
}

// summaryView lists the choices made so far.
func (m *Model) summaryView(inner int) string {
	t := m.t()
	const keyW = 11
	lines := []string{sectionStyle.Render(t.Summary)}
	kv := func(k, v string) {
		lines = append(lines, mutedStyle.Width(keyW).Render(truncate(k, keyW-1))+textStyle.Render(truncate(v, inner-keyW)))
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
	return strings.Join(lines, "\n")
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
		// Last, so it is the first to be dropped on narrow terminals.
		bs = append(bs, binding{"ctrl+l", m.lang.Next().Name()})
	}
	const sep = "   "
	room := m.width - footerStyle.GetHorizontalFrameSize()
	for i, b := range bs {
		part := helpDescStyle.Render(b.desc)
		if b.key != "" {
			part = keycapStyle.Render(b.key) + " " + part
		}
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
	if m.confirmQuit {
		return []binding{{"←/→", t.HelpChoose}, {"enter", t.HelpConfirm}, {"esc", t.HelpStay}}
	}
	bs := m.stepBindings()
	if m.canGoBack() {
		// Insert "back" before the last hint (quit / exit).
		last := len(bs) - 1
		bs = append(bs[:last:last], binding{"shift+tab", t.HelpBack}, bs[last])
	}
	return bs
}

func (m *Model) stepBindings() []binding {
	t := m.t()
	quit := binding{"esc", t.HelpQuit}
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
		return []binding{{"tab", t.HelpMove}, {"enter", t.HelpNextSubmit}, {"ctrl+r", m.revealLabel()}, quit}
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

// ---------------------------------------------------------------- building blocks

// page renders a screen: a step counter, the title, a one-line subtitle
// saying what the screen is for, and the body.
func (m *Model) page(title, subtitle, body string) string {
	t := m.t()
	st, cur := m.visibleStages()
	eyebrow := strings.ToUpper(fmt.Sprintf(t.StepOf, cur+1, len(st)))
	if !m.showSidebar() {
		eyebrow += " · " + strings.ToUpper(st[cur].name(t))
	}
	var b strings.Builder
	b.WriteString(eyebrowStyle.Render(truncate(eyebrow, m.panelInner())))
	b.WriteString("\n")
	b.WriteString(titleStyle.Render(title))
	b.WriteString("\n")
	if subtitle != "" {
		b.WriteString(subtitleStyle.Render(m.wrap(subtitle)))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(body)
	return b.String()
}

// note renders text quoted from the institution profile, set off by an
// accent bar.
func (m *Model) note(text string) string {
	w := m.textWidth() - noteStyle.GetHorizontalFrameSize()
	return noteStyle.Render(textStyle.Render(wrapText(text, w, m.panelInner()-noteStyle.GetHorizontalFrameSize())))
}

// card renders key/value rows in a box.
func (m *Model) card(rows [][2]string) string {
	keyW := 0
	for _, r := range rows {
		keyW = max(keyW, lipgloss.Width(r[0]))
	}
	keyW += 2
	valW := max(m.textWidth()-cardStyle.GetHorizontalFrameSize()-keyW, 8)
	var lines []string
	for _, r := range rows {
		val := r[1]
		if !strings.Contains(val, "\x1b]8;") { // do not wrap hyperlinks
			val = textStyle.Render(wrapText(val, valW, valW))
		}
		key := mutedStyle.Width(keyW).Render(r[0])
		lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Top, key, val))
	}
	return cardStyle.Render(strings.Join(lines, "\n"))
}

// alert renders a coloured box with a badge and text.
func (m *Model) alert(col color.Color, badge lipgloss.Style, label, text string, width int) string {
	w := min(width, m.textWidth()) - alertStyle.GetHorizontalFrameSize()
	body := badge.Render(label)
	if text != "" {
		body += "\n\n" + wrapText(text, w, w)
	}
	return alertStyle.BorderForeground(col).Width(w + alertStyle.GetHorizontalFrameSize()).Render(body)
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

// question renders an optional note, a prompt and yes/no buttons.
func (m *Model) question(text, prompt string) string {
	s := ""
	if text != "" {
		s = m.note(text) + "\n\n"
	}
	if prompt != "" {
		s += boldStyle.Render(prompt) + "\n\n"
	}
	return s + m.buttons(m.yes, m.t().Yes, m.t().No)
}

func (m *Model) errLine() string {
	if m.errMsg == nil {
		return ""
	}
	return "\n" + errorStyle.Render(m.wrap("✗ "+m.errMsg(m.lang))) + "\n"
}

// field renders a labelled, boxed text input. The box is highlighted when
// the input has focus.
func (m *Model) field(label string, idx int, hint string) string {
	if idx >= len(m.inputs) {
		return ""
	}
	w := min(m.textWidth(), maxInputWidth)
	box := inputStyle
	lab, bar := mutedStyle.Render(label), ruleStyle.Render("│ ")
	if idx == m.focus {
		box = box.BorderForeground(colAccent)
		lab, bar = selectedStyle.Render(label), selectedStyle.Render("┃ ")
	}
	in := m.inputs[idx]
	var s string
	if m.compact {
		in.SetWidth(max(w-3, 4))
		s = lab + "\n" + bar + in.View() + "\n"
	} else {
		in.SetWidth(max(w-box.GetHorizontalFrameSize()-1, 4))
		s = lab + "\n" + box.Width(w).Render(in.View()) + "\n"
	}
	if hint != "" {
		for _, line := range strings.Split(wrapText(hint, m.textWidth()-1, m.panelInner()-1), "\n") {
			s += mutedStyle.Render(" "+line) + "\n"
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
	return " " + m.link(m.t().UsernameGuide, u, m.textWidth()-1) + "\n"
}

// link renders label as a hyperlink to url, or, if the terminal does not
// support hyperlinks, as "label: url" wrapped to width.
func (m *Model) link(label, url string, width int) string {
	if m.hyperlinks {
		return hyperlink(url, linkStyle.Render(label)+mutedStyle.Render(" ↗"))
	}
	return mutedStyle.Render(wrapText(label+": "+url, width, m.panelInner()))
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

// ---------------------------------------------------------------- screens

func (m *Model) panelView() string {
	t := m.t()
	if m.confirmQuit {
		box := alertStyle.BorderForeground(colWarn).Render(
			warnStyle.Bold(true).Render(t.Quit) + "\n\n" + m.buttons(m.quitYes, t.QuitButton, t.StayButton))
		return m.page(t.QuitTitle, t.QuitNoChanges, box)
	}

	switch m.step {
	case stepIntro:
		return m.welcomeView()

	case stepConfirm:
		return m.page(t.StageEligibility, t.EligibilitySubtitle,
			m.question(m.p.InitConfirmationText(m.lang), t.Continue))

	case stepTerms:
		return m.page(t.TermsTitle, t.TermsSubtitle, m.question(m.p.TermsOfUse.In(m.lang), t.Continue))

	case stepDirExists:
		return m.page(t.ExistingConfig, t.ExistingSubtitle,
			m.question(fmt.Sprintf(t.CatDirExists, m.opts.Store.Dir), t.Continue))

	case stepPlaintext:
		warn := m.alert(colWarn, badgeWarn, t.Warning, t.PlaintextWarning, m.textWidth())
		return m.page(m.chosen.Info().Name, t.PlaintextSubtitle,
			warn+"\n\n"+boldStyle.Render(t.WriteFile)+"\n\n"+m.buttons(m.yes, t.Yes, t.No))

	case stepWired:
		return m.page(t.StageWired, t.WiredSubtitle, m.question(t.Wired, ""))

	case stepBackend:
		return m.backendView()

	case stepCreds:
		return m.credsView()

	case stepP12File:
		return m.page(t.CertTitle, fmt.Sprintf(t.SelectYour, t.P12Title),
			m.field(t.CertFile, 0, t.TildeHint)+m.errLine())

	case stepP12Pass:
		s := m.field(t.ImportPassword, 0, "")
		if m.busy {
			s += "\n" + m.spinner.View() + " " + t.CheckingCert + "\n"
		}
		return m.page(t.CertPassTitle, t.CertProtected, s+m.errLine())

	case stepP12User:
		return m.page(t.Username, t.NoIdentity,
			m.field(t.Username, 0, m.usernameHint())+m.usernameGuide()+m.errLine())

	case stepInstalling:
		name := "backend"
		if m.chosen != nil {
			name = m.chosen.Info().Name
		}
		return m.page(t.Installing, t.InstallingSubtitle,
			m.spinner.View()+" "+fmt.Sprintf(t.Configuring, boldStyle.Render(name)))

	case stepDone:
		return m.doneView()

	case stepFailed:
		box := m.alert(colError, badgeError, "✗ "+t.Failed, fmt.Sprint(m.outcome.Err), m.textWidth())
		return m.page(t.FailedTitle, t.FailedSubtitle,
			box+"\n\n"+mutedStyle.Render(m.wrap(fmt.Sprintf(t.FailedHint, m.p.Email))))
	}
	return ""
}

func (m *Model) welcomeView() string {
	t := m.t()
	rows := [][2]string{
		{t.KeyInstitution, m.p.InstName.In(m.lang)},
		{t.KeyNetwork, strings.Join(m.p.SSIDs, ", ")},
	}
	// Without hyperlinks the URL is too long for the card, so it is shown
	// below it on a line of its own.
	help := ""
	if u := m.p.URL.In(m.lang); u != "" {
		if m.hyperlinks {
			rows = append(rows, [2]string{t.KeyHelp, m.link(t.HelpGuide, u, 0)})
		} else {
			help = "\n" + m.link(t.HelpGuide, u, m.textWidth()) + "\n"
		}
	}
	if m.p.Email != "" && !m.showSidebar() { // the sidebar already shows it
		rows = append(rows, [2]string{t.KeySupport, m.p.Email})
	}
	body := m.card(rows) + "\n" + help + "\n" +
		activeButtonStyle.Render(t.GetStarted) + "\n\n" +
		faintStyle.Render(m.wrap(t.BasedOn))
	return m.page(t.StageWelcome, fmt.Sprintf(t.WelcomeSubtitle, m.p.ProfileName.In(m.lang)), body)
}

func (m *Model) credsView() string {
	t := m.t()
	var s strings.Builder
	s.WriteString(m.field(t.Username, fieldUser, m.usernameHint()))
	s.WriteString(m.usernameGuide())
	s.WriteString("\n")
	s.WriteString(m.field(t.Password, fieldPass, ""))
	s.WriteString("\n")
	s.WriteString(m.field(t.RepeatPassword, fieldRepeat, ""))
	if m.passwordsMismatch() {
		s.WriteString(warnStyle.Render(" ⚠ " + t.PasswordMismatch))
		s.WriteString("\n")
	}
	s.WriteString(m.errLine())
	return m.page(t.StageCredentials, t.CredentialsPrompt, s.String())
}

func (m *Model) backendView() string {
	t := m.t()
	if m.probes == nil {
		return m.page(t.StageBackend, t.ChooseBackend, m.spinner.View()+" "+t.Detecting)
	}
	var s strings.Builder
	anyUsable := false
	w := m.textWidth()
	indent := lipgloss.NewStyle().PaddingLeft(4)
	for i, p := range m.probes {
		info := p.Backend.Info()
		selected := i == m.cursor && p.Usable()
		var mark, name, state, detail string
		switch {
		case p.Unsupported != nil:
			mark, name = faintStyle.Render("⊘"), mutedStyle.Render(info.Name)
			state, detail = errorStyle.Render(t.StateUnsupported), p.Unsupported.Error()
		case !p.Status.Available:
			mark, name = faintStyle.Render("⊘"), mutedStyle.Render(info.Name)
			state, detail = mutedStyle.Render(t.StateUnavailable), p.Status.Detail.In(m.lang)
		default:
			anyUsable = true
			mark, name = mutedStyle.Render("○"), textStyle.Bold(true).Render(info.Name)
			if selected {
				mark, name = selectedStyle.Render("◉"), selectedStyle.Render(info.Name)
			}
			state, detail = okStyle.Render("● "+t.StateAvailable), p.Status.Detail.In(m.lang)
		}
		bar := "  "
		if selected {
			bar = selectedStyle.Render("▌ ")
		}
		line := bar + mark + " " + name
		pad := max(w-lipgloss.Width(line)-lipgloss.Width(state), 1)
		s.WriteString(line)
		s.WriteString(strings.Repeat(" ", pad))
		s.WriteString(state)
		s.WriteString("\n")
		desc := mutedStyle.Render(wrapText(info.Description.In(m.lang), w-4, w-4))
		if detail != "" {
			desc += "\n" + faintStyle.Render(wrapText(detail, w-4, w-4))
		}
		s.WriteString(indent.Render(desc))
		s.WriteString("\n")
		if i < len(m.probes)-1 {
			s.WriteString("\n")
		}
	}
	if !anyUsable {
		s.WriteString("\n")
		s.WriteString(errorStyle.Render(t.NoBackend))
	}
	return m.page(t.StageBackend, t.ChooseBackend, strings.TrimRight(s.String(), "\n"))
}

func (m *Model) doneView() string {
	t := m.t()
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
	var s strings.Builder
	s.WriteString(badgeOK.Render("✓ " + strings.ToUpper(t.InstallFinished)))
	s.WriteString("\n\n")
	s.WriteString(m.card(rows))
	if m.outcome.Result != nil && len(m.outcome.Result.Notes) > 0 {
		s.WriteString("\n\n")
		s.WriteString(sectionStyle.Render(t.Details))
		s.WriteString("\n")
		w := m.textWidth() - 2
		for _, n := range m.outcome.Result.Notes {
			lines := strings.Split(wrapText(n.In(m.lang), w, m.panelInner()-2), "\n")
			s.WriteString(okStyle.Render("✓ "))
			s.WriteString(mutedStyle.Render(lines[0]))
			s.WriteString("\n")
			for _, l := range lines[1:] {
				s.WriteString("  ")
				s.WriteString(mutedStyle.Render(l))
				s.WriteString("\n")
			}
		}
	}
	return m.page(t.DoneTitle, t.DoneSubtitle, strings.TrimRight(s.String(), "\n"))
}
