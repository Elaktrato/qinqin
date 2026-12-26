package exampacks_test

import (
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/exampacks"
)

// FuzzParse: no input makes the exam.json reader panic, and every file it accepts keeps the format's rules (a
// paper with question types; every question with an English explanation and, by its type, the paper's number of
// choices (sentence-order 4) and an answer among them, no choices and an answer among its item's bank options, or no
// choices or answer and 1 to 4 accepted answers).
func FuzzParse(f *testing.F) {
	for _, level := range []string{"hsk1", "hsk2", "hsk3", "hsk4", "hsk5", "hsk6"} {
		if hsk, err := os.ReadFile("../../../plugins/data/zh-exam-" + level + "/exam.json"); err == nil {
			f.Add(hsk)
		}
	}
	f.Add(hsk5Seed(f))
	for _, s := range []string{
		smallExam,
		`{"version":1,"language":"ja","level":"n1","paper":{"minutes":1,"shortMinutes":1,"types":[]},"items":[]}`,
		`{"version":1}`,
		`[]`,
		``,
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		file, err := exampacks.Parse(raw)
		if err != nil {
			return
		}
		if len(file.Paper.Types) == 0 || len(file.Items) > exampacks.MaxItems {
			t.Fatalf("accepted a paper of %d types and %d items", len(file.Paper.Types), len(file.Items))
		}
		for _, it := range file.Items {
			qs := it.QuestionsOf()
			if len(qs) == 0 || len(qs) > exampacks.MaxQuestions {
				t.Fatalf("accepted item %s with %d questions", it.ID, len(qs))
			}
			typ, _ := exampacks.TypeOf(it.Type)
			want := file.Paper.ChoicesOf()
			if typ.Shape == exampacks.ShapeOrder {
				want = 4
			}
			for _, q := range qs {
				var ok bool
				switch {
				case typ.Shape == exampacks.ShapePinyin:
					ok = q.Choices == nil && q.Answer == nil && len(q.Accept) >= 1 && len(q.Accept) <= 4
				case typ.Shape.IsBank():
					ok = q.Choices == nil && q.Answer != nil && *q.Answer >= 0 && *q.Answer < len(it.Bank)
				default:
					ok = len(q.Choices) == want && q.Answer != nil && *q.Answer >= 0 && *q.Answer < want
				}
				if !ok || q.Explanation["en"] == "" {
					t.Fatalf("accepted question %+v", q)
				}
			}
			if typ.Shape == exampacks.ShapeBankOrder {
				inOrder := len(qs) == len(it.Bank)
				for i, q := range qs {
					inOrder = inOrder && *q.Answer == i
				}
				if len(qs) != len(it.Bank) || inOrder {
					t.Fatalf("accepted paragraph-order item %s: %d questions for %d parts, or in order", it.ID, len(qs), len(it.Bank))
				}
			}
		}
	})
}

// hsk5Seed is an HSK 5 exam holding the valid cloze and paragraph-order items of the contract fixtures, so the
// fuzzer starts from both types (no pack holds them yet).
func hsk5Seed(f *testing.F) []byte {
	raw, err := os.ReadFile("../../../docs/contracts/exam-packs/items.json")
	if err != nil {
		f.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Valid bool            `json:"valid"`
			Item  json.RawMessage `json:"item"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		f.Fatal(err)
	}
	seen := map[string]bool{}
	var list []json.RawMessage
	for _, c := range fixture.Cases {
		var it struct {
			ID   string `json:"id"`
			Type string `json:"type"`
		}
		if c.Valid && json.Unmarshal(c.Item, &it) == nil && (it.Type == "cloze" || it.Type == "paragraph-order") {
			if !seen[it.ID] {
				seen[it.ID] = true
				list = append(list, c.Item)
			}
		}
	}
	exam, err := json.Marshal(map[string]any{
		"version": 1, "language": "zh", "level": "hsk5",
		"paper": map[string]any{"scoring": "hsk", "minutes": 35, "shortMinutes": 15, "types": []map[string]any{
			{"type": "cloze", "items": 1, "short": 1, "instruction": map[string]string{"zh": "选词填空。"}},
			{"type": "paragraph-order", "items": 1, "short": 1, "instruction": map[string]string{"zh": "排列顺序。"}},
		}},
		"items": list,
	})
	if err != nil {
		f.Fatal(err)
	}
	if _, err := exampacks.Parse(exam); err != nil {
		f.Fatalf("the HSK 5 seed does not parse: %v", err)
	}
	return exam
}
