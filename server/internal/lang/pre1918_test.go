package lang

import (
	"slices"
	"testing"
)

// A Russian word printed before the 1918 reform gives the spellings of today
// it may stand for; a word written as today gives none of its own letters
// back, and Portuguese or German get none of these.
func TestRussianOlderSpellings(t *testing.T) {
	for s, want := range map[string][]string{
		"хлѣбъ":         {"хлеб"},
		"Хлѣбъ":         {"Хлеб"},
		"ХЛѢБЪ":         {"ХЛЕБ"},
		"Россія":        {"Россия", "Россие"},
		"Россiя":        {"Россия", "Россие"}, // a Latin i, as some digitised books have it
		"міръ":          {"мир"},
		"каѳедра":       {"кафедра"},
		"Ѳедоръ":        {"Федор"},
		"мѵро":          {"миро"},
		"новаго":        {"нового", "новего"},
		"Добраго":       nil, // capitalised without an older letter: maybe a name
		"синяго":        {"синего"},
		"новыя":         {"новые"},
		"синія":         {"синия", "синие"},
		"здания":        nil, // a word of today: -ия only with a letter of the older spelling
		"возка":         nil, // воз before к is no older spelling (воска is wax)
		"низко":         nil,
		"возстаніе":     {"возстание", "восстание"},
		"обезпеченіе":   {"обезпечение", "обеспечение"},
		"черезчуръ":     {"черезчур", "чересчур"},
		"разсказаннаго": {"разсказанного", "разсказаннего", "рассказаннаго", "рассказанного", "рассказаннего"},
		"РОССIЯ":        {"РОССИЯ", "РОССИЕ"},
		"iюня":          {"июня"},
		"какъ‑то":       {"как‑то"},
		"ОНѢ":           {"ОНИ", "ОНЕ"},
		"разсказъ":      {"разсказ", "рассказ"},
		"безполезный":   {"бесполезный"},
		"небезпокойный": {"небеспокойный"},
		"какъ-то":       {"как-то"},
		"онѣ":           {"они", "оне"},
		"Ея":            {"Её"},
		"предразсудокъ": {"предразсудок", "предрассудок"},
		"безразсудный":  {"безрассудный"},
		"саго":          nil, // two letters before an ending at least
		"Живаго":        nil, // a capitalised word only with an older letter
		"Київ":          nil, // a Ukrainian word quoted in a Russian book
		"безопасный":    nil, // без before a vowel or a voiced consonant stays
		"безумный":      nil,
		"дом":           nil,
		"разве":         nil,
		"съ":            {"с"},
		"ъ":             nil,
		"Thomas":        nil,
	} {
		if got := OlderSpellings("ru", s); !slices.Equal(got, want) {
			t.Errorf("OlderSpellings(ru, %q) = %q, want %q", s, got, want)
		}
	}
	if got := OlderSpellings("pt", "хлѣбъ"); got != nil {
		t.Errorf("pt: %q", got)
	}
	if got := OlderSpellings("de", "хлѣбъ"); got != nil {
		t.Errorf("de: %q", got)
	}
	if !ReadsOlderSpellings("ru") || !ReadsOlderSpellings("pt") || ReadsOlderSpellings("de") {
		t.Error("ReadsOlderSpellings")
	}
}

// A search query printed before the 1918 reform tries today's spellings in
// lower case and with е and ё as each other too, stress marks ignored; a
// query in today's spelling and another language get none.
func TestPreReformSearchSpellings(t *testing.T) {
	for q, want := range map[string][]string{
		"хлѣбъ":  {"хлеб", "Хлеб", "хлёб", "Хлёб"},
		"Хлѣбъ":  {"Хлеб", "хлеб", "Хлёб", "хлёб"},
		"хлѣ́бъ": {"хлеб", "Хлеб", "хлёб", "Хлёб"},
		"міръ":   {"мир", "Мир"},
		"Новаго": {"нового", "новего", "Нового", "Новего", "новёго", "Новёго"},
		"хлеб":   nil,
		"":       nil,
	} {
		if got := PreReformSearchSpellings("ru", q); !slices.Equal(got, want) {
			t.Errorf("PreReformSearchSpellings(ru, %q) = %q, want %q", q, got, want)
		}
	}
	if got := PreReformSearchSpellings("pt", "pharmacia"); got != nil {
		t.Errorf("pt: %q", got)
	}
}
