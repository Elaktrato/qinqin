package api_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/levels"
	"qinqin/internal/pack"
)

// compoundsCedict: 你好 and 银行 are in the hsk-mini level list; the rest
// are not. K好 is never a compound (a Latin letter).
const compoundsCedict = "你好 你好 [ni3 hao3] /hello/\n" +
	"好人 好人 [hao3 ren2] /good person/\n" +
	"很好 很好 [hen3 hao3] /very good/\n" +
	"好好學習 好好学习 [hao3 hao3 xue2 xi2] /to study hard/\n" +
	"你們 你们 [ni3 men5] /you (plural)/\n" +
	"銀行 银行 [yin2 hang2] /bank/\n" +
	"好 好 [hao3] /good/\n" +
	"你 你 [ni3] /you/\n" +
	"K好 K好 [K hao3] /a form with a Latin letter/\n"

type compoundsBody struct {
	Compounds []struct {
		Char  string `json:"char"`
		Words []struct {
			ID      int64  `json:"id"`
			Written string `json:"written"`
			Glosses []struct {
				Gloss string `json:"gloss"`
			} `json:"glosses"`
		} `json:"words"`
	} `json:"compounds"`
}

func compoundsOf(t *testing.T, tsURL, token string, id int64) (int, compoundsBody) {
	t.Helper()
	resp := doJSON(t, http.MethodGet, tsURL, fmt.Sprintf("/api/entries/%d/compounds", id), token, nil)
	var body compoundsBody
	if resp.StatusCode == http.StatusOK {
		decodeJSON(t, resp, &body)
	} else {
		resp.Body.Close()
	}
	return resp.StatusCode, body
}

func words(b compoundsBody) map[string][]string {
	out := map[string][]string{}
	for _, g := range b.Compounds {
		out[g.Char] = []string{}
		for _, w := range g.Words {
			out[g.Char] = append(out[g.Char], w.Written)
		}
	}
	return out
}

func TestEntryCompounds(t *testing.T) {
	lang.Register(lang.Zh{})
	ts, sqlDB := newServer(t)
	lookupImport(t, sqlDB, pack.Manifest{
		ID: "cedict-test", Name: "CC-CEDICT test", Version: "1", Type: "dictionary", Language: "zh",
		License: "CC BY-SA 4.0", Attribution: "MDBG", Format: "cedict",
	}, "dictionary.txt", compoundsCedict)
	pk, err := pack.LoadPack(levelsFixture)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := levels.Import(context.Background(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	hao := lexID(t, sqlDB, "zh", "character", "好")
	nihao := lexID(t, sqlDB, "zh", "word", "你好")

	// Signed out: 401; an unknown entry: 404.
	if code, _ := compoundsOf(t, ts.URL, "", hao); code != http.StatusUnauthorized {
		t.Fatalf("signed out = %d, want 401", code)
	}
	alice := registerUser(t, ts.URL, "alice", "")
	if code, _ := compoundsOf(t, ts.URL, alice, 999999); code != http.StatusNotFound {
		t.Fatalf("unknown entry = %d, want 404", code)
	}

	// A character: the level list's word first, then shorter, then by text.
	code, body := compoundsOf(t, ts.URL, alice, hao)
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if got := fmt.Sprint(words(body)); got != "map[好:[你好 好人 很好 好好学习]]" {
		t.Errorf("compounds of 好 = %s", got)
	}
	if g := body.Compounds[0].Words[0]; g.ID != nihao || len(g.Glosses) != 1 || g.Glosses[0].Gloss != "hello" {
		t.Errorf("first word = %+v", g)
	}

	// A word: one group per character, never the word itself.
	_, body = compoundsOf(t, ts.URL, alice, nihao)
	if got := fmt.Sprint(words(body)); got != "map[你:[你们] 好:[好人 很好 好好学习]]" {
		t.Errorf("compounds of 你好 = %s", got)
	}

	// Nothing of the caller is read: another user gets the same answer.
	bob := registerUser(t, ts.URL, "bob", alice)
	_, other := compoundsOf(t, ts.URL, bob, nihao)
	if fmt.Sprint(words(other)) != fmt.Sprint(words(body)) {
		t.Errorf("bob's answer %v differs from alice's %v", words(other), words(body))
	}

	// A word without a live sense (its dictionary uninstalled, or a local
	// file that dropped it on re-import) is no compound, as lookup hides it.
	haoren := lexID(t, sqlDB, "zh", "word", "好人")
	if _, err := sqlDB.Exec(`UPDATE senses SET deleted_at = '2026-11-29T00:00:00Z' WHERE entry_id = ?`, haoren); err != nil {
		t.Fatal(err)
	}
	if _, body = compoundsOf(t, ts.URL, alice, hao); fmt.Sprint(words(body)) != "map[好:[你好 很好 好好学习]]" {
		t.Errorf("compounds of 好 with 好人 retired = %s", fmt.Sprint(words(body)))
	}
}
