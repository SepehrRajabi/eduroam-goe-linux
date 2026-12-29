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
	"image/color"

	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

// Colours and styles are package state, rebuilt by setStyles once Bubble Tea
// reports the terminal's background colour. Until then the dark palette is
// used, which is also what most terminals have.
var (
	colAccent, colAccentBg, colText, colMuted, colFaint,
	colSubtleBg, colError, colOK, colWarn, colOnAccent color.Color

	headerStyle, headerTitleStyle, headerDimStyle, sidebarStyle,
	panelStyle, footerStyle, eyebrowStyle, titleStyle,
	subtitleStyle, ruleStyle, textStyle, mutedStyle,
	faintStyle, errorStyle, okStyle, warnStyle,
	selectedStyle, boldStyle, sectionStyle, linkStyle,
	noteStyle, cardStyle, alertStyle, inputStyle,
	keycapStyle, helpDescStyle, buttonStyle, activeButtonStyle,
	badgeOK, badgeError, badgeWarn lipgloss.Style
)

// darkBackground is the background setStyles last built the styles for.
var darkBackground = true

func init() { setStyles(true) }

// inputStyles returns the text input styles matching the current palette.
func inputStyles() textinput.Styles {
	s := textinput.DefaultStyles(darkBackground)
	s.Focused.Placeholder, s.Blurred.Placeholder = mutedStyle, mutedStyle
	s.Focused.Text, s.Blurred.Text = textStyle, textStyle
	return s
}

// setStyles builds every colour and style for a light or dark background.
func setStyles(dark bool) {
	darkBackground = dark
	ld := lipgloss.LightDark(dark)

	colAccent = ld(lipgloss.Color("#1F5FAD"), lipgloss.Color("#6CA8F0"))
	colAccentBg = ld(lipgloss.Color("#1F5FAD"), lipgloss.Color("#2D5F9E"))
	colText = ld(lipgloss.Color("#1A1A1A"), lipgloss.Color("#E6E6E6"))
	colMuted = ld(lipgloss.Color("#5F5F5F"), lipgloss.Color("#9A9A9A"))
	colFaint = ld(lipgloss.Color("#C4C4C4"), lipgloss.Color("#4A4A4A"))
	colSubtleBg = ld(lipgloss.Color("#ECECEC"), lipgloss.Color("#2C2C2C"))
	colError = ld(lipgloss.Color("#B3261E"), lipgloss.Color("#F2827A"))
	colOK = ld(lipgloss.Color("#1E7B34"), lipgloss.Color("#6FCF87"))
	colWarn = ld(lipgloss.Color("#8A5A00"), lipgloss.Color("#F0C060"))
	colOnAccent = lipgloss.Color("#FFFFFF")

	// Frame
	headerStyle = lipgloss.NewStyle().Background(colAccentBg).Foreground(colOnAccent)
	headerTitleStyle = headerStyle.Bold(true)
	headerDimStyle = headerStyle.Foreground(ld(lipgloss.Color("#D6E4F5"), lipgloss.Color("#B9CCE6")))
	sidebarStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, true, false, false).
		BorderForeground(colFaint).
		Padding(1, 2, 0, 2)
	panelStyle = lipgloss.NewStyle().Padding(1, 3, 0, 3)
	footerStyle = lipgloss.NewStyle().Padding(0, 1)

	// Page heading
	eyebrowStyle = lipgloss.NewStyle().Foreground(colMuted).Bold(true)
	titleStyle = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	subtitleStyle = lipgloss.NewStyle().Foreground(colMuted)

	// Text
	ruleStyle = lipgloss.NewStyle().Foreground(colFaint)
	textStyle = lipgloss.NewStyle().Foreground(colText)
	mutedStyle = lipgloss.NewStyle().Foreground(colMuted)
	faintStyle = lipgloss.NewStyle().Foreground(colFaint)
	errorStyle = lipgloss.NewStyle().Foreground(colError)
	okStyle = lipgloss.NewStyle().Foreground(colOK)
	warnStyle = lipgloss.NewStyle().Foreground(colWarn)
	selectedStyle = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	boldStyle = lipgloss.NewStyle().Bold(true)
	sectionStyle = lipgloss.NewStyle().Foreground(colMuted).Bold(true)
	linkStyle = lipgloss.NewStyle().Foreground(colAccent).Underline(true)

	// Blocks
	noteStyle = lipgloss.NewStyle().
		Border(lipgloss.ThickBorder(), false, false, false, true).
		BorderForeground(colAccent).
		PaddingLeft(1)
	cardStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colFaint).
		Padding(0, 1)
	alertStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	inputStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colFaint).Padding(0, 1)

	// Help footer
	keycapStyle = lipgloss.NewStyle().Foreground(colText).Background(colSubtleBg).Padding(0, 1)
	helpDescStyle = lipgloss.NewStyle().Foreground(colMuted)

	// Buttons
	buttonStyle = lipgloss.NewStyle().Padding(0, 3).Foreground(colMuted).Background(colSubtleBg)
	activeButtonStyle = lipgloss.NewStyle().Padding(0, 3).Bold(true).Foreground(colOnAccent).Background(colAccentBg)

	// Badges
	badgeOK = lipgloss.NewStyle().Bold(true).Padding(0, 1).Foreground(colOnAccent).Background(ld(lipgloss.Color("#1E7B34"), lipgloss.Color("#2F7D45")))
	badgeError = lipgloss.NewStyle().Bold(true).Padding(0, 1).Foreground(colOnAccent).Background(ld(lipgloss.Color("#B3261E"), lipgloss.Color("#A33A33")))
	badgeWarn = lipgloss.NewStyle().Bold(true).Padding(0, 1).Foreground(lipgloss.Color("#1A1A1A")).Background(ld(lipgloss.Color("#F0C060"), lipgloss.Color("#E0B050")))
}
