package feeds

import (
	"strings"
	"testing"
)

func TestLetterWords(t *testing.T) {
	for text, want := range map[string]int{
		"":                          0,
		"Heute schneit es.":         3,
		"d'água Rhein-Main – 2026":  2,
		"сло\u0301во и сло\u0301ва": 3,
		"Kaiser’s - Wort -Wort":     3,
		"今天下雪 und es schneit":       3,
		"123 45,6 % — !":            0,
	} {
		if got := letterWords(text); got != want {
			t.Errorf("letterWords(%q) = %d, want %d", text, got, want)
		}
	}
}

func TestExcerpt(t *testing.T) {
	for text, want := range map[string]bool{
		"Die Kinder spielen draußen.":                     false,
		"Die Kinder spielen draußen …":                    true,
		"Die Kinder spielen draußen [...]":                true,
		"Die Kinder spielen draußen (…)":                  true,
		"Дети играют на улице. Читать далее →":            true,
		"As crianças brincam lá fora. Leia mais »":        true,
		"Vaikai žaidžia lauke. Skaityti daugiau »":        true,
		"Apie tai kalbėsime plačiau.":                     false,
		"Kanak-kanak bermain di luar. Baca selanjutnya":   true,
		"今天北京下雪了。阅读全文":                                    true,
		"He said: \"read more books\", and then he left.": false,
		"Read more: the full report is out. It is long.":  false,
	} {
		if got := excerpt(text); got != want {
			t.Errorf("excerpt(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestDropRelatedLinks(t *testing.T) {
	keep := []string{
		"<p>Text ohne Links.</p>",
		`<p>Text mit <a href="/x">Link</a>.</p>`,
		// A list of facts, not of links.
		`<p>Text.</p><ul><li>Paris</li><li>Tiflis</li></ul>`,
		// A list of links inside the article, without a heading.
		`<p>Text.</p><ul><li><a href="/a">A</a></li></ul><p>Weiter.</p>`,
	}
	for _, s := range keep {
		if got := dropRelatedLinks(s); got != s {
			t.Errorf("dropRelatedLinks(%q) = %q", s, got)
		}
	}
	for in, want := range map[string]string{
		"<p>Текст.</p>\n  <h4>Читайте также</h4><ul><li><a href='https://x.example/a'><b>А</b> б</a></li><li><a href='/b'>Б</a></li></ul>\n": "<p>Текст.</p>",
		"<p>Текст.</p><h4>Что еще почитать</h4><ul><li><a href='/a'>А</a></li></ul>\n<p>Записала Кира</p>":                                   "<p>Текст.</p> <p>Записала Кира</p>",
		"<p>Texto.</p><ul> <li> <a href='/a'>A</a> </li> </ul> ": "<p>Texto.</p>",
	} {
		if got := dropRelatedLinks(in); strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("dropRelatedLinks(%q) = %q, want %q", in, got, want)
		}
	}
}
