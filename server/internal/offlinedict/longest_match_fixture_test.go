package offlinedict

import (
	"context"
	"testing"

	"qinqin/internal/freq"
	"qinqin/internal/lexicon"
	"qinqin/internal/lookup"
)

// docs/contracts/offline/longest-match.json: the Reader popup's offline match (apps/web/src/lib/offline/longestMatch.ts)
// against the server's lookup (lookup.Service.Lookup) over the fixture lexicon, with the built-in Japanese rule table
// (docs/contracts/lemma/ja.rules.json) and no frequency pack (the device keeps none). Each case is a text, a code-point
// offset and optional kinds; expect is the ranked results, best first, as the fields the popup reads.
// UPDATE_OFFLINE_LONGEST_MATCH_FIXTURE=1 rewrites the file.

type matchCase struct {
	Name   string        `json:"name"`
	Lang   string        `json:"lang"`
	Text   string        `json:"text"`
	Offset int           `json:"offset"`
	Kinds  []string      `json:"kinds,omitempty"`
	Expect []matchResult `json:"expect"`
}

type matchResult struct {
	EntryID int64    `json:"entryId"`
	Term    string   `json:"term"`
	Reading string   `json:"reading"`
	Matched string   `json:"matched"`
	Start   int      `json:"start"`
	End     int      `json:"end"`
	Reasons []string `json:"reasons"`
	Tags    []string `json:"tags"`
}

var matchQueries = []matchCase{
	{Name: "zh: the longest written form first, then the shorter ones", Lang: "zh", Text: "我爱中国人", Offset: 2},
	{Name: "zh: a word in the middle of a sentence", Lang: "zh", Text: "中文书店很好", Offset: 2},
	{Name: "zh: a traditional form shows the simplified headword", Lang: "zh", Text: "書店", Offset: 0},
	{Name: "zh: one character", Lang: "zh", Text: "好的", Offset: 0},
	{Name: "zh: kind character", Lang: "zh", Text: "中国", Offset: 0, Kinds: []string{"character"}},
	{Name: "zh: a Latin letter starts no word", Lang: "zh", Text: "abc中国", Offset: 0},
	{Name: "zh: punctuation starts no word", Lang: "zh", Text: "，中国", Offset: 0},
	{Name: "zh: an offset past the text", Lang: "zh", Text: "中国", Offset: 5},
	{Name: "ja: a polite past deinflects to the dictionary form", Lang: "ja", Text: "食べました", Offset: 0},
	{Name: "ja: the longest form beats a deinflection of a shorter prefix", Lang: "ja", Text: "食べ物を買う", Offset: 0},
	{Name: "ja: a する compound is found by its stem", Lang: "ja", Text: "勉強しています", Offset: 0},
	{Name: "ja: a する compound in the past", Lang: "ja", Text: "電話した", Offset: 0},
	{Name: "ja: a usually-kana expression by its reading", Lang: "ja", Text: "こんにちは", Offset: 0},
	{Name: "ja: one reading, three entries", Lang: "ja", Text: "あめがふる", Offset: 0},
	{Name: "ja: katakana as written", Lang: "ja", Text: "アメ", Offset: 0},
	{Name: "ja: an i-adjective negative", Lang: "ja", Text: "高くない", Offset: 0},
	{Name: "ja: a godan past", Lang: "ja", Text: "飲んだ", Offset: 0},
	{Name: "ja: an ichidan polite form", Lang: "ja", Text: "見ます", Offset: 0},
	{Name: "ja: kuru negative", Lang: "ja", Text: "来ない", Offset: 0},
	{Name: "ja: suru past by its kana", Lang: "ja", Text: "した", Offset: 0},
	{Name: "ja: a compound noun before a suffix", Lang: "ja", Text: "本屋さん", Offset: 0},
	{Name: "ja: a particle", Lang: "ja", Text: "をする", Offset: 0},
	{Name: "ja: an offset inside the text", Lang: "ja", Text: "コーヒーを飲みたい", Offset: 5},
	{Name: "ja: nothing at a kana that starts no entry", Lang: "ja", Text: "東京へ行く", Offset: 2},
	{Name: "ja: kind word", Lang: "ja", Text: "食べる", Offset: 0, Kinds: []string{"word"}},
	{Name: "ja: a kanji character entry", Lang: "ja", Text: "食", Offset: 0},
}

func TestLongestMatchFixture(t *testing.T) {
	w, lines := fixtureWorld(t)
	svc := lookup.Service{Lexicon: lexicon.Store{DB: w.db}, Freq: freq.Store{DB: w.db}, DB: w.db}
	cases := make([]matchCase, 0, len(matchQueries))
	for _, c := range matchQueries {
		found, err := svc.Lookup(context.Background(), c.Lang, c.Text, c.Offset, c.Kinds)
		if err != nil {
			t.Fatal(err)
		}
		c.Expect = []matchResult{}
		for _, r := range found {
			reasons := r.Reasons
			if reasons == nil {
				reasons = []string{}
			}
			c.Expect = append(c.Expect, matchResult{EntryID: r.EntryID, Term: r.Term, Reading: r.Reading, Matched: r.Matched, Start: r.Start, End: r.End, Reasons: reasons, Tags: r.Tags})
		}
		cases = append(cases, c)
	}
	checkFixture(t, "longest-match.json", "UPDATE_OFFLINE_LONGEST_MATCH_FIXTURE", map[string]any{
		"version": 1,
		"rule":    "offline/longest-match",
		"_doc": "The Reader popup's offline match over the kept dictionaries (README.md, Device lookup) against the server's GET /api/lookup " +
			"(lookup.Service.Lookup) with the built-in Japanese rule table (docs/contracts/lemma/ja.rules.json) and no frequency pack. " +
			"dictionaries: the offline files of the small lexicon search.json uses (every line, revision 1). cases: a text, a code-point " +
			"offset and optional kinds; expect: the ranked results, best first (entryId, term, reading, matched, start, end, reasons, tags). " +
			"Go: server/internal/offlinedict/longest_match_fixture_test.go (UPDATE_OFFLINE_LONGEST_MATCH_FIXTURE=1); " +
			"web: apps/web/src/lib/offline/longestMatch.test.ts.",
		"dictionaries": fixtureDictionaries(lines),
		"cases":        cases,
	})
}
