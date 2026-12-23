package main

import (
	"strings"
	"testing"
)

// The faults the first real build showed (#736, 2026-12-22), on lines shaped like the real extract's.

// TestEtymologyNumberAsString: English Wiktionary's extract writes etymology_number as a string ("1"); such lines
// read (fato, the suit and the Brazilian spelling of facto), and REPORT.md names the first lines that do not decode.
func TestEtymologyNumberAsString(t *testing.T) {
	out, report := buildSample(t, sampleOverrides)
	keys, _ := words(t, out)
	for _, k := range []string{"fato|noun", "fato|noun|2"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("no entry %s: a line with a string etymology_number was not read", k)
		}
	}
	for _, want := range []string{"(1 unreadable)", "first unreadable lines of the English extract: line 65 (broken): json: cannot unmarshal"} {
		if !strings.Contains(report, want) {
			t.Errorf("REPORT.md lacks %q:\n%s", want, report)
		}
	}
}

// TestPointerGlosses: a page whose only meaning is a pointer, with no alt_of link ("European Portuguese standard
// spelling of quilômetro", "pre-reform spelling (used until 1990) of ótimo"), is read as that link.
func TestPointerGlosses(t *testing.T) {
	for _, overrides := range []string{sampleOverrides, ""} {
		out, _ := buildSample(t, overrides)
		keys, _ := words(t, out)
		en := meaningsOf(t, out, idMeaningEN)
		// Madrid and Madri are two words by the rule; the teachers' override (second real build) joins them.
		madrid := []wantEntry{
			{"Madrid|name", varietyPT, "", "Madrid (the capital city of Spain)"},
			{"Madri|name", varietyBR, "", "Madrid (the capital city of Spain)"},
		}
		if overrides != "" {
			madrid = []wantEntry{
				{"Madrid|name", "", "", "Madrid (the capital city of Spain)"},
				{"Madri|name", varietyBR, "Madrid", "Brazilian spelling of Madrid"},
			}
		}
		checkEntries(t, out, madrid)
		for _, c := range []struct{ key, variety, spelling, meaning string }{
			// A European spelling is the headword with the Brazilian page's meanings; the Brazilian page names it.
			{"quilómetro|noun", "", "", "kilometre"},
			{"quilômetro|noun", varietyBR, "quilómetro", "Brazilian spelling of quilómetro"},
			{"connosco|adverb", "", "", "(prepositional) with us"},
			{"conosco|adverb", varietyBR, "connosco", "Brazilian spelling of connosco"},
			{"oxigénio|noun", "", "", "oxygen"},
			{"oxigênio|noun", varietyBR, "oxigénio", "Brazilian spelling of oxigénio"},
			// A European form is another word (planear/planejar, REVIEW.md): each keeps the meanings, labelled by country.
			{"planear|verb", varietyPT, "", "(transitive) to plan"},
			{"planejar|verb", varietyBR, "", "(transitive) to plan"},
			// Wiktionary calls a double spelling a "form" too: accents only (bidé, bidê) make it a spelling.
			{"bidé|noun", "", "", "bidet"},
			{"bidê|noun", varietyBR, "bidé", "Brazilian spelling of bidé"},
			// Pre-reform pages: Portugal used acção, acto, óptimo until 1990 (former), theatro until 1911 (obsolete).
			{"acção|noun", varietyPre1990, "ação", "former spelling of ação (before the 1990 spelling reform)"},
			{"acto|noun", varietyPre1990, "ato", "former spelling of ato (before the 1990 spelling reform)"},
			{"óptimo|adjective", varietyPre1990, "ótimo", "former spelling of ótimo (before the 1990 spelling reform)"},
			{"theatro|noun", varietyPre1990, "teatro", "obsolete spelling of teatro"},
			// A pre-reform spelling of a contraction (tagged contraction) is still a spelling.
			{"dahi|contraction", varietyPre1990, "do", "obsolete spelling of do"},
		} {
			l, ok := keys[c.key]
			if !ok {
				t.Errorf("overrides %q: no entry %s", overrides, c.key)
				continue
			}
			if l.Attrs["variety"] != c.variety || l.Attrs["spelling"] != c.spelling {
				t.Errorf("overrides %q: %s variety %q spelling %q, want %q %q", overrides, c.key, l.Attrs["variety"], l.Attrs["spelling"], c.variety, c.spelling)
			}
			if got := en[c.key]; len(got) == 0 || got[0][0] != c.meaning {
				t.Errorf("overrides %q: %s (en) = %v, want %q first", overrides, c.key, got, c.meaning)
			}
		}
	}
}

// TestAlternativeFormsAreNoSpellings: a clipping, an eye-dialect spelling, an abbreviation, a contraction, a dialect
// or uncommon form is a word of its own with Wiktionary's line, never a spelling: it does not take the headword's
// place or its meanings (estar, bem, telemóvel, outubro, Madrid keep theirs), and a Brazil label does not make it a
// Brazilian spelling (SE, PM, até).
func TestAlternativeFormsAreNoSpellings(t *testing.T) {
	out, report := buildSample(t, sampleOverrides)
	keys, _ := words(t, out)
	en := meaningsOf(t, out, idMeaningEN)
	for _, c := range []struct{ key, variety, meaning string }{
		{"estar|verb", "", "to be (in a place or a state)"},
		{"tar|verb", varietyPT, "(chiefly Portugal) clipping of estar"},
		{"bem|adverb", "", "well"},
		// An eye-dialect spelling takes the country it represents (round 1 on the real build, D16).
		{"bãim|adverb", varietyPT, "eye dialect spelling of bem, representing Portugal Portuguese"},
		{"telemóvel|noun", varietyPT, "(Portugal) mobile phone; cell phone"},
		{"tlmv|noun", varietyPT, "(Portugal, Internet slang) abbreviation of telemóvel"},
		{"outubro|noun", "", "October"},
		{"oitubro|noun", varietyPT, "(Portugal, dialectal) alternative form of outubro"},
		{"Madride|name", varietyPT, "(Portugal, uncommon) alternative form of Madrid"},
		{"SE|name", "", "abbreviation of Sergipe: a state of Brazil"},
		{"PM|noun", varietyBR, "(Brazil) initialism of polícia militar"},
		{"até|interjection", varietyBR, "(Brazil, informal) short for any farewell containing até (até logo, até já): see you"},
		{"ao|contraction", "", "contraction of a (“to”) + o m sg (“the”)"},
	} {
		l, ok := keys[c.key]
		if !ok {
			t.Errorf("no entry %s", c.key)
			continue
		}
		if l.Attrs["spelling"] != "" || l.Attrs["variety"] != c.variety {
			t.Errorf("%s: variety %q spelling %q, want variety %q and no spelling", c.key, l.Attrs["variety"], l.Attrs["spelling"], c.variety)
		}
		if got := en[c.key]; len(got) != 1 || got[0][0] != c.meaning {
			t.Errorf("%s (en) = %v, want %q", c.key, got, c.meaning)
		}
	}
	// A contraction read from its line names its parts (ao: a + o).
	if g := keys["ao|contraction"].Attrs["grammar"]; !strings.Contains(g, `"parts":["a","o"]`) {
		t.Errorf("ao grammar = %s, want parts a + o", g)
	}
	if !strings.Contains(report, "alternative forms read as words of their own (abbreviations, clippings, contractions, dialect and eye-dialect forms, …): 20") {
		t.Errorf("REPORT.md lacks the count of alternative forms read as words:\n%s", report)
	}
}

// An override that joins a European form to the Brazilian form it took its meanings from makes the European form the
// headword of both countries.
func TestOverrideJoinsForm(t *testing.T) {
	lx := newLexicon()
	head := &lemma{word: "registar", pos: "verb", variety: varietyPT, formOf: "registrar", en: []sense{{gloss: "to register"}}}
	br := &lemma{word: "registrar", pos: "verb", variety: varietyBR, en: []sense{{gloss: "to register"}}}
	lx.push(head)
	lx.push(br)
	lx.applyOverrides([]override{{word: "registrar", pos: "verb", variety: varietyBR, spelling: "registar"}})
	if head.variety != "" || br.spelling != "registar" || br.variety != varietyBR {
		t.Errorf("registar %+v, registrar %+v", head, br)
	}
}

// An override naming as headword a word the extract makes a spelling of the line's word (espetador and espectador
// name each other) makes it the headword, with the meanings.
func TestOverrideBreaksSpellingCycle(t *testing.T) {
	lx := newLexicon()
	br := &lemma{word: "espectador", pos: "noun", en: []sense{{gloss: "spectator"}}}
	pt := &lemma{word: "espetador", pos: "noun", spelling: "espectador"}
	lx.push(br)
	lx.push(pt)
	lx.applyOverrides([]override{{word: "espectador", pos: "noun", variety: varietyBR, spelling: "espetador"}})
	if pt.spelling != "" || len(pt.en) != 1 || br.spelling != "espetador" || br.variety != varietyBR {
		t.Errorf("espetador %+v, espectador %+v", pt, br)
	}
}

// An override that makes a spelling a headword again takes its meanings back from the European page that took them,
// also when that page has a homograph (Bahia, the state, and Baía, a surname and the state's European spelling; the
// second real build's read).
func TestOverrideRestoresHeadwordAmongHomographs(t *testing.T) {
	lx := newLexicon()
	surname := &lemma{word: "Baía", pos: "name", en: []sense{{gloss: "a surname"}}}
	state := &lemma{word: "Baía", pos: "name", altTarget: "Bahia", en: []sense{{gloss: "Bahia (a state of Brazil)"}}}
	br := &lemma{word: "Bahia", pos: "name", variety: varietyBR, spelling: "Baía"}
	lx.push(surname)
	lx.push(state)
	lx.push(br)
	lx.applyOverrides([]override{{word: "Bahia", pos: "name", variety: "-"}})
	if br.spelling != "" || br.variety != "" || len(br.en) != 1 || br.en[0].gloss != "Bahia (a state of Brazil)" {
		t.Errorf("Bahia %+v", br)
	}
}
