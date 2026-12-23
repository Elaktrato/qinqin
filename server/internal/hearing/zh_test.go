package hearing

import "testing"

// y and w only spell a final (yan is ian with no initial, wei is uei, said
// ui after an initial), so a syllable spelled with them lines up with one
// spelled with an initial: the hint names what differs.
func TestSplitZhSpellsOutYAndW(t *testing.T) {
	for in, want := range map[string]zhSyllable{
		"yi1":    {"", "i", '1'},
		"yin1":   {"", "in", '1'},
		"ying2":  {"", "ing", '2'},
		"ya1":    {"", "ia", '1'},
		"yan3":   {"", "ian", '3'},
		"yong3":  {"", "iong", '3'},
		"you3":   {"", "iu", '3'},
		"yu2":    {"", "ü", '2'},
		"yue4":   {"", "üe", '4'},
		"yuan2":  {"", "üan", '2'},
		"yun2":   {"", "ün", '2'},
		"wu3":    {"", "u", '3'},
		"wo3":    {"", "uo", '3'},
		"wan4":   {"", "uan", '4'},
		"wei4":   {"", "ui", '4'},
		"wen4":   {"", "un", '4'},
		"weng1":  {"", "ueng", '1'},
		"jiu3":   {"j", "iu", '3'},
		"gui4":   {"g", "ui", '4'},
		"lun2":   {"l", "un", '2'},
		"jun1":   {"j", "ün", '1'},
		"juan3":  {"j", "üan", '3'},
		"lü4":    {"l", "ü", '4'},
		"er2":    {"", "er", '2'},
		"zhang1": {"zh", "ang", '1'},
		"ng2":    {"", "ng", '2'},
		"hng5":   {"", "hng", '5'},
	} {
		if got, ok := splitZh(in); !ok || got != want {
			t.Errorf("splitZh(%q) = %+v %v, want %+v", in, got, ok, want)
		}
	}
}

func TestNasalTipSeesThroughShortenedFinals(t *testing.T) {
	for _, p := range [][2]string{{"un", "ueng"}, {"un", "ong"}, {"an", "ang"}, {"in", "ing"}} {
		if got := zhFinalTip(p[0], p[1]); got != "nasal" {
			t.Errorf("zhFinalTip(%q, %q) = %q, want nasal", p[0], p[1], got)
		}
	}
	if got := zhFinalTip("ün", "ong"); got != "" {
		t.Errorf("ün against ong: %q", got)
	}
}
