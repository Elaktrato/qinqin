package sentences

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// FuzzReadPack: readPack never panics on a sentences.json, and what it
// accepts keeps its promises: every group has a word and sentences, every
// sentence a text and a translation, the reading and the entry key (#720)
// trimmed.
func FuzzReadPack(f *testing.F) {
	f.Add([]byte(`{"entries":[{"word":"你好","sentences":[{"hanzi":"你好。","translation":"Hello."}]}]}`))
	f.Add([]byte(`{"entries":[{"word":"下","reading":"もと","sentences":[{"id":11,"hanzi":"先生の下で学ぶ。","translation":"I study under the teacher.","tid":12,"tby":"x"}]}]}`))
	f.Add([]byte(`{"entries":[{"word":"стать","reading":"стать","key":" стать|verb ","sentences":[{"id":21,"hanzi":"Он хочет стать врачом.","translation":"Er will Arzt werden.","by":"a","tid":22}]}]}`))
	f.Add([]byte(`{"entries":[],"credits":{}}`))
	f.Add([]byte(`{"entries":[{"word":"x","sentences":[{"hanzi":"y","translation":"z","by":"a"}]}]}`))
	f.Fuzz(func(t *testing.T, body []byte) {
		if len(body) > 1<<16 {
			return
		}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, sentencesFile), body, 0o644); err != nil {
			t.Fatal(err)
		}
		groups, err := readPack(dir)
		if err != nil {
			return
		}
		for _, g := range groups {
			if g.Word == "" || len(g.Sentences) == 0 {
				t.Fatalf("accepted a group without a word or sentences: %+v", g)
			}
			if g.Key != strings.TrimSpace(g.Key) || g.Reading != strings.TrimSpace(g.Reading) {
				t.Fatalf("key %q or reading %q not trimmed", g.Key, g.Reading)
			}
			for _, s := range g.Sentences {
				if strings.TrimSpace(s.Hanzi) == "" || strings.TrimSpace(s.Translation) == "" {
					t.Fatalf("accepted a sentence without text or translation: %+v", s)
				}
				if s.ID == 0 && (s.By != "" || s.TID != 0 || s.TBy != "") {
					t.Fatalf("accepted a credit without an id: %+v", s)
				}
			}
		}
	})
}
