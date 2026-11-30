package api_test

import (
	"fmt"
	"net/http"
	"testing"

	"qinqin/internal/lang"
	"qinqin/internal/pack"
)

// homophonesCedict: 公式, 攻势, 工事 and 公事 are all gōng shì; 共识 is
// gòng shí (other tones) and 宫 is another syllable.
const homophonesCedict = "公式 公式 [gong1 shi4] /formula/\n" +
	"攻勢 攻势 [gong1 shi4] /offensive/\n" +
	"工事 工事 [gong1 shi4] /defensive structure/\n" +
	"公事 公事 [gong1 shi4] /public affairs/\n" +
	"共識 共识 [gong4 shi2] /consensus/\n" +
	"宮殿 宫殿 [gong1 dian4] /palace/\n"

type homophonesBody struct {
	Homophones []struct {
		ID      int64  `json:"id"`
		Written string `json:"written"`
		Glosses []struct {
			Gloss string `json:"gloss"`
		} `json:"glosses"`
	} `json:"homophones"`
}

func homophonesOf(t *testing.T, tsURL, token string, id int64) (int, []string) {
	t.Helper()
	resp := doJSON(t, http.MethodGet, tsURL, fmt.Sprintf("/api/entries/%d/homophones", id), token, nil)
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return resp.StatusCode, nil
	}
	var body homophonesBody
	decodeJSON(t, resp, &body)
	out := []string{}
	for _, w := range body.Homophones {
		if len(w.Glosses) == 0 {
			t.Errorf("homophone %s has no gloss", w.Written)
		}
		out = append(out, w.Written)
	}
	return resp.StatusCode, out
}

// GET /api/entries/{id}/homophones (#135): the words that sound the same
// (tones included), never the entry itself; signed-in only; the same for
// every caller.
func TestEntryHomophones(t *testing.T) {
	lang.Register(lang.Zh{})
	ts, sqlDB := newServer(t)
	lookupImport(t, sqlDB, pack.Manifest{
		ID: "cedict-homophones", Name: "CC-CEDICT test", Version: "1", Type: "dictionary", Language: "zh",
		License: "CC BY-SA 4.0", Attribution: "MDBG", Format: "cedict",
	}, "dictionary.txt", homophonesCedict)
	gongshi := lexID(t, sqlDB, "zh", "word", "公式")

	if code, _ := homophonesOf(t, ts.URL, "", gongshi); code != http.StatusUnauthorized {
		t.Fatalf("signed out = %d, want 401", code)
	}
	alice := registerUser(t, ts.URL, "alice", "")
	if code, _ := homophonesOf(t, ts.URL, alice, 999999); code != http.StatusNotFound {
		t.Fatalf("unknown entry = %d, want 404", code)
	}
	code, got := homophonesOf(t, ts.URL, alice, gongshi)
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if fmt.Sprint(got) != "[攻势 工事 公事]" {
		t.Errorf("homophones of 公式 = %v, want [攻势 工事 公事]", got)
	}
	// Another syllable or other tones have none here.
	if _, got := homophonesOf(t, ts.URL, alice, lexID(t, sqlDB, "zh", "word", "共识")); len(got) != 0 {
		t.Errorf("homophones of 共识 = %v, want none", got)
	}
	// Nothing of the caller is read: another user gets the same answer.
	bob := registerUser(t, ts.URL, "bob", alice)
	if _, other := homophonesOf(t, ts.URL, bob, gongshi); fmt.Sprint(other) != "[攻势 工事 公事]" {
		t.Errorf("bob's answer %v", other)
	}
	// A word without a live sense is no homophone, as lookup hides it.
	if _, err := sqlDB.Exec(`UPDATE senses SET deleted_at = '2026-11-30T00:00:00Z' WHERE entry_id = ?`, lexID(t, sqlDB, "zh", "word", "工事")); err != nil {
		t.Fatal(err)
	}
	if _, got := homophonesOf(t, ts.URL, alice, gongshi); fmt.Sprint(got) != "[攻势 公事]" {
		t.Errorf("homophones of 公式 with 工事 retired = %v", got)
	}
}
