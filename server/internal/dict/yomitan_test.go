package dict_test

import (
	"archive/zip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
	"qinqin/internal/yomitan"
)

// yomitanFixture is the fixture dictionary (CC0, written for the tests).
var yomitanFixture = filepath.Join("..", "yomitan", "testdata", "fixture")

// yomitanBase is a JMdict with two of the fixture's headwords: 学校 and
// 走る attach to these entries, the other words make their own.
const yomitanBase = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [<!ENTITY n "noun"><!ENTITY v5r "Godan verb">]>
<JMdict>
<entry><ent_seq>1206600</ent_seq><k_ele><keb>学校</keb><ke_pri>ichi1</ke_pri></k_ele><r_ele><reb>がっこう</reb><re_pri>ichi1</re_pri></r_ele>
<sense><pos>&n;</pos><gloss>school (JMdict)</gloss></sense></entry>
<entry><ent_seq>1404975</ent_seq><k_ele><keb>走る</keb></k_ele><r_ele><reb>はしる</reb></r_ele>
<sense><pos>&v5r;</pos><gloss>to run (JMdict)</gloss></sense></entry>
</JMdict>
`

// zipDir zips the files of dir to path.
func zipFixtureDir(t *testing.T, dir, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	err = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	})
	if err == nil {
		err = zw.Close()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		t.Fatal(err)
	}
}

// yomitanPack stages the fixture as an upload of the plain zip is staged:
// manifest.json written from index.json beside dictionary.zip.
func yomitanPack(t *testing.T) *pack.Pack {
	t.Helper()
	return yomitanPackOf(t, yomitanFixture)
}

// yomitanPackOf is yomitanPack of the Yomitan files in fixture.
func yomitanPackOf(t *testing.T, fixture string) *pack.Pack {
	t.Helper()
	dir := t.TempDir()
	zipFixtureDir(t, fixture, filepath.Join(dir, yomitan.ZipName))
	raw, err := os.ReadFile(filepath.Join(fixture, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	ix, err := yomitan.ParseIndex(raw)
	if err != nil {
		t.Fatal(err)
	}
	m, err := yomitan.ManifestFor(ix, "")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(m)
	mustWriteFile(t, filepath.Join(dir, "manifest.json"), string(data))
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return &pk
}

// sensesOf returns the senses of dictionary dictID on entry id.
func sensesOf(t *testing.T, ctx context.Context, sqlDB *sql.DB, id, dictID int64) []lexicon.Sense {
	t.Helper()
	e, err := lexicon.Store{DB: sqlDB}.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	var out []lexicon.Sense
	for _, s := range e.Senses {
		if s.DictionaryID == dictID {
			out = append(out, s)
		}
	}
	return out
}

func entryByKey(t *testing.T, sqlDB *sql.DB, kind, key string) int64 {
	t.Helper()
	var id int64
	if err := sqlDB.QueryRow(`SELECT id FROM entries WHERE language = 'ja' AND kind = ? AND ext_key = ?`, kind, key).Scan(&id); err != nil {
		t.Fatalf("entry %s %s: %v", kind, key, err)
	}
	return id
}

func TestYomitanImportsIntoTheLexicon(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	importLexicon(t, sqlDB, yomitanBase)
	pk := yomitanPack(t)
	res, err := dict.ImportLexicon(ctx, sqlDB, pk)
	if err != nil {
		t.Fatal(err)
	}
	// 学校, 走る (existing), 猫又, すごい, ありがとう (new), 猫, 学 (kanji).
	if res.Entries != 7 || res.Senses != 9 || res.Media != 1 || res.FreqRows != 2 || res.Pitch != 1 || res.Meta != 1 {
		t.Errorf("result %+v", res)
	}
	var dictID int64
	var local int
	var license, hash string
	if err := sqlDB.QueryRow(`SELECT id, local, license, content_hash FROM dictionaries WHERE pack_id = ?`, pk.ID).Scan(&dictID, &local, &license, &hash); err != nil {
		t.Fatal(err)
	}
	if local != 1 || license != yomitan.License || hash == "" {
		t.Errorf("registry row local %d, licence %q, hash %q", local, license, hash)
	}

	school := entryByKey(t, sqlDB, "word", "j:1206600")
	got := sensesOf(t, ctx, sqlDB, school, dictID)
	if len(got) != 2 || !slices.Equal(got[0].Glosses, []string{"school"}) || !slices.Equal(got[1].Glosses, []string{"school (institution); schoolhouse"}) {
		t.Fatalf("学校 attaches to the JMdict entry with two senses: %+v", got)
	}
	if !slices.Equal(got[0].POS, []string{"n"}) || !slices.Equal(got[0].Tags, []string{"P"}) {
		t.Errorf("pos %v tags %v", got[0].POS, got[0].Tags)
	}
	var rich struct {
		Glosses  [][]yomitan.Node  `json:"glosses"`
		TagNotes map[string]string `json:"tagNotes"`
	}
	if err := json.Unmarshal([]byte(got[1].Rich), &rich); err != nil || len(rich.Glosses) != 1 || rich.Glosses[0][0].Tag != "ul" || rich.TagNotes["n"] != "noun (common)" {
		t.Errorf("rich %s (%v)", got[1].Rich, err)
	}

	run := sensesOf(t, ctx, sqlDB, entryByKey(t, sqlDB, "word", "j:1404975"), dictID)
	if len(run) != 2 || run[0].Glosses[2] != "to hurry" || run[1].Glosses[0] != "to flow (of liquids)" {
		t.Errorf("走る keeps the rows' order across banks: %+v", run)
	}

	neko := entryByKey(t, sqlDB, "word", lexicon.LocalKey(pk.ID, "猫又", "ねこまた"))
	e, err := lexicon.Store{DB: sqlDB}.Get(ctx, neko)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Forms) != 1 || e.Forms[0].Text != "猫又" || len(e.Readings) < 2 || e.Readings[0].Value != "ねこまた" || e.Readings[1].Type != "romaji" {
		t.Errorf("猫又 is a new entry with its form, reading and romaji: %+v %+v", e.Forms, e.Readings)
	}
	if len(e.Senses) != 1 || !slices.Equal(e.Senses[0].Glosses, []string{"Kind; a yōkai; Tails; two; Picture; a two-tailed cat", "picture of a nekomata"}) {
		t.Errorf("猫又 senses %+v", e.Senses)
	}
	kana := entryByKey(t, sqlDB, "word", lexicon.LocalKey(pk.ID, "ありがとう", "ありがとう"))
	if e, _ := (lexicon.Store{DB: sqlDB}).Get(ctx, kana); len(e.Forms) != 0 || e.Readings[0].Value != "ありがとう" {
		t.Errorf("a kana-only row makes an entry without a form: %+v", e)
	}

	// 猫 has no character entry of another pack: the file makes a local one.
	cat := sensesOf(t, ctx, sqlDB, entryByKey(t, sqlDB, "character", lexicon.LocalCharacterKey(pk.ID, "猫")), dictID)
	if len(cat) != 1 || cat[0].Glosses[0] != "cat" || !strings.Contains(cat[0].Rich, `"key":"freq","value":"1300"`) || !strings.Contains(cat[0].Rich, `"label":"Stroke count"`) {
		t.Errorf("猫 kanji sense %+v", cat)
	}

	var media int
	var mime string
	if err := sqlDB.QueryRow(`SELECT COUNT(*), MAX(mime) FROM dictionary_media WHERE dictionary_id = ?`, dictID).Scan(&media, &mime); err != nil || media != 1 || mime != "image/png" {
		t.Errorf("media %d %q (%v): only the real PNG is stored", media, mime, err)
	}
	var freqLocal, freqRows int
	if err := sqlDB.QueryRow(`SELECT p.local, (SELECT COUNT(*) FROM frequency f WHERE f.pack_id = p.id) FROM frequency_packs p WHERE p.pack_id = ? AND p.deleted_at IS NULL`, pk.ID).Scan(&freqLocal, &freqRows); err != nil || freqLocal != 1 || freqRows != 2 {
		t.Errorf("frequency pack local %d rows %d (%v)", freqLocal, freqRows, err)
	}

	// A caller who may not see local packs gets the JMdict sense only.
	hidden, err := lexicon.Store{DB: sqlDB}.Get(pack.HideLocal(ctx), school)
	if err != nil {
		t.Fatal(err)
	}
	if len(hidden.Senses) != 1 || hidden.Senses[0].Glosses[0] != "school (JMdict)" {
		t.Errorf("hidden: %+v", hidden.Senses)
	}
}

func TestYomitanReimportOfTheSameFileWritesNothing(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	pk := yomitanPack(t)
	if _, err := dict.ImportLexicon(ctx, sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	var before int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM senses WHERE deleted_at IS NULL`).Scan(&before)
	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	res, err := dict.ImportLexicon(ctx, sqlDB, yomitanPack(t))
	if err != nil || !res.Unchanged {
		t.Fatalf("re-import %+v, %v", res, err)
	}
	var after, tomb int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM senses WHERE deleted_at IS NULL`).Scan(&after)
	sqlDB.QueryRow(`SELECT COUNT(*) FROM senses WHERE deleted_at IS NOT NULL`).Scan(&tomb)
	if after != before || tomb != 0 {
		t.Errorf("live senses %d -> %d, %d tombstones", before, after, tomb)
	}
}

func TestYomitanChangedFileReplacesItsSenses(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := dict.ImportLexicon(ctx, sqlDB, yomitanPack(t)); err != nil {
		t.Fatal(err)
	}
	// The same dictionary without its second term bank and its frequency rows.
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	os.MkdirAll(filepath.Join(src, "img"), 0o755)
	filepath.WalkDir(yomitanFixture, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == "term_bank_2.json" || d.Name() == "term_meta_bank_1.json" {
			return err
		}
		rel, _ := filepath.Rel(yomitanFixture, p)
		data, _ := os.ReadFile(p)
		return os.WriteFile(filepath.Join(src, rel), data, 0o644)
	})
	pk := yomitanPack(t)
	os.Remove(filepath.Join(pk.Dir, yomitan.ZipName))
	zipFixtureDir(t, src, filepath.Join(pk.Dir, yomitan.ZipName))
	res, err := dict.ImportLexicon(ctx, sqlDB, pk)
	if err != nil || res.Unchanged || res.Senses != 8 {
		t.Fatalf("changed import %+v, %v", res, err)
	}
	var live int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM senses s JOIN dictionaries d ON d.id = s.dictionary_id WHERE d.pack_id = ? AND s.deleted_at IS NULL`, pk.ID).Scan(&live)
	if live != 8 {
		t.Errorf("%d live senses, want 8", live)
	}
	var freqLive int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM frequency_packs WHERE pack_id = ? AND deleted_at IS NULL`, pk.ID).Scan(&freqLive)
	if freqLive != 0 {
		t.Error("a file without frequency rows uninstalls its earlier frequency pack")
	}
}

func TestYomitanUninstallRemovesSensesAndPictures(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	pk := yomitanPack(t)
	if _, err := dict.ImportLexicon(ctx, sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	d, err := dict.ByPack(ctx, sqlDB, pk.ID)
	if err != nil || !d.Local {
		t.Fatalf("%+v %v", d, err)
	}
	if err := dict.Uninstall(ctx, sqlDB, d.ID); err != nil {
		t.Fatal(err)
	}
	var live, media int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM senses WHERE dictionary_id = ? AND deleted_at IS NULL`, d.ID).Scan(&live)
	sqlDB.QueryRow(`SELECT COUNT(*) FROM dictionary_media WHERE dictionary_id = ?`, d.ID).Scan(&media)
	if live != 0 || media != 0 {
		t.Errorf("after uninstall: %d senses, %d pictures", live, media)
	}
	// Installing it again brings everything back.
	res, err := dict.ImportLexicon(ctx, sqlDB, yomitanPack(t))
	if err != nil || res.Unchanged || res.Media != 1 {
		t.Errorf("reinstall %+v %v", res, err)
	}
}

func TestYomitanFileWithoutDictionaryBanksIsRefused(t *testing.T) {
	pk := yomitanPack(t)
	os.Remove(filepath.Join(pk.Dir, yomitan.ZipName))
	src := t.TempDir()
	for _, name := range []string{"index.json", "term_meta_bank_1.json"} {
		data, _ := os.ReadFile(filepath.Join(yomitanFixture, name))
		os.WriteFile(filepath.Join(src, name), data, 0o644)
	}
	zipFixtureDir(t, src, filepath.Join(pk.Dir, yomitan.ZipName))
	_, err := dict.ImportLexicon(context.Background(), dbtest.Open(t), pk)
	if !errors.Is(err, pack.ErrInvalidPack) || !strings.Contains(err.Error(), "frequency pack") {
		t.Errorf("error %v", err)
	}
}

func TestYomitanRowErrorNamesTheBank(t *testing.T) {
	pk := yomitanPack(t)
	os.Remove(filepath.Join(pk.Dir, yomitan.ZipName))
	src := t.TempDir()
	data, _ := os.ReadFile(filepath.Join(yomitanFixture, "index.json"))
	os.WriteFile(filepath.Join(src, "index.json"), data, 0o644)
	os.WriteFile(filepath.Join(src, "term_bank_1.json"), []byte(`[["ok","","","",0,["x"],0,""],["","","","",0,["x"],0,""]]`), 0o644)
	zipFixtureDir(t, src, filepath.Join(pk.Dir, yomitan.ZipName))
	sqlDB := dbtest.Open(t)
	_, err := dict.ImportLexicon(context.Background(), sqlDB, pk)
	if !errors.Is(err, pack.ErrInvalidPack) || !strings.Contains(err.Error(), "term_bank_1.json row 1") {
		t.Errorf("error %v", err)
	}
	var n int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM dictionaries`).Scan(&n)
	if n != 0 {
		t.Error("a refused pack leaves nothing behind")
	}
}

// TestYomitanGlossLanguage: a Yomitan dictionary's gloss language is its
// index.json targetLanguage, normalized; en when it names none.
func TestYomitanGlossLanguage(t *testing.T) {
	for target, want := range map[string]string{"en": "en", " ES ": "es", "pt_BR": "pt-br", "": "en", "not a language": "en"} {
		fixture := t.TempDir()
		if err := os.CopyFS(fixture, os.DirFS(yomitanFixture)); err != nil {
			t.Fatal(err)
		}
		var ix map[string]any
		raw, err := os.ReadFile(filepath.Join(fixture, "index.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &ix); err != nil {
			t.Fatal(err)
		}
		if target == "" {
			delete(ix, "targetLanguage")
		} else {
			ix["targetLanguage"] = target
		}
		raw, _ = json.Marshal(ix)
		if err := os.WriteFile(filepath.Join(fixture, "index.json"), raw, 0o644); err != nil {
			t.Fatal(err)
		}
		sqlDB := dbtest.Open(t)
		pk := yomitanPackOf(t, fixture)
		if _, err := dict.ImportLexicon(context.Background(), sqlDB, pk); err != nil {
			t.Fatalf("targetLanguage %q: %v", target, err)
		}
		var got string
		if err := sqlDB.QueryRow(`SELECT gloss_language FROM dictionaries WHERE pack_id = ?`, pk.ID).Scan(&got); err != nil || got != want {
			t.Errorf("targetLanguage %q: gloss_language = %q (err %v), want %q", target, got, err, want)
		}
	}
}
