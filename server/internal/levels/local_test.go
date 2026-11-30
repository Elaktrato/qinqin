package levels_test

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/lang"
	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// putLocalWord stores a word entry as a Yomitan dictionary makes it (a y: key).
func putLocalWord(t *testing.T, sqlDB *sql.DB, written, reading string, pri int) {
	t.Helper()
	ctx := context.Background()
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	e := &lexicon.Entry{Language: "ja", Kind: "word", Key: lexicon.LocalKey("yomitan-local", written, reading), Pri: pri,
		Forms:    []lexicon.Form{{Text: written}},
		Readings: []lexicon.Reading{{Type: "kana", Value: reading, Plain: reading}}}
	if _, err := (lexicon.Store{DB: sqlDB}).PutTx(ctx, tx, e, 0); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

// A level pack never resolves a member to a headword a local dictionary made
// (#299 Ruling 12: no headword it made reaches anonymous callers or a data
// package): a word only the local file has is skipped, and one the shared
// dictionary has joins through the shared entry even when the local one ranks
// higher.
func TestLevelsNeverResolveToLocalHeadwords(t *testing.T) {
	lang.Register(lang.Ja{})
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	importDictionary(t, sqlDB, pack.Manifest{
		ID: "jmdict-test", Name: "JMdict test", Version: "1", Type: "dictionary", Language: "ja",
		License: "CC BY-SA 4.0", Attribution: "EDRDG", Format: "jmdict",
	}, "jmdict.xml", kazeJMdict)
	kaze := jaWordID(t, sqlDB, "j:1500620")
	putLocalWord(t, sqlDB, "猫", "ねこ", 0)
	putLocalWord(t, sqlDB, "風", "かぜ", 1000)
	putLocalWord(t, sqlDB, "ねこ", "ねこ", 0)

	pk := jaLevelsPack(t, "local", `{"unit":"word","levels":[
		{"name":"N5","entries":[{"form":"風","reading":"かぜ"},{"form":"猫","reading":"ねこ"},"ねこ"]}]}`)
	res, err := levels.Import(ctx, sqlDB, pk)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if res.Members != 1 || !slices.Contains(res.Skipped, "猫") || !slices.Contains(res.Skipped, "ねこ") {
		t.Errorf("result = %+v, want 1 member, 猫 and ねこ skipped", res)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM level_members m JOIN entries e ON e.id = m.entry_id
		WHERE m.deleted_at IS NULL AND e.ext_key LIKE 'y:%'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d members are local headwords (err %v)", n, err)
	}
	if got, err := levels.ForEntry(ctx, sqlDB, kaze); err != nil || len(got) != 1 {
		t.Errorf("badges of 風 かぜ = %+v (err %v), want N5", got, err)
	}
}
