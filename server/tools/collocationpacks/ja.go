package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"qinqin/internal/collocations"
)

// Japanese collocations come from JMdict's expressions (part of speech exp) that are a noun, を, が or に and a
// verb or adjective, both of them JMdict words of that part of speech: 電話を切る, 気が合う, 手に入れる. The noun's
// row hides the verb, the verb's row hides the noun. The reading is the expression's first kana reading, the meaning
// its first two English glosses.

// jaPattern splits an expression into its noun, particle and verb or adjective.
var jaPattern = regexp.MustCompile(`^(.+?)(を|が|に)(.+)$`)

type jmEntry struct {
	KEles []struct {
		KEb string `xml:"keb"`
	} `xml:"k_ele"`
	REles []struct {
		Reb string `xml:"reb"`
	} `xml:"r_ele"`
	Senses []struct {
		Pos     []string `xml:"pos"`
		Glosses []struct {
			Lang string `xml:"lang,attr"`
			Text string `xml:",chardata"`
		} `xml:"gloss"`
	} `xml:"sense"`
}

// jaKind is what a JMdict word may stand as in an expression: a noun, a verb or adjective, or neither.
type jaKind uint8

const (
	jaNoun jaKind = 1 << iota
	jaPred
)

// posKind is the kind of a JMdict part-of-speech entity (&n; &v5r; &adj-i; ...).
func posKind(pos string) jaKind {
	p := strings.Trim(pos, "&;")
	switch {
	case p == "n" || p == "pn" || p == "n-adv" || p == "n-t":
		return jaNoun
	case strings.HasPrefix(p, "v1") || strings.HasPrefix(p, "v5") || p == "vk" || p == "vs-i" || p == "vs-s" || p == "vz" ||
		p == "adj-i" || p == "adj-ix":
		return jaPred
	}
	return 0
}

type jaExpr struct {
	written, reading string
	glosses          []string
}

// readJa reads a JMdict XML file.
func readJa(r io.Reader) (*extraction, error) {
	ex := newExtraction()
	kinds := map[string]jaKind{}
	var exprs []jaExpr
	d := xml.NewDecoder(r)
	d.Strict = false
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("jmdict: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "entry" {
			continue
		}
		var e jmEntry
		if err := d.DecodeElement(&e, &se); err != nil {
			return nil, fmt.Errorf("jmdict: %w", err)
		}
		ex.entries++
		var kind jaKind
		isExp := false
		var glosses []string
		for _, s := range e.Senses {
			for _, p := range s.Pos {
				kind |= posKind(p)
				isExp = isExp || strings.Trim(p, "&;") == "exp"
			}
			for _, g := range s.Glosses {
				if (g.Lang == "" || g.Lang == "eng") && strings.TrimSpace(g.Text) != "" {
					glosses = append(glosses, strings.TrimSpace(g.Text))
				}
			}
		}
		var forms []string
		for _, k := range e.KEles {
			forms = append(forms, strings.TrimSpace(k.KEb))
		}
		for _, re := range e.REles {
			forms = append(forms, strings.TrimSpace(re.Reb))
		}
		for _, f := range forms {
			kinds[f] |= kind
		}
		if !isExp || len(e.REles) == 0 {
			continue
		}
		reading := strings.TrimSpace(e.REles[0].Reb)
		written := reading
		if len(e.KEles) > 0 {
			written = strings.TrimSpace(e.KEles[0].KEb)
		}
		exprs = append(exprs, jaExpr{written: written, reading: reading, glosses: glosses})
	}
	ex.seen = len(exprs)
	var nounRows, predRows []collocations.Row
	for _, x := range exprs {
		m := jaPattern.FindStringSubmatch(x.written)
		if m == nil {
			ex.drop("no noun + particle + verb")
			continue
		}
		noun, pred := m[1], m[3]
		if kinds[noun]&jaNoun == 0 || kinds[pred]&jaPred == 0 {
			ex.drop("its parts are not a JMdict noun and verb or adjective")
			continue
		}
		meaning := cleanMeaning(strings.Join(x.glosses[:min(2, len(x.glosses))], "; "))
		nounRows = append(nounRows, collocations.Row{Word: noun, Phrase: x.written, Partner: pred, Reading: x.reading, Meaning: meaning})
		predRows = append(predRows, collocations.Row{Word: pred, Phrase: x.written, Partner: noun, Reading: x.reading, Meaning: meaning})
	}
	for _, row := range nounRows {
		ex.add(row, "under the noun")
	}
	// A verb's rows after every noun's: a common verb (する, なる) takes hundreds; the noun's list is the useful one.
	slices.SortStableFunc(predRows, func(a, b collocations.Row) int { return strings.Compare(a.Word, b.Word) })
	for _, row := range predRows {
		ex.add(row, "under the verb or adjective")
	}
	return ex, nil
}
