package main

import "testing"

// #799: the committed stoplist's мат families stop whole lemmas, ё as е; keep: lines and look-alikes stay.
func TestStoplistFamilies(t *testing.T) {
	s, err := readStoplist("frequency-stoplist.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"мудак", "ёбаный", "пиздец", "хуйня", "охуеть", "съебаться", "заебать", "выблядок", "мандавошка", "залупа"} {
		if !s.stops(lemma{key: w + "|noun", written: w}) {
			t.Errorf("%s is not stopped", w)
		}
	}
	for _, w := range []string{"себе", "небо", "тебе", "учебник", "хлеб", "ребёнок", "рубля", "корабля", "оскорблять", "команда",
		"Херсон", "мудрый", "мандарин", "мандат", "хрен", "бляха", "втихую", "страховать"} {
		if s.stops(lemma{key: w + "|noun", written: w}) {
			t.Errorf("%s is stopped", w)
		}
	}
}
