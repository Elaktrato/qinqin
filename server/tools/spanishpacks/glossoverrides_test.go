package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/tools/internal/packkit"
)

// The committed gloss-overrides.tsv (the teacher review's meaning fixes, #207) parses, and has a line for each pack.
func TestCommittedGlossOverrides(t *testing.T) {
	ovs, err := packkit.ReadGlossOverrides("gloss-overrides.tsv")
	if err != nil {
		t.Fatal(err)
	}
	langs := map[string]int{}
	for _, o := range ovs {
		langs[o.Lang]++
	}
	if langs["en"] < 50 || langs["de"] < 50 {
		t.Errorf("lines per language: %v", langs)
	}
}

// TestGlossOverrideAddRemove: the sample build applies testdata/gloss-overrides-sample.tsv: a gloss replaced as written;
// a "+" line adds its new gloss as the first meaning (several "+" lines of one word in file order, also to a word with
// none), "+last" as the last; a new gloss "-" removes the gloss (a meaning moved: removed, then added where it
// belongs); REPORT.md counts the lines and lists the one finding no gloss.
func TestGlossOverrideAddRemove(t *testing.T) {
	out := buildSample(t)
	first := func(id string) map[string][]string {
		m := map[string][]string{}
		for k, ss := range meaningsOf(t, out, id) {
			for _, s := range ss {
				m[k] = append(m[k], s[0])
			}
		}
		return m
	}
	en, de := first(idMeaningEN), first(idMeaningDE)
	for _, c := range []struct {
		pack       map[string][]string
		key        string
		want       []string
		lang, what string
	}{
		{en, "coche|noun", []string{"car — test line"}, "en", "replaced"},
		{de, "coche|noun", []string{"Auto (test)"}, "de", "replaced"},
		{en, "casa|noun", []string{"home", "house"}, "en", "moved first"},
		{en, "dar|verb", []string{"to hand (test)", "to deal (test)", "to give"}, "en", "two added first, in file order"},
		{de, "casa|noun", []string{"Haus", "Heim, Zuhause", "Haushalt (test)"}, "de", "added last"},
		{de, "mar|noun", []string{"Meer (test)"}, "de", "added to a word with none"},
	} {
		if !slices.Equal(c.pack[c.key], c.want) {
			t.Errorf("%s %s (%s): %q, want %q", c.lang, c.key, c.what, c.pack[c.key], c.want)
		}
	}
	report, err := os.ReadFile(filepath.Join(out, "REPORT.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(report), "## Gloss overrides (gloss-overrides.tsv, #207)\n\n- applied: en 5, de 3; finding no gloss: 1\n") ||
		!strings.Contains(string(report), `line 6: en mar|noun "cat"`) {
		t.Errorf("report:\n%s", report)
	}
}

// TestCommittedFirstMeanings: the review's added first meanings (REVIEW.md "Follow-ups round 1"): me's object and
// reflexive senses, and the German meanings the fill could not give (en, muy, olvidar, quién) or that A1-A2 words
// lacked.
func TestCommittedFirstMeanings(t *testing.T) {
	ovs, err := packkit.ReadGlossOverrides("gloss-overrides.tsv")
	if err != nil {
		t.Fatal(err)
	}
	first := map[string]string{}
	for _, o := range ovs {
		if k := o.Lang + " " + o.Key; o.Gloss == packkit.GlossAddFirst && first[k] == "" {
			first[k] = o.Repl // several "+" lines of a word: the first comes first
		}
	}
	for k, want := range map[string]string{
		"en me|pronoun":     "me (direct/indirect object), myself",
		"de me|pronoun":     "mich, mir",
		"de lo|pronoun":     "ihn, es; (höflich) Sie",
		"de en|preposition": "in, an, auf",
		"de muy|adverb":     "sehr",
		"de olvidar|verb":   "vergessen",
		"de quién|pronoun":  "wer?, wen?, wem?",
	} {
		if first[k] != want {
			t.Errorf("%s: first meaning %q, want %q", k, first[k], want)
		}
	}
}
