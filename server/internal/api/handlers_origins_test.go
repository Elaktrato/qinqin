package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
)

// goldenOrigins is the converter's golden origins pack (#202).
const goldenOrigins = "../../tools/wiktionary/testdata/golden/han-origins-wiktionary"

// originIDs are the entries of the origins fixture.
type originIDs struct {
	ma, maSimp, woman, horse, nichi, jaNichi, kuni, word, men int64
}

// seedOrigins writes zh and ja entries through the lexicon store: 媽 and its
// simplified partner 妈 (linked as variants), its components 女 and 馬, 日
// in both languages, a ja kanji 国 without a record or variant, the word
// 好人 and the one-character word entry 门 (CC-CEDICT style).
func seedOrigins(t *testing.T, sqlDB *sql.DB) originIDs {
	t.Helper()
	ctx := context.Background()
	st := lexicon.Store{DB: sqlDB}
	var dict int64
	if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
		VALUES ('d', 'd', '1', 'x', 'x', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dict); err != nil {
		t.Fatal(err)
	}
	put := func(language, kind, written string) int64 {
		t.Helper()
		id, err := st.Put(ctx, &lexicon.Entry{Language: language, Kind: kind, Key: language + ":" + written,
			Forms: []lexicon.Form{{Text: written}}, Senses: []lexicon.Sense{{Glosses: []string{written}}}}, dict)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	var ids originIDs
	ids.maSimp = put("zh", "character", "妈")
	ids.ma = put("zh", "character", "媽")
	ids.woman = put("zh", "character", "女")
	ids.horse = put("zh", "character", "馬")
	ids.nichi = put("zh", "character", "日")
	ids.jaNichi = put("ja", "character", "日")
	ids.kuni = put("ja", "character", "国")
	ids.word = put("zh", "word", "好人")
	ids.men = put("zh", "word", "门")
	if err := st.Link(ctx, ids.maSimp, ids.ma, lexicon.LinkVariant); err != nil {
		t.Fatal(err)
	}
	return ids
}

func installGoldenOrigins(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	p, err := pack.LoadPack(goldenOrigins)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := packs.Import(context.Background(), sqlDB, p); err != nil {
		t.Fatal(err)
	}
}

// originAnswer is GET /api/entries/{id}/origin.
type originAnswer struct {
	Origin *struct {
		Char       string `json:"char"`
		Kind       string `json:"kind"`
		Text       string `json:"text"`
		Components []struct {
			Char    string `json:"char"`
			Role    string `json:"role"`
			Gloss   string `json:"gloss"`
			EntryID *int64 `json:"entryId"`
		} `json:"components"`
		Source struct {
			PackID   string `json:"packId"`
			Name     string `json:"name"`
			Language string `json:"language"`
			License  string `json:"license"`
			Section  string `json:"section"`
		} `json:"source"`
	} `json:"origin"`
}

func getOrigin(t *testing.T, base string, id int64, token string) (int, originAnswer, string) {
	t.Helper()
	code, raw := getStarter(t, base, fmt.Sprintf("/api/entries/%d/origin", id), token)
	var a originAnswer
	if code == http.StatusOK {
		if err := json.Unmarshal(raw, &a); err != nil {
			t.Fatalf("decode %s: %v", raw, err)
		}
	}
	return code, a, string(raw)
}

// The route is for signed-in users; two users get the same answer (it holds
// no user data); an unknown entry is 404.
func TestOriginRouteAccess(t *testing.T) {
	ts, sqlDB := newServer(t)
	ids := seedOrigins(t, sqlDB)
	installGoldenOrigins(t, sqlDB)
	if code, _, _ := getOrigin(t, ts.URL, ids.ma, ""); code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d, want 401", code)
	}
	alice := registerUser(t, ts.URL, "alice", "")
	bob := registerUser(t, ts.URL, "bob", alice)
	codeA, _, rawA := getOrigin(t, ts.URL, ids.ma, alice)
	codeB, _, rawB := getOrigin(t, ts.URL, ids.ma, bob)
	if codeA != http.StatusOK || codeB != http.StatusOK || rawA != rawB {
		t.Fatalf("alice %d %s, bob %d %s", codeA, rawA, codeB, rawB)
	}
	if code, _, _ := getOrigin(t, ts.URL, 999999, alice); code != http.StatusNotFound {
		t.Fatalf("unknown entry = %d, want 404", code)
	}
}

func TestOriginAnswers(t *testing.T) {
	ts, sqlDB := newServer(t)
	ids := seedOrigins(t, sqlDB)
	alice := registerUser(t, ts.URL, "alice", "")

	// No pack installed: every entry answers {"origin":null}.
	if code, a, raw := getOrigin(t, ts.URL, ids.ma, alice); code != http.StatusOK || a.Origin != nil || strings.TrimSpace(raw) != `{"origin":null}` {
		t.Fatalf("no pack: %d %q", code, raw)
	}
	installGoldenOrigins(t, sqlDB)

	// The record, its components linked to the entries of the entry's language, the source.
	_, a, raw := getOrigin(t, ts.URL, ids.ma, alice)
	o := a.Origin
	if o == nil || o.Char != "媽" || o.Kind != "phono-semantic-compound" || len(o.Components) != 2 {
		t.Fatalf("媽 = %s", raw)
	}
	if c := o.Components[0]; c.Char != "女" || c.Role != "semantic" || c.Gloss != "woman" || c.EntryID == nil || *c.EntryID != ids.woman {
		t.Errorf("女 = %+v", c)
	}
	if c := o.Components[1]; c.Char != "馬" || c.Role != "phonetic" || c.EntryID == nil || *c.EntryID != ids.horse {
		t.Errorf("馬 = %+v", c)
	}
	if s := o.Source; s.PackID != "han-origins-wiktionary" || s.Language != "zh" || s.License != "CC BY-SA 4.0" ||
		s.Section != "Chinese" || s.Name != "Wiktionary character origins" {
		t.Errorf("source = %+v", s)
	}

	// The simplified 妈 has no record: its variant 媽's is served, naming 媽.
	if _, a, raw := getOrigin(t, ts.URL, ids.maSimp, alice); a.Origin == nil || a.Origin.Char != "媽" {
		t.Errorf("妈 = %s", raw)
	}
	// A component without an entry has no entryId (河's 氵 and 可 are not in the fixture).
	// A one-character word entry gets the record; 门's component 門 has no entry.
	if _, a, raw := getOrigin(t, ts.URL, ids.men, alice); a.Origin == nil || a.Origin.Kind != "simplified" ||
		len(a.Origin.Components) != 1 || a.Origin.Components[0].EntryID != nil {
		t.Errorf("门 = %s", raw)
	}
	// A Japanese kanji is served the Chinese entry's record.
	if _, a, raw := getOrigin(t, ts.URL, ids.jaNichi, alice); a.Origin == nil || a.Origin.Kind != "pictogram" ||
		a.Origin.Source.Language != "zh" || a.Origin.Source.Section != "Chinese" {
		t.Errorf("ja 日 = %s", raw)
	}
	// No record and no variant, and a word of two characters: no origin.
	for name, id := range map[string]int64{"国": ids.kuni, "好人": ids.word} {
		if code, a, raw := getOrigin(t, ts.URL, id, alice); code != http.StatusOK || a.Origin != nil {
			t.Errorf("%s = %d %s", name, code, raw)
		}
	}
}

// GET /api/origin-packs lists the installed packs with their notice, for
// anyone (the Sources page); an uninstalled pack is gone from it.
func TestOriginPacksList(t *testing.T) {
	ts, sqlDB := newServer(t)
	if code, raw := getStarter(t, ts.URL, "/api/origin-packs", ""); code != http.StatusOK || strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("empty = %d %s", code, raw)
	}
	installGoldenOrigins(t, sqlDB)
	code, raw := getStarter(t, ts.URL, "/api/origin-packs", "")
	var list []struct {
		PackID, Name, Version, Language, License, Attribution, Notice string
	}
	if code != http.StatusOK || json.Unmarshal(raw, &list) != nil || len(list) != 1 {
		t.Fatalf("list = %d %s", code, raw)
	}
	if p := list[0]; p.PackID != "han-origins-wiktionary" || p.Language != "zh" || p.Version != "2026-11-29" ||
		p.License != "CC BY-SA 4.0" || p.Attribution == "" || p.Notice == "" {
		t.Fatalf("pack = %+v", p)
	}
	if err := packs.Uninstall(context.Background(), sqlDB, pack.TypeOrigins, "han-origins-wiktionary"); err != nil {
		t.Fatal(err)
	}
	if _, raw := getStarter(t, ts.URL, "/api/origin-packs", ""); strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("after uninstall = %s", raw)
	}
}
