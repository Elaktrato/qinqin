package courses

import "testing"

func TestBopomofoOf(t *testing.T) {
	for _, c := range []struct{ in, lang, want string }{
		{"jīntiān xīngqīyī.", "zh", "ㄐㄧㄣ ㄊㄧㄢ ㄒㄧㄥ ㄑㄧ ㄧ"},
		{"nǐ hǎo!", "zh", "ㄋㄧˇ ㄏㄠˇ"},
		{"dì-yī", "zh", "ㄉㄧˋ ㄧ"},
		{"māma", "zh", "ㄇㄚ ˙ㄇㄚ"},
		{"ma?", "zh", "˙ㄇㄚ"},
		{"yí ge rén", "zh", "ㄧˊ ˙ㄍㄜ ㄖㄣˊ"},
		{"mā", "ja", ""},
		{"", "zh", ""},
		{"hello world", "zh", ""},
	} {
		if got := bopomofoOf(c.in, c.lang); got != c.want {
			t.Errorf("bopomofoOf(%q, %s) = %q, want %q", c.in, c.lang, got, c.want)
		}
	}
}
