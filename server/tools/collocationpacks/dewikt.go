package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/collocations"
)

// German collocations come from the "Charakteristische Wortkombinationen" of German Wiktionary's German entries
// (the pages-articles dump): lists of the word's typical phrases, the word in italics and its partner linked
// (''Entscheidung'' [[treffen]], [[falsch]]e ''Entscheidung''). A line is cut into items at commas, semicolons and
// slashes. An item is kept when, after its labels (''mit [[Verb]]:''), templates and brackets are dropped, it holds
// the word and exactly one partner: one linked word that is no function word (or, with no link, one plain word that
// is none), in at most deWords words. An item that is only a linked word borrows the phrase of the nearest item of its
// list that is kept, with its partner swapped (''Entscheidung'' [[treffen]], [[tragen]]: Entscheidung tragen). Each
// phrase is also listed under its partner when the partner is a German entry of the dump.

// deWords is the most words a phrase may have.
const deWords = 6

// deFunctionWords are partners that are no collocation: articles, pronouns, prepositions, particles.
var deFunctionWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`der die das den dem des ein eine einen einem einer eines kein keine keinen keinem
		keiner mein meine meinen meinem meiner sein seine seinen seinem seiner ihr ihre ihren ihrem ihrer unser unsere
		dein deine euer eure in im ins an am ans auf aus bei mit nach von vom vor zu zum zur über unter um durch für
		gegen ohne hinter neben zwischen seit bis als wie und oder nicht sich jemand jemanden jemandem jemandes etwas
		etw jmd jmdm jmdn es er sie wir man dieser diese dieses diesen diesem so sehr noch auch nur schon ganz mehr`) {
		deFunctionWords[w] = true
	}
}

var (
	deSectionRe = regexp.MustCompile(`(?m)^== *[^=\n]*\(\{\{Sprache\|([^}|]+)\}\}\) *==\s*$`)
	deBlockRe   = regexp.MustCompile(`\{\{Charakteristische Wortkombinationen\}\}\n((?::[^\n]*(?:\n|$))+)`)
	deNameRe    = regexp.MustCompile(`\{\{Wortart\|(Toponym|Vorname|Nachname|Eigenname|Abkürzung|Buchstabe|Zeichen|Symbol)\|`)
	deCommentRe = regexp.MustCompile(`(?s)<!--.*?-->|<ref[^>]*/>|(?s)<ref.*?</ref>|<[^>]+>`)
	deSenseRe   = regexp.MustCompile(`^:+\s*(\[[^\]]*\])?\s*`)
	deLabelRe   = regexp.MustCompile(`(?:mit\s+)?''[^']*?:''|''(?:mit|in)\s+\[\[[^\]]+\]\][^']*?:''|mit\s+''\[\[[^\]]+\]\][^']*?:''\s*`)
	deLinkRe    = regexp.MustCompile(`\[\[([^\]|]+)(?:\|([^\]]+))?\]\]([\p{L}]*)`)
	deItalicRe  = regexp.MustCompile(`''([^']+)''`)
)

type dePage struct {
	Title string `xml:"title"`
	NS    int    `xml:"ns"`
	Text  string `xml:"revision>text"`
}

// deItem is one phrase of a list: its text, the partner's lemma (the link target) and surface (as written in the
// text), the word's surface, and whether it is only a linked word.
type deItem struct {
	text, partner, surface, head string
	bare                         bool
	// linked: the partner is a link; ending is what the phrase writes after the link ("e" in [[falsch]]e). A bare
	// partner borrows only the phrase of a linked partner with its ending, so a list mixing verbs and adjectives
	// (Entscheidung [[treffen]], [[schwer]]e) never writes "Entscheidung schwere".
	linked bool
	ending string
}

// deRow is a phrase found under a word, with its partner's lemma (the link target, to list the phrase under the
// partner too) and the word as the phrase writes it (the partner of that second row).
type deRow struct {
	collocations.Row
	lemma, headSurface string
}

// readDe reads a German Wiktionary pages-articles dump.
func readDe(r io.Reader) (*extraction, error) {
	ex := newExtraction()
	titles := map[string]bool{}
	var found []deRow
	d := xml.NewDecoder(r)
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("dump: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "page" {
			continue
		}
		var p dePage
		if err := d.DecodeElement(&p, &se); err != nil {
			return nil, fmt.Errorf("dump: %w", err)
		}
		ex.lines++
		if p.NS != 0 {
			continue
		}
		body := germanSection(p.Text)
		if body == "" {
			continue
		}
		ex.entries++
		if deNameRe.MatchString(body) {
			continue
		}
		titles[p.Title] = true
		for _, m := range deBlockRe.FindAllStringSubmatch(body, -1) {
			for _, line := range strings.Split(strings.TrimRight(m[1], "\n"), "\n") {
				found = append(found, deLineRows(p.Title, line, ex)...)
			}
		}
	}
	for _, row := range found {
		ex.add(row.Row, "listed under the word")
	}
	for _, row := range found {
		if titles[row.lemma] && row.lemma != row.Word {
			ex.add(collocations.Row{Word: row.lemma, Phrase: row.Phrase, Partner: row.headSurface}, "under the partner")
		}
	}
	return ex, nil
}

// germanSection is the text of a page's German section (up to the next language section), or "".
func germanSection(text string) string {
	locs := deSectionRe.FindAllStringSubmatchIndex(text, -1)
	for i, l := range locs {
		if text[l[2]:l[3]] != "Deutsch" {
			continue
		}
		end := len(text)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		return text[l[1]:end]
	}
	return ""
}

// deLineRows is the phrases of one line of a word's list (see the comment at the top).
func deLineRows(title, line string, ex *extraction) []deRow {
	line = deCommentRe.ReplaceAllString(line, "")
	line = deSenseRe.ReplaceAllString(line, "")
	line = deLabelRe.ReplaceAllString(line, "")
	line = dropTemplates(line)
	line = dropBrackets(line)
	var out []deRow
	for _, group := range splitOutsideLinks(line, ';') {
		var items []deItem
		for _, part := range splitOutsideLinks(group, ',', '/') {
			ex.seen++
			it, why := deParseItem(title, part)
			if why != "" {
				ex.drop(why)
				continue
			}
			items = append(items, it)
		}
		for i, it := range items {
			if it.bare {
				frame := nearestFrame(items, i)
				if frame < 0 {
					ex.drop("a partner without the word")
					continue
				}
				f := items[frame]
				it.text = strings.Replace(f.text, f.surface, it.surface, 1)
				it.head = f.head
			}
			out = append(out, deRow{Row: collocations.Row{Word: title, Phrase: it.text, Partner: it.surface},
				lemma: it.partner, headSurface: it.head})
		}
	}
	return out
}

// nearestFrame is the index of the item a bare partner at i borrows its phrase from: the nearest one before it with
// the word and a linked partner of the same ending, else the nearest such after it, else -1.
func nearestFrame(items []deItem, i int) int {
	fits := func(j int) bool { return !items[j].bare && items[j].linked && items[j].ending == items[i].ending }
	for j := i - 1; j >= 0; j-- {
		if fits(j) {
			return j
		}
	}
	for j := i + 1; j < len(items); j++ {
		if fits(j) {
			return j
		}
	}
	return -1
}

// deLink is a linked partner candidate: its target and its text in the phrase.
type deLink struct{ lemma, surface, ending string }

// deParseItem reads one item, or says why it is none.
func deParseItem(title, part string) (deItem, string) {
	part = strings.TrimSpace(part)
	if part == "" {
		return deItem{}, "empty"
	}
	if strings.ContainsAny(part, "…=„“\"{}<>") || strings.Contains(part, "...") {
		return deItem{}, "an ellipsis, a gloss or markup"
	}
	// The word's occurrence: the first italic text without a link, else the title as a word (below).
	head := ""
	plain := deItalicRe.ReplaceAllStringFunc(part, func(m string) string {
		inner := strings.Trim(m, "'")
		if !strings.Contains(inner, "[[") && head == "" {
			head = strings.TrimSpace(inner)
		}
		return inner
	})
	plain = strings.ReplaceAll(plain, "'", "")
	var links []deLink
	text := deLinkRe.ReplaceAllStringFunc(plain, func(m string) string {
		sm := deLinkRe.FindStringSubmatch(m)
		target, shown := sm[1], sm[2]
		if i := strings.IndexByte(target, '#'); i >= 0 {
			target = target[:i]
		}
		target = strings.TrimSpace(target)
		if shown == "" {
			shown = target
		}
		surface := shown + sm[3]
		if !deFunctionWords[strings.ToLower(surface)] && !deFunctionWords[strings.ToLower(target)] && target != title {
			links = append(links, deLink{target, surface, sm[3]})
		}
		return surface
	})
	text = strings.Join(strings.Fields(text), " ")
	if text == "" || strings.ContainsAny(text, "[]|") {
		return deItem{}, "an ellipsis, a gloss or markup"
	}
	words := strings.Fields(text)
	if !slices.Contains(words, head) {
		head = ""
		for _, w := range words {
			if w == title {
				head = w
				break
			}
		}
	}
	if head == "" {
		if len(links) == 1 && len(words) == 1 && isWord(links[0].surface) {
			return deItem{text: text, partner: links[0].lemma, surface: links[0].surface, bare: true, ending: links[0].ending}, ""
		}
		return deItem{}, "no word in it"
	}
	if len(words) < 2 || len(words) > deWords {
		return deItem{}, "not 2 to 6 words"
	}
	switch len(links) {
	case 1:
		l := links[0]
		if !slices.Contains(words, l.surface) || l.surface == head || strings.Count(text, l.surface) != 1 || !isWord(l.surface) {
			return deItem{}, "the partner not one word of it"
		}
		return deItem{text: text, partner: l.lemma, surface: l.surface, head: head, linked: true, ending: l.ending}, ""
	case 0:
		var rest []string
		for _, w := range words {
			if w != head && !deFunctionWords[strings.ToLower(w)] {
				rest = append(rest, w)
			}
		}
		if len(rest) != 1 || strings.Count(text, rest[0]) != 1 || !isWord(rest[0]) {
			return deItem{}, "no single partner"
		}
		return deItem{text: text, partner: rest[0], surface: rest[0], head: head}, ""
	}
	return deItem{}, "more than one partner"
}

// isWord: letters only (a hyphen inside).
func isWord(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && r != '-' {
			return false
		}
	}
	return s != ""
}

// dropTemplates removes every {{...}} (nested ones too).
func dropTemplates(s string) string {
	var b strings.Builder
	depth := 0
	for i := 0; i < len(s); i++ {
		switch {
		case strings.HasPrefix(s[i:], "{{"):
			depth++
			i++
		case depth > 0 && strings.HasPrefix(s[i:], "}}"):
			depth--
			i++
		case depth == 0:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// dropBrackets removes every (...) (nested ones too): glosses, registers, optional words.
func dropBrackets(s string) string {
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch {
		case r == '(':
			depth++
		case r == ')' && depth > 0:
			depth--
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// splitOutsideLinks splits s at any of seps that is not inside [[...]].
func splitOutsideLinks(s string, seps ...rune) []string {
	var out []string
	depth, start := 0, 0
	for i, r := range s {
		switch {
		case strings.HasPrefix(s[i:], "[["):
			depth++
		case strings.HasPrefix(s[i:], "]]") && depth > 0:
			depth--
		case depth == 0 && slices.Contains(seps, r):
			out = append(out, s[start:i])
			start = i + utf8.RuneLen(r)
		}
	}
	return append(out, s[start:])
}
