package corrections

import (
	"reflect"
	"testing"

	"qinqin/internal/lexicon"
)

func g(id int64) *int64 { return &id }

func packEntry() lexicon.Entry {
	return lexicon.Entry{
		ID: 7, Language: "zh", Kind: "word", Key: "猫",
		Readings: []lexicon.Reading{{Type: "pinyin", Value: "mao1", Plain: "mao"}},
		Senses: []lexicon.Sense{
			{DictionaryID: 1, Ord: 0, POS: []string{"n"}, Glosses: []string{"cat"}},
			{DictionaryID: 1, Ord: 1, Glosses: []string{"wrong sense"}},
			{DictionaryID: 2, Ord: 0, Glosses: []string{"Katze"}},
		},
	}
}

func readingFix(id int64, group *int64, value string, base []ReadingValue) Correction {
	return Correction{ID: id, Kind: KindReading, GroupID: group,
		Patch: Patch{Readings: []ReadingValue{{Type: "pinyin", Value: value}}}, Base: Base{Readings: base}}
}

func senseFix(id int64, group *int64, dict int64, ord int, glosses []string, base *SenseValue) Correction {
	return Correction{ID: id, Kind: KindMeaning, GroupID: group,
		Patch: Patch{Sense: &SensePatch{DictionaryID: dict, Ord: ord, Glosses: glosses}}, Base: Base{Sense: base}}
}

var packReading = []ReadingValue{{Type: "pinyin", Value: "mao1"}}

// The layer order: pack, server corrections, group corrections; the last
// one of the same field wins, so a group correction overrides a server one.
func TestApplyLayerOrder(t *testing.T) {
	e := packEntry()
	list := []Correction{
		readingFix(2, g(5), "mao2", packReading), // a group correction, given first
		readingFix(1, nil, "mao3", packReading),  // the server correction
	}
	out, applied, conflicts := Apply(e, list)
	if len(conflicts) != 0 {
		t.Fatalf("conflicts %v", conflicts)
	}
	if got := out.Readings[0].Value; got != "mao2" {
		t.Errorf("reading = %q, want the group's mao2 on top of the server's", got)
	}
	if len(applied) != 2 || applied[0].ID != 1 || applied[1].ID != 2 {
		t.Errorf("applied = %+v, want server 1 then group 2", applied)
	}
	if e.Readings[0].Value != "mao1" {
		t.Errorf("the pack entry was changed: %v", e.Readings)
	}
}

func TestApplySenseReplaceAndAdd(t *testing.T) {
	e := packEntry()
	base := &SenseValue{POS: []string{}, Glosses: []string{"wrong sense"}}
	list := []Correction{
		senseFix(1, nil, 1, 1, []string{"right sense"}, base),
		senseFix(2, nil, 1, -1, []string{"CL:隻|只[zhi1]"}, nil),
	}
	out, applied, conflicts := Apply(e, list)
	if len(conflicts) != 0 || len(applied) != 2 {
		t.Fatalf("applied %v conflicts %v", applied, conflicts)
	}
	got := []string{}
	for _, s := range out.Senses {
		got = append(got, s.Glosses[0])
	}
	want := []string{"cat", "right sense", "CL:隻|只[zhi1]", "Katze"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("senses = %v, want %v", got, want)
	}
	if applied[0].SenseIndex != 1 || applied[1].SenseIndex != 2 {
		t.Errorf("sense indexes = %d, %d", applied[0].SenseIndex, applied[1].SenseIndex)
	}
	if out.Senses[2].Ord != 2 || out.Senses[2].DictionaryID != 1 {
		t.Errorf("added sense = %+v", out.Senses[2])
	}
	if e.Senses[1].Glosses[0] != "wrong sense" || len(e.Senses) != 3 {
		t.Errorf("the pack entry was changed: %v", e.Senses)
	}
}

// A pack update changed the corrected field: the correction stops applying
// and is reported as a conflict, neither kept silently nor lost.
func TestApplyPackUpdateConflict(t *testing.T) {
	e := packEntry()
	e.Senses[1].Glosses = []string{"upstream fixed it"} // the pack update
	list := []Correction{
		senseFix(1, nil, 1, 1, []string{"right sense"}, &SenseValue{POS: []string{}, Glosses: []string{"wrong sense"}}),
		readingFix(2, nil, "mao3", []ReadingValue{{Type: "pinyin", Value: "mao4"}}),
	}
	out, applied, conflicts := Apply(e, list)
	if len(applied) != 0 || !reflect.DeepEqual(conflicts, []int64{1, 2}) {
		t.Fatalf("applied %v conflicts %v", applied, conflicts)
	}
	if out.Senses[1].Glosses[0] != "upstream fixed it" || out.Readings[0].Value != "mao1" {
		t.Errorf("the pack values must show: %v %v", out.Senses[1], out.Readings)
	}
	// A sense that no longer exists is a conflict too.
	e2 := packEntry()
	e2.Senses = e2.Senses[:1]
	_, applied, conflicts = Apply(e2, []Correction{senseFix(3, nil, 1, 1, []string{"x"}, &SenseValue{POS: []string{}, Glosses: []string{"wrong sense"}})})
	if len(applied) != 0 || !reflect.DeepEqual(conflicts, []int64{3}) {
		t.Errorf("missing sense: applied %v conflicts %v", applied, conflicts)
	}
}

// Reverting is leaving the correction out of the list (only approved ones
// are loaded): the pack value is back.
func TestApplyRevert(t *testing.T) {
	e := packEntry()
	fix := readingFix(1, nil, "mao3", packReading)
	out, _, _ := Apply(e, []Correction{fix})
	if out.Readings[0].Value != "mao3" {
		t.Fatalf("not applied: %v", out.Readings)
	}
	out, applied, _ := Apply(e, nil)
	if out.Readings[0].Value != "mao1" || len(applied) != 0 {
		t.Errorf("after revert: %v %v", out.Readings, applied)
	}
}

// An added sense of a dictionary the viewer does not see (no sense of it on
// the entry) is not applied: nothing of a scoped dictionary leaks.
func TestApplyAddNeedsTheDictionary(t *testing.T) {
	_, applied, conflicts := Apply(packEntry(), []Correction{senseFix(1, nil, 9, -1, []string{"x"}, nil)})
	if len(applied) != 0 || len(conflicts) != 0 {
		t.Errorf("applied %v conflicts %v", applied, conflicts)
	}
}

func TestBaseOf(t *testing.T) {
	e := packEntry()
	b, ok := BaseOf(e, KindReading, Patch{Readings: []ReadingValue{{Type: "pinyin", Value: "x"}}})
	if !ok || !reflect.DeepEqual(b.Readings, packReading) {
		t.Errorf("reading base %v %v", b, ok)
	}
	b, ok = BaseOf(e, KindPartOfSpeech, Patch{Sense: &SensePatch{DictionaryID: 1, Ord: 0}})
	if !ok || !reflect.DeepEqual(b.Sense, &SenseValue{POS: []string{"n"}, Glosses: []string{"cat"}}) {
		t.Errorf("sense base %+v %v", b.Sense, ok)
	}
	if _, ok = BaseOf(e, KindMeaning, Patch{Sense: &SensePatch{DictionaryID: 1, Ord: 5}}); ok {
		t.Error("a sense that is not there has no base")
	}
	b, ok = BaseOf(e, KindMeaning, Patch{Sense: &SensePatch{DictionaryID: 2, Ord: -1}})
	if !ok || b.Sense != nil {
		t.Errorf("an added sense has an empty base: %+v %v", b, ok)
	}
	if _, ok = BaseOf(e, KindMeaning, Patch{Sense: &SensePatch{DictionaryID: 9, Ord: -1}}); ok {
		t.Error("adding to a dictionary without a sense on the entry is refused")
	}
}

func TestOrderServerFirst(t *testing.T) {
	list := []Correction{{ID: 5, GroupID: g(3)}, {ID: 9, GroupID: g(2)}, {ID: 4}, {ID: 1, GroupID: g(3)}}
	Order(list)
	var got []int64
	for _, c := range list {
		got = append(got, c.ID)
	}
	if !reflect.DeepEqual(got, []int64{4, 9, 1, 5}) {
		t.Errorf("order = %v", got)
	}
}
