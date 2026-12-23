package api_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/ai"
	"qinqin/internal/exampacks"
	"qinqin/internal/pack"
)

const apiExam = `{"version":1,"language":"ja","level":"n1","paper":{"minutes":110,"shortMinutes":30,"types":[` +
	`{"type":"context","items":1,"short":1,"instruction":{"ja":"選んでください。","en":"Choose."}},` +
	`{"type":"short-text","items":1,"short":0,"instruction":{"ja":"読んでください。"}}]},"items":[` +
	`{"id":"n1-context-0001","section":"vocab","type":"context","stem":"よく（　　）。","choices":["食べる","主題","議題","宿題"],"answer":0,"explanation":{"en":"Eat."},"tests":{"word":{"form":"食べる","reading":"たべる"}}},` +
	`{"id":"n1-short-text-0001","section":"reading","type":"short-text","passage":{"texts":[{"text":"本文。"}]},"questions":[` +
	`{"id":"n1-short-text-0001-1","stem":"どれか。","choices":["あ","い","う","え"],"answer":2,"explanation":{"en":"Why."}},` +
	`{"id":"n1-short-text-0001-2","stem":"なぜか。","choices":["あ","い","う","え"],"answer":1,"explanation":{"en":"Why."}}]}]}`

func apiExamPack(t *testing.T) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"manifest.json": `{"id":"ja-exam-n1","name":"Japanese practice exam N1","version":"2","type":"exam","language":"ja",` +
			`"license":"CC BY 4.0","attribution":"qinqin contributors","format":"exam-json"}`,
		"exam.json": apiExam,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// #659: GET /api/exam-packs lists the installed exam packs with their paper (public, for the credits), GET
// /api/exam-packs/{id} serves every item with its answers to a signed-in learner, and POST /api/exam-packs/words
// resolves the words a report offers to add against the installed dictionary.
func TestExamPackRoutes(t *testing.T) {
	ts, sqlDB := newServer(t)
	if _, err := exampacks.Import(t.Context(), sqlDB, apiExamPack(t)); err != nil {
		t.Fatal(err)
	}
	lookupImport(t, sqlDB, pack.Manifest{ID: "jmdict-ex", Name: "JMdict test", Version: "1", Type: "dictionary", Language: "ja",
		License: "CC BY-SA 4.0", Attribution: "EDRDG", Format: "jmdict"}, "jmdict.xml", examplesJMdict)

	resp := doJSON(t, http.MethodGet, ts.URL, "/api/exam-packs?language=ja", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/exam-packs = %d, want 200 (public)", resp.StatusCode)
	}
	var list struct {
		Packs []struct {
			PackID, Version, Level, License, Hash string
			Minutes, ShortMinutes                 int
			Types                                 []struct {
				Type, Section           string
				Items, Short, Available int
				Instruction             map[string]string
			}
		}
	}
	decodeJSON(t, resp, &list)
	if len(list.Packs) != 1 {
		t.Fatalf("list = %+v", list)
	}
	p := list.Packs[0]
	if p.PackID != "ja-exam-n1" || p.Version != "2" || p.Level != "n1" || p.License != "CC BY 4.0" || p.Hash == "" ||
		p.Minutes != 110 || p.ShortMinutes != 30 || len(p.Types) != 2 {
		t.Fatalf("pack = %+v", p)
	}
	if ty := p.Types[0]; ty.Type != "context" || ty.Section != "vocab" || ty.Items != 1 || ty.Short != 1 || ty.Available != 1 ||
		ty.Instruction["en"] != "Choose." {
		t.Fatalf("first type = %+v", ty)
	}
	if ty := p.Types[1]; ty.Type != "short-text" || ty.Section != "reading" || ty.Short != 0 || ty.Available != 1 {
		t.Fatalf("second type = %+v", ty)
	}
	var none struct{ Packs []any }
	decodeJSON(t, doJSON(t, http.MethodGet, ts.URL, "/api/exam-packs?language=zh", "", nil), &none)
	if len(none.Packs) != 0 {
		t.Fatalf("zh packs = %+v", none)
	}

	if resp := doJSON(t, http.MethodGet, ts.URL, "/api/exam-packs/ja-exam-n1", "", nil); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /api/exam-packs/{id} signed out = %d, want 401", resp.StatusCode)
	}
	tok := readerToken(t, ts.URL)
	if resp := doJSON(t, http.MethodGet, ts.URL, "/api/exam-packs/nope", tok, nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown pack = %d, want 404", resp.StatusCode)
	}
	resp = doJSON(t, http.MethodGet, ts.URL, "/api/exam-packs/ja-exam-n1", tok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/exam-packs/ja-exam-n1 = %d", resp.StatusCode)
	}
	var full struct {
		PackID string
		Types  []any
		Items  []struct {
			ID, Section, Type string
			Answer            *int
			Passage           *struct{ Texts []struct{ Text string } }
			Questions         []struct {
				ID     string
				Answer int
			}
		}
	}
	decodeJSON(t, resp, &full)
	if full.PackID != "ja-exam-n1" || len(full.Types) != 2 || len(full.Items) != 2 {
		t.Fatalf("full = %+v", full)
	}
	if it := full.Items[0]; it.ID != "n1-context-0001" || it.Answer == nil || *it.Answer != 0 {
		t.Fatalf("single item = %+v", it)
	}
	if it := full.Items[1]; it.Passage == nil || it.Passage.Texts[0].Text != "本文。" || len(it.Questions) != 2 || it.Questions[0].Answer != 2 {
		t.Fatalf("text item = %+v", it)
	}

	words := map[string]any{"language": "ja", "words": []map[string]string{{"form": "食べる", "reading": "たべる"}, {"form": "無い語"}}}
	if resp := doJSON(t, http.MethodPost, ts.URL, "/api/exam-packs/words", "", words); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("words signed out = %d, want 401", resp.StatusCode)
	}
	resp = doJSON(t, http.MethodPost, ts.URL, "/api/exam-packs/words", tok, words)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/exam-packs/words = %d", resp.StatusCode)
	}
	var got struct {
		Entries []*struct {
			ID      int64
			Written string
			Gloss   string
		}
	}
	decodeJSON(t, resp, &got)
	if len(got.Entries) != 2 || got.Entries[0] == nil || got.Entries[0].Written != "食べる" || got.Entries[0].Gloss != "to eat" ||
		got.Entries[0].ID == 0 || got.Entries[1] != nil {
		t.Fatalf("words = %+v, want 食べる (to eat) and null", got.Entries)
	}
	many := make([]map[string]string, 201)
	for i := range many {
		many[i] = map[string]string{"form": "語"}
	}
	for name, body := range map[string]any{
		"no language":    map[string]any{"words": []map[string]string{{"form": "語"}}},
		"empty form":     map[string]any{"language": "ja", "words": []map[string]string{{"form": ""}}},
		"too many words": map[string]any{"language": "ja", "words": many},
	} {
		if st := doJSON(t, http.MethodPost, ts.URL, "/api/exam-packs/words", tok, body).StatusCode; st != http.StatusBadRequest {
			t.Errorf("%s = %d, want 400", name, st)
		}
	}
}

// The tutor's note: the exam's facts written up with the learner's own key; nothing stored but the usage row.
func TestExamTutorNote(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, true)
	body := map[string]any{"language": "ja", "level": "n1", "explanationLanguage": "de",
		"facts": []string{"Scores: reading 3 of 5 right; 5 questions in all.", "  ", "Missed (short-text): どれか — no answer, right \"う\"."}}
	r := doJSON(t, http.MethodPost, e.url, "/api/exams/tutor", e.token, body)
	if r.StatusCode != 200 {
		t.Fatalf("tutor: %d %s", r.StatusCode, aiBodyOf(t, r))
	}
	var got struct{ Provider, Model, Text string }
	decodeJSON(t, r, &got)
	if got.Provider == "" || got.Text != "A fake exam note (2 facts)." {
		t.Fatalf("tutor = %+v", got)
	}

	status := func(body map[string]any) int {
		return doJSON(t, http.MethodPost, e.url, "/api/exams/tutor", e.token, body).StatusCode
	}
	for name, b := range map[string]map[string]any{
		"no language":                   {"language": "", "facts": []string{"a"}},
		"long level":                    {"language": "ja", "level": strings.Repeat("n", 21), "facts": []string{"a"}},
		"unlisted explanation language": {"language": "ja", "facts": []string{"a"}, "explanationLanguage": "xx"},
	} {
		if st := status(b); st != 400 {
			t.Errorf("%s = %d", name, st)
		}
	}
	if st := status(map[string]any{"language": "ja", "facts": []string{" "}}); st != 422 {
		t.Errorf("no facts = %d", st)
	}
	many := make([]string, ai.MaxExamTutorFacts+1)
	for i := range many {
		many[i] = "a fact"
	}
	if st := status(map[string]any{"language": "ja", "facts": many}); st != 413 {
		t.Errorf("too many facts = %d", st)
	}
	if st := status(map[string]any{"language": "ja", "facts": []string{strings.Repeat("語", ai.MaxExamTutorFactRunes+1)}}); st != 413 {
		t.Errorf("a long fact = %d", st)
	}
	if st := status(map[string]any{"language": "ja", "facts": []string{"[[fake:empty]]"}}); st != 422 {
		t.Errorf("an empty note = %d", st)
	}
	if r := doJSON(t, http.MethodPost, e.url, "/api/exams/tutor", "", body); r.StatusCode != 401 {
		t.Errorf("anonymous = %d", r.StatusCode)
	}
}

// Nothing happens without a key.
func TestExamTutorNeedsAKey(t *testing.T) {
	e := newJournalEnv(t, ai.Fake{}, false)
	r := doJSON(t, http.MethodPost, e.url, "/api/exams/tutor", e.token, map[string]any{"language": "ja", "facts": []string{"a"}})
	if r.StatusCode == 200 {
		t.Fatalf("without a key: %d", r.StatusCode)
	}
}
