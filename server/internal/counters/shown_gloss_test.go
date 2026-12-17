package counters_test

import (
	"testing"

	"qinqin/internal/counters"
	"qinqin/internal/lexicon"
)

// TestShownGlossSkipsMarkedTiers: a preferred-language tier whose pick is
// marked (a vulg tag, a "(vulgar)" note) gives way to a clean English
// counted gloss; a marked gloss answers only when no tier has a clean one.
func TestShownGlossSkipsMarkedTiers(t *testing.T) {
	senses := []lexicon.Sense{
		{DictionaryID: 1, GlossLanguage: "es", Tags: []string{"vulg"}, Glosses: []string{"polla", "CL:隻|只[zhi1]"}},
		{DictionaryID: 1, GlossLanguage: "es", Glosses: []string{"pava (vulgar)", "CL:隻|只[zhi1]"}},
		{DictionaryID: 2, GlossLanguage: "en", Glosses: []string{"young hen", "CL:隻|只[zhi1]"}},
	}
	if got := counters.ShownGloss(senses, "es"); got != "young hen" {
		t.Errorf("ShownGloss(es) = %q, want young hen", got)
	}
	if got := counters.ShownGloss(senses[:2], "es"); got != "polla" {
		t.Errorf("only marked glosses: %q, want polla", got)
	}
	clean := append([]lexicon.Sense{{DictionaryID: 1, GlossLanguage: "es", Glosses: []string{"pollita", "CL:隻|只[zhi1]"}}}, senses...)
	if got := counters.ShownGloss(clean, "es"); got != "pollita" {
		t.Errorf("a clean Spanish gloss: %q, want pollita", got)
	}
}
