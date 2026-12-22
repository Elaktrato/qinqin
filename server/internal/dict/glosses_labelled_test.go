package dict_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/dict"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// #799: a dictionary whose manifest says rudeLabels (a Wiktionary meaning
// pack) tags its senses labelled, so the topic explicit words ("penis")
// mark none of its glosses; without it, nothing changes.
func TestGlossesRudeLabelsTagTheSenses(t *testing.T) {
	for _, labelled := range []bool{false, true} {
		sqlDB := dbtest.Open(t)
		importLexicon(t, sqlDB, lexiconJMdict)
		m := glossesManifest
		m.RudeLabels = labelled
		dir := t.TempDir()
		manifest, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		mustWriteFile(t, filepath.Join(dir, "manifest.json"), string(manifest))
		mustWriteFile(t, filepath.Join(dir, "glosses.json"), `{"entries":[{"word":"成る","reading":"なる","senses":[["penis"]]}]}`)
		pk, err := pack.LoadPack(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := dict.ImportLexicon(context.Background(), sqlDB, &pk); err != nil {
			t.Fatal(err)
		}
		want := [][2][]string{{{"reading:なる"}, {"penis"}}}
		mark := lexicon.MarkVulgar
		if labelled {
			want = [][2][]string{{{"reading:なる", lexicon.TagLabelled}, {"penis"}}}
			mark = ""
		}
		got := shortSenses(t, sqlDB, "1375610")
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("rudeLabels %v: senses %v, want %v", labelled, got, want)
		}
		if r := lexicon.GlossRudeMark(lexicon.Sense{Tags: got[0][0]}, "penis"); r != mark {
			t.Errorf("rudeLabels %v: mark %q, want %q", labelled, r, mark)
		}
	}
}
