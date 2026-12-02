package sentences_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lang"
	"qinqin/internal/pack"
	"qinqin/internal/sentences"
)

// jaPack loads a ja sentences pack with the given id and sentences.json.
func jaPack(t *testing.T, id, body string) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	for name, b := range map[string]string{
		"manifest.json": `{"id":"` + id + `","name":"ja sentences","version":"1.0","type":"sentences",` +
			`"language":"ja","license":"CC BY 2.0 FR","attribution":"Qinqin test fixtures","format":"json"}`,
		"sentences.json": body,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return pk
}

// seedShita imports two JMdict words written 下 (もと, and the higher-ranked した).
func seedShita(t *testing.T, sqlDB *sql.DB) (moto, shita int64) {
	t.Helper()
	lang.Register(lang.Ja{})
	importDictionary(t, sqlDB, pack.Manifest{
		ID: "jmdict-test", Name: "JMdict test", Version: "1", Type: "dictionary", Language: "ja",
		License: "CC BY-SA 4.0", Attribution: "EDRDG", Format: "jmdict",
	}, "jmdict.xml", `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [
<!ENTITY n "noun (common) (futsuumeishi)">
]>
<JMdict>
<entry><ent_seq>1009800</ent_seq><k_ele><keb>下</keb></k_ele><r_ele><reb>もと</reb></r_ele>
<sense><pos>&n;</pos><gloss>under (the influence of)</gloss></sense></entry>
<entry><ent_seq>1009850</ent_seq><k_ele><keb>下</keb><ke_pri>ichi1</ke_pri></k_ele><r_ele><reb>した</reb><re_pri>ichi1</re_pri></r_ele>
<sense><pos>&n;</pos><gloss>below</gloss></sense></entry>
</JMdict>
`)
	return lexID(t, sqlDB, "ja", "word", "j:1009800"), lexID(t, sqlDB, "ja", "word", "j:1009850")
}

// #373: a group's reading files its sentences under the word with that form
// and reading (OpenJLPT gives both), not the best-ranked word of the form.
func TestGroupReadingPicksTheWordWithThatReading(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	moto, shita := seedShita(t, sqlDB)
	pk := jaPack(t, "ja-sentences-openjlpt", `{"entries":[
{"word":"下","reading":"もと","sentences":[{"id":11,"hanzi":"先生の下で学ぶ。","translation":"I study under the teacher."}]},
{"word":"下","reading":"ない","sentences":[{"id":12,"hanzi":"机の下にいる。","translation":"It is under the desk."}]}]}`)
	if res, err := sentences.ImportPack(ctx, sqlDB, pk); err != nil || res.Sentences != 2 {
		t.Fatalf("import = %+v, %v", res, err)
	}
	if got, _ := sentences.ForEntry(ctx, sqlDB, moto, 0); len(got) != 1 || got[0].Credit.ID != 11 {
		t.Errorf("下 もと = %+v, want sentence 11", got)
	}
	// A reading no word of the form has falls back to the form alone.
	if got, _ := sentences.ForEntry(ctx, sqlDB, shita, 0); len(got) != 1 || got[0].Credit.ID != 12 {
		t.Errorf("下 した = %+v, want sentence 12", got)
	}
}

// #373: a sentence id alone credits the sentence: its Tatoeba page, no owner,
// no translation link.
func TestSentenceIDAloneIsACredit(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	_, shita := seedShita(t, sqlDB)
	pk := jaPack(t, "ja-sentences-openjlpt", `{"entries":[{"word":"下","reading":"した","sentences":[
{"id":194412,"hanzi":"机の下にいる。","pinyin":"つくえのしたにいる。","translation":"It is under the desk."}]}]}`)
	if _, err := sentences.ImportPack(ctx, sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	got, err := sentences.ForEntry(ctx, sqlDB, shita, 0)
	if err != nil || len(got) != 1 {
		t.Fatalf("sentences = %+v, %v", got, err)
	}
	c := got[0].Credit
	if c == nil || c.Source != "Tatoeba" || c.ID != 194412 || c.Owner != "" || c.URL != "https://tatoeba.org/sentences/show/194412" ||
		c.TranslationID != 0 || c.TranslationURL != "" {
		t.Errorf("credit = %+v", c)
	}
	if got[0].Pinyin != "つくえのしたにいる。" {
		t.Errorf("reading = %q", got[0].Pinyin)
	}
}

// #373: a Tatoeba sentence two packs give the same entry shows once: the copy
// with an owner, else the first; sentences with other ids all show.
func TestSameTatoebaSentenceShowsOnce(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	_, shita := seedShita(t, sqlDB)
	// The pack without owners imports first (ja-sentences-openjlpt sorts before ja-sentences-tatoeba).
	for _, pk := range []pack.Pack{
		jaPack(t, "ja-sentences-openjlpt", `{"entries":[{"word":"下","reading":"した","sentences":[
{"id":12,"hanzi":"机の下にいる。","pinyin":"つくえのしたにいる。","translation":"It is under the desk."},
{"id":13,"hanzi":"下を見て。","translation":"Look down."}]}]}`),
		jaPack(t, "ja-sentences-tatoeba", `{"entries":[{"word":"下","sentences":[
{"id":12,"hanzi":"机の下にいる。","translation":"It's under the desk.","by":"owner","tid":99,"tby":"tr"},
{"id":14,"hanzi":"下に行く。","translation":"Go down.","by":"owner","tid":98,"tby":"tr"}]}]}`),
	} {
		if _, err := sentences.ImportPack(ctx, sqlDB, pk); err != nil {
			t.Fatal(err)
		}
	}
	got, err := sentences.ForEntry(ctx, sqlDB, shita, 0)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, s := range got {
		ids = append(ids, s.Credit.ID)
		if s.Credit.ID == 12 && (s.SourcePack != "ja-sentences-tatoeba" || s.Credit.Owner != "owner") {
			t.Errorf("sentence 12 = %+v, want the credited copy", s)
		}
	}
	if len(ids) != 3 || ids[0] != 12 || ids[1] != 13 || ids[2] != 14 {
		t.Errorf("ids = %v, want [12 13 14] (12 once, in the first copy's place)", ids)
	}
	texts, err := sentences.TextsForEntries(ctx, sqlDB, []int64{shita}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"机の下にいる。", "下を見て。", "下に行く。"}; len(texts[shita]) != 3 || texts[shita][0] != want[0] || texts[shita][1] != want[1] || texts[shita][2] != want[2] {
		t.Errorf("texts = %q, want %q", texts[shita], want)
	}
}
