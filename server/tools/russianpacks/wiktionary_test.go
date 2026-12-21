package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/pack"
)

const (
	sampleEnWikt = "testdata/kaikki/enwiktionary-Russian.jsonl"
	sampleDeWikt = "testdata/kaikki/dewiktionary-Russisch.jsonl"
)

// buildWiktionary builds the sample with both Wiktionary extracts.
func buildWiktionary(t *testing.T, en, de string) (string, string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "packs")
	var log bytes.Buffer
	err := run([]string{"build", "--openrussian", sampleExport, "--version", "openrussian@50e210c+kaikki@2026-12-20", "--out", out,
		"--pin", samplePin, "--overrides", sampleOverrides, "--enwiktionary", en, "--dewiktionary", de}, &log)
	if err != nil {
		t.Fatalf("build: %v\n%s", err, log.String())
	}
	return out, log.String()
}

func keysOf[T any](lines []T, key func(T) string) []string {
	var out []string
	for _, l := range lines {
		out = append(out, key(l))
	}
	slices.Sort(out)
	return out
}

// The OpenRussian words without stress take it from Wiktionary when the
// lemmas of their spelling give one stress; the English extract first.
func TestWiktionaryStressFill(t *testing.T) {
	out, report := buildWiktionary(t, sampleEnWikt, sampleDeWikt)
	words := map[string]dictLine{}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, idWords, "dictionary.json")) {
		words[l.Key] = l
	}
	for _, k := range []string{
		"феноме́н|noun",           // two canonical stresses: the labelled (colloquial) фено́мен gives way
		"Варша́ва|noun",           // a lower-case name in the export: Wiktionary's stress and capital
		"заве́дующая|noun",        // a plain fill-in
		"Кишинёв|noun",            // ё (and the capital) from Wiktionary
		"теплопрозра́чность|noun", // from German Wiktionary: English has no lemma
		"безнадёжно|other",        // the alt-of entry безнадежно is no lemma; безнадёжно is
		"да́бы|other",
		"ах|noun", // one vowel: nothing to fill
	} {
		if _, ok := words[k]; !ok {
			t.Errorf("no ru-words entry %s", k)
		}
	}
	for _, k := range []string{
		"прощанье|noun",      // only an alt-of entry: no lemma, no stress
		"сыскной|adjective",  // the two Wiktionaries disagree (сыскно́й, сы́скной): left unmarked
		"планироваться|verb", // German Wiktionary gives two stresses (плани́роваться, планирова́ться)
		"захарова|noun",      // only a surname in Wiktionary: no stress, no capital
		"ма́ркер|noun",       // the teacher review's override is never replaced
	} {
		if _, ok := words[k]; !ok {
			t.Errorf("no ru-words entry %s (left as it was)", k)
		}
	}
	if w := words["Кишинёв|noun"]; w.Written != "Кишинёв" {
		t.Errorf("Кишинёв written %q", w.Written)
	}
	for _, want := range []string{
		"- stress filled in: 6 from English Wiktionary, 1 from German Wiktionary (ё put back: 2, letter case taken: 2)",
		"- left unmarked: the two Wiktionaries disagree 1 (сыскной: сыскно́й, сы́скной); several stresses 1; surnames 1; a name where the export's English meaning is none 0; no lemma 1",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("REPORT.md lacks %q:\n%s", want, report)
		}
	}
	filled, err := os.ReadFile(filepath.Join(out, "stress-filled.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(filled), "noun\tваршава\tВарша́ва\ten\tproper\tWarsaw\tWarschau\tWarsaw (the capital city of Poland)\n") ||
		!strings.Contains(string(filled), "noun\tфеномен\tфеноме́н\ten\tmismatch\t") || strings.Count(string(filled), "\n") != 8 {
		t.Errorf("stress-filled.tsv:\n%s", filled)
	}
	// The meaning packs follow the new keys.
	en := map[string]bool{}
	for _, l := range readEntries[glossLine](t, filepath.Join(out, idMeaningEN, "glosses.json")) {
		en[l.Key] = true
	}
	if !en["Варша́ва|noun"] || en["варшава|noun"] {
		t.Errorf("openrussian-en keeps the old key of варшава: %v", en)
	}
}

// Wiktionary's meanings go only to words with none in the pair, keyed to
// ru-words or ru-words-wiktionary; one language per pack.
func TestWiktionaryMeanings(t *testing.T) {
	out, _ := buildWiktionary(t, sampleEnWikt, sampleDeWikt)
	words := map[string]bool{}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, idWords, "dictionary.json")) {
		words[l.Key] = true
	}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, idWordsWikt, "dictionary.json")) {
		if words[l.Key] {
			t.Errorf("%s is in ru-words and ru-words-wiktionary", l.Key)
		}
		words[l.Key] = true
	}
	for _, p := range []struct {
		openRussian, wikt string
		want              []string
	}{
		{idMeaningEN, idWiktEN, []string{
			"Кишинёв|noun", "ах|noun", "безнадёжно|other", "вмеша́ться|verb", "вчера́|other", "дождли́вый|adjective",
			"заве́дующая|noun", "ло́вко|other", "пропылесо́сить|verb", "проща́ние|noun",
			"пылесо́с|noun", "табли́чка|noun", "тво́ро́г|noun", "сто́лик|noun", "атла́с|noun", "победи́ть|verb",
			"жо́па|noun", "конча́ть|verb", "моска́ль|noun", "хуй|noun",
		}},
		// вчера́: German Wiktionary's sense is a description, not a translation (left out).
		{idMeaningDE, idWiktDE, []string{"пылесо́с|noun", "сосу́лька|noun", "теплопрозра́чность|noun", "жо́па|noun", "конча́ть|verb", "хуй|noun"}},
	} {
		have := map[string]bool{}
		for _, l := range readEntries[glossLine](t, filepath.Join(out, p.openRussian, "glosses.json")) {
			have[l.Key] = true
		}
		lines := readEntries[glossLine](t, filepath.Join(out, p.wikt, "glosses.json"))
		for _, l := range lines {
			if have[l.Key] {
				t.Errorf("%s repeats %s, which %s already gives meanings", p.wikt, l.Key, p.openRussian)
			}
			if !words[l.Key] {
				t.Errorf("%s: %s has no word entry", p.wikt, l.Key)
			}
		}
		slices.Sort(p.want)
		if got := keysOf(lines, func(l glossLine) string { return l.Key }); !slices.Equal(got, p.want) {
			t.Errorf("%s keys = %v, want %v", p.wikt, got, p.want)
		}
	}
	senses := map[string][][]string{}
	for _, l := range readEntries[glossLine](t, filepath.Join(out, idWiktEN, "glosses.json")) {
		senses[l.Key] = l.Senses
	}
	// A "diminutive of" sense goes when the lemma has another; when it is the only one it stays.
	if got := senses["табли́чка|noun"]; !slices.EqualFunc(got, [][]string{{"plate, nameplate, sign"}}, slices.Equal) {
		t.Errorf("табличка = %v", got)
	}
	if got := senses["сто́лик|noun"]; !slices.EqualFunc(got, [][]string{{"diminutive of стол: small table, little table"}}, slices.Equal) {
		t.Errorf("столик = %v", got)
	}
	de := map[string][][]string{}
	for _, l := range readEntries[glossLine](t, filepath.Join(out, idWiktDE, "glosses.json")) {
		de[l.Key] = l.Senses
	}
	// German Wiktionary's labels are quoted in front of its gloss.
	if got := de["пылесо́с|noun"]; !slices.EqualFunc(got, [][]string{{"Staubsauger"}, {"(umgangssprachlich, scherzhaft) Vielfraß"}}, slices.Equal) {
		t.Errorf("пылесос (de) = %v", got)
	}
	if got := senses["ах|noun"]; !slices.EqualFunc(got, [][]string{{"ah!, oh!"}}, slices.Equal) {
		t.Errorf("ах (the export's noun, Wiktionary's interjection) = %v", got)
	}
	// Vulgar, offensive and slang senses stay, labelled, after the unlabelled ones (owner, 2026-12-21; D17): English
	// Wiktionary's raw gloss carries its label; a sense whose gloss shows none gets the tag's word in front.
	for k, want := range map[string][][]string{
		"жо́па|noun":    {{"(vulgar) ass, arse, butt"}},
		"конча́ть|verb": {{"to finish, to end"}, {"(vulgar, slang) to come, to cum"}},
		"моска́ль|noun": {{"(derogatory, ethnic slur) Russian (person), Muscovite"}},
		"хуй|noun":      {{"(vulgar, obscene) dick, cock, prick"}},
	} {
		if got := senses[k]; !slices.EqualFunc(got, want, slices.Equal) {
			t.Errorf("%s (en) = %v, want %v", k, got, want)
		}
	}
	for k, want := range map[string][][]string{
		"жо́па|noun":    {{"(vulgär) Arsch, Hintern"}},
		"конча́ть|verb": {{"beenden, aufhören"}, {"(vulgär) kommen (einen Orgasmus haben)"}},
		"хуй|noun":      {{"(vulgär, obszön) Schwanz"}},
	} {
		if got := de[k]; !slices.EqualFunc(got, want, slices.Equal) {
			t.Errorf("%s (de) = %v, want %v", k, got, want)
		}
	}
	for id, gloss := range map[string]string{idWiktEN: "", idWiktDE: "de"} {
		var m struct{ GlossLanguage, Format, Language, License string }
		b, _ := os.ReadFile(filepath.Join(out, id, "manifest.json"))
		if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != gloss || m.Format != "glosses-json" || m.Language != "ru" || m.License != "CC BY-SA 4.0" {
			t.Errorf("%s manifest = %+v (%v)", id, m, err)
		}
	}
}

// ru-words-wiktionary: the lemmas no ru-words word spells, with their
// grammar and tables; no names, inflected forms, removed words or senses.
func TestWiktionaryWords(t *testing.T) {
	out, _ := buildWiktionary(t, sampleEnWikt, sampleDeWikt)
	lines := readEntries[dictLine](t, filepath.Join(out, idWordsWikt, "dictionary.json"))
	got := keysOf(lines, func(l dictLine) string { return l.Key })
	// атла́с (satin) is a homograph of the export's а́тлас; тво́ро́г keeps its two unlabelled stresses; столик is a
	// diminutive; победить is defective; жопа (vulgar), хуй (obscene), москаль (a slur) and кончать (a vulgar sense besides a plain
	// one) stay (owner, 2026-12-21); ланита (every sense obsolete), басурман (obsolete and offensive), Москва (a
	// name), перебо́рот (removed by the review), молока (a form) and the export's own spellings are left out.
	want := []string{"вчера́|other", "дождли́вый|adjective", "пропылесо́сить|verb", "проща́ние|noun", "пылесо́с|noun", "сосу́лька|noun",
		"тво́ро́г|noun", "сто́лик|noun", "атла́с|noun", "победи́ть|verb", "жо́па|noun", "конча́ть|verb", "моска́ль|noun", "хуй|noun"}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("ru-words-wiktionary keys = %v, want %v", got, want)
	}
	by := map[string]dictLine{}
	for _, l := range lines {
		by[l.Key] = l
		if len(l.Readings) != 1 || l.Readings[0].Value+"|"+l.POS[0] != l.Key || plain(l.Readings[0].Value) != l.Written {
			t.Errorf("%s: written %q, readings %v", l.Key, l.Written, l.Readings)
		}
	}
	gram := func(k string) grammar {
		var g grammar
		if err := json.Unmarshal([]byte(by[k].Attrs["grammar"]), &g); err != nil {
			t.Errorf("%s grammar: %v", k, err)
		}
		return g
	}
	if g := gram("пылесо́с|noun"); g.POS != posNoun || g.Gender != "m" || g.Animate == nil || *g.Animate {
		t.Errorf("пылесос grammar = %+v", g)
	}
	if g := gram("сосу́лька|noun"); g.Gender != "f" || g.Animate == nil || *g.Animate {
		t.Errorf("сосулька grammar = %+v (German Wiktionary's gender, the animacy its table shows)", g)
	}
	if g := gram("пропылесо́сить|verb"); g.Aspect != "perfective" || !slices.Equal(g.AspectPartners, []string{"пылесо́сить"}) {
		t.Errorf("пропылесосить grammar = %+v", g)
	}
	table := func(k, attr string) map[string]map[string][]string {
		var m map[string]map[string][]string
		if err := json.Unmarshal([]byte(by[k].Attrs[attr]), &m); err != nil {
			t.Errorf("%s %s: %v", k, attr, err)
		}
		return m
	}
	if d := table("пылесо́с|noun", "declension"); !slices.Equal(d["plural"]["genitive"], []string{"пылесо́сов"}) || len(d["singular"]) != 6 {
		t.Errorf("пылесос declension = %v", d)
	}
	c := table("пропылесо́сить|verb", "conjugation")
	if !slices.Equal(c["future"]["1s"], []string{"пропылесо́шу"}) || c["present"] != nil || !slices.Equal(c["past"]["plural"], []string{"пропылесо́сили"}) ||
		!slices.Equal(c["imperative"]["2p"], []string{"пропылесо́сьте"}) {
		t.Errorf("пропылесосить conjugation = %v", c)
	}
	// A defective verb (no first person singular) has no future table, only its past and imperative.
	if c := table("победи́ть|verb", "conjugation"); c["future"] != nil || len(c["past"]) != 4 || len(c["imperative"]) != 2 {
		t.Errorf("победить conjugation = %v", c)
	}
	d := table("дождли́вый|adjective", "declension")
	if !slices.Equal(d["masculine"]["accusative"], []string{"дождли́вый", "дождли́вого"}) ||
		!slices.Equal(d["feminine"]["instrumental"], []string{"дождли́вой"}) ||
		!slices.Equal(d["plural"]["short"], []string{"дождли́вы"}) || !slices.Equal(d["neuter"]["genitive"], []string{"дождли́вого"}) {
		t.Errorf("дождливый declension = %v", d)
	}
	var cmp map[string][]string
	if err := json.Unmarshal([]byte(by["дождли́вый|adjective"].Attrs["comparison"]), &cmp); err != nil ||
		!slices.Equal(cmp["comparative"], []string{"дождли́вее"}) || !slices.Equal(cmp["superlative"], []string{"дождли́вейший"}) {
		t.Errorf("дождливый comparison = %v (%v)", cmp, err)
	}
	var m struct {
		GlossLanguage *string
		Format        string
	}
	b, _ := os.ReadFile(filepath.Join(out, idWordsWikt, "manifest.json"))
	if err := json.Unmarshal(b, &m); err != nil || m.GlossLanguage != nil || m.Format != "json" {
		t.Errorf("ru-words-wiktionary manifest = %+v (%v)", m, err)
	}
}

// gaps.tsv lists the frequent ru-words words with no meaning in a pair,
// once both packs of the pair are counted, and the lines the next review
// reads.
func TestWiktionaryGaps(t *testing.T) {
	out, _ := buildWiktionary(t, sampleEnWikt, sampleDeWikt)
	b, err := os.ReadFile(filepath.Join(out, "gaps.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if rows[0] != gapsHeader {
		t.Fatalf("gaps.tsv header %q", rows[0])
	}
	meant := map[string]map[string]bool{"en": {}, "de": {}}
	for pair, ids := range map[string][]string{"en": {idMeaningEN, idWiktEN}, "de": {idMeaningDE, idWiktDE}} {
		for _, id := range ids {
			for _, l := range readEntries[glossLine](t, filepath.Join(out, id, "glosses.json")) {
				meant[pair][l.Key] = true
			}
		}
	}
	got := map[string]string{}
	for _, r := range rows[1:] {
		f := strings.Split(r, "\t")
		if len(f) != 8 {
			t.Fatalf("gaps.tsv row %q", r)
		}
		if f[0] == "no-meaning" && meant[f[1]][f[6]] {
			t.Errorf("gaps.tsv lists %s for %s, which has a meaning", f[6], f[1])
		}
		got[f[0]+" "+f[1]+" "+f[6]] = f[7]
	}
	for k, details := range map[string]string{
		"no-meaning en прощанье|noun":       "siehe прощание",
		"alternative-form en прощанье|noun": "alternative form of проща́ние",
		"surname - захарова|noun":           "a surname in Wiktionary: a removal candidate",
		"mismatch en феноме́н|noun":         "феноме́н: phenomenon; (colloquial) prodigy, phenomenal person",
		"other-pos - ах|noun":               "Wiktionary files it as another part of speech",
		"homograph-added - атла́с|noun":     "a homograph of an export word",
		"definition de вчера́|other":        "German Wiktionary describes it rather than translating it",
		"diminutive-only en сто́лик|noun":   "diminutive of стол: small table, little table",
	} {
		if g, ok := got[k]; !ok || g != details {
			t.Errorf("gaps.tsv %s = %q (listed: %v), want %q", k, g, ok, details)
		}
	}
}

// The six packs import, ru-words-wiktionary before the meaning packs, and
// every meaning line finds its word.
func TestWiktionaryImport(t *testing.T) {
	out, _ := buildWiktionary(t, sampleEnWikt, sampleDeWikt)
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	for _, id := range []string{idWords, idWordsWikt, idMeaningEN, idMeaningDE, idWiktEN, idWiktDE} {
		p, err := pack.LoadPack(filepath.Join(out, id))
		if err != nil {
			t.Fatal(err)
		}
		res, err := dict.ImportLexicon(ctx, sqlDB, &p)
		if err != nil {
			t.Fatalf("import %s: %v", id, err)
		}
		if res.Unknown != 0 {
			t.Errorf("%s: %d lines found no word", id, res.Unknown)
		}
	}
}

// A gzipped extract reads as the plain one; the report counts the lines
// that do not decode and the entries of other languages.
func TestWiktionaryExtracts(t *testing.T) {
	gz := filepath.Join(t.TempDir(), "en.jsonl.gz")
	raw, err := os.ReadFile(sampleEnWikt)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	w.Write(raw)
	w.Close()
	if err := os.WriteFile(gz, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	plainOut, plainReport := buildWiktionary(t, sampleEnWikt, sampleDeWikt)
	gzOut, _ := buildWiktionary(t, gz, sampleDeWikt)
	for _, f := range []string{idWiktEN + "/glosses.json", idWordsWikt + "/dictionary.json", idWords + "/dictionary.json"} {
		a, _ := os.ReadFile(filepath.Join(plainOut, f))
		b, _ := os.ReadFile(filepath.Join(gzOut, f))
		if len(a) == 0 || !bytes.Equal(a, b) {
			t.Errorf("%s differs between the plain and the gzipped extract", f)
		}
	}
	for _, want := range []string{
		"- lines: 40 (not JSON: 1); entries of another language: 1",
		"- senses labelled vulgar, obscene, derogatory or offensive (kept, after the others): 4",
		"- left out: inflected forms 1, alternative forms and entries without a meaning 2, other parts of speech 1 (suffix), not Russian letters 1",
		"- left out: names 2, removed by the teacher review 1, every sense obsolete, archaic or dialectal 2, nouns without animacy 0",
	} {
		if !strings.Contains(plainReport, want) {
			t.Errorf("REPORT.md lacks %q:\n%s", want, plainReport)
		}
	}
}

// TestGoldenWiktionary: the build with both extracts is
// testdata/golden-wiktionary, file for file.
func TestGoldenWiktionary(t *testing.T) {
	out, _ := buildWiktionary(t, sampleEnWikt, sampleDeWikt)
	compareGolden(t, out, "testdata/golden-wiktionary")
	for _, id := range []string{idWordsWikt, idWiktEN, idWiktDE} {
		b, err := os.ReadFile(filepath.Join(out, id, "LICENSE"))
		if err != nil || !strings.Contains(string(b), "Attribution-ShareAlike 4.0 International") {
			t.Errorf("%s/LICENSE: %v", id, err)
		}
	}
}

// D18: a new word that would repeat an export word stops the build; isNew
// keeps such words out, so this is the check behind it.
func TestRepeatsExport(t *testing.T) {
	exports := []exportWord{{"за́мок", true}, {"замок", false}}
	if err := repeatsExport("За́мок|noun", "За́мок", exports[:1]); err == nil {
		t.Error("the same stress in another letter case passed")
	}
	if err := repeatsExport("замо́к|noun", "замо́к", exports); err == nil {
		t.Error("an export word of unknown stress passed")
	}
	if err := repeatsExport("замо́к|noun", "замо́к", exports[:1]); err != nil {
		t.Errorf("a homograph: %v", err)
	}
	if fresh, homograph := isNew(&wLemma{stress: "замо́к"}, exports[:1]); !fresh || !homograph {
		t.Errorf("замо́к next to за́мок: new %v, homograph %v", fresh, homograph)
	}
	if fresh, _ := isNew(&wLemma{stress: "замо́к"}, exports); fresh {
		t.Error("замо́к next to an unmarked замок is new")
	}
}

// D17 as the owner decided it (2026-12-21): only obsolete, archaic and
// dialectal senses can keep a lemma out; vulgar, offensive and slang senses
// stay with their label, after the unlabelled ones.
func TestCoarseSenses(t *testing.T) {
	sense := func(g string, tags []string, raw ...string) kSense {
		return kSense{Glosses: []string{g}, Tags: tags, RawTags: raw}
	}
	entry := func(senses ...kSense) kEntry {
		return kEntry{LangCode: "ru", Pos: "noun", Word: "слово", Senses: senses}
	}
	for _, c := range []struct {
		name, edition string
		e             kEntry
		marked1       bool
		senses        []string
	}{
		{"every sense obsolete", "en", entry(sense("a", []string{"obsolete"}), sense("b", []string{"archaic"})), true, []string{"a", "b"}},
		{"obsolete and dialectal and vulgar", "en", entry(sense("a", []string{"obsolete", "vulgar"}), sense("b", []string{"dialectal"})), true, []string{"b", "(vulgar) a"}},
		{"every sense vulgar", "en", entry(sense("a", []string{"vulgar"}), sense("b", []string{"offensive"})), false, []string{"(vulgar) a", "(offensive) b"}},
		// Common slang counts as a normal meaning (owner, 2026-12-21): labelled, in Wiktionary's order.
		{"slang and obsolete", "en", entry(sense("a", []string{"slang"}), sense("b", []string{"obsolete"})), false, []string{"(slang) a", "b"}},
		{"slang first", "en", entry(sense("a", []string{"slang"}), sense("b", nil), sense("c", []string{"derogatory"}), sense("d", []string{"colloquial"})), false,
			[]string{"(slang) a", "b", "d", "(derogatory) c"}},
		{"English slang label", "en", entry(kSense{Glosses: []string{"money"}, RawGlosses: []string{"(slang) money"}}, sense("grandmothers", nil)), false,
			[]string{"(slang) money", "grandmothers"}},
		{"German slang", "de", entry(sense("Auto", []string{"slang"}), sense("Schubkarre", nil)), false, []string{"(Slang) Auto", "Schubkarre"}},
		{"German Slang label", "de", entry(sense("Geld", nil, "Slang"), sense("Großmütter", nil)), false, []string{"(Slang) Geld", "Großmütter"}},
		{"English label in the raw gloss", "en", entry(kSense{Glosses: []string{"a"}, RawGlosses: []string{"(vulgar slang) a"}, Tags: []string{"slang", "vulgar"}}), false, []string{"(vulgar slang) a"}},
		{"German raw tag only", "de", entry(sense("a", nil, "vulgär"), sense("b", nil)), false, []string{"b", "(vulgär) a"}},
		{"German raw tag derb", "de", entry(sense("a", nil, "derb"), sense("b", nil, "umgangssprachlich")), false, []string{"(umgangssprachlich) b", "(derb) a"}},
		{"German tag without its raw tag", "de", entry(sense("a", []string{"offensive", "derogatory"}), sense("b", nil)), false, []string{"b", "(abwertend, beleidigend) a"}},
		{"German raw tag beside the tag", "de", entry(sense("a", []string{"vulgar"}, "übertragen", "vulgär")), false, []string{"(übertragen, vulgär) a"}},
		// The review (#783, adjudicator round 1): a coarse tag always shows, also beside another label; each label once, in a fixed order.
		{"English label naming another thing", "en", entry(kSense{Glosses: []string{"to come"}, RawGlosses: []string{"(colloquial) to come"}, Tags: []string{"colloquial", "vulgar"}}, sense("to end", nil)), false,
			[]string{"to end", "(vulgar) (colloquial) to come"}},
		{"English label of a slur", "en", entry(kSense{Glosses: []string{"a"}, RawGlosses: []string{"(derogatory, ethnic slur) a"}, Tags: []string{"derogatory", "ethnic", "offensive", "slur"}}), false,
			[]string{"(derogatory, ethnic slur) a"}},
		{"English label without its tag", "en", entry(kSense{Glosses: []string{"a"}, RawGlosses: []string{"(vulgar) a"}}, sense("b", nil)), false, []string{"b", "(vulgar) a"}},
		{"English derogatory and pejorative", "en", entry(sense("a", []string{"pejorative", "derogatory"})), false, []string{"(derogatory) a"}},
		{"German colloquial and a vulgar tag", "de", entry(sense("a", []string{"vulgar"}, "umgangssprachlich")), false, []string{"(umgangssprachlich, vulgär) a"}},
		{"German abwertend and a vulgar tag", "de", entry(sense("a", []string{"vulgar", "derogatory"}, "abwertend")), false, []string{"(abwertend, vulgär) a"}},
		// #799: a slur is labelled „diskriminierend“, the senses contract's slur word, not „beleidigend“ (derogatory);
		// like English, a slur label names offensive, one way only.
		{"German slur", "de", entry(sense("a", []string{"slur"})), false, []string{"(diskriminierend) a"}},
		{"German slang, slur and derogatory", "de", entry(sense("a", []string{"slang", "slur", "derogatory", "offensive"})), false, []string{"(abwertend, diskriminierend, Slang) a"}},
		{"German offensive slur", "de", entry(sense("a", []string{"offensive", "slur"}), sense("b", nil)), false, []string{"b", "(diskriminierend) a"}},
		{"German diskriminierend label of a slur", "de", entry(sense("a", []string{"offensive", "slur"}, "diskriminierend")), false, []string{"(diskriminierend) a"}},
		{"German beleidigend label of a slur", "de", entry(sense("a", []string{"offensive", "slur"}, "beleidigend")), false, []string{"(beleidigend, diskriminierend) a"}},
		{"German offensive without a slur", "de", entry(sense("a", []string{"offensive"})), false, []string{"(beleidigend) a"}},
		{"German vulgar and obscene", "de", entry(sense("a", []string{"obscene", "vulgar"})), false, []string{"(vulgär, obszön) a"}},
		// Adjudicator round 2: one way only; an offensive label does not name a slur, vulgär does not name obscene.
		{"English offensive label of a slur", "en", entry(kSense{Glosses: []string{"a"}, RawGlosses: []string{"(offensive) a"}, Tags: []string{"offensive", "slur"}}), false, []string{"(slur) (offensive) a"}},
		{"English slur inside the label", "en", entry(kSense{Glosses: []string{"a"}, RawGlosses: []string{"(homophobic slur) a"}, Tags: []string{"offensive", "slur"}}), false, []string{"(homophobic slur) a"}},
		{"German vulgär and an obscene tag", "de", entry(sense("a", []string{"obscene", "vulgar"}, "vulgär")), false, []string{"(vulgär, obszön) a"}},
	} {
		x := &extract{edition: c.edition, byFold: map[string][]*wLemma{}, alts: map[string]string{}, definitions: map[string]bool{}}
		x.st.byPos = map[string]int{}
		x.add(c.e)
		if len(x.lemmas) != 1 {
			t.Errorf("%s: %d lemmas", c.name, len(x.lemmas))
			continue
		}
		l := x.lemmas[0]
		var got []string
		for _, s := range l.senses {
			got = append(got, s[0])
		}
		if l.marked1 != c.marked1 || !slices.Equal(got, c.senses) {
			t.Errorf("%s: marked1 %v, senses %q; want %v, %q", c.name, l.marked1, got, c.marked1, c.senses)
		}
	}
	// Two lemmas of one word: every plain sense comes before every coarse one.
	wk := &wikt{}
	rough := &wLemma{senses: [][]string{{"(vulgar) a"}, {"b"}}, coarse: []bool{true, false}}
	plain := &wLemma{senses: [][]string{{"c"}, {"(offensive) d"}}, coarse: []bool{false, true}}
	var st wiktMeaningStats
	got := wk.mergeSenses([]*wLemma{rough, plain}, &st)
	if want := [][]string{{"b"}, {"c"}, {"(vulgar) a"}, {"(offensive) d"}}; !slices.EqualFunc(got, want, slices.Equal) || st.senses != 4 {
		t.Errorf("merged senses = %v (%d), want %v", got, st.senses, want)
	}
}
