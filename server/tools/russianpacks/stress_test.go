package main

import "testing"

func TestStressed(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"молоко'", "молоко́"},
		{"го'д", "год"}, // one vowel: no mark
		{"ещё'", "ещё"}, // ё carries the stress
		{"конфере'нц-за'л", "конфере́нц-за́л"}, // a compound keeps both marks
		{"по-ру'сски", "по-ру́сски"},
		{"в'", "в"}, // a mark after a consonant goes
		{"Москва'", "Москва́"},
	} {
		if got := stressed(c.src, &stressStats{}); got != c.want {
			t.Errorf("stressed(%q) = %q, want %q", c.src, got, c.want)
		}
	}
}

func TestCleanForm(t *testing.T) {
	for _, c := range []struct {
		src, want string
		ok        bool
	}{
		{"(до'лжною)", "до'лжною", true},
		{"[[са'мый]] [[лени'вый]]", "са'мый лени'вый", true},
		{"псѝхоневропато'лог", "психоневропато'лог", true}, // a grave beside an apostrophe is secondary stress
		{"поднакопѝть", "поднакопи'ть", true},              // alone, it is the stress
		{"поднакопи\u0300ть", "поднакопи'ть", true},        // the combining grave too
		{"ме`жплане'тен", "межплане'тен", true},
		{"квалифици'рованa", "", false}, // a Latin a
		{"_устар._застона'ю", "", false},
		{"серёг=>", "", false},
		{"адзін", "", false}, // і is not Russian
		{"", "", false},
	} {
		got, ok := cleanForm(c.src)
		if got != c.want || ok != c.ok {
			t.Errorf("cleanForm(%q) = %q, %v, want %q, %v", c.src, got, ok, c.want, c.ok)
		}
	}
}

func TestHeadword(t *testing.T) {
	for _, c := range []struct{ bare, accented, written, stress string }{
		{"молоко", "молоко'", "молоко", "молоко́"},
		{"падёж", "паде'ж", "падёж", "падёж"},     // ё put back, its mark goes
		{"маркёр", "ма'ркер", "маркёр", "маркёр"}, // the columns disagree: the bare form, unmarked
		{"неметчина", "Неме'тчина", "Неметчина", "Неме́тчина"},
		{"замок", "замо'к", "замок", "замо́к"},
	} {
		w, s := headword(c.bare, c.accented, &stressStats{})
		if w != c.written || s != c.stress {
			t.Errorf("headword(%q, %q) = %q, %q, want %q, %q", c.bare, c.accented, w, s, c.written, c.stress)
		}
	}
}

func TestReadOverrides(t *testing.T) {
	ov, err := readOverrides("testdata/stress-overrides.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if fix := ov.stress["noun\tма'ркер"]; fix.stress != "ма́ркер" || fix.written != "маркер" {
		t.Errorf("override = %+v", fix)
	}
	if ov.remove["other\tперебо'рот"] == "" {
		t.Errorf("removals = %v", ov.remove)
	}
	if _, err := readOverrides("stress-overrides.tsv"); err != nil {
		t.Errorf("the committed overrides: %v", err)
	}
}
