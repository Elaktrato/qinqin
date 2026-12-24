package main

import (
	"slices"
	"testing"
)

// TestSpainIPA checks that Madrid's standard is picked over one region's or a dialect's transcription and over an
// editor's placeholder, with the sounds as kaikki.org gives them for el, estar and hacer.
func TestSpainIPA(t *testing.T) {
	cases := map[string]struct {
		sounds []kSound
		want   []string
	}{
		"el": {[]kSound{{IPA: "/el/"}, {IPA: "[el]"}, {IPA: "/eɾ/", Tags: []string{"Andalusia"}},
			{IPA: "/e/", Tags: []string{"dialectal"}}}, []string{"/el/"}},
		"estar": {[]kSound{{IPA: "/esˈtaɾ/"}, {IPA: "[esˈt̪aɾ]"},
			{IPA: "[e(h)ˈt̪(ʰ)a(ɾ) ~ e(h)ˈt̻͡s̪(ʰ)a(ɾ)]", Tags: []string{"Andalusia"}}}, []string{"/esˈtaɾ/"}},
		"hacer": {[]kSound{{IPA: "/aˈseɾ/", Tags: []string{"Latin-America"}}, {IPA: "/aˈθeɾ/", Tags: []string{"Spain"}}},
			[]string{"/aˈθeɾ/"}},
		"placeholder": {[]kSound{{IPA: "[…]"}}, nil},
		"region only": {[]kSound{{IPA: "/eɾ/", Tags: []string{"Andalusia"}}}, nil},
	}
	for name, c := range cases {
		var st ipaStats
		if got := spainIPA(c.sounds, &st); !slices.Equal(got, c.want) {
			t.Errorf("%s: spainIPA = %q, want %q", name, got, c.want)
		}
	}
}
