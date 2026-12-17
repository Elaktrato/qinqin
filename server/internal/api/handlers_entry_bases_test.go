package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/levels"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/pack"
)

func postBases(t *testing.T, tsURL, token string, body any) *http.Response {
	t.Helper()
	return doJSON(t, http.MethodPost, tsURL, "/api/entries/bases", token, body)
}

func TestEntryBasesRequiresSession(t *testing.T) {
	ts, _ := newServer(t)
	if resp := postBases(t, ts.URL, "", map[string]any{"ids": []int64{1}}); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("without token: status = %d, want 401", resp.StatusCode)
	}
}

func TestEntryBasesOrderOmissionAndDuplicates(t *testing.T) {
	ts, sqlDB := newServer(t)
	seedEntries(t, sqlDB)
	alice := registerUser(t, ts.URL, "alice", "")
	fa := lexID(t, sqlDB, "zh", "character", "发")
	hao := lexID(t, sqlDB, "zh", "character", "好")

	resp := postBases(t, ts.URL, alice, map[string]any{"ids": []int64{hao, 999999, fa, hao}})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var got []model.EntryBase
	decodeJSON(t, resp, &got)
	if len(got) != 2 || got[0].ID != hao || got[1].ID != fa {
		t.Fatalf("bases = %+v, want [好, 发] in request order, unknown omitted, duplicate once", got)
	}
	if got[0].Written != "好" || got[0].Language != "zh" {
		t.Errorf("first base = %+v", got[0])
	}
	// The shape is the one of GET /api/schemes/{id}/entries: no detail sections.
	resp = postBases(t, ts.URL, alice, map[string]any{"ids": []int64{hao}})
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, forbidden := range []string{"senses", "forms", "sentences"} {
		if strings.Contains(string(raw), `"`+forbidden+`"`) {
			t.Errorf("response carries %q: %s", forbidden, raw)
		}
	}
}

func TestEntryBasesRejectsBadIDLists(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	big := make([]int64, 501)
	for i := range big {
		big[i] = int64(i + 1)
	}
	max := big[:500]
	for name, body := range map[string]any{
		"empty":    map[string]any{"ids": []int64{}},
		"missing":  map[string]any{},
		"501":      map[string]any{"ids": big},
		"zero":     map[string]any{"ids": []int64{0}},
		"negative": map[string]any{"ids": []int64{-3}},
	} {
		resp := postBases(t, ts.URL, alice, body)
		text, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest || errorCode(t, text) != "bad_request" || !strings.Contains(string(text), "1 to 500 entry ids") {
			t.Errorf("%s: status = %d body %q, want 400 with the ids message", name, resp.StatusCode, text)
		}
	}
	// Ids of the wrong JSON type are not the body the route reads: the one
	// malformed answer of every route (#411).
	for name, body := range map[string]any{
		"string id":    map[string]any{"ids": []any{"1"}},
		"fractional":   map[string]any{"ids": []any{1.5}},
		"not an array": map[string]any{"ids": 7},
	} {
		resp := postBases(t, ts.URL, alice, body)
		text, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest || errorCode(t, text) != "bad_request" || !strings.Contains(string(text), "Malformed request body.") {
			t.Errorf("%s: status = %d body %q, want 400 Malformed request body.", name, resp.StatusCode, text)
		}
	}
	// The cap itself is allowed (unknown ids are simply omitted).
	if resp := postBases(t, ts.URL, alice, map[string]any{"ids": max}); resp.StatusCode != http.StatusOK {
		t.Errorf("500 ids: status = %d, want 200", resp.StatusCode)
	}
}

func TestEntryBasesBodyCap(t *testing.T) {
	ts, _ := newServer(t)
	alice := registerUser(t, ts.URL, "alice", "")
	// 4000 seven-digit ids is about 32 KiB, over the 16 KiB cap: 413, not 400.
	ids := make([]int64, 4000)
	for i := range ids {
		ids[i] = 1000000 + int64(i)
	}
	if resp := postBases(t, ts.URL, alice, map[string]any{"ids": ids}); resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", resp.StatusCode)
	}
}

func TestEntryBasesAppliesOnlyTheCallersOverlay(t *testing.T) {
	ts, sqlDB := newServer(t)
	seedEntries(t, sqlDB)
	alice := registerUser(t, ts.URL, "alice", "")
	bob := registerUser(t, ts.URL, "bob", alice)
	fa := lexID(t, sqlDB, "zh", "character", "发")
	path := "/api/entries/" + strconv.FormatInt(fa, 10)
	if resp := doJSON(t, http.MethodPut, ts.URL, path, alice, map[string]any{
		"written":  "發",
		"readings": []map[string]string{{"type": "pinyin", "value": "fa4"}},
	}); resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT overlay: status = %d", resp.StatusCode)
	}
	read := func(token string) model.EntryBase {
		resp := postBases(t, ts.URL, token, map[string]any{"ids": []int64{fa}})
		var got []model.EntryBase
		decodeJSON(t, resp, &got)
		if len(got) != 1 {
			t.Fatalf("bases = %+v", got)
		}
		return got[0]
	}
	a, b := read(alice), read(bob)
	if a.Written != "發" || len(a.Readings) != 1 || a.Readings[0].Value != "fa4" {
		t.Errorf("alice sees %+v, want her patched 發 / fa4", a)
	}
	if b.Written != "发" {
		t.Errorf("bob sees %q, want the shared 发 (one user's overlay never shows to another)", b.Written)
	}
	// It agrees with GET /api/entries/{id} for the same caller.
	entry := getEntryBody(t, ts.URL, fa)
	if entry.Written != b.Written {
		t.Errorf("anonymous entry %q vs bob's base %q", entry.Written, b.Written)
	}
}

// #305: "with" adds the entry's glosses (sense order, distinct, at most 8)
// and its lowest level per scheme; unknown names are ignored, and without
// "with" the rows carry neither member.
func TestEntryBasesWithGlossesAndLevels(t *testing.T) {
	lang.Register(lang.Zh{})
	ts, sqlDB := newServer(t)
	ids := seedSchemeEntries(t, sqlDB)
	pk, err := pack.LoadPack(levelsFixture)
	if err != nil {
		t.Fatalf("load fixture pack: %v", err)
	}
	if _, err := levels.Import(context.Background(), sqlDB, pk); err != nil {
		t.Fatalf("import fixture scheme: %v", err)
	}
	alice := registerUser(t, ts.URL, "alice", "")

	type level struct {
		Scheme string `json:"scheme"`
		Level  string `json:"level"`
	}
	type row struct {
		ID      int64     `json:"id"`
		Written string    `json:"written"`
		Glosses *[]string `json:"glosses"`
		Levels  *[]level  `json:"levels"`
	}
	read := func(body map[string]any) []row {
		t.Helper()
		resp := postBases(t, ts.URL, alice, body)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d", resp.StatusCode)
		}
		var got []row
		decodeJSON(t, resp, &got)
		return got
	}

	plain := read(map[string]any{"ids": []int64{ids.nihao}})
	if len(plain) != 1 || plain[0].Glosses != nil || plain[0].Levels != nil {
		t.Fatalf("without with: %+v, want no glosses or levels", plain)
	}

	got := read(map[string]any{"ids": []int64{ids.nihao, ids.yinhang}, "with": []string{"glosses", "levels", "later"}})
	if len(got) != 2 {
		t.Fatalf("rows = %+v", got)
	}
	if got[0].Glosses == nil || len(*got[0].Glosses) != 1 || (*got[0].Glosses)[0] != "hello" {
		t.Errorf("你好 glosses = %v, want [hello]", got[0].Glosses)
	}
	if got[0].Levels == nil || len(*got[0].Levels) != 1 || (*got[0].Levels)[0] != (level{"HSK mini", "1"}) {
		t.Errorf("你好 levels = %+v, want HSK mini 1", got[0].Levels)
	}
	if got[1].Glosses == nil || len(*got[1].Glosses) != 1 || (*got[1].Glosses)[0] != "bank" {
		t.Errorf("银行 glosses = %v, want [bank]", got[1].Glosses)
	}
	if got[1].Levels == nil || len(*got[1].Levels) != 1 || (*got[1].Levels)[0] != (level{"HSK mini", "2"}) {
		t.Errorf("银行 levels = %+v, want HSK mini 2", got[1].Levels)
	}

	only := read(map[string]any{"ids": []int64{ids.hao}, "with": []string{"levels"}})
	if len(only) != 1 || only[0].Glosses != nil || only[0].Levels == nil {
		t.Errorf("with levels only: %+v, want levels (a list) and no glosses", only)
	}

	if resp := postBases(t, ts.URL, alice, map[string]any{"ids": []int64{ids.nihao}, "with": "glosses"}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("with as a string: status = %d, want 400", resp.StatusCode)
	}
}

// "with": ["glosses"] reads the senses in the caller's gloss preference:
// a Spanish dictionary installed before an English one does not fill an
// English reader's glosses, and the answer varies on the language.
func TestEntryBasesGlossesFollowTheGlossPreference(t *testing.T) {
	lang.Register(lang.Zh{})
	ts, sqlDB := newServer(t)
	ids := seedSchemeEntries(t, sqlDB)
	alice := registerUser(t, ts.URL, "alice", "")
	ctx := context.Background()
	st := lexicon.Store{DB: sqlDB}
	put := func(pack, gl string, glosses []string) {
		t.Helper()
		var d int64
		if err := sqlDB.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, gloss_language)
			VALUES (?, ?, '1', 'x', 'x', '2026-01-01T00:00:00Z', ?) RETURNING id`, pack, pack, gl).Scan(&d); err != nil {
			t.Fatal(err)
		}
		e, err := st.Get(ctx, ids.nihao)
		if err != nil {
			t.Fatal(err)
		}
		e.Senses = []lexicon.Sense{{Glosses: glosses}}
		if _, err := st.Put(ctx, e, d); err != nil {
			t.Fatal(err)
		}
	}
	spanish := []string{"hola", "buenas", "saludos", "qué tal", "buen día", "hola a todos", "holi", "bienvenido"}
	put("d-es", "es", spanish)
	put("d-en", "en", []string{"hi", "how do you do"})

	glosses := func(language string) []string {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"ids": []int64{ids.nihao}, "with": []string{"glosses"}})
		req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/entries/bases", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+alice)
		req.Header.Set("X-Qinqin-Interface-Language", language)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		vary := strings.Join(resp.Header.Values("Vary"), ", ")
		if !strings.Contains(vary, "X-Qinqin-Interface-Language") || !strings.Contains(vary, "Accept-Language") {
			t.Errorf("%s: Vary %q lacks the language headers", language, vary)
		}
		var rows []struct {
			Glosses []string `json:"glosses"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil || len(rows) != 1 {
			t.Fatalf("%s: rows %+v, %v", language, rows, err)
		}
		return rows[0].Glosses
	}
	// The English glosses (the seeded dictionary's "hello" and d-en's) come
	// first; Spanish only fills what is left of the eight.
	en := glosses("en")
	firstSpanish := slices.IndexFunc(en, func(g string) bool { return slices.Contains(spanish, g) })
	if len(en) < 3 || en[0] != "hello" || firstSpanish >= 0 && firstSpanish < slices.Index(en, "how do you do") ||
		!slices.Contains(en, "hi") || !slices.Contains(en, "how do you do") {
		t.Errorf("en glosses = %v, want the English glosses first", en)
	}
	if es := glosses("es"); strings.Join(es, ",") != strings.Join(spanish, ",") {
		t.Errorf("es glosses = %v, want %v", es, spanish)
	}
}
