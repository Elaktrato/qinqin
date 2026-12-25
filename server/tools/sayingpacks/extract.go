package main

import (
	"cmp"
	"encoding/json"
	"io"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"qinqin/internal/sayings"
	"qinqin/tools/internal/packkit"
)

// kEntry is the part of one entry of a kaikki.org extract of English
// Wiktionary that a saying is made from.
type kEntry struct {
	Word      string   `json:"word"`
	LangCode  string   `json:"lang_code"`
	Pos       string   `json:"pos"`
	Redirects []string `json:"redirects"`
	Senses    []kSense `json:"senses"`
	Forms     []struct {
		Form string     `json:"form"`
		Tags []string   `json:"tags"`
		Ruby [][]string `json:"ruby"`
	} `json:"forms"`
	Sounds []struct {
		ZhPron string   `json:"zh_pron"`
		Other  string   `json:"other"`
		Tags   []string `json:"tags"`
	} `json:"sounds"`
	EtymologyText      string `json:"etymology_text"`
	EtymologyTemplates []struct {
		Name string            `json:"name"`
		Args map[string]string `json:"args"`
	} `json:"etymology_templates"`
	EtymologyExamples []struct {
		Translation string `json:"translation"`
	} `json:"etymology_examples"`
	Translations []json.RawMessage `json:"translations"`
	Descendants  []json.RawMessage `json:"descendants"`
}

type kSense struct {
	Glosses    []string `json:"glosses"`
	Tags       []string `json:"tags"`
	Categories []struct {
		Name string `json:"name"`
	} `json:"categories"`
	Examples []struct {
		Text        string   `json:"text"`
		Translation string   `json:"translation"`
		English     string   `json:"english"`
		Type        string   `json:"type"`
		Tags        []string `json:"tags"`
	} `json:"examples"`
}

func (s kSense) has(tag string) bool { return slices.Contains(s.Tags, tag) }

func (s kSense) inCategory(suffixes ...string) bool {
	for _, c := range s.Categories {
		for _, suf := range suffixes {
			if strings.HasSuffix(c.Name, suf) {
				return true
			}
		}
	}
	return false
}

// dialectTags mark a Chinese sense that is not Mandarin (or Classical
// Chinese, which Mandarin learners meet in chengyu).
var dialectTags = []string{"Cantonese", "Hokkien", "Teochew", "Hakka", "Min", "Wu", "Xiang", "Gan", "Jin", "Taiwanese-Hokkien", "Shanghainese", "Puxian-Min"}

// skipTags mark a sense that is no meaning of its own (a form of another
// word) or not for a learner (a misspelling, an obsolete sense).
var skipTags = []string{"form-of", "alt-of", "misspelling", "obsolete", "archaic", "no-gloss"}

// rudeTags mark a vulgar or offensive sense: the saying is labelled rude.
var rudeTags = []string{"vulgar", "offensive", "derogatory", "slur", "ethnic"}

// A saying with its order key.
type candidate struct {
	s     sayings.Saying
	score float64
}

// extraction is what one read of an extract gives.
type extraction struct {
	lines, entries int
	badLines       []string
	byKind         map[string]int
	literal        map[string]int // sayings with a literal meaning, by kind
	examples       int
	cands          []candidate
	redirects      map[string][]string // zh: page title → the spellings that redirect to it (simplified, variants)
}

var (
	litRe       = regexp.MustCompile(`(?i)\bliterally,?:?\s*[“"‘]([^”"’]{2,200})[”"’]`)
	glossLitRe  = regexp.MustCompile(`(?i)\s*\((?:lit\.|literally):?\s*[“"‘]?([^)“”"]{2,200}?)[”"’]?\)`)
	derivedFrom = regexp.MustCompile(`^(?:From|Univerbation of|Compound of)\b[^.]*\+`)
	sentenceEnd = regexp.MustCompile(`([.!?])\s+`)
	parenTail   = regexp.MustCompile(`\s*\([^)]*\)$`)
)

func read(r io.Reader, language string) (*extraction, error) {
	ex := &extraction{byKind: map[string]int{}, literal: map[string]int{}, redirects: map[string][]string{}}
	lines, err := packkit.EachLine(r, func(b []byte, n int) error {
		var e kEntry
		if err := json.Unmarshal(b, &e); err != nil {
			packkit.KeepBadLine(&ex.badLines, b, n, err)
			return nil
		}
		if e.LangCode != language && !(language == "zh" && e.LangCode == "zh") {
			return nil
		}
		ex.entries++
		if e.Pos == "soft-redirect" {
			if language == "zh" && len(e.Redirects) == 1 && e.Redirects[0] != e.Word {
				ex.redirects[e.Redirects[0]] = append(ex.redirects[e.Redirects[0]], e.Word)
			}
			return nil
		}
		if c, ok := saying(e, language, len(b)); ok {
			ex.cands = append(ex.cands, c)
		}
		return nil
	})
	ex.lines = lines
	if err != nil {
		return nil, err
	}
	return ex, nil
}

// kept is the sayings in pack order: the most notable first, each text
// once (a page with several entries of one saying gives the first).
func (ex *extraction) kept(language string) []sayings.Saying {
	for i := range ex.cands {
		c := &ex.cands[i]
		if rs := ex.redirects[c.s.Text]; len(rs) > 0 && language == "zh" {
			simp := simplifiedOf(c.s.Text, rs)
			c.s.Variants = append(append([]string{c.s.Text}, c.s.Variants...), rs...)
			c.s.Text = simp
		}
	}
	slices.SortStableFunc(ex.cands, func(a, b candidate) int {
		return cmp.Or(cmpBool(a.s.Rude, b.s.Rude), cmp.Compare(b.score, a.score), cmp.Compare(len(a.s.Text), len(b.s.Text)), strings.Compare(a.s.Text, b.s.Text))
	})
	seen := map[string]bool{}
	var out []sayings.Saying
	for _, c := range ex.cands {
		if seen[c.s.Text] {
			continue
		}
		c.s.Variants = slices.DeleteFunc(slices.Compact(c.s.Variants), func(v string) bool { return v == c.s.Text })
		if len(c.s.Variants) > sayings.MaxVariants {
			c.s.Variants = c.s.Variants[:sayings.MaxVariants]
		}
		if c.s.Validate() != nil {
			continue
		}
		seen[c.s.Text] = true
		out = append(out, c.s)
		ex.byKind[c.s.Kind]++
		if c.s.Literal != "" {
			ex.literal[c.s.Kind]++
		}
		if len(c.s.Examples) > 0 {
			ex.examples++
		}
	}
	return out
}

// cmpBool orders false before true.
func cmpBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

// simplifiedOf picks the simplified spelling of a Chinese page title among
// the spellings that redirect to it: the one of the same length that
// differs from it in the most characters (an alternative traditional form
// differs in one or two, the simplified form in every simplified
// character), else the first.
func simplifiedOf(title string, redirects []string) string {
	t := []rune(title)
	best, most := redirects[0], -1
	for _, r := range redirects {
		rr := []rune(r)
		if len(rr) != len(t) {
			continue
		}
		diff := 0
		for i := range rr {
			if rr[i] != t[i] {
				diff++
			}
		}
		if diff > most {
			best, most = r, diff
		}
	}
	return best
}

// saying makes a saying of an entry, or says it is none.
func saying(e kEntry, language string, size int) (candidate, bool) {
	text := packkit.CleanText(e.Word)
	if text == "" || len(text) > sayings.MaxTextBytes {
		return candidate{}, false
	}
	kind, senses := kindOf(e, language, text)
	if kind == "" {
		return candidate{}, false
	}
	s := sayings.Saying{Text: text, Kind: kind}
	for _, sn := range senses {
		for _, g := range sn.Glosses[len(sn.Glosses)-1:] {
			g = packkit.CleanText(g)
			if m := glossLitRe.FindStringSubmatch(g); m != nil {
				if s.Literal == "" {
					s.Literal = strings.TrimSpace(m[1])
				}
				g = strings.TrimSpace(glossLitRe.ReplaceAllString(g, ""))
			}
			g = strings.TrimSuffix(g, ".")
			if g != "" && len(g) <= sayings.MaxMeaningBytes && !slices.Contains(s.Meanings, g) && len(s.Meanings) < sayings.MaxMeanings {
				s.Meanings = append(s.Meanings, g)
			}
		}
		for _, x := range sn.Examples {
			if len(s.Examples) == sayings.MaxExamples {
				break
			}
			if x.Type == "quotation" || slices.Contains(x.Tags, "Traditional-Chinese") {
				continue
			}
			ex := sayings.Example{Text: packkit.CleanText(x.Text), Translation: packkit.CleanText(cmp.Or(x.Translation, x.English))}
			if ex.Text == "" || len(ex.Text) > sayings.MaxExampleBytes || len(ex.Translation) > sayings.MaxExampleBytes {
				continue
			}
			if language != "en" && ex.Translation == "" {
				continue
			}
			s.Examples = append(s.Examples, ex)
		}
	}
	if len(s.Meanings) == 0 {
		return candidate{}, false
	}
	if lit := literalOf(e); lit != "" {
		s.Literal = lit
	}
	if len(s.Literal) > sayings.MaxLiteralBytes || strings.EqualFold(s.Literal, s.Meanings[0]) {
		s.Literal = ""
	}
	s.Reading = readingOf(e, language, text)
	s.Origin = originOf(e, language)
	for _, f := range e.Forms {
		if slices.Contains(f.Tags, "alternative") && language != "ja" {
			if v := packkit.CleanText(f.Form); v != "" && v != text {
				s.Variants = append(s.Variants, v)
			}
		}
	}
	if slices.ContainsFunc(senses, func(sn kSense) bool { return slices.ContainsFunc(rudeTags, sn.has) }) {
		s.Rude = true
	}
	score := 2*float64(min(len(e.Translations), 20)) + 2*float64(min(len(e.Descendants), 20)) + 3*float64(len(s.Examples)) + math.Log2(float64(size))
	if s.Literal != "" {
		score += 2
	}
	return candidate{s: s, score: score}, true
}

// kindOf is the kind of saying an entry is, with the senses that make it
// one; "" when it is none.
func kindOf(e kEntry, language, text string) (string, []kSense) {
	keep := func(pick func(kSense) bool) []kSense {
		var out []kSense
		for _, s := range e.Senses {
			if len(s.Glosses) == 0 || slices.ContainsFunc(skipTags, s.has) {
				continue
			}
			if language == "zh" && slices.ContainsFunc(dialectTags, s.has) && !s.has("Mandarin") {
				continue
			}
			if pick(s) {
				out = append(out, s)
			}
		}
		return out
	}
	all := func(kSense) bool { return true }
	switch language {
	case "zh":
		if e.Pos != "phrase" && e.Pos != "proverb" {
			return "", nil
		}
		if ss := keep(func(s kSense) bool { return s.inCategory(" chengyu") }); len(ss) > 0 {
			return sayings.KindChengyu, ss
		}
		if ss := keep(func(s kSense) bool { return e.Pos == "proverb" || s.inCategory(" proverbs") }); len(ss) > 0 {
			return sayings.KindProverb, ss
		}
		return "", nil
	case "ja":
		yoji := slices.ContainsFunc(e.EtymologyTemplates, func(t struct {
			Name string            `json:"name"`
			Args map[string]string `json:"args"`
		}) bool {
			return t.Name == "ja-yojijukugo"
		})
		if ss := keep(func(s kSense) bool { return yoji || s.inCategory("Japanese yojijukugo") }); len(ss) > 0 && utf8.RuneCountInString(text) == 4 {
			return sayings.KindYojijukugo, ss
		}
	}
	if e.Pos == "proverb" {
		if ss := keep(all); len(ss) > 0 {
			return sayings.KindProverb, ss
		}
		return "", nil
	}
	if e.Pos == "name" || e.Pos == "character" || slices.Contains(packkit.SkippedPos, e.Pos) {
		return "", nil
	}
	multi := strings.Contains(text, " ") || language == "ja" && utf8.RuneCountInString(text) >= 3
	if !multi {
		return "", nil
	}
	if language == "en" && !englishIdiomShape(e, text) {
		return "", nil
	}
	if ss := keep(func(s kSense) bool { return s.has("idiomatic") }); len(ss) > 0 {
		return sayings.KindIdiom, ss
	}
	return "", nil
}

// englishIdiomShape: English Wiktionary tags many phrasal verbs (break up)
// and compound nouns (heat wave) idiomatic; an English idiom is a phrase,
// an adjective, adverb or interjection of several words, or a verb or noun
// of at least three words (kick the bucket, red tape is left out), never a
// phrasal verb.
func englishIdiomShape(e kEntry, text string) bool {
	for _, s := range e.Senses {
		if s.inCategory("phrasal verbs") || slices.ContainsFunc(s.Categories, func(c struct {
			Name string `json:"name"`
		}) bool {
			return strings.Contains(c.Name, "phrasal verbs")
		}) {
			return false
		}
	}
	switch e.Pos {
	case "verb", "noun":
		return len(strings.Fields(text)) >= 3
	}
	return true
}

// literalOf is what the saying says word for word: the etymology's {{lit}}
// template, else its "Literally, “…”".
func literalOf(e kEntry) string {
	for _, t := range e.EtymologyTemplates {
		if t.Name == "lit" || t.Name == "literally" {
			if v := packkit.CleanText(t.Args["1"]); v != "" {
				return strings.TrimSuffix(v, ".")
			}
		}
	}
	if m := litRe.FindStringSubmatch(e.EtymologyText); m != nil {
		return strings.TrimSuffix(packkit.CleanText(m[1]), ".")
	}
	return ""
}

// readingOf is the saying's pronunciation: Mandarin pinyin, the kana of
// the Japanese ruby, the stressed Russian spelling; "" for the others.
func readingOf(e kEntry, language, text string) string {
	switch language {
	case "zh":
		// A proverb's clauses are written one sound each, in order; the
		// first run of plain Mandarin pinyin is the reading.
		var parts []string
		for _, s := range e.Sounds {
			plain := len(s.Tags) == 2 && slices.Contains(s.Tags, "Mandarin") && slices.Contains(s.Tags, "Pinyin")
			if s.ZhPron == "" || !plain {
				if len(parts) > 0 {
					break
				}
				continue
			}
			p := parenTail.ReplaceAllString(packkit.CleanText(s.ZhPron), "")
			if slices.Contains(parts, p) {
				break
			}
			parts = append(parts, p)
		}
		return strings.Join(parts, ", ")
	case "ja":
		for _, f := range e.Forms {
			if slices.Contains(f.Tags, "canonical") && len(f.Ruby) > 0 {
				var b strings.Builder
				rest := f.Form
				for _, r := range f.Ruby {
					if len(r) != 2 {
						continue
					}
					i := strings.Index(rest, r[0])
					if i < 0 {
						break
					}
					b.WriteString(rest[:i] + r[1])
					rest = rest[i+len(r[0]):]
				}
				b.WriteString(rest)
				if k := packkit.CleanText(b.String()); k != text {
					return k
				}
			}
		}
	case "ru":
		for _, f := range e.Forms {
			if slices.Contains(f.Tags, "canonical") {
				if v := packkit.CleanText(f.Form); v != text && strings.ReplaceAll(v, "\u0301", "") == text {
					return v
				}
			}
		}
	}
	return ""
}

// originOf is where the saying comes from: the sentences of its etymology
// that are not its literal meaning, a word-by-word split or a glossary
// label, with a Chinese story's translation; "" when nothing is left.
func originOf(e kEntry, language string) string {
	var keep []string
	for _, line := range strings.Split(e.EtymologyText, "\n") {
		for _, sent := range sentenceEnd.Split(sentenceEnd.ReplaceAllString(line, "$1\x00"), -1) {
			for _, p := range strings.Split(sent, "\x00") {
				p = packkit.CleanText(p)
				low := strings.ToLower(p)
				switch {
				case len(p) < 12, strings.HasPrefix(low, "literally"), strings.Contains(low, "literally, “"),
					strings.HasPrefix(low, "yojijukugo"), derivedFrom.MatchString(p), strings.HasPrefix(low, "sum of parts"),
					strings.HasPrefix(low, "see also"):
					continue
				}
				keep = append(keep, p)
			}
		}
	}
	out := strings.Join(keep, " ")
	if language == "zh" {
		for _, x := range e.EtymologyExamples {
			if t := packkit.CleanText(x.Translation); t != "" && len(out)+len(t)+3 <= 1200 {
				out = strings.TrimSpace(out + " — " + t)
				break
			}
		}
		out = strings.TrimPrefix(out, "— ")
	}
	if len(out) > sayings.MaxOriginBytes {
		return ""
	}
	return out
}
