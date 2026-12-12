package ankiimport

import (
	"context"
	"reflect"
	"testing"
	"time"

	"qinqin/internal/lexicon"
)

// fakeLexicon resolves words from maps: written+"|"+reading (or written
// alone) to word ids, single characters to character ids.
type fakeLexicon struct {
	words map[string]int64
	chars map[string]int64
	asked []Word
}

func (f *fakeLexicon) BestWordReadingID(_ context.Context, language, form, reading string) (int64, error) {
	f.asked = append(f.asked, Word{form, reading})
	if id, ok := f.words[form+"|"+reading]; ok {
		return id, nil
	}
	if id, ok := f.words[form]; ok {
		return id, nil
	}
	return 0, lexicon.ErrNotFound
}

func (f *fakeLexicon) BestCharacterID(_ context.Context, language, form string) (int64, error) {
	if id, ok := f.chars[form]; ok {
		return id, nil
	}
	return 0, lexicon.ErrNotFound
}

var planNow = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

func opts() Options {
	return Options{UserID: 7, WorkspaceID: 12, Language: "zh", Now: planNow, FallbackDeck: "my words"}
}

func cardByKey(p *Plan, key string) *Planned {
	for _, c := range p.Cards {
		if c.Key() == key {
			return c
		}
	}
	return nil
}

func TestBuildPlansTheSample(t *testing.T) {
	col := mustRead(t, legacyPackage(t, sampleCollection(), 2))
	lex := &fakeLexicon{words: map[string]int64{"学习": 101, "水": 102}}
	p, err := Build(context.Background(), col, opts(), lex)
	if err != nil {
		t.Fatal(err)
	}
	want := Counts{Notes: 3, Cards: 5, Matched: 3, Unmatched: 0, Reviews: 3, WithoutHistory: 0, OtherCards: 1, Media: 2}
	if p.Counts != want {
		t.Fatalf("counts %+v, want %+v", p.Counts, want)
	}
	if !reflect.DeepEqual(lex.asked[0], Word{"学习", "xuéxí"}) {
		t.Fatalf("asked %v: HTML is cleaned, the Pinyin field is the reading", lex.asked)
	}
	v := cardByKey(p, "vocab:101")
	if v == nil || v.Deck != "Chinese::HSK 1" || len(v.Reviews) != 2 || !reflect.DeepEqual(v.Tags, []string{"verb", "hsk1"}) ||
		!reflect.DeepEqual(v.NoteKinds, []string{"vocab", "reverse"}) || v.Written != "学习" || !v.CreatedAt.Equal(time.UnixMilli(1768000000000)) {
		t.Fatalf("vocab %+v", v)
	}
	if v.Reviews[0].EventID != EventID(7, 12, "g-xuexi", 0, 1768035600000) {
		t.Fatalf("event id %s", v.Reviews[0].EventID)
	}
	if r := cardByKey(p, "reverse:101"); r == nil || !r.Suspended || len(r.Reviews) != 0 {
		t.Fatalf("reverse %+v", r)
	}
	if s := cardByKey(p, "vocab:102"); s == nil || s.Deck != "Chinese::HSK 1" || len(s.Reviews) != 1 || s.Reviews[0].Grade != 1 {
		t.Fatalf("水 %+v", s)
	}
	if c := cardByKey(p, "cloze:101"); c == nil || c.Deck != "Default" {
		t.Fatalf("cloze %+v", c)
	}
	if len(p.Cards) != 4 {
		t.Fatalf("%d cards", len(p.Cards))
	}
}

func TestBuildListsUnmatchedNotes(t *testing.T) {
	col := mustRead(t, legacyPackage(t, sampleCollection(), 0))
	p, err := Build(context.Background(), col, opts(), &fakeLexicon{words: map[string]int64{"水": 102}})
	if err != nil {
		t.Fatal(err)
	}
	if p.Counts.Matched != 1 || p.Counts.Unmatched != 2 || len(p.Cards) != 1 {
		t.Fatalf("counts %+v", p.Counts)
	}
	if !reflect.DeepEqual(p.Unmatched, []Word{{"学习", "xuéxí"}, {"学习", ""}}) {
		t.Fatalf("unmatched %v", p.Unmatched)
	}
}

func TestBuildFollowsTheLearnersMapping(t *testing.T) {
	col := mustRead(t, legacyPackage(t, sampleCollection(), 0))
	o := opts()
	o.Mappings = map[string]Mapping{"1700000000001": {Written: 2, Reading: -1}, "1700000000002": {Written: 9, Reading: -1}}
	lex := &fakeLexicon{words: map[string]int64{"water": 900, "学习": 101}}
	p, err := Build(context.Background(), col, o, lex)
	if err != nil {
		t.Fatal(err)
	}
	if p.Mappings["1700000000001"] != (Mapping{2, -1}) || p.Mappings["1700000000002"] != (Mapping{0, -1}) {
		t.Fatalf("mappings %v: an invalid mapping falls back to the guess", p.Mappings)
	}
	if cardByKey(p, "vocab:900") == nil || cardByKey(p, "cloze:101") == nil {
		t.Fatalf("cards %+v", p.Cards)
	}
}

func TestBuildReadsFuriganaAndFallsBackToCharacters(t *testing.T) {
	col := &Collection{Format: FormatAPKG, HTML: true, Decks: map[int64]string{},
		NoteTypes: []NoteType{{ID: "1", Fields: []string{"Expression", "Meaning"}}},
		Notes: []Note{
			{ID: 1768000000000, GUID: "a", Fields: []string{" 日本[にほん] 語[ご]", "Japanese"}, Cards: []Card{{New: true}}},
			{ID: 1768000000001, GUID: "b", Fields: []string{"火", "fire"}, Cards: []Card{{New: true}}},
			{ID: 1768000000002, GUID: "c", Fields: []string{"日本語", "again"}, Cards: []Card{{New: true}}},
		}}
	lex := &fakeLexicon{words: map[string]int64{"日本語|にほんご": 5, "日本語": 5}, chars: map[string]int64{"火": 6}}
	o := opts()
	o.Language = "ja"
	p, err := Build(context.Background(), col, o, lex)
	if err != nil {
		t.Fatal(err)
	}
	if lex.asked[0] != (Word{"日本語", "にほんご"}) {
		t.Fatalf("asked %v", lex.asked)
	}
	ch := cardByKey(p, "vocab:6")
	if ch == nil || !ch.Character || ch.Deck != "my words" {
		t.Fatalf("character card %+v", ch)
	}
	// Two notes of one entry are one card.
	if len(p.Cards) != 2 || p.Counts.Matched != 3 {
		t.Fatalf("cards %d counts %+v", len(p.Cards), p.Counts)
	}
}

func TestBuildMergesHistoriesOfOneEntryInOrder(t *testing.T) {
	col := &Collection{Format: FormatAPKG, HTML: true, Decks: map[int64]string{},
		NoteTypes: []NoteType{{ID: "1", Fields: []string{"Word"}}},
		Notes: []Note{
			{ID: 1768000000000, GUID: "a", Fields: []string{"水"}, Cards: []Card{{Revlog: []Revlog{{ID: 1768122000000, Ease: 3, Type: 1, Factor: 2500}}}}},
			{ID: 1768000000001, GUID: "b", Fields: []string{"水"}, Cards: []Card{{Revlog: []Revlog{{ID: 1768035600000, Ease: 2, Type: 0}}}}},
		}}
	o := opts()
	o.Deck = GeneralDeckID
	p, err := Build(context.Background(), col, o, &fakeLexicon{words: map[string]int64{"水": 1}})
	if err != nil {
		t.Fatal(err)
	}
	c := p.Cards[0]
	if len(p.Cards) != 1 || len(c.Reviews) != 2 || c.Reviews[0].Grade != 2 || c.Deck != "" {
		t.Fatalf("card %+v", c)
	}
}

func TestBuildCountsCardsWithoutHistory(t *testing.T) {
	col := &Collection{Format: FormatAPKG, HTML: true, Decks: map[int64]string{},
		NoteTypes: []NoteType{{ID: "1", Fields: []string{"Word"}}},
		Notes:     []Note{{ID: 1, GUID: "a", Fields: []string{"水"}, Cards: []Card{{New: false}, {Ord: 1, New: true}, {Ord: 2}}}},
	}
	p, err := Build(context.Background(), col, opts(), &fakeLexicon{words: map[string]int64{"水": 1}})
	if err != nil {
		t.Fatal(err)
	}
	if p.Counts.WithoutHistory != 1 || p.Counts.OtherCards != 1 {
		t.Fatalf("counts %+v", p.Counts)
	}
}

func TestDeckLabelAndIDs(t *testing.T) {
	long := ""
	for range 100 {
		long += "字"
	}
	if got := DeckLabel(" Chinese::<b>HSK</b> "); got != "Chinese::<b>HSK</b>" {
		t.Errorf("label %q: a deck name is plain text", got)
	}
	if got := []rune(DeckLabel(long)); len(got) != 80 {
		t.Errorf("%d runes", len(got))
	}
	first, again := DeckID("Chinese"), DeckID("Chinese")
	if first == DeckID("chinese") || first != again || len(DeckID("x")) != len("d-anki-")+16 {
		t.Errorf("deck ids %s %s", DeckID("Chinese"), DeckID("chinese"))
	}
}
