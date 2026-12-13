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

// Package i18n holds the user-interface languages and their message
// catalogues.
package i18n

import (
	"fmt"
	"os"
	"strings"
)

// Lang is a supported user-interface language.
type Lang string

// Supported languages.
const (
	EN Lang = "en"
	DE Lang = "de"
)

// Default is used when no supported language is requested or detected.
const Default = EN

// All lists the supported languages in the order they are cycled through.
var All = []Lang{EN, DE}

// Name returns the language's name in that language.
func (l Lang) Name() string {
	switch l {
	case DE:
		return "Deutsch"
	default:
		return "English"
	}
}

// Next returns the language after l, wrapping around.
func (l Lang) Next() Lang {
	for i, x := range All {
		if x == l {
			return All[(i+1)%len(All)]
		}
	}
	return Default
}

// Parse accepts a language code ("de"), a locale ("de_DE.UTF-8") or a
// language name ("Deutsch", "german").
func Parse(s string) (Lang, error) {
	if l, ok := fromLocale(s); ok {
		return l, nil
	}
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "english":
		return EN, nil
	case "deutsch", "german":
		return DE, nil
	}
	return "", fmt.Errorf("unsupported language %q (supported: %s)", s, codes())
}

// Detect returns the language from the environment, following the POSIX
// precedence LC_ALL, LC_MESSAGES, LANG. Unsupported or unset locales
// (including "C" and "POSIX") select Default.
func Detect() Lang { return detect(os.Getenv) }

func detect(getenv func(string) string) Lang {
	for _, v := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if s := getenv(v); s != "" {
			if l, ok := fromLocale(s); ok {
				return l
			}
			return Default
		}
	}
	return Default
}

// fromLocale extracts the language from a code or locale such as
// "de", "de_AT", "de-CH" or "de_DE.UTF-8@euro".
func fromLocale(s string) (Lang, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, "_-.@"); i >= 0 {
		s = s[:i]
	}
	for _, l := range All {
		if string(l) == s {
			return l, true
		}
	}
	return "", false
}

func codes() string {
	out := make([]string, len(All))
	for i, l := range All {
		out[i] = string(l)
	}
	return strings.Join(out, ", ")
}

// Text is a string with translations. Missing translations fall back to
// the Default language.
type Text map[Lang]string

// Plain returns a Text that reads the same in every language.
func Plain(s string) Text { return Text{Default: s} }

// In returns the text in language l.
func (t Text) In(l Lang) string {
	if s, ok := t[l]; ok {
		return s
	}
	return t[Default]
}

// Sprintf formats every translation of format with the same arguments.
func Sprintf(format Text, args ...any) Text {
	out := make(Text, len(format))
	for l, f := range format {
		out[l] = fmt.Sprintf(f, args...)
	}
	return out
}

// Get returns the message catalogue for l.
func Get(l Lang) *Strings {
	if s, ok := catalogs[l]; ok {
		return s
	}
	return catalogs[Default]
}

var catalogs = map[Lang]*Strings{EN: &en, DE: &de}
