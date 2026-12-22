package main

import (
	"slices"
	"strings"
	"testing"
)

// The shipped file parses: one line per verb, stressed forms, a reason each.
func TestAspectOverridesFile(t *testing.T) {
	fixes, err := readAspectOverrides(aspectOverridesTSV)
	if err != nil {
		t.Fatal(err)
	}
	if got := fixes["ви́деть"]; !slices.Equal(got, []string{"уви́деть"}) {
		t.Errorf("ви́деть = %q", got)
	}
	if got, ok := fixes["быть"]; !ok || len(got) != 0 {
		t.Errorf("быть = %q, %v; want no partner", got, ok)
	}
}

// A line replaces the verb's list, - empties it, and a line whose verb or
// partner the pack lacks changes nothing and is counted.
func TestAspectOverridesApply(t *testing.T) {
	fixes, err := readAspectOverrides("# c\nви́деть\tуви́деть\tpair\nуви́деть\tви́деть\tpair\nбыть\t-\tnone\nидти́\tпойти́\tpair\nспать\tвы́спаться\tpair\n")
	if err != nil {
		t.Fatal(err)
	}
	verb := func(stress, g string) dictLine {
		return dictLine{Key: stress + "|verb", Attrs: map[string]string{"grammar": g}}
	}
	lines := []dictLine{
		verb("ви́деть", `{"pos":"verb","aspect":"imperfective","aspectPartners":["зави́деть","уви́деть"]}`),
		verb("уви́деть", `{"pos":"verb","aspect":"perfective","aspectPartners":["ви́деть"]}`),
		verb("быть", `{"pos":"verb","aspect":"imperfective","aspectPartners":["побы́ть"]}`),
		verb("спать", `{"pos":"verb","aspect":"imperfective"}`),
		{Key: "ви́деть|noun", Attrs: map[string]string{}},
	}
	st := fixes.apply(lines)
	want := []string{
		`{"pos":"verb","aspect":"imperfective","aspectPartners":["уви́деть"]}`,
		`{"pos":"verb","aspect":"perfective","aspectPartners":["ви́деть"]}`,
		`{"pos":"verb","aspect":"imperfective"}`,
		`{"pos":"verb","aspect":"imperfective"}`,
	}
	for i, w := range want {
		if lines[i].Attrs["grammar"] != w {
			t.Errorf("%s: %s, want %s", lines[i].Key, lines[i].Attrs["grammar"], w)
		}
	}
	if st.applied != 3 || !slices.Equal(st.noVerb, []string{"идти́"}) || !slices.Equal(st.noTarget, []string{"спать → вы́спаться"}) {
		t.Errorf("stats = %+v", st)
	}
	if r := st.report(); !strings.Contains(r, "aspect partner lists from the teacher review: 3") || !strings.Contains(r, "спать → вы́спаться") {
		t.Errorf("report:\n%s", r)
	}
}

// Lines that are not one verb, its stressed partners and a reason are refused.
func TestReadAspectOverridesRefuses(t *testing.T) {
	for _, in := range []string{
		"ви́деть\tуви́деть\n",                 // no reason
		"видеть\tуви́деть\tno stress\n",       // verb without its stress
		"ви́деть\tувидеть\tno stress\n",       // partner without its stress
		"ви́деть\tуви́деть;уви́деть\ttwice\n", // a partner twice
		"ви́деть\tви́деть\titself\n",          // the verb itself
		"ви́деть\t-\ta\nви́деть\t-\tb\n",      // a verb twice
		"see\t-\tLatin\n", // not Russian
	} {
		if _, err := readAspectOverrides(in); err == nil {
			t.Errorf("%q: no error", in)
		}
	}
}
