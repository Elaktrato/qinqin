package dict_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// jmdictMultilang is a JMdict with English, German and Spanish glosses.
const jmdictMultilang = "testdata/jmdict-multilang.xml"

// glossPack writes a jmdict pack of the multilang fixture with the given
// id and gloss language ("" = none stated) and loads it.
func glossPack(t *testing.T, id, glossLanguage string) *pack.Pack {
	t.Helper()
	xml, err := os.ReadFile(jmdictMultilang)
	if err != nil {
		t.Fatalf("read %s: %v", jmdictMultilang, err)
	}
	return glossPackOf(t, id, glossLanguage, string(xml))
}

// glossPackOf is glossPack of the JMdict document xml.
func glossPackOf(t *testing.T, id, glossLanguage, xml string) *pack.Pack {
	t.Helper()
	m := jmdictManifest
	m.ID, m.Name, m.GlossLanguage = id, "JMdict "+id, glossLanguage
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	dir := t.TempDir()
	mustWriteFile(t, filepath.Join(dir, "manifest.json"), string(raw))
	mustWriteFile(t, filepath.Join(dir, "jmdict.xml"), xml)
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatalf("LoadPack: %v", err)
	}
	return &pk
}

func importGloss(t *testing.T, sqlDB *sql.DB, id, glossLanguage string) dict.Result {
	t.Helper()
	res, err := dict.ImportLexicon(context.Background(), sqlDB, glossPack(t, id, glossLanguage))
	if err != nil {
		t.Fatalf("import %s: %v", id, err)
	}
	return res
}

// entryShape is what one word entry holds apart from its senses: the
// attributes the English JMdict pack owns.
type entryShape struct {
	Forms    []lexicon.Form
	Readings []lexicon.Reading
	Pri      int
	UK       bool
	Attrs    map[string]string
}

// glossState is every entry of the fixture: its shape, and its glosses
// by dictionary pack id (one string per sense, glosses joined by "; ").
type glossState struct {
	Shapes map[string]entryShape
	Senses map[string]map[string][]string
}

func readGlossState(t *testing.T, sqlDB *sql.DB) glossState {
	t.Helper()
	packs := map[int64]string{}
	rows, err := sqlDB.Query(`SELECT id, pack_id FROM dictionaries`)
	if err != nil {
		t.Fatalf("dictionaries: %v", err)
	}
	for rows.Next() {
		var (
			id   int64
			name string
		)
		if err := rows.Scan(&id, &name); err != nil {
			t.Fatalf("scan: %v", err)
		}
		packs[id] = name
	}
	rows.Close()
	st := glossState{Shapes: map[string]entryShape{}, Senses: map[string]map[string][]string{}}
	for _, seq := range []string{"1412300", "1577980", "1528300"} {
		e := lexiconEntry(t, sqlDB, seq)
		st.Shapes[seq] = entryShape{Forms: e.Forms, Readings: e.Readings, Pri: e.Pri, UK: e.UK, Attrs: e.Attrs}
		by := map[string][]string{}
		for _, s := range e.Senses {
			by[packs[s.DictionaryID]] = append(by[packs[s.DictionaryID]], strings.Join(s.Glosses, "; "))
		}
		st.Senses[seq] = by
	}
	return st
}

func TestJMdictGlossLanguageKeepsItsGlosses(t *testing.T) {
	sqlDB := dbtest.Open(t)
	res := importGloss(t, sqlDB, "jmdict-es", "es")
	// これ has no Spanish gloss: skipped and counted, not an error.
	if res.Entries != 2 || res.Senses != 2 || res.Skipped != 1 {
		t.Errorf("result = %+v, want 2 entries, 2 senses, 1 skipped", res)
	}
	var gloss string
	if err := sqlDB.QueryRow(`SELECT gloss_language FROM dictionaries WHERE pack_id = 'jmdict-es'`).Scan(&gloss); err != nil || gloss != "es" {
		t.Errorf("gloss_language = %q (err %v), want es", gloss, err)
	}
	iru := lexiconEntry(t, sqlDB, "1577980")
	// Only the second sense has a Spanish gloss; it keeps its own
	// structure (stagr as a reading tag, misc, xref) and takes the
	// German-only first sense's uk, as the first kept sense.
	if len(iru.Senses) != 1 {
		t.Fatalf("いる senses = %+v, want 1", iru.Senses)
	}
	s := iru.Senses[0]
	if !reflect.DeepEqual(s.Glosses, []string{"quedarse"}) || !reflect.DeepEqual(s.Xrefs, []string{"ある・1"}) ||
		!reflect.DeepEqual(s.Tags, []string{lexicon.TagReading + "いる", "uk"}) {
		t.Errorf("いる sense = %+v", s)
	}
	// The entry's uk comes from every sense, whatever the gloss language:
	// here from the German-only first sense, which the Spanish pack leaves
	// out.
	if !iru.UK {
		t.Error("いる is not uk")
	}
	gakkou := lexiconEntry(t, sqlDB, "1412300")
	if got := gakkou.Senses[0].Glosses; !reflect.DeepEqual(got, []string{"escuela", "colegio"}) {
		t.Errorf("学校 glosses = %v", got)
	}
}

func TestJMdictUnsupportedGlossLanguage(t *testing.T) {
	sqlDB := dbtest.Open(t)
	_, err := dict.ImportLexicon(context.Background(), sqlDB, glossPack(t, "jmdict-zh", "zh"))
	if err == nil || !strings.Contains(err.Error(), "glossLanguage") {
		t.Errorf("import of a jmdict pack glossed in zh = %v, want a glossLanguage error", err)
	}
}

// TestJMdictGlossPacksCoexist installs the English and Spanish packs in
// both orders: the entries are the English pack's alone, and each
// dictionary keeps its own senses; uninstalling one leaves the other's.
func TestJMdictGlossPacksCoexist(t *testing.T) {
	alone := dbtest.Open(t)
	importGloss(t, alone, "jmdict", "")
	enAlone := readGlossState(t, alone)

	orders := map[string][][2]string{
		"en then es": {{"jmdict", ""}, {"jmdict-es", "es"}},
		"es then en": {{"jmdict-es", "es"}, {"jmdict", ""}},
	}
	var states []glossState
	for name, order := range orders {
		sqlDB := dbtest.Open(t)
		for _, p := range order {
			importGloss(t, sqlDB, p[0], p[1])
		}
		st := readGlossState(t, sqlDB)
		if !reflect.DeepEqual(st.Shapes, enAlone.Shapes) {
			t.Errorf("%s: entries = %+v, want the English pack's alone %+v", name, st.Shapes, enAlone.Shapes)
		}
		states = append(states, st)

		// Uninstalling the Spanish pack leaves the English senses, and
		// the other way round.
		for _, gone := range []string{"jmdict-es", "jmdict"} {
			db := dbtest.Open(t)
			for _, p := range order {
				importGloss(t, db, p[0], p[1])
			}
			if err := dict.Uninstall(context.Background(), db, dictionaryID(t, db, gone)); err != nil {
				t.Fatalf("uninstall %s: %v", gone, err)
			}
			after := readGlossState(t, db)
			for seq, by := range st.Senses {
				for packID, senses := range by {
					got := after.Senses[seq][packID]
					want := senses
					if packID == gone {
						want = nil
					}
					if !reflect.DeepEqual(got, want) {
						t.Errorf("%s, %s uninstalled: senses of %s in %s = %v, want %v", name, gone, seq, packID, got, want)
					}
				}
			}
		}
	}
	if !reflect.DeepEqual(states[0].Senses, states[1].Senses) {
		t.Errorf("senses differ by install order:\n%v\n%v", states[0].Senses, states[1].Senses)
	}
	want := map[string][]string{"jmdict": {"school"}, "jmdict-es": {"escuela; colegio"}}
	if got := states[0].Senses["1412300"]; !reflect.DeepEqual(got, want) {
		t.Errorf("学校 senses = %v, want %v", got, want)
	}
}

// TestJMdictGlossPackKeepsEnglishAttrs installs a Spanish pack built from
// another JMdict release (学校 lost its priority tags and gained a form)
// over the English pack: the entry keeps the English pack's priority and
// forms, and only gains the missing form after them.
func TestJMdictGlossPackKeepsEnglishAttrs(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importGloss(t, sqlDB, "jmdict", "")
	before := lexiconEntry(t, sqlDB, "1412300")
	raw, err := os.ReadFile(jmdictMultilang)
	if err != nil {
		t.Fatal(err)
	}
	other := strings.NewReplacer("<ke_pri>news1</ke_pri>", "", "<re_pri>news1</re_pri><re_pri>nf02</re_pri>", "",
		"<k_ele><keb>學校</keb>", "<k_ele><keb>学挍</keb></k_ele><k_ele><keb>學校</keb>").Replace(string(raw))
	if _, err := dict.ImportLexicon(context.Background(), sqlDB, glossPackOf(t, "jmdict-es", "es", other)); err != nil {
		t.Fatalf("import jmdict-es: %v", err)
	}
	after := lexiconEntry(t, sqlDB, "1412300")
	if after.Pri != before.Pri || after.UK != before.UK {
		t.Errorf("pri/uk %d/%v -> %d/%v, want the English pack's", before.Pri, before.UK, after.Pri, after.UK)
	}
	var forms []string
	for _, f := range after.Forms {
		forms = append(forms, f.Text)
	}
	if want := []string{"学校", "學校", "学挍"}; !reflect.DeepEqual(forms, want) {
		t.Errorf("forms = %v, want %v", forms, want)
	}
}

// TestJMdictGlossPackAloneOwnsItsEntries re-imports a Spanish pack
// installed without the English one from a newer release (学校 lost its
// priority tags and its form 學校): the entry follows the new release, as
// the English pack's re-import would, instead of keeping the stale
// priority and form.
func TestJMdictGlossPackAloneOwnsItsEntries(t *testing.T) {
	sqlDB := dbtest.Open(t)
	importGloss(t, sqlDB, "jmdict-es", "es")
	before := lexiconEntry(t, sqlDB, "1412300")
	if len(before.Forms) != 2 || before.Pri == 0 {
		t.Fatalf("学校 before = %+v, want two forms and a priority", before)
	}
	raw, err := os.ReadFile(jmdictMultilang)
	if err != nil {
		t.Fatal(err)
	}
	newer := strings.NewReplacer("<ke_pri>news1</ke_pri>", "", "<re_pri>news1</re_pri><re_pri>nf02</re_pri>", "",
		"<k_ele><keb>學校</keb><ke_inf>&oK;</ke_inf></k_ele>", "").Replace(string(raw))
	if _, err := dict.ImportLexicon(context.Background(), sqlDB, glossPackOf(t, "jmdict-es", "es", newer)); err != nil {
		t.Fatalf("re-import jmdict-es: %v", err)
	}
	after := lexiconEntry(t, sqlDB, "1412300")
	if after.Pri != 0 {
		t.Errorf("pri = %d, want 0 (the newer release has no priority tags)", after.Pri)
	}
	var forms []string
	for _, f := range after.Forms {
		forms = append(forms, f.Text)
	}
	if want := []string{"学校"}; !reflect.DeepEqual(forms, want) {
		t.Errorf("forms = %v, want %v (學校 dropped)", forms, want)
	}
}

// TestJMdictGlossPackReimportWritesNothing re-imports an identical Spanish
// pack, alone and beside the English one: no entry, form, reading or sense
// row is written again (restamped), none is added.
func TestJMdictGlossPackReimportWritesNothing(t *testing.T) {
	for name, packs := range map[string][][2]string{
		"alone":          {{"jmdict-es", "es"}},
		"beside English": {{"jmdict", ""}, {"jmdict-es", "es"}},
		"before English": {{"jmdict-es", "es"}, {"jmdict", ""}},
	} {
		sqlDB := dbtest.Open(t)
		for _, p := range packs {
			importGloss(t, sqlDB, p[0], p[1])
		}
		tables := []string{"entries", "forms", "readings", "senses"}
		before := map[string]int{}
		for _, table := range tables {
			if _, err := sqlDB.Exec(`UPDATE ` + table + ` SET updated_at = '2020-01-01T00:00:00Z'`); err != nil {
				t.Fatalf("backdate %s: %v", table, err)
			}
			before[table] = totalRows(t, sqlDB, table)
		}
		importGloss(t, sqlDB, "jmdict-es", "es")
		for _, table := range tables {
			var n int
			if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM ` + table + ` WHERE updated_at > '2021-01-01T00:00:00Z'`).Scan(&n); err != nil {
				t.Fatalf("count %s: %v", table, err)
			}
			if n != 0 {
				t.Errorf("%s: %s: %d rows restamped by an identical re-import", name, table, n)
			}
			if got := totalRows(t, sqlDB, table); got != before[table] {
				t.Errorf("%s: %s rows %d -> %d", name, table, before[table], got)
			}
		}
	}
}

func TestCedictGlossLanguageGerman(t *testing.T) {
	sqlDB := dbtest.Open(t)
	dir := t.TempDir()
	m := pack.Manifest{ID: "handedict-sample", Name: "HanDeDict sample", Version: "1", Type: "dictionary",
		Language: "zh", GlossLanguage: "de", License: "CC BY-SA 2.0 DE", Attribution: "HanDeDict", Format: "cedict"}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	mustWriteFile(t, filepath.Join(dir, "manifest.json"), string(raw))
	mustWriteFile(t, filepath.Join(dir, "dictionary.txt"), "學校 学校 [xue2 xiao4] /Schule/\n")
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatalf("LoadPack: %v", err)
	}
	res, err := dict.ImportLexicon(context.Background(), sqlDB, &pk)
	if err != nil || res.Entries != 1 {
		t.Fatalf("import = %+v, %v; want one entry", res, err)
	}
	var gloss string
	if err := sqlDB.QueryRow(`SELECT gloss_language FROM dictionaries WHERE pack_id = 'handedict-sample'`).Scan(&gloss); err != nil || gloss != "de" {
		t.Errorf("gloss_language = %q (err %v), want de", gloss, err)
	}
}

// jmdictLangSenses is shaped like the real multilingual JMdict: each other
// language's glosses in <sense> elements of their own, after the English
// ones, mostly without <pos>.
const jmdictLangSenses = "testdata/jmdict-langsenses.xml"

func importLangSenses(t *testing.T, sqlDB *sql.DB, id, glossLanguage string) {
	t.Helper()
	xml, err := os.ReadFile(jmdictLangSenses)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dict.ImportLexicon(context.Background(), sqlDB, glossPackOf(t, id, glossLanguage, string(xml))); err != nil {
		t.Fatalf("import %s: %v", id, err)
	}
}

// senseView is one sense's glosses, part of speech and tags.
type senseView struct {
	Glosses, POS, Tags []string
}

func senseViews(e lexicon.Entry) []senseView {
	var out []senseView
	for _, s := range e.Senses {
		out = append(out, senseView{s.Glosses, s.POS, s.Tags})
	}
	return out
}

// TestJMdictGlossSensesPartOfSpeech: a non-English sense inherits <pos>
// only from a kept sense before it; with none stated it gets the entry's
// every part of speech (first seen first), so a Spanish-only install still
// deinflects. Misc tags stay on their own sense. The English pack is as
// before: a sense inherits from the sense before it.
func TestJMdictGlossSensesPartOfSpeech(t *testing.T) {
	es := dbtest.Open(t)
	importLangSenses(t, es, "jmdict-es", "es")
	want := []senseView{
		{[]string{"comer"}, []string{"v1", "vt"}, []string{}},
		{[]string{"vivir de"}, []string{"v1", "vt"}, []string{"col"}},
	}
	if got := senseViews(lexiconEntry(t, es, "1358280")); !reflect.DeepEqual(got, want) {
		t.Errorf("食べる (es) senses = %+v, want %+v", got, want)
	}
	// 同じ: the Spanish sense that states n passes it on; the union
	// (adj-na, n) is only for a sense with none stated before it.
	want = []senseView{
		{[]string{"lo mismo"}, []string{"n"}, []string{}},
		{[]string{"igual"}, []string{"n"}, []string{}},
	}
	if got := senseViews(lexiconEntry(t, es, "1004290")); !reflect.DeepEqual(got, want) {
		t.Errorf("同じ (es) senses = %+v, want %+v", got, want)
	}

	en := dbtest.Open(t)
	importLangSenses(t, en, "jmdict", "")
	want = []senseView{
		{[]string{"to eat"}, []string{"v1", "vt"}, []string{}},
		{[]string{"to live on (e.g. a salary)"}, []string{"v1", "vt"}, []string{}},
	}
	if got := senseViews(lexiconEntry(t, en, "1358280")); !reflect.DeepEqual(got, want) {
		t.Errorf("食べる (en) senses = %+v, want %+v", got, want)
	}
}

// TestJMdictGlossPackWithoutItsLanguage: JMdict_e (English only) under a
// Spanish manifest fails the import instead of registering an empty
// dictionary.
func TestJMdictGlossPackWithoutItsLanguage(t *testing.T) {
	sqlDB := dbtest.Open(t)
	englishOnly := `<?xml version="1.0" encoding="UTF-8"?>
<JMdict>
<entry>
<ent_seq>1412300</ent_seq>
<k_ele><keb>学校</keb></k_ele>
<r_ele><reb>がっこう</reb></r_ele>
<sense><gloss>school</gloss></sense>
</entry>
</JMdict>
`
	_, err := dict.ImportLexicon(context.Background(), sqlDB, glossPackOf(t, "jmdict-es", "es", englishOnly))
	if !errors.Is(err, pack.ErrInvalidPack) || !strings.Contains(err.Error(), "no es glosses: use the full multilingual JMdict.gz") {
		t.Fatalf("import = %v, want ErrInvalidPack naming the missing es glosses", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM dictionaries WHERE pack_id = 'jmdict-es'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("dictionaries jmdict-es = %d (err %v), want none", n, err)
	}
}

// TestJMdictGlossPackUsuallyKana: real JMdict states uk on the English
// first sense only, and senses load by dictionary, so a non-English pack's
// first kept sense takes the entry's first sense's uk. 下さる then shows
// as くださる with the Spanish pack alone and in either install order, as
// with the English pack alone.
func TestJMdictGlossPackUsuallyKana(t *testing.T) {
	for name, packs := range map[string][][2]string{
		"en alone":   {{"jmdict", ""}},
		"es alone":   {{"jmdict-es", "es"}},
		"es then en": {{"jmdict-es", "es"}, {"jmdict", ""}},
		"en then es": {{"jmdict", ""}, {"jmdict-es", "es"}},
	} {
		sqlDB := dbtest.Open(t)
		for _, p := range packs {
			importLangSenses(t, sqlDB, p[0], p[1])
		}
		e := lexiconEntry(t, sqlDB, "1184270")
		if got := e.DisplayForm(""); got != "くださる" {
			t.Errorf("%s: 下さる display form = %q, want くださる", name, got)
		}
		for _, s := range e.Senses {
			if strings.Join(s.Glosses, "; ") == "dar" && !reflect.DeepEqual(s.Tags, []string{"uk"}) {
				t.Errorf("%s: Spanish sense tags = %v, want [uk]", name, s.Tags)
			}
		}
	}
	// The English pack keeps its own tags.
	en := dbtest.Open(t)
	importLangSenses(t, en, "jmdict", "")
	want := []senseView{{[]string{"to give"}, []string{"v5aru", "vt"}, []string{"hon", "uk"}}}
	if got := senseViews(lexiconEntry(t, en, "1184270")); !reflect.DeepEqual(got, want) {
		t.Errorf("下さる (en) senses = %+v, want %+v", got, want)
	}
}
