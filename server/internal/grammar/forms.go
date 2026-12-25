package grammar

import (
	"context"
	"database/sql"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lang"
)

// The watch-out rule (#375, docs/contracts/journal/watch-out.json): a journal
// correction matches a grammar point when it introduces one of the point's
// forms, the grammar words its title names ("〜によると / 〜によれば",
// "ように: so that …", "只有……才……"). The rule is conservative: a form is at
// least MinFormRunes characters, it must start where the correction starts
// to differ from the quote, a form two points claim (not joined by sameAs)
// is nobody's, and of the forms one correction introduces, one contained in
// another gives way.

// MinFormRunes is the least number of characters of a form of language,
// its parts together: 3 where the script has kana (kana are syllables: two
// occur inside unrelated words, れる in 忘れる, ない in 少ない), 2 for Han (a
// character is a morpheme; one alone, 了 or 的, is everywhere).
func MinFormRunes(language string) int {
	if lang.ProfileOf(language).Kana {
		return 3
	}
	return 2
}

// PointTitle is a grammar point as the watch-out rule reads it: its key
// "<packId>:<lessonId>", its title and its sameAs points.
type PointTitle struct {
	Point  string   `json:"point"`
	Title  string   `json:"title"`
	SameAs []string `json:"sameAs,omitempty"`
}

var (
	// parenthetical drops a gloss: 〜に（time）, 末(に).
	parenthetical = regexp.MustCompile(`（[^）]*）|\([^)]*\)`)
	// alternatives separate the forms of one title.
	alternatives = regexp.MustCompile(`\s*(?:/|／| and |,|，|、|:|：|;|；)\s*`)
	// partBreaks separate the parts of one form: 〜ほど〜ない, 只有……才…….
	partBreaks = regexp.MustCompile(`[〜～…+\-.]+`)
)

// scriptOf is the script of the forms of a language: kana and kanji for a
// Han language with kana (Japanese), Han for the others (Chinese); nil for
// every other language, whose titles name no form.
func scriptOf(language string) func(rune) bool {
	p := lang.ProfileOf(language)
	switch {
	case p.Script == lang.ScriptHan && p.Kana:
		return func(r rune) bool {
			return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || r == 'ー' || r == '々'
		}
	case p.Script == lang.ScriptHan:
		return func(r rune) bool { return unicode.Is(unicode.Han, r) }
	}
	return nil
}

// Forms returns the forms a point's title names, each a list of parts in
// order, each form once; none for a language without a script rule.
func Forms(title, language string) [][]string {
	in := scriptOf(language)
	if in == nil {
		return nil
	}
	var out [][]string
	least := MinFormRunes(language)
	seen := map[string]bool{}
	for _, chunk := range alternatives.Split(parenthetical.ReplaceAllString(title, ""), -1) {
		for _, tok := range strings.Fields(chunk) {
			var parts []string
			for _, p := range partBreaks.Split(tok, -1) {
				if p != "" {
					parts = append(parts, p)
				}
			}
			if len(parts) == 0 || !allIn(parts, in) {
				continue
			}
			n := 0
			for _, p := range parts {
				n += utf8.RuneCountInString(p)
			}
			key := strings.Join(parts, "〜")
			if n < least || seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, parts)
		}
	}
	return out
}

func allIn(parts []string, in func(rune) bool) bool {
	for _, p := range parts {
		for _, r := range p {
			if !in(r) {
				return false
			}
		}
	}
	return true
}

// hasInOrder reports whether text holds every part, each after the last.
func hasInOrder(text string, parts []string) bool {
	for _, p := range parts {
		i := strings.Index(text, p)
		if i < 0 {
			return false
		}
		text = text[i+len(p):]
	}
	return true
}

type indexedForm struct {
	parts  []string
	joined string   // the parts written together, for the containment rule
	points []string // the points of the one group that claims it, sorted
}

// FormIndex holds the usable forms of the installed points of a language.
type FormIndex struct {
	forms []indexedForm
}

// NewFormIndex builds the index of points: points joined by sameAs (either
// direction, among these points) form one group; a form claimed by two
// groups is dropped.
func NewFormIndex(language string, points []PointTitle) *FormIndex {
	parent := map[string]string{}
	for _, p := range points {
		parent[p.Point] = p.Point
	}
	var find func(string) string
	find = func(x string) string {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	for _, p := range points {
		for _, s := range p.SameAs {
			if _, ok := parent[s]; ok {
				parent[find(s)] = find(p.Point)
			}
		}
	}
	members := map[string][]string{}
	for _, p := range points {
		root := find(p.Point)
		members[root] = append(members[root], p.Point)
	}
	type claim struct {
		parts []string
		roots map[string]bool
	}
	claims := map[string]*claim{}
	var order []string
	for _, p := range points {
		for _, f := range Forms(p.Title, language) {
			key := strings.Join(f, "〜")
			c := claims[key]
			if c == nil {
				c = &claim{parts: f, roots: map[string]bool{}}
				claims[key] = c
				order = append(order, key)
			}
			c.roots[find(p.Point)] = true
		}
	}
	ix := &FormIndex{}
	for _, key := range order {
		c := claims[key]
		if len(c.roots) != 1 {
			continue
		}
		var root string
		for r := range c.roots {
			root = r
		}
		ps := slices.Clone(members[root])
		slices.Sort(ps)
		ix.forms = append(ix.forms, indexedForm{parts: c.parts, joined: strings.Join(c.parts, ""), points: ps})
	}
	return ix
}

// changeStart is the byte offset in correction where it starts to differ
// from quote, after the longest common prefix.
func changeStart(quote, correction string) int {
	i := 0
	for i < len(correction) && i < len(quote) {
		r, n := utf8.DecodeRuneInString(correction[i:])
		q, m := utf8.DecodeRuneInString(quote[i:])
		if r != q || n != m {
			break
		}
		i += n
	}
	return i
}

// Match returns the points a correction matches, sorted: those whose form
// the correction introduces — it has the form and the quote has not (in
// order, every part), and one of the form's parts starts where the
// correction starts to differ from the quote (ています does not introduce
// います, わかった not かった) — except a form contained in another form
// the correction introduces.
func (ix *FormIndex) Match(quote, correction string) []string {
	at := correction[changeStart(quote, correction):]
	var hit []indexedForm
	for _, f := range ix.forms {
		if !hasInOrder(correction, f.parts) || hasInOrder(quote, f.parts) {
			continue
		}
		for _, p := range f.parts {
			if strings.HasPrefix(at, p) {
				hit = append(hit, f)
				break
			}
		}
	}
	var out []string
	for _, f := range hit {
		inner := false
		for _, g := range hit {
			if g.joined != f.joined && strings.Contains(g.joined, f.joined) {
				inner = true
				break
			}
		}
		if inner {
			continue
		}
		for _, p := range f.points {
			if !slices.Contains(out, p) {
				out = append(out, p)
			}
		}
	}
	slices.Sort(out)
	return out
}

// LoadFormIndex builds the index of the installed points of language.
func LoadFormIndex(ctx context.Context, sqlDB *sql.DB, language string) (*FormIndex, error) {
	packs, err := ListPacks(ctx, sqlDB, language)
	if err != nil {
		return nil, err
	}
	var points []PointTitle
	for _, p := range packs {
		for _, l := range p.Lessons {
			points = append(points, PointTitle{Point: p.PackID + ":" + l.ID, Title: l.Title, SameAs: l.SameAs})
		}
	}
	return NewFormIndex(language, points), nil
}

// Within returns the points whose form text holds (every part, in order),
// sorted, except a form contained in another form text holds: the lessons a
// sentence most likely uses, for Explain this sentence.
func (ix *FormIndex) Within(text string) []string {
	var hit []indexedForm
	for _, f := range ix.forms {
		if hasInOrder(text, f.parts) {
			hit = append(hit, f)
		}
	}
	var out []string
	for _, f := range hit {
		inner := false
		for _, g := range hit {
			if g.joined != f.joined && strings.Contains(g.joined, f.joined) {
				inner = true
				break
			}
		}
		if inner {
			continue
		}
		for _, p := range f.points {
			if !slices.Contains(out, p) {
				out = append(out, p)
			}
		}
	}
	slices.Sort(out)
	return out
}
