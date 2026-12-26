package main

import (
	"slices"
	"strings"
	"testing"
)

// TestMeaningsDecodeEntities: an HTML entity the export keeps inside its XML
// (&amp;apos; reads as "&apos;") is decoded before the lemma or the
// definition is split, so its semicolon never splits a meaning (어머니
// "ma'am" was "ma&apos" and "am").
func TestMeaningsDecodeEntities(t *testing.T) {
	const x = `<LexicalResource><Lexicon>
<LexicalEntry att="id" val="74361"><feat att="partOfSpeech" val="명사"/>
<Lemma><feat att="writtenForm" val="어머니"/></Lemma>
<Sense val="1"><Equivalent><feat att="language" val="영어"/><feat att="lemma" val="mother"/></Equivalent></Sense>
<Sense val="2"><Equivalent><feat att="language" val="영어"/><feat att="lemma" val="ma&amp;apos;am"/></Equivalent></Sense>
<Sense val="3"><Equivalent><feat att="language" val="영어"/><feat att="lemma" val=""/><feat att="definition" val="one&amp;apos;s mother; more."/></Equivalent></Sense>
<Sense val="4"><Equivalent><feat att="language" val="영어"/><feat att="lemma" val="&amp;quot;pil, pil&amp;quot;, bubbling"/></Equivalent></Sense>
</LexicalEntry></Lexicon></LexicalResource>`
	entries, _, err := readEntries(strings.NewReader(x))
	if err != nil {
		t.Fatal(err)
	}
	st := newWordStats()
	var ms meaningStats
	got := meanings(dictionary(entries, &st), "영어", &ms)
	if len(got) != 1 {
		t.Fatalf("lines = %+v", got)
	}
	want := [][]string{{"mother"}, {"ma'am"}, {"one's mother"}, {`"pil, pil"`, "bubbling"}}
	if !slices.EqualFunc(got[0].Senses, want, slices.Equal) {
		t.Errorf("senses = %q, want %q", got[0].Senses, want)
	}
}

func TestRomanizations(t *testing.T) {
	for _, c := range []struct{ word, reading, want string }{
		{"가", "", "ga"},
		{"을", "", "eul"},
		{"번", "번", "beon"},
		{"의", "", "ui"},
		{"그렇게", "", "geureoke"},       // aspiration with ㅎ
		{"-거든요", "", "-geodeunnyo"},   // the inserted ㄴ
		{"-답니까", "", "-damnikka"},     // nasalisation
		{"시집살이", "시집싸리", "sijipsari"}, // the tensed 싸 written plain
		{"신라", "", "silla"},
		{"-을 수밖에 없다", "", "-eul subakke eopda"},
		{"좋아", "", "joa"},
		{"음력설", "음녁썰", "eumnyeokseol"},
		{"같이", "", "gachi"}, // ㅌ before 이 as ㅊ
		{"굳이", "", "guji"},
	} {
		if r := romanizations(c.word, c.reading); !r[romanKey(c.want)] {
			t.Errorf("romanizations(%s, %s) = %v, want %s", c.word, c.reading, r, c.want)
		}
	}
	if romanizations("어머니", "어머니")["mother"] {
		t.Error("어머니 romanized as mother")
	}
}

// TestPruneSenses: placeholder senses go when a meaning is left, a line of
// placeholders only stays, a repeated sense goes, a capitalised name and a
// loanword's English are no romanization, and a romanization in the first
// sense stays and counts as a meaning (씨름), so the placeholders beside it go
// (-아서). A sense whose glosses an earlier one all gives goes too (커피), one
// that adds a gloss stays (물).
func TestPruneSenses(t *testing.T) {
	var st meaningStats
	lines := []glossLine{
		{Word: "가", Key: "k1", Senses: [][]string{{"subject marker"}, {"ga"}, {"ga"}, {"(no equivalent expression)"}}},
		{Word: "-아서", Key: "k2", Senses: [][]string{{"-aseo"}, {"-aseo"}, {"(no equivalent expression)"}}},
		{Word: "어머니", Reading: "어머니", Key: "k3", Senses: [][]string{{"mother"}, {"mother"}, {"ma'am"}, {"mother"}}},
		{Word: "부산", Reading: "부산", Key: "k4", Senses: [][]string{{"Busan"}, {"port"}}},
		{Word: "펜", Key: "k5", loan: true, Senses: [][]string{{"pen"}, {"writing"}}},
		{Word: "떡", Reading: "떡", Key: "k6", Senses: [][]string{{"tteok", "rice cake"}, {"tteok"}, {"(No hay expresión equivalente)", "tteok"}}},
		{Word: "씨름", Reading: "씨름", Key: "k7", Senses: [][]string{{"ssireum"}, {"struggle"}}},
		{Word: "커피", Key: "k8", loan: true, Senses: [][]string{{"coffee", "coffee beans", "ground coffee"}, {"coffee"}}},
		{Word: "물", Reading: "물", Key: "k9", Senses: [][]string{{"water"}, {"water", "sea water"}, {"sea water", "water"}}},
	}
	pruneSenses(lines, &st)
	want := [][][]string{
		{{"subject marker"}},
		{{"-aseo"}},
		{{"mother"}, {"ma'am"}},
		{{"Busan"}, {"port"}},
		{{"pen"}, {"writing"}},
		{{"tteok", "rice cake"}},
		{{"ssireum"}, {"struggle"}},
		{{"coffee", "coffee beans", "ground coffee"}},
		{{"water"}, {"water", "sea water"}},
	}
	for i, l := range lines {
		if !slices.EqualFunc(l.Senses, want[i], slices.Equal) {
			t.Errorf("%s: senses = %q, want %q", l.Word, l.Senses, want[i])
		}
	}
	if st.romanized != 4 || st.noEquivalent != 3 || st.repeated != 2 || st.covered != 2 {
		t.Errorf("romanized %d, no equivalent %d, repeated %d, covered %d; want 4, 3, 2, 2",
			st.romanized, st.noEquivalent, st.repeated, st.covered)
	}
}

// TestOverridesBeforePrune: an override addresses the senses before the
// placeholders go, so the particle's sense 1 is still the "ga" it replaces.
func TestOverridesBeforePrune(t *testing.T) {
	ovs, err := readOverrides("krdict-en\tkrdict:66341\t1\tsubject marker\n")
	if err != nil {
		t.Fatal(err)
	}
	lines := []glossLine{{Word: "가", Key: "krdict:66341", Senses: [][]string{{"ga"}, {"ga"}, {"ga"}}}}
	lines, _ = applyOverrides(idMeaningEN, lines, ovs)
	var st meaningStats
	pruneSenses(lines, &st)
	tally(lines, &st)
	if len(lines) != 1 || !slices.EqualFunc(lines[0].Senses, [][]string{{"subject marker"}}, slices.Equal) || st.senses != 1 {
		t.Errorf("lines = %+v, stats %+v", lines, st)
	}
}
