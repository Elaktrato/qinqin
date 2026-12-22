package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode/utf8"
)

// Reasons filled.tsv lists a word for (D25), in the order it lists them after the filled words.
const (
	reasonFilled         = "filled"
	reasonBrazilOnly     = "held: only Brazilian meanings"
	reasonCheck          = "held: check word"
	reasonDroppedRude    = "dropped: rude word on a word that is not"
	reasonPortugalOnBR   = "dropped: Portugal line on a Brazilian word"
	reasonGender         = "dropped: another gender"
	reasonNoGloss        = "dropped: homograph with no gloss"
	reasonImpersonal     = "dropped: impersonal German verb"
	reasonHomographs     = "not filled: two entries"
	reasonMixed          = "read: mixed register"
	reasonPossibleBrazil = "read: possible Brazilian sense"
	reasonColloquial     = "read: colloquial word"
	reasonQualifier      = "read: unknown qualifier"
)

var reasonOrder = []string{reasonFilled, reasonBrazilOnly, reasonCheck, reasonDroppedRude, reasonPortugalOnBR, reasonGender,
	reasonNoGloss, reasonImpersonal, reasonHomographs, reasonMixed, reasonPossibleBrazil, reasonColloquial, reasonQualifier}

// listLine is one line of filled.tsv.
type listLine struct {
	reason, key, word, text, other string
}

// list records a line of filled.tsv once.
func (f *filler) list(reason string, l *lemma, word, key, text string) {
	other := ""
	if l != nil {
		var gs []string
		for i, s := range f.other[l] {
			if i == 3 {
				break
			}
			gs = append(gs, s.gloss)
		}
		other = strings.Join(gs, " | ")
	}
	f.listOther(reason, word, key, text, other)
}

// listOther records a line of filled.tsv once, with the given text in its last column.
func (f *filler) listOther(reason, word, key, text, other string) {
	x := listLine{reason, key, word, text, other}
	if !slices.Contains(f.listed, x) {
		f.listed = append(f.listed, x)
	}
}

// fillCheck is a line of fill-checks.tsv (D10): a word whose filled meaning must start with one of first; the words of
// brazil only with the Brazil label; the words of drop never.
type fillCheck struct {
	lang, word          string
	first, brazil, drop []string
}

// readFillChecks reads fill-checks.tsv: lang, word, first, brazil, drop (comma-separated lists), and a reason.
func readFillChecks(path string) ([]fillCheck, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<16)
	var out []fillCheck
	header := false
	list := func(s string) []string {
		var xs []string
		for _, x := range strings.Split(s, ",") {
			if x = strings.TrimSpace(x); x != "" {
				xs = append(xs, x)
			}
		}
		return xs
	}
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fs := strings.Split(line, "\t")
		if !header {
			if line != "lang\tword\tfirst\tbrazil\tdrop\treason" {
				return nil, fmt.Errorf("%s: line %d: want the header lang, word, first, brazil, drop, reason", path, n)
			}
			header = true
			continue
		}
		if len(fs) != 6 {
			return nil, fmt.Errorf("%s: line %d: want 6 tab-separated fields, got %d", path, n, len(fs))
		}
		c := fillCheck{lang: fs[0], word: strings.TrimSpace(fs[1]), first: list(fs[2]), brazil: list(fs[3]), drop: list(fs[4])}
		if (c.lang != "de" && c.lang != "en") || c.word == "" || len(c.first) == 0 || strings.TrimSpace(fs[5]) == "" {
			return nil, fmt.Errorf("%s: line %d: want lang de or en, a word, the first meanings and a reason", path, n)
		}
		out = append(out, c)
	}
	return out, sc.Err()
}

// labelRegister is the strongest register a gloss's leading label names ("(vulgar, figuratively) mess"), or -1.
func labelRegister(gloss string) int {
	if !strings.HasPrefix(gloss, "(") {
		return -1
	}
	i := strings.Index(gloss, ")")
	if i < 0 {
		return -1
	}
	words := strings.FieldsFunc(strings.ToLower(gloss[1:i]), func(r rune) bool { return r == ',' || r == ';' || r == ' ' })
	return registerOf(words, words)
}

var colloquialWords = []string{"colloquial", "informal", "slang", "umgangssprachlich", "ugs.", "salopp", "slang"}

func colloquialLabel(gloss string) bool {
	i := strings.Index(gloss, ")")
	if !strings.HasPrefix(gloss, "(") || i < 0 {
		return false
	}
	l := strings.ToLower(gloss[1:i])
	return slices.ContainsFunc(colloquialWords, func(w string) bool { return strings.Contains(l, w) })
}

// Register of a Portuguese word, from its meanings in the other language (D1).
const (
	regUnknown = iota // no meanings, or some rude and some not
	regNone           // none rude
	regAll            // all rude
)

func (f *filler) register(l *lemma) (kind, first int) {
	other := f.other[l]
	if len(other) == 0 {
		return regUnknown, -1
	}
	rude := 0
	for _, s := range other {
		if labelRegister(s.gloss) >= 0 {
			rude++
		}
	}
	switch rude {
	case 0:
		return regNone, -1
	case len(other):
		return regAll, labelRegister(other[0].gloss)
	}
	return regUnknown, -1
}

// apply gives every entry its meanings from the tables, in order (D1, D6, D7, D10, D22, D23).
func (f *filler) apply() {
	labels := enLabels
	if f.lang == "de" {
		labels = deLabels
	}
	for _, l := range f.order {
		// Identical meanings are one (D18): their labels only when all lines agree.
		var cs []fillCand
		for _, c := range f.cands[l] {
			i := slices.IndexFunc(cs, func(x fillCand) bool { return x.gloss == c.gloss })
			if i < 0 {
				cs = append(cs, c)
				continue
			}
			x := &cs[i]
			if x.variety != c.variety {
				x.variety = ""
			}
			x.lineReg, x.headReg = strongest(x.lineReg, c.lineReg), strongest(x.headReg, c.headReg)
			x.group, x.weight, x.place, x.order = min(x.group, c.group), max(x.weight, c.weight), min(x.place, c.place), min(x.order, c.order)
		}
		// A Brazilian word: every meaning Brazilian; a line that says Portugal is dropped (D6).
		if l.variety == varietyBR {
			kept := cs[:0]
			for _, c := range cs {
				if c.variety == varietyPT {
					f.list(reasonPortugalOnBR, l, l.word, l.key, c.gloss)
					continue
				}
				c.variety = varietyBR
				kept = append(kept, c)
			}
			cs = kept
		}
		// The register of the Portuguese word (D1).
		kind, first := f.register(l)
		regs := make([]int, len(cs))
		kept := cs[:0]
		var keptRegs []int
		for i, c := range cs {
			switch kind {
			case regAll:
				regs[i] = first
			case regNone:
				regs[i] = c.lineReg
				if c.lineReg < 0 && c.headReg >= 0 {
					f.list(reasonDroppedRude, l, l.word, l.key, c.gloss)
					continue
				}
			default:
				regs[i] = strongest(c.lineReg, c.headReg)
			}
			kept, keptRegs = append(kept, c), append(keptRegs, regs[i])
		}
		cs, regs = kept, keptRegs
		if kind == regUnknown && slices.ContainsFunc(regs, func(r int) bool { return r >= 0 }) {
			f.list(reasonMixed, l, l.word, l.key, "")
		}
		// The check words (D10).
		firstOf := make([]bool, len(cs))
		if i := slices.IndexFunc(f.checks, func(c fillCheck) bool { return c.word == l.word }); i >= 0 {
			ck := f.checks[i]
			kept, keptRegs := cs[:0], regs[:0]
			var keptFirst []bool
			for j, c := range cs {
				if slices.Contains(ck.drop, c.base) {
					continue
				}
				if slices.Contains(ck.brazil, c.base) {
					c.variety = varietyBR
				}
				kept, keptRegs, keptFirst = append(kept, c), append(keptRegs, regs[j]), append(keptFirst, slices.Contains(ck.first, c.base))
			}
			cs, regs, firstOf = kept, keptRegs, keptFirst
			if !slices.Contains(firstOf, true) {
				f.list(reasonCheck, l, l.word, l.key, strings.Join(glosses(cs), " | "))
				continue
			}
		}
		// Only Brazilian meanings for a word with a sense of Portugal or of both countries in the other language (D7).
		if len(cs) > 0 && !slices.ContainsFunc(cs, func(c fillCand) bool { return c.variety != varietyBR }) &&
			slices.ContainsFunc(f.other[l], func(s sense) bool { return s.variety != varietyBR }) {
			f.list(reasonBrazilOnly, l, l.word, l.key, strings.Join(glosses(cs), " | "))
			continue
		}
		// Order (D22): check-word firsts, normal, dated or regional, Brazil-only, rude; then the German (English) rude words
		// first among rude ones, the sense's table length, the line's order.
		type ranked struct {
			c          fillCand
			reg, group int
		}
		var rs []ranked
		for i, c := range cs {
			g := c.group
			switch {
			case firstOf[i]:
				g = -1
			case regs[i] >= 0:
				g = 3
			case c.variety == varietyBR:
				g = 2
			}
			rs = append(rs, ranked{c, regs[i], g})
		}
		slices.SortStableFunc(rs, func(a, b ranked) int {
			ah, bh := a.c.headReg >= 0, b.c.headReg >= 0
			return cmp.Or(cmp.Compare(a.group, b.group), cmpBool(bh, ah), cmp.Compare(b.c.weight, a.c.weight),
				cmp.Compare(a.c.place, b.c.place), cmp.Compare(a.c.order, b.c.order))
		})
		var out []sense
		var shown []shownMeaning
		rude := -1
		for _, r := range rs {
			var parts []string
			if v, ok := labels[r.c.variety]; ok {
				parts = append(parts, v)
			}
			if r.reg >= 0 {
				parts = append(parts, registerWord(r.reg, f.lang))
			}
			g := r.c.gloss
			// A meaning that only repeats one before it (round 2; #750).
			if repeatsEarlier(shown, shownMeaning{r.c.gloss, r.c.base, r.c.order}) {
				continue
			}
			if len(parts) > 0 {
				g = "(" + strings.Join(parts, ", ") + ") " + g
			}
			if utf8.RuneCountInString(g) > maxGlossRunes || slices.ContainsFunc(out, func(s sense) bool { return s.gloss == g }) {
				continue
			}
			if len(out) == maxFill {
				// The owner's rule (D23): a rude meaning keeps the last place rather than vanish.
				if r.reg >= 0 && rude < 0 {
					out[maxFill-1] = sense{g, r.c.variety}
					shown[maxFill-1] = shownMeaning{r.c.gloss, r.c.base, r.c.order}
					rude = maxFill - 1
				}
				f.st.cut++
				continue
			}
			if r.reg >= 0 && rude < 0 {
				rude = len(out)
			}
			out = append(out, sense{g, r.c.variety})
			shown = append(shown, shownMeaning{r.c.gloss, r.c.base, r.c.order})
		}
		if len(out) == 0 {
			continue
		}
		for _, s := range out {
			if labelRegister(s.gloss) >= 0 {
				f.st.rude++
			}
		}
		f.st.words++
		f.st.senses += len(out)
		if f.lang == "de" {
			l.de = out
		} else {
			l.en = out
		}
		f.filled = append(f.filled, l)
		f.list(reasonFilled, l, l.word, l.key, strings.Join(glosses2(out), " | "))
		// For the teachers' read (D9, D5): unlabelled meanings of a word with Brazilian and other senses; colloquial words.
		other := f.other[l]
		if slices.ContainsFunc(out, func(s sense) bool { return s.variety == "" }) &&
			slices.ContainsFunc(other, func(s sense) bool { return s.variety == varietyBR }) &&
			slices.ContainsFunc(other, func(s sense) bool { return s.variety != varietyBR }) {
			f.list(reasonPossibleBrazil, l, l.word, l.key, strings.Join(glosses2(out), " | "))
		}
		if len(other) > 0 && !slices.ContainsFunc(other, func(s sense) bool { return !colloquialLabel(s.gloss) }) {
			f.list(reasonColloquial, l, l.word, l.key, strings.Join(glosses2(out), " | "))
		}
	}
}

func strongest(a, b int) int {
	switch {
	case a < 0:
		return b
	case b < 0:
		return a
	}
	return min(a, b)
}

func cmpBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

func glosses(cs []fillCand) []string {
	var gs []string
	for _, c := range cs {
		gs = append(gs, c.gloss)
	}
	return gs
}

func glosses2(ss []sense) []string {
	var gs []string
	for _, s := range ss {
		gs = append(gs, s.gloss)
	}
	return gs
}

// filledHeader is filled.tsv's first line.
const filledHeader = "reason\tpair\tkey\tword\tmeanings\tother"

// filledTSV lists, for the teachers' read and the coverage command's "before", every word the fill gave meanings
// (reason filled) and the words held back, dropped or worth a read (D25), with each word's meanings in the other
// language.
func filledTSV(fills map[string]*filler) string {
	var b strings.Builder
	b.WriteString(filledHeader + "\n")
	for _, reason := range reasonOrder {
		for _, p := range []struct{ id, lang string }{{idMeaningEN, "en"}, {idMeaningDE, "de"}} {
			f := fills[p.lang]
			if f == nil {
				continue
			}
			for _, x := range f.listed {
				if x.reason == reason {
					fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\n", x.reason, p.id, x.key, x.word, tsvField(x.text), tsvField(x.other))
				}
			}
		}
	}
	return b.String()
}

// fillReport is REPORT.md's section on one fill.
func fillReport(id, what string, f *filler) string {
	s := f.st
	var b strings.Builder
	fmt.Fprintf(&b, "\n## %s: the fill from %s\n\n", id, what)
	fmt.Fprintf(&b, "- lines: %d (%d unreadable, %d of other languages); entries with a Portuguese translation: %d, translations: %d\n",
		s.lines, s.bad, s.otherLang, s.entries, s.translations)
	b.WriteString(badLinesLine("the extract", s.badLines))
	fmt.Fprintf(&b, "- translations of a word with meanings already (left out): %d; of no pt-words word: %d; of a word of another part of speech: %d; "+
		"of two entries of one form and part of speech (left out): %d; through another spelling to its headword: %d\n",
		s.hasMeaning, s.unknown, s.otherPos, s.ambiguous, s.viaSpelling)
	fmt.Fprintf(&b, "- left out: tables still to be checked %d, obsolete senses %d, another gender %d, homographs with no gloss %d, impersonal German verbs %d\n",
		s.checkTable, s.obsolete, s.gender, s.noGloss, s.impersonal)
	fmt.Fprintf(&b, "- without a gloss: the first sense of a word with one entry %d, a check word's first meaning %d; homographs told apart by the "+
		"table's English words %d; German pages moved to the homograph their German words mean %d\n", s.mainSense, s.checkSense, s.byEnglish, s.rejoined)
	fmt.Fprintf(&b, "- words filled: %d with %d meanings (labelled rude: %d); past %d per word: %d\n", s.words, s.senses, s.rude, maxFill, s.cut)
	counts := map[string]int{}
	for _, x := range f.listed {
		counts[x.reason]++
	}
	var parts []string
	for _, r := range reasonOrder {
		if counts[r] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", r, counts[r]))
		}
	}
	fmt.Fprintf(&b, "- filled.tsv: %s\n", strings.Join(parts, "; "))
	return b.String()
}

// shownMeaning is a filled meaning kept for a word: its gloss without labels, its German (English) word and the line
// of that word's entry in the extract.
type shownMeaning struct {
	gloss, base string
	entry       int
}

// repeatsEarlier reports whether a filled meaning c only repeats one kept before it: a word an earlier meaning's
// bracket names ("Scheiße (Kot)", then "Kot", round 2; "Frau (verheiratete Frau, Ehefrau)", then "Ehefrau"), or
// another sense of the same German (English) entry as an earlier meaning with a bracket (conta: "Konto (Bankwesen)",
// then "Konto (Buchhaltung)"; #750, the decks' review), or the bare word after one (Berlin (Hauptstadt …), then Berlin).
// A bracketed sense after the entry's bare word stays (merda: "Scheiße", then "Scheiße (etwas sehr Schlechtes)"), and
// so does a sense of another entry of the same word (banco: Bank the institute, Bank the seat).
func repeatsEarlier(before []shownMeaning, c shownMeaning) bool {
	bare := !strings.Contains(c.gloss, " (")
	for _, b := range before {
		_, bracket, ok := strings.Cut(b.gloss, " (")
		if b.entry == c.entry && b.base == c.base && (ok || bare) {
			return true
		}
		if !ok || !strings.HasSuffix(bracket, ")") {
			continue
		}
		for _, item := range strings.FieldsFunc(strings.TrimSuffix(bracket, ")"), func(r rune) bool { return r == ',' || r == ';' }) {
			if strings.TrimSpace(item) == c.base {
				return true
			}
		}
	}
	return false
}
