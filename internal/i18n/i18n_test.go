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

package i18n

import (
	"reflect"
	"regexp"
	"slices"
	"testing"
)

var verbRE = regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z%]`)

// TestCatalogsComplete checks that every catalogue sets every field and
// uses the same format verbs as English.
func TestCatalogsComplete(t *testing.T) {
	ref := reflect.ValueOf(en)
	typ := ref.Type()
	for _, l := range All {
		v := reflect.ValueOf(*Get(l))
		for i := range typ.NumField() {
			name := typ.Field(i).Name
			s := v.Field(i).String()
			if s == "" {
				t.Errorf("%s: %s is empty", l, name)
				continue
			}
			want := verbRE.FindAllString(ref.Field(i).String(), -1)
			if got := verbRE.FindAllString(s, -1); !slices.Equal(got, want) {
				t.Errorf("%s: %s uses verbs %v, English uses %v", l, name, got, want)
			}
		}
	}
}

func TestDetect(t *testing.T) {
	cases := []struct {
		env  map[string]string
		want Lang
	}{
		{nil, EN},
		{map[string]string{"LANG": "de_DE.UTF-8"}, DE},
		{map[string]string{"LANG": "de_AT"}, DE},
		{map[string]string{"LANG": "en_US.UTF-8"}, EN},
		{map[string]string{"LANG": "fr_FR.UTF-8"}, EN},
		{map[string]string{"LANG": "C"}, EN},
		{map[string]string{"LANG": "de_DE.UTF-8", "LC_ALL": "C.UTF-8"}, EN},
		{map[string]string{"LANG": "en_GB.UTF-8", "LC_MESSAGES": "de_CH"}, DE},
		{map[string]string{"LC_ALL": "de_DE@euro", "LC_MESSAGES": "en_US"}, DE},
	}
	for _, c := range cases {
		if got := detect(func(k string) string { return c.env[k] }); got != c.want {
			t.Errorf("detect(%v) = %s, want %s", c.env, got, c.want)
		}
	}
}

func TestParse(t *testing.T) {
	for in, want := range map[string]Lang{
		"de": DE, "DE": DE, "de_DE.UTF-8": DE, "Deutsch": DE, "german": DE,
		"en": EN, "en-US": EN, "English": EN,
	} {
		if got, err := Parse(in); err != nil || got != want {
			t.Errorf("Parse(%q) = %s, %v; want %s", in, got, err, want)
		}
	}
	for _, in := range []string{"", "fr", "klingon"} {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q): expected error", in)
		}
	}
}

func TestNextAndText(t *testing.T) {
	if EN.Next() != DE || DE.Next() != EN {
		t.Error("Next does not cycle EN -> DE -> EN")
	}
	tx := Text{EN: "hello", DE: "hallo"}
	if tx.In(DE) != "hallo" || tx.In(EN) != "hello" || tx.In("fr") != "hello" {
		t.Error("Text.In does not fall back to English")
	}
	if Plain("x").In(DE) != "x" {
		t.Error("Plain text should read the same in every language")
	}
}
