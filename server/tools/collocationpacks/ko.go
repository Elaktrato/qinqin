package main

import (
	"bufio"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"strings"

	"qinqin/internal/collocations"
)

// Korean collocations come from the phrase examples (용례 of type 구) of the Basic Korean Dictionary (한국어기초사전,
// krdict, the NIKL export the Korean packs are built from): krdict gives most senses a few short phrases with the word
// in its dictionary form (손을 빌리다, 의견을 밝히다, 치열한 첩보전). A collocation is a phrase example of a word entry
// (단어) of a content part of speech that:
//   - is two words (어절) of Hangul, without punctuation besides a final full stop,
//   - holds the head word once, as one of the two words: the word itself, or for a noun the noun and a particle
//     (의견을, 서랍에),
//   - the other word is the partner; before a verb or adjective, its particle is dropped when what is left is a noun
//     of krdict (손을 빌리다: 손).
// Each phrase is also listed under its partner when the partner is a word of krdict.

// koParticles are the particles a noun takes in krdict's phrases, longest first.
var koParticles = []string{"에게서", "으로서", "에다가", "에서", "에게", "한테", "으로", "까지", "부터", "처럼", "보다", "이랑",
	"로서", "에다", "하고", "께서", "마저", "조차", "이나", "이", "가", "을", "를", "은", "는", "에", "로", "와", "과", "의",
	"도", "만", "께", "랑", "나"}

// koPos are the parts of speech kept, and whether each is a noun (takes particles).
var koPos = map[string]bool{"명사": true, "대명사": true, "수사": true, "의존 명사": true, "동사": false, "형용사": false,
	"부사": false, "관형사": false}

var koTextRe = regexp.MustCompile(`^[가-힣]+ [가-힣]+$`)

type koEntry struct {
	Feats  []feat `xml:"feat"`
	Lemmas []struct {
		Feats []feat `xml:"feat"`
	} `xml:"Lemma"`
	Senses []struct {
		Examples []struct {
			Feats []feat `xml:"feat"`
		} `xml:"SenseExample"`
	} `xml:"Sense"`
}

type feat struct {
	Att string `xml:"att,attr"`
	Val string `xml:"val,attr"`
}

func featVal(fs []feat, att string) string {
	for _, f := range fs {
		if f.Att == att {
			return strings.TrimSpace(f.Val)
		}
	}
	return ""
}

// readKo reads the krdict export files.
func readKo(in buildInput) (*extraction, error) {
	ex := newExtraction()
	nouns := map[string]bool{}
	heads := map[string]bool{}
	type example struct {
		head, text string
		noun       bool
	}
	var found []example
	err := in.each(func(r io.Reader) error {
		cs := &controlStripper{r: r}
		d := xml.NewDecoder(bufio.NewReader(cs))
		d.Strict = true
		for {
			tok, err := d.Token()
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
			se, ok := tok.(xml.StartElement)
			if !ok || se.Name.Local != "LexicalEntry" {
				continue
			}
			var e koEntry
			if err := d.DecodeElement(&e, &se); err != nil {
				return err
			}
			if featVal(e.Feats, "lexicalUnit") != "단어" || len(e.Lemmas) == 0 {
				continue
			}
			noun, ok := koPos[featVal(e.Feats, "partOfSpeech")]
			word := featVal(e.Lemmas[0].Feats, "writtenForm")
			if !ok || !koTextRe.MatchString(word+" 가") {
				continue
			}
			ex.entries++
			heads[word] = true
			if noun {
				nouns[word] = true
			}
			for _, s := range e.Senses {
				for _, x := range s.Examples {
					if featVal(x.Feats, "type") != "구" {
						continue
					}
					ex.seen++
					found = append(found, example{word, featVal(x.Feats, "example"), noun})
				}
			}
		}
	})
	if err != nil {
		return nil, err
	}
	// noun splits a word into a krdict noun and its particle ("", "" when it is none).
	noun := func(w string) (string, string) {
		if nouns[w] {
			return w, ""
		}
		for _, p := range koParticles {
			if n, ok := strings.CutSuffix(w, p); ok && nouns[n] {
				return n, p
			}
		}
		return "", ""
	}
	type kept struct {
		row         collocations.Row
		headSurface string
	}
	var under []kept
	for _, x := range found {
		text := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(x.text), "."))
		if !koTextRe.MatchString(text) {
			ex.drop("not two words of Hangul")
			continue
		}
		words := strings.Fields(text)
		at := -1
		for i, w := range words {
			n, _ := noun(w)
			if w == x.head || (x.noun && n == x.head) {
				if at >= 0 {
					at = -2
					break
				}
				at = i
			}
		}
		if at < 0 {
			ex.drop("the head word not once in it")
			continue
		}
		other := words[1-at]
		partner := other
		if !x.noun && at == 1 {
			if n, _ := noun(other); n != "" {
				partner = n // 손을 빌리다: 손
			}
		}
		row := collocations.Row{Word: x.head, Phrase: text, Partner: partner}
		ex.add(row, "phrase example")
		if heads[partner] && partner != x.head {
			under = append(under, kept{row, words[at]})
		}
	}
	for _, k := range under {
		surface := k.headSurface
		if n, _ := noun(surface); n == k.row.Word {
			surface = n // 의견을 밝히다 under 밝히다: 의견
		}
		ex.add(collocations.Row{Word: k.row.Partner, Phrase: k.row.Phrase, Partner: surface}, underPartner)
	}
	return ex, nil
}

// controlStripper drops the C0 control characters other than tab, line feed and carriage return (krdict's export
// holds stray ones that a strict XML parser refuses). Bytewise is safe: no UTF-8 continuation byte is below 0x80.
type controlStripper struct {
	r io.Reader
}

func (c *controlStripper) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	j := 0
	for i := 0; i < n; i++ {
		if b := p[i]; b >= 0x20 || b == '\t' || b == '\n' || b == '\r' {
			p[j] = b
			j++
		}
	}
	return j, err
}
