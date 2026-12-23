package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	lemmarules "qinqin/internal/lemma"
)

// TestLemmaRulesCommitted: plugins/data/ko-lemma/rules.json is what lemma-rules writes.
func TestLemmaRulesCommitted(t *testing.T) {
	want, err := lemmaRulesJSON()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../../plugins/data/ko-lemma/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("plugins/data/ko-lemma/rules.json differs from lemma.go: run go run ./tools/koreanpacks lemma-rules from server/")
	}
}

// koLexicon is a small dictionary: headword → parts of speech.
type koLexicon map[string][]string

// lemmas returns the dictionary forms the table reads surface as, each with its reasons, that the lexicon has with a
// part of speech of the candidate's class; the surface itself when the lexicon has it.
func lemmas(tb *lemmarules.Table, lex koLexicon, surface string) []string {
	var out []string
	for _, c := range tb.Deinflect(surface) {
		if tb.ClassMatches(c.Class, lex[c.Form]) {
			out = append(out, c.Form+" ["+strings.Join(c.Reasons, ", ")+"]")
		}
	}
	return out
}

func koTable(t *testing.T) *lemmarules.Table {
	t.Helper()
	b, err := lemmaRulesJSON()
	if err != nil {
		t.Fatal(err)
	}
	tb, err := lemmarules.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	return tb
}

// TestLemmaRules: the forms of the plan's classes reach their dictionary form, with the reasons in order.
func TestLemmaRules(t *testing.T) {
	tb := koTable(t)
	lex := koLexicon{}
	for _, w := range []string{"가다", "먹다", "오다", "보다", "주다", "마시다", "되다", "하다", "공부하다", "듣다", "들다", "춥다", "돕다",
		"짓다", "낫다", "그렇다", "빨갛다", "하얗다", "모르다", "부르다", "이르다", "푸다", "쓰다", "바쁘다", "살다", "사다", "읽다", "크다",
		"작다", "보내다", "서다", "길다", "만들다"} {
		lex[w] = []string{"verb"}
	}
	for _, w := range []string{"학교", "학생", "의사", "나", "저", "너", "친구", "서울", "책", "이것", "그것", "사람", "여기"} {
		lex[w] = []string{"noun"}
	}
	for surface, want := range map[string]string{
		"갔어요": "가다", "먹었어요": "먹다", "와요": "오다", "봤어요": "보다", "줘요": "주다", "마셔요": "마시다", "돼요": "되다",
		"해요": "하다", "공부했어요": "공부하다", "공부합니다": "공부하다", "들어요": "듣다", "추워요": "춥다", "도와요": "돕다", "지어요": "짓다",
		"나아요": "낫다", "그래요": "그렇다", "빨개요": "빨갛다", "하얘요": "하얗다", "몰라요": "모르다", "불러요": "부르다", "이르러요": "이르다",
		"퍼요": "푸다", "써요": "쓰다", "바빠요": "바쁘다", "사세요": "살다", "사는": "살다", "삽니다": "살다", "읽으세요": "읽다",
		"가셨어요": "가다", "먹겠습니다": "먹다", "먹고": "먹다", "먹지만": "먹다", "먹는": "먹다", "먹은": "먹다", "먹을": "먹다",
		"먹으면": "먹다", "가면": "가다", "살면": "살다", "들으면": "듣다", "추우면": "춥다", "지으면": "짓다", "그러면": "그렇다",
		"큰": "크다", "작은": "작다", "추운": "춥다", "그런": "그렇다", "긴": "길다", "먹어서": "먹다", "가서": "가다", "먹었다": "먹다",
		"갑니다": "가다", "먹습니다": "먹다", "먹지요": "먹다", "먹네요": "먹다", "갈게요": "가다", "먹을까요": "먹다", "먹는다": "먹다",
		"간다": "가다", "만든다": "만들다", "보내요": "보내다", "서요": "서다", "먹어": "먹다",
		"학교에서": "학교", "학교에서는": "학교", "학생이": "학생", "친구가": "친구", "책을": "책", "친구를": "친구", "학생은": "학생",
		"서울로": "서울", "책으로": "책", "친구에게도": "친구", "여기까지만": "여기", "학생이에요": "학생", "의사예요": "의사",
		"학생입니다": "학생", "의사였어요": "의사", "학생이었어요": "학생", "난": "나", "내가": "나", "제가": "저", "그건": "그것", "사람들": "사람",
	} {
		got := lemmas(tb, lex, surface)
		ok := false
		for _, g := range got {
			ok = ok || strings.HasPrefix(g, want+" ")
		}
		if !ok {
			t.Errorf("%s: %v, want %s", surface, got, want)
		}
	}
	// Reasons in order: 가셨어요 is polite past (ᆻ어요), the 아/어 form 가셔 of 가시다, honorific (시).
	for _, g := range lemmas(tb, lex, "가셨어요") {
		if strings.HasPrefix(g, "가다 ") && g != "가다 [polite past, -아/-어 form, honorific]" {
			t.Errorf("가셨어요: %s", g)
		}
	}
}

// TestLemmaRealForms is opt-in: QINQIN_KO_WORDS names a built ko-words pack; every sample conjugated form (the attr
// forms) of a verb or adjective must lead back to its entry, within the miss budget.
func TestLemmaRealForms(t *testing.T) {
	dir := os.Getenv("QINQIN_KO_WORDS")
	if dir == "" {
		t.Skip("set QINQIN_KO_WORDS to a built ko-words pack")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "dictionary.json"))
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		Entries []struct {
			Written string            `json:"written"`
			POS     []string          `json:"pos"`
			Attrs   map[string]string `json:"attrs"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	lex := koLexicon{}
	for _, e := range d.Entries {
		lex[e.Written] = append(lex[e.Written], e.POS...)
	}
	tb := koTable(t)
	total, hit, maxWork, maxCands := 0, 0, 0, 0
	misses := map[string]int{}
	var examples []string
	for _, e := range d.Entries {
		if e.Attrs["forms"] == "" || e.Attrs["unit"] != "" {
			continue
		}
		var forms []struct {
			W string `json:"w"`
		}
		if err := json.Unmarshal([]byte(e.Attrs["forms"]), &forms); err != nil {
			t.Fatal(err)
		}
		for _, f := range forms {
			if f.W == e.Written || strings.ContainsAny(f.W, " -") {
				continue
			}
			total++
			found := false
			cands, work := tb.DeinflectBudget(f.W, lemmarules.MaxWork)
			maxWork, maxCands = max(maxWork, work), max(maxCands, len(cands))
			for _, c := range cands {
				if c.Form == e.Written && tb.ClassMatches(c.Class, e.POS) {
					found = true
					break
				}
			}
			if found {
				hit++
				continue
			}
			r := []rune(f.W)
			misses[string(r[len(r)-1])]++
			if len(examples) < 4000 {
				examples = append(examples, e.Written+" "+f.W)
			}
		}
	}
	rate := float64(hit) / float64(total)
	t.Logf("sample forms: %d of %d reach their entry (%.2f%%); at most %d work units and %d candidates a form", hit, total, 100*rate, maxWork, maxCands)
	type kv struct {
		k string
		n int
	}
	var top []kv
	for k, n := range misses {
		top = append(top, kv{k, n})
	}
	sort.Slice(top, func(i, j int) bool { return top[i].n > top[j].n })
	var sb strings.Builder
	for i, x := range top {
		if i == 15 {
			break
		}
		fmt.Fprintf(&sb, "%s:%d ", x.k, x.n)
	}
	t.Logf("misses by last syllable: %s", sb.String())
	if out := os.Getenv("QINQIN_KO_MISSES"); out != "" {
		_ = os.WriteFile(out, []byte(strings.Join(examples, "\n")+"\n"), 0o644)
	}
	// The misses are the export's own slips (a form written as pronounced: 감칠만도, 착츱이; a typo: 이린것도, 블러내어;
	// a form filed under the wrong homonym) and a few archaic forms (듣자오니, 마오): the budget is 0.5%.
	if rate < 0.995 {
		t.Errorf("hit rate %.4f below the budget of 0.995", rate)
	}
	if maxWork >= lemmarules.MaxWork || maxCands >= lemmarules.MaxCandidates {
		t.Errorf("a form reached a bound: %d units, %d candidates", maxWork, maxCands)
	}
}
