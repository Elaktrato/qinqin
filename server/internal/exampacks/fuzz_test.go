package exampacks_test

import (
	"testing"

	"qinqin/internal/exampacks"
)

// FuzzParse: no input makes the exam.json reader panic, and every file it accepts keeps the format's rules (a
// paper with question types, every question with four choices, an answer 0–3 and an English explanation).
func FuzzParse(f *testing.F) {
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
			for _, q := range qs {
				if len(q.Choices) != 4 || q.Answer == nil || *q.Answer < 0 || *q.Answer > 3 || q.Explanation["en"] == "" {
					t.Fatalf("accepted question %+v", q)
				}
			}
		}
	})
}
