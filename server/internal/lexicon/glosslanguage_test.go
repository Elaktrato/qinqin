package lexicon_test

import (
	"context"
	"reflect"
	"testing"

	"qinqin/internal/lexicon"
)

// glossDictionary adds a dictionary glossed in glossLanguage.
func glossDictionary(t *testing.T, st lexicon.Store, packID, glossLanguage string) int64 {
	t.Helper()
	id := addDictionary(t, st, packID)
	mustExec(t, st, `UPDATE dictionaries SET gloss_language = ? WHERE id = ?`, glossLanguage, id)
	return id
}

func TestPreferGlossLanguage(t *testing.T) {
	senses := []lexicon.Sense{
		{DictionaryID: 1, GlossLanguage: "es", Glosses: []string{"escuela"}},
		{DictionaryID: 1, GlossLanguage: "es", Glosses: []string{"colegio"}},
		{DictionaryID: 2, GlossLanguage: "de", Glosses: []string{"Schule"}},
		{DictionaryID: 3, GlossLanguage: "en", Glosses: []string{"school"}},
		{DictionaryID: 4, Glosses: []string{"academy"}}, // no language read: English
	}
	firsts := func(l []lexicon.Sense) []string {
		out := []string{}
		for _, s := range l {
			out = append(out, s.Glosses[0])
		}
		return out
	}
	for _, c := range []struct {
		preferred string
		want      []string
	}{
		{"en", []string{"school", "academy", "escuela", "colegio", "Schule"}},
		{"", []string{"school", "academy", "escuela", "colegio", "Schule"}},
		{"de", []string{"Schule", "school", "academy", "escuela", "colegio"}},
		{"es-MX", []string{"escuela", "colegio", "school", "academy", "Schule"}},
		{"ja", []string{"school", "academy", "escuela", "colegio", "Schule"}},
	} {
		if got := firsts(lexicon.PreferGlossLanguage(senses, c.preferred)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("PreferGlossLanguage(%q) = %v, want %v", c.preferred, got, c.want)
		}
	}
	if senses[0].GlossLanguage != "es" || senses[3].Glosses[0] != "school" {
		t.Error("PreferGlossLanguage changed the slice given")
	}
	// The one gloss of a list follows: the Spanish dictionary installed
	// first no longer answers an English reader.
	if got := lexicon.DisplayGloss(lexicon.PreferGlossLanguage(senses, "en"), ""); got != "school" {
		t.Errorf("DisplayGloss for en = %q, want school", got)
	}
	if got := lexicon.DisplayGloss(lexicon.PreferGlossLanguage(senses, "es"), ""); got != "escuela" {
		t.Errorf("DisplayGloss for es = %q, want escuela", got)
	}
}

// TestPreferredDisplayGloss: the short-sense rule runs within a gloss
// language tier, so an English short sense (ja-glosses-openjlpt) does not
// beat a Spanish reader's everyday Spanish sense; an English reader still
// gets the short one.
func TestPreferredDisplayGloss(t *testing.T) {
	senses := []lexicon.Sense{
		{DictionaryID: 1, GlossLanguage: "es", Glosses: []string{"escuela"}},
		{DictionaryID: 2, GlossLanguage: "en", Glosses: []string{"school building", "school"}},
		{DictionaryID: 3, GlossLanguage: "en", Tags: []string{lexicon.TagShort}, Glosses: []string{"school"}},
	}
	for _, c := range []struct{ preferred, want string }{
		{"es", "escuela"},
		{"en", "school"},
		{"de", "school"},
		{"", "school"},
	} {
		if got := lexicon.PreferredDisplayGloss(senses, c.preferred, ""); got != c.want {
			t.Errorf("PreferredDisplayGloss(%q) = %q, want %q", c.preferred, got, c.want)
		}
	}
	// DisplayGloss over the reordered senses alone gives the short English one.
	if got := lexicon.DisplayGloss(lexicon.PreferGlossLanguage(senses, "es"), ""); got != "school" {
		t.Errorf("DisplayGloss(PreferGlossLanguage es) = %q; the test no longer shows the difference", got)
	}
	// A tier without glosses gives way to the next.
	if got := lexicon.PreferredDisplayGloss(senses[1:], "es", ""); got != "school" {
		t.Errorf("no Spanish sense: %q, want school", got)
	}
	if got := lexicon.PreferredDisplayGloss(nil, "es", ""); got != "" {
		t.Errorf("no senses: %q", got)
	}
	// The reading pin narrows every tier before the split.
	pinned := []lexicon.Sense{
		{DictionaryID: 1, GlossLanguage: "es", Tags: []string{lexicon.TagReading + "なま"}, Glosses: []string{"crudo"}},
		{DictionaryID: 1, GlossLanguage: "es", Tags: []string{lexicon.TagReading + "せい"}, Glosses: []string{"vida"}},
		{DictionaryID: 2, GlossLanguage: "en", Tags: []string{lexicon.TagReading + "せい"}, Glosses: []string{"life"}},
	}
	if got := lexicon.PreferredDisplayGloss(pinned, "es", "せい"); got != "vida" {
		t.Errorf("pinned せい for es = %q, want vida", got)
	}
	if got := lexicon.PreferredDisplayGloss(pinned, "en", "なま"); got != "crudo" {
		t.Errorf("pinned なま for en = %q, want crudo (no English sense of that reading)", got)
	}
}

// TestPreferredDisplayGlossSkipsMarkedTiers: a preferred-language tier with
// only vulgar or slang glosses (a vulg tag, a "(vulgar)" note) gives way to
// a clean English gloss; a marked gloss answers only when no tier has a
// clean one.
func TestPreferredDisplayGlossSkipsMarkedTiers(t *testing.T) {
	senses := []lexicon.Sense{
		{DictionaryID: 1, GlossLanguage: "es", Tags: []string{"vulg"}, Glosses: []string{"polla"}},
		{DictionaryID: 1, GlossLanguage: "es", Glosses: []string{"pava (vulgar)"}},
		{DictionaryID: 2, GlossLanguage: "en", Glosses: []string{"young hen"}},
	}
	if got := lexicon.PreferredDisplayGloss(senses, "es", ""); got != "young hen" {
		t.Errorf("PreferredDisplayGloss(es) = %q, want young hen", got)
	}
	if got := lexicon.PreferredDisplayGloss(senses[:2], "es", ""); got != "polla" {
		t.Errorf("only marked glosses: %q, want polla", got)
	}
	if got := lexicon.PreferredDisplayGloss(senses[:2], "en", ""); got != "polla" {
		t.Errorf("only marked Spanish glosses for en: %q, want polla", got)
	}
}

// TestSensesCarryGlossLanguage: a loaded sense names its dictionary's gloss
// language.
func TestSensesCarryGlossLanguage(t *testing.T) {
	st := newStore(t)
	es := glossDictionary(t, st, "jmdict-es", "es")
	en := addDictionary(t, st, "jmdict")
	e := &lexicon.Entry{Language: "ja", Kind: "word", Key: "j:1", Forms: []lexicon.Form{{Text: "学校"}},
		Senses: []lexicon.Sense{{Glosses: []string{"escuela"}}}}
	id := mustPut(t, st, e, es)
	e.Senses = []lexicon.Sense{{Glosses: []string{"school"}}}
	mustPut(t, st, e, en)
	got, err := st.GetMany(context.Background(), []int64{id})
	if err != nil || len(got) != 1 {
		t.Fatalf("GetMany = %v, %v", got, err)
	}
	langs := map[int64]string{}
	for _, s := range got[0].Senses {
		langs[s.DictionaryID] = s.GlossLanguage
	}
	if want := map[int64]string{es: "es", en: "en"}; !reflect.DeepEqual(langs, want) {
		t.Errorf("gloss languages = %v, want %v", langs, want)
	}
}

// TestCharactersPreferGlossLanguage: a character's gloss comes from the
// dictionaries in the gloss language asked for, then English, whatever
// their ids.
func TestCharactersPreferGlossLanguage(t *testing.T) {
	st := newStore(t)
	es := glossDictionary(t, st, "kanjidic-es", "es")
	en := addDictionary(t, st, "kanjidic2")
	putChar(t, st, es, charFixture{lang: "ja", char: "日", attrs: map[string]string{"src": "kd2"},
		glosses: [][]string{{"sol"}}})
	putChar(t, st, en, charFixture{lang: "ja", char: "日", attrs: map[string]string{"src": "kd2"},
		glosses: [][]string{{"sun"}}})
	for glossLanguage, want := range map[string]string{"en": "sun", "de": "sun", "": "sun", "es": "sol", "es-mx": "sol"} {
		set, err := st.Characters(context.Background(), "ja", glossLanguage)
		if err != nil || len(set.Rows) != 1 {
			t.Fatalf("Characters(ja, %q) = %+v, %v", glossLanguage, set, err)
		}
		if got := set.Rows[0].Gloss; got != want {
			t.Errorf("Characters(ja, %q) gloss = %q, want %q", glossLanguage, got, want)
		}
	}
}
