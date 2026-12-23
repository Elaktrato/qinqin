package wiktfill

import (
	"slices"
	"testing"
)

// testLang is Portuguese as portuguesepacks gives it, enough for the rules these tests hold.
var testLang = Lang{Code: "pt", Name: "Portuguese", WordsPack: "pt-words", Taught: "PT", Other: "BR", TaughtName: "Portugal",
	OtherName: "Brazilian", Variety: func(tags, raw []string) string { return "" },
	Labels:    map[string]map[string]string{"en": {"BR": "Brazil", "PT": "Portugal"}, "de": {"BR": "Brasilien", "PT": "Portugal"}},
	Masculine: "o", Feminine: "a", OtherColumn: "brazil"}

// TestFillCap (D23): at most five meanings, and a rude one keeps the last place rather than vanish.
func TestFillCap(t *testing.T) {
	l := &Entry{Word: "x", Pos: "noun", Key: "x|noun"}
	f := newFiller([]*Entry{l}, nil, testLang, "de", nil)
	for i, g := range []string{"A", "B", "C", "D", "E", "F"} {
		f.cands[l] = append(f.cands[l], fillCand{gloss: g, base: g, lineReg: -1, headReg: -1, weight: 10 - i})
	}
	f.cands[l] = append(f.cands[l], fillCand{gloss: "R", base: "R", lineReg: -1, headReg: 1, weight: 1})
	f.order = []*Entry{l}
	f.apply()
	var got []string
	for _, s := range l.DE {
		got = append(got, s.Gloss)
	}
	if want := []string{"A", "B", "C", "D", "(vulgär) R"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// A filled meaning that only repeats one before it is left out (#860, the decks' review round 2): the same German
// gloss text, the same sense of the same German entry written again (one sense named by two table lines), or the word
// an earlier meaning's bracket is (Scheiße (Kot), then Kot; round 2). Another sense of the same German entry is a
// meaning of its own and stays (apagar: löschen the fire, the light, the data; conta: Konto (Bankwesen), Konto
// (Buchhaltung)), and so does the bare word beside a bracketed sense (afundar: versinken, versinken (in einen Zustand
// geraten)), a word named among others in a bracket (de novo: neuerdings (erneut, nochmals, wiederum), then wiederum)
// and another German entry of the same word (banco: Bank the institute, Bank the seat).
func TestRepeatedMeaning(t *testing.T) {
	m := func(gloss, base string, entry int, sense string) shownMeaning {
		return shownMeaning{gloss, base, entry, sense}
	}
	for _, c := range []struct {
		before []shownMeaning
		next   shownMeaning
		want   bool
	}{
		{[]shownMeaning{m("Konto (Bankwesen)", "Konto", 7, "1")}, m("Konto (Bankwesen)", "Konto", 8, "2"), true},
		{[]shownMeaning{m("Konto (Bankwesen)", "Konto", 7, "1")}, m("Konto (Geldkonto)", "Konto", 7, "1"), true},
		{[]shownMeaning{m("Empfang (Rezeption)", "Empfang", 3, "4")}, m("Empfang (die Rezeption)", "Empfang", 3, "4"), true},
		{[]shownMeaning{m("Scheiße (Kot)", "Scheiße", 1, "1")}, m("Kot", "Kot", 2, ""), true},
		{[]shownMeaning{m("Konto (Bankwesen)", "Konto", 7, "1")}, m("Konto (Buchhaltung)", "Konto", 7, "2"), false},
		{[]shownMeaning{m("löschen (ein Feuer vernichten)", "löschen", 5, "1")},
			m("löschen (das Leuchten einer Lichtquelle beenden)", "löschen", 5, "2"), false},
		{[]shownMeaning{m("versinken (in einen Zustand geraten)", "versinken", 2, "2")}, m("versinken", "versinken", 2, ""), false},
		{[]shownMeaning{m("Berlin (Hauptstadt Deutschlands)", "Berlin", 2, "1")}, m("Berlin (deutsches Bundesland)", "Berlin", 2, "3"), false},
		{[]shownMeaning{m("neuerdings (erneut, nochmals, wiederum)", "neuerdings", 1, "2")}, m("wiederum", "wiederum", 3, "1"), false},
		{[]shownMeaning{m("Scheiße", "Scheiße", 1, "")}, m("Scheiße (etwas sehr Schlechtes)", "Scheiße", 1, "2"), false},
		{[]shownMeaning{m("Bank (Geldinstitut)", "Bank", 1, "1")}, m("Bank (Sitzbank)", "Bank", 2, "1"), false},
		{[]shownMeaning{m("Rechnung (Mathematik)", "Rechnung", 1, "1")}, m("Konto (Bankwesen)", "Konto", 2, "1"), false},
	} {
		if got := repeatsEarlier(c.before, c.next); got != c.want {
			t.Errorf("%q after %v: %v, want %v", c.next.gloss, c.before, got, c.want)
		}
	}
}

// Another sense of a German entry takes a place under the meaning cap (D23) like any meaning, so a lower-ranked word
// stays cut (#860: when the repeat rule left out apagar's second and third löschen, the freed places let comum's
// "platt (erschöpft)", cacau's "Schickermoos" and posição's "Stellung" up); a true repeat takes none.
func TestRepeatedMeaningUnderCap(t *testing.T) {
	l := &Entry{Word: "apagar", Pos: "verb", Key: "apagar|verb"}
	f := newFiller([]*Entry{l}, nil, testLang, "de", nil)
	add := func(gloss, base string, order int, sense string, weight int) {
		f.cands[l] = append(f.cands[l], fillCand{gloss: gloss, base: base, lineReg: -1, headReg: -1, weight: weight, order: order, sense: sense})
	}
	add("löschen (ein Feuer vernichten)", "löschen", 1, "1", 20)
	add("löschen (Feuer bekämpfen)", "löschen", 1, "1", 19)
	add("löschen (das Leuchten einer Lichtquelle beenden)", "löschen", 1, "2", 18)
	add("löschen (Inhalte oder Daten entfernen)", "löschen", 1, "3", 17)
	add("ausmachen", "ausmachen", 2, "", 16)
	add("tilgen", "tilgen", 3, "", 15)
	add("abwischen", "abwischen", 4, "", 14)
	f.order = []*Entry{l}
	f.apply()
	var got []string
	for _, s := range l.DE {
		got = append(got, s.Gloss)
	}
	want := []string{"löschen (ein Feuer vernichten)", "löschen (das Leuchten einer Lichtquelle beenden)",
		"löschen (Inhalte oder Daten entfernen)", "ausmachen", "tilgen"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}
