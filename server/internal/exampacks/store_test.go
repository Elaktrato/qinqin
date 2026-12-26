package exampacks_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/exampacks"
	"qinqin/internal/pack"
)

const smallExam = `{"version":1,"language":"ja","level":"n1","paper":{"minutes":110,"shortMinutes":30,"types":[` +
	`{"type":"context","items":1,"short":1,"instruction":{"ja":"選んでください。"}},` +
	`{"type":"short-text","items":1,"short":0,"instruction":{"ja":"読んでください。"}}]},"items":[` +
	`{"id":"n1-context-0001","section":"vocab","type":"context","stem":"まだ（　　）が残る。","choices":["課題","主題","議題","宿題"],"answer":0,"explanation":{"en":"A task."},"tests":{"word":{"form":"課題","reading":"かだい"}}},` +
	`{"id":"n1-short-text-0001","section":"reading","type":"short-text","passage":{"texts":[{"text":"本文。"}]},"questions":[` +
	`{"id":"n1-short-text-0001-1","stem":"どれか。","choices":["あ","い","う","え"],"answer":2,"explanation":{"en":"Why."}},` +
	`{"id":"n1-short-text-0001-2","stem":"なぜか。","choices":["あ","い","う","え"],"answer":1,"explanation":{"en":"Why."}}]}]}`

// firstItem is the context item of smallExam.
const firstItem = `{"id":"n1-context-0001","section":"vocab","type":"context","stem":"まだ（　　）が残る。","choices":["課題","主題","議題","宿題"],"answer":0,"explanation":{"en":"A task."},"tests":{"word":{"form":"課題","reading":"かだい"}}}`

func examPack(t *testing.T, id, language, exam string) pack.Pack {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"manifest.json": `{"id":"` + id + `","name":"Japanese exam","version":"1","type":"exam","language":"` + language + `",` +
			`"license":"CC BY 4.0","attribution":"qinqin contributors","format":"exam-json"}`,
		"exam.json": exam,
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

// An exam pack imports, lists with its level and paper, is found by id, uninstalls, and a second uninstall is not
// found.
func TestImportListGetUninstall(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	r, err := exampacks.Import(ctx, sqlDB, examPack(t, "ja-exam-n1", "ja", smallExam))
	if err != nil || r.Items != 2 || r.Questions != 3 {
		t.Fatalf("Import = %+v, %v", r, err)
	}
	if again, err := exampacks.Import(ctx, sqlDB, examPack(t, "ja-exam-n1", "ja", smallExam)); err != nil || again != r {
		t.Fatalf("re-import = %+v, %v", again, err)
	}
	list, err := exampacks.List(ctx, sqlDB, "ja")
	if err != nil || len(list) != 1 || list[0].ID != "ja-exam-n1" || list[0].Level != "n1" || list[0].File == nil ||
		list[0].File.Paper.Minutes != 110 || len(list[0].File.Items) != 2 {
		t.Fatalf("List = %+v, %v", list, err)
	}
	if other, _ := exampacks.List(ctx, sqlDB, "zh"); len(other) != 0 {
		t.Fatalf("List(zh) = %+v", other)
	}
	p, err := exampacks.Get(ctx, sqlDB, "ja-exam-n1")
	if err != nil || p.Hash != exampacks.Hash([]byte(smallExam)) || p.File.Items[1].Questions[1].ID != "n1-short-text-0001-2" {
		t.Fatalf("Get = %+v, %v", p, err)
	}
	if err := exampacks.Uninstall(ctx, sqlDB, "ja-exam-n1"); err != nil {
		t.Fatal(err)
	}
	if err := exampacks.Uninstall(ctx, sqlDB, "ja-exam-n1"); !errors.Is(err, pack.ErrNotFound) || !errors.Is(err, exampacks.ErrNotFound) {
		t.Fatalf("second uninstall: %v", err)
	}
	if _, err := exampacks.Get(ctx, sqlDB, "ja-exam-n1"); !errors.Is(err, exampacks.ErrNotFound) {
		t.Fatalf("Get after uninstall: %v", err)
	}
	if _, err := exampacks.Import(ctx, sqlDB, examPack(t, "ja-exam-n1", "ja", smallExam)); err != nil {
		t.Fatal(err)
	}
	if _, err := exampacks.Get(ctx, sqlDB, "ja-exam-n1"); err != nil {
		t.Fatalf("Get after re-import: %v", err)
	}
}

// A pack whose exam.json is of another language than its manifest, breaks a rule or holds more is refused.
func TestImportRefusesABadPack(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	for name, p := range map[string]pack.Pack{
		"another language": examPack(t, "x", "zh", smallExam),
		"version 2":        examPack(t, "y", "ja", strings.Replace(smallExam, `"version":1`, `"version":2`, 1)),
		"answer 5":         examPack(t, "z", "ja", strings.Replace(smallExam, `"answer":0`, `"answer":5`, 1)),
		"data after":       examPack(t, "w", "ja", smallExam+"{}"),
		"unknown member":   examPack(t, "v", "ja", strings.Replace(smallExam, `"level":"n1"`, `"level":"n1","x":1`, 1)),
	} {
		if _, err := exampacks.Import(ctx, sqlDB, p); !errors.Is(err, pack.ErrInvalidPack) {
			t.Errorf("%s: %v, want ErrInvalidPack", name, err)
		}
	}
}

// The paper's rules: minutes, short exam no longer and no larger, an instruction in the pack's language.
func TestPaperRules(t *testing.T) {
	for name, exam := range map[string]string{
		"short longer":      strings.Replace(smallExam, `"shortMinutes":30`, `"shortMinutes":120`, 1),
		"no minutes":        strings.Replace(smallExam, `"minutes":110`, `"minutes":0`, 1),
		"short over items":  strings.Replace(smallExam, `"items":1,"short":1`, `"items":1,"short":2`, 1),
		"no ja instruction": strings.Replace(smallExam, `{"ja":"選んでください。"}`, `{"en":"Choose."}`, 1),
		"level with a dash": strings.Replace(smallExam, `"level":"n1"`, `"level":"n-1"`, 1),
		"duplicate id":      strings.Replace(smallExam, `"items":[{`, `"items":[`+firstItem+`,{`, 1),
		"type twice": strings.Replace(smallExam, `{"type":"context","items":1,"short":1,"instruction":{"ja":"選んでください。"}},`,
			`{"type":"context","items":1,"short":1,"instruction":{"ja":"選んでください。"}},`+
				`{"type":"context","items":1,"short":1,"instruction":{"ja":"選んでください。"}},`, 1),
		"unknown scoring":     strings.Replace(smallExam, `"minutes":110`, `"scoring":"toefl","minutes":110`, 1),
		"five choices":        strings.Replace(smallExam, `"minutes":110`, `"choices":5,"minutes":110`, 1),
		"empty scoring":       strings.Replace(smallExam, `"minutes":110`, `"scoring":"","minutes":110`, 1),
		"zero choices":        strings.Replace(smallExam, `"minutes":110`, `"choices":0,"minutes":110`, 1),
		"null scoring":        strings.Replace(smallExam, `"minutes":110`, `"scoring":null,"minutes":110`, 1),
		"null choices":        strings.Replace(smallExam, `"minutes":110`, `"choices":null,"minutes":110`, 1),
		"unknown in paper":    strings.Replace(smallExam, `"minutes":110`, `"colour":"red","minutes":110`, 1),
		"choices in capitals": strings.Replace(smallExam, `"minutes":110`, `"Choices":null,"minutes":110`, 1),
		"null short":          strings.Replace(smallExam, `"short":0`, `"short":null`, 1),
		"stem in capitals":    strings.Replace(smallExam, `"stem":"まだ`, `"STEM":"まだ`, 1),
		"hsk with vocab":      strings.Replace(smallExam, `"minutes":110`, `"scoring":"hsk","minutes":110`, 1),
		"topik with vocab":    strings.Replace(smallExam, `"minutes":110`, `"scoring":"topik","minutes":110`, 1),
		"topik in capitals":   strings.Replace(smallTopik, `"scoring":"topik"`, `"scoring":"TOPIK"`, 1),
		"reading before vocab": strings.Replace(smallExam,
			`{"type":"context","items":1,"short":1,"instruction":{"ja":"選んでください。"}},{"type":"short-text","items":1,"short":0,"instruction":{"ja":"読んでください。"}}`,
			`{"type":"short-text","items":1,"short":0,"instruction":{"ja":"読んでください。"}},{"type":"context","items":1,"short":1,"instruction":{"ja":"選んでください。"}}`, 1),
	} {
		if _, err := exampacks.Parse([]byte(exam)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := exampacks.Parse([]byte(smallExam)); err != nil {
		t.Fatal(err)
	}
	f, err := exampacks.Parse([]byte(smallTopik))
	if err != nil {
		t.Fatal(err)
	}
	if f.Paper.ScoringOf() != exampacks.ScoringTOPIK {
		t.Errorf("scoring %q, want topik", f.Paper.ScoringOf())
	}
}

// smallTopik is a TOPIK-scored paper: reading types only (a blank question and a topic text).
const smallTopik = `{"version":1,"language":"ko","level":"topik1","paper":{"scoring":"topik","minutes":60,"shortMinutes":20,"types":[` +
	`{"type":"topic","items":1,"short":1,"instruction":{"ko":"무엇에 대한 이야기입니까?"}},` +
	`{"type":"blank","items":1,"short":1,"instruction":{"ko":"알맞은 것을 고르십시오."}}]},"items":[` +
	`{"id":"topik1-topic-0001","section":"reading","type":"topic","passage":{"texts":[{"text":"사과가 있습니다. 배도 있습니다."}]},"questions":[` +
	`{"id":"topik1-topic-0001-1","stem":"무엇에 대한 이야기입니까?","choices":["과일","날씨","가족","운동"],"answer":0,"explanation":{"en":"Fruit."}}]},` +
	`{"id":"topik1-blank-0001","section":"reading","type":"blank","stem":"덥습니다. 그래서 （　　）을 켭니다.","choices":["에어컨","우산","모자","시계"],"answer":0,"explanation":{"en":"Air conditioner."}}]}`

// A pack's exam is parsed once per content hash: List and Get share it, and a re-import with other questions is
// read anew, never served stale.
func TestListParsesEachExamOnce(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := exampacks.Import(ctx, sqlDB, examPack(t, "ja-exam-n1", "ja", smallExam)); err != nil {
		t.Fatal(err)
	}
	first, err := exampacks.List(ctx, sqlDB, "")
	if err != nil || len(first) != 1 || first[0].File == nil {
		t.Fatalf("List = %+v, %v", first, err)
	}
	again, err := exampacks.List(ctx, sqlDB, "ja")
	if err != nil || len(again) != 1 || again[0].File != first[0].File {
		t.Fatalf("second List = %+v, %v: want the same parsed exam", again, err)
	}
	if p, err := exampacks.Get(ctx, sqlDB, "ja-exam-n1"); err != nil || p.File != first[0].File {
		t.Fatalf("Get = %+v, %v: want the same parsed exam", p, err)
	}
	changed := strings.Replace(smallExam, `"minutes":110`, `"minutes":105`, 1)
	if _, err := exampacks.Import(ctx, sqlDB, examPack(t, "ja-exam-n1", "ja", changed)); err != nil {
		t.Fatal(err)
	}
	after, err := exampacks.List(ctx, sqlDB, "ja")
	if err != nil || len(after) != 1 || after[0].File == nil || after[0].File.Paper.Minutes != 105 {
		t.Fatalf("List after a re-import = %+v, %v: want the new exam", after, err)
	}
	if p, err := exampacks.Get(ctx, sqlDB, "ja-exam-n1"); err != nil || p.File != after[0].File {
		t.Fatalf("Get after a re-import = %+v, %v", p, err)
	}
}
