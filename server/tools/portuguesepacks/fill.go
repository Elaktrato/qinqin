package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

// The fill-in from translation tables (#742, Portuguese plan P4): German Wiktionary has far fewer Portuguese entries
// than English Wiktionary, so a Portuguese word with no German meaning takes the German words whose translation table
// lists it (Frühstück → Portugiesisch: pequeno-almoço gives pequeno-almoço "(Portugal) Frühstück"), and a word with no
// English meaning the English words whose table lists it, the same way. The rules are the teacher review's
// (REVIEW.md, "P4", decisions D1–D26; plan §8, P4 rulings):
//
//   - only a word with no meaning in the pair is filled (P4.1);
//   - a table line joins only the one full entry of its written form and part of speech, whole and in the same case;
//     another spelling's entry leads to its headword; of two entries, the one whose English meanings name an English
//     word of the German table's sense (U-Bahn: subway, so metro|noun|2), else none; a line whose gender is not the
//     entry's is left out; an entry without one gender shows the line's article ("(a capital) Hauptstadt"; D13);
//   - the meaning is the German (English) headword, with "sich" for a reflexive German sense (D19) and "to" before an
//     English verb (D21), and a short gloss of the sense in brackets when the word, counting every entry of its
//     spelling and part of speech, has senses the line does not name ("Bank (Geldinstitut)"; D16, D17); a line that
//     names the first sense of a German word with one entry has none (Zug for comboio, Tisch for mesa: the bare
//     headword reads in its main sense; Starter Q1); a line that would need one and has none usable is left out,
//     unless it names the first sense of an English word with one entry or a check word names the headword as its
//     first meaning;
//   - German senses marked veraltet are left out; veraltend, regional, Austrian and Swiss ones come after the others, the
//     last two marked behind ("Paradeiser (österreichisch)"; D20); "to be checked" tables are not read (D14);
//   - labels in front describe the Portuguese word: the table's Brazil/Portugal qualifier, Brasilien for every meaning of
//     a Brazilian word (D6), and one register label (D1, D4) taken from the word's meanings in the other language when
//     all of them are rude; when none is, a rude German (English) word is left out, unless the line itself marks the
//     Portuguese word so; fill-checks.tsv names words whose meaning must come first (D10);
//   - order: normal, then dated or regional, Brazil-only, rude; within a group the words whose sense has the longest
//     table first, then the order of the line (D22); at most five, one of them rude when any is (D23);
//   - filled.tsv lists every filled word and, by reason, what was held back, dropped or is worth a teacher's read (D25).

// maxFill is the most meanings a word takes from translation tables in one language (D23).
const maxFill = 5

// maxFillGloss is the longest sense gloss put in brackets (D17).
const maxFillGloss = 40

// tEntry is the part of an entry of German or English Wiktionary (in the edition's own language) the fill reads.
type tEntry struct {
	Word         string         `json:"word"`
	LangCode     string         `json:"lang_code"`
	Pos          string         `json:"pos"`
	Senses       []tSense       `json:"senses"`
	Translations []tTranslation `json:"translations"`
}

type tSense struct {
	Glosses    []string `json:"glosses"`
	SenseIndex string   `json:"sense_index"`
	Tags       []string `json:"tags"`
	RawTags    []string `json:"raw_tags"`
	FormOf     []kLink  `json:"form_of"`
}

// tTranslation is one line of a translation table: English Wiktionary's extracts name the language "code" in older
// versions and "lang_code" in newer ones.
type tTranslation struct {
	Word       string   `json:"word"`
	LangCode   string   `json:"lang_code"`
	Code       string   `json:"code"`
	Sense      string   `json:"sense"`
	SenseIndex string   `json:"sense_index"`
	Tags       []string `json:"tags"`
	RawTags    []string `json:"raw_tags"`
}

// Register labels, strongest first (D4): the tags and German raw labels that name each, and its word in each language.
var registers = []struct {
	en, de     string
	tags, raws []string
}{
	{"slur", "diskriminierend", []string{"slur", "ethnic-slur"}, []string{"diskriminierend", "rassistisch"}},
	{"vulgar", "vulgär", []string{"vulgar", "obscene"}, []string{"vulgär", "vulg.", "derb", "obszön"}},
	{"offensive", "beleidigend", []string{"offensive"}, []string{"beleidigend", "schimpfwort"}},
	{"derogatory", "abwertend", []string{"derogatory", "pejorative"}, []string{"abwertend", "abw.", "pejorativ"}},
}

// registerOf is the strongest register a tag list names (an index into registers), or -1.
func registerOf(tags, raw []string) int {
	for i, r := range registers {
		if slices.ContainsFunc(tags, func(t string) bool { return slices.Contains(r.tags, t) }) ||
			slices.ContainsFunc(raw, func(t string) bool { return slices.Contains(r.raws, strings.ToLower(strings.TrimSpace(t))) }) {
			return i
		}
	}
	return -1
}

func registerWord(i int, lang string) string {
	if lang == "de" {
		return registers[i].de
	}
	return registers[i].en
}

// Marks of a German sense that move or drop it (D20).
var (
	obsoleteTags = []string{"obsolete", "archaic"}
	obsoleteRaws = []string{"veraltet"}
	datedTags    = []string{"dated", "regional"}
	datedRaws    = []string{"veraltend", "regional"}
	regionTags   = []struct{ tag, word string }{{"Austrian", "österreichisch"}, {"Austria", "österreichisch"}, {"Swiss", "schweizerisch"}, {"Switzerland", "schweizerisch"}}
	// A regional word that is also colloquial says so behind it ("leiwand (österreichisch, umgangssprachlich)"; round 2).
	colloquialTags = []string{"colloquial", "informal"}
	colloquialRaws = []string{"umgangssprachlich", "ugs."}
	// impersonalTags: a German verb sense used only with "es" (es gibt) where the verb has personal senses too: its
	// headword alone would mislead (round 2); a verb that is impersonal in every sense (regnen) is its own meaning.
	impersonalTags = []string{"impersonal"}
	impersonalRaws = []string{"unpersönlich"}
	// checkTables: a sense text that names a table of translations still to be checked (D14).
	checkTables = regexp.MustCompile(`(?i)to be checked|zu prüfen|zu überprüfen`)
	// englishModals take no "to" (D21).
	englishModals = []string{"can", "could", "may", "might", "must", "shall", "should", "will", "would", "ought"}
	// knownQualifiers are the line marks the fill reads; any other is listed (D9).
	knownQualifiers = []string{"masculine", "feminine", "plural", "singular", "neuter", "m", "f", "n"}
)

func tagged(s tSense, tags, raws []string) bool {
	return slices.ContainsFunc(s.Tags, func(t string) bool { return slices.Contains(tags, t) }) ||
		slices.ContainsFunc(s.RawTags, func(t string) bool { return slices.Contains(raws, strings.ToLower(strings.TrimSpace(t))) })
}

var senseIndexRe = regexp.MustCompile(`(\d+)([a-z]?)(?:\s*[–-]\s*(\d+))?`)

// senseIndexes reads a sense index list ("1", "1, 2", "1–3", "2a") into indexes.
func senseIndexes(s string) []string {
	var keys []string
	for _, m := range senseIndexRe.FindAllStringSubmatch(s, -1) {
		from, _ := strconv.Atoi(m[1])
		if m[3] != "" && m[2] == "" {
			if to, _ := strconv.Atoi(m[3]); to >= from && to-from < 20 {
				for i := from; i <= to; i++ {
					keys = append(keys, strconv.Itoa(i))
				}
				continue
			}
		}
		keys = append(keys, m[1]+m[2])
	}
	return keys
}

// tLine is one Portuguese line of a table, kept until every entry's senses are counted.
type tLine struct {
	head, pos, word string
	senses          []tSense // the entry's senses the line names (all of them when it names none)
	all             int      // the entry's senses
	t               tTranslation
	weight, place   int      // the translations of its sense; its place among the Portuguese ones
	order           int      // the entry's line in the extract
	direct          []string // the other Portuguese words of its sense
	impersonal      bool     // every sense of the entry is impersonal (regnen): its headword is the right meaning
	first           bool     // the line names, by its sense index, the entry's first sense
	english         []string // the English words of its sense (German Wiktionary's tables): they tell homographs apart
}

// fillCand is one meaning offered to one Portuguese entry.
type fillCand struct {
	gloss       string // without the labels in front
	base        string // the German (English) headword as written
	variety     string
	lineReg     int // the register the table line gives the Portuguese word, or -1
	headReg     int // the register of the German (English) word's sense, or -1
	group       int // 0 normal, 1 dated or regional
	weight      int
	place       int
	order       int
	sense       string // the German (English) entry's senses the line names: its sense indexes, else its table's gloss
	viaSpelling bool
}

// fillStats counts one fill.
type fillStats struct {
	lines, bad, otherLang, entries, translations                  int
	badLines                                                      []string // the first unreadable lines (kaikki.go)
	filled, hasMeaning, unknown, otherPos, ambiguous, viaSpelling int
	checkTable, obsolete, noGloss, gender, impersonal             int
	mainSense, checkSense, byEnglish, rejoined                    int
	words, senses, cut, rude                                      int
}

// filler fills one language's meanings.
type filler struct {
	lang   string // de or en: the edition and the meanings' language
	full   map[string][]*lemma
	spell  map[string][]*lemma
	words  map[string]bool
	empty  map[*lemma]bool
	counts map[string]int // the senses of every word|pos of the edition, over its entries (D16)
	heads  map[string]int // the entries with senses of every word|pos of the edition
	// bridge is, for a Portuguese word and the German headword whose table names it, the English words of that sense
	// (German Wiktionary's tables only): what tells the Portuguese homographs apart (meia: Socke, sock).
	bridge map[string][]string
	lx     *lexicon
	lines  []tLine
	cands  map[*lemma][]fillCand
	order  []*lemma
	checks []fillCheck
	st     fillStats
	filled []*lemma
	listed []listLine
	// other is the meanings each entry has in the other language, before any fill: its register and varieties (D1, D7).
	other map[*lemma][]sense
}

func newFiller(lx *lexicon, lang string, checks []fillCheck) *filler {
	f := &filler{lang: lang, full: map[string][]*lemma{}, spell: map[string][]*lemma{}, words: map[string]bool{},
		empty: map[*lemma]bool{}, counts: map[string]int{}, heads: map[string]int{}, bridge: map[string][]string{},
		cands: map[*lemma][]fillCand{}, other: map[*lemma][]sense{}, lx: lx}
	for _, c := range checks {
		if c.lang == lang {
			f.checks = append(f.checks, c)
		}
	}
	for _, l := range lx.lemmas {
		k := l.word + "|" + l.pos
		f.words[l.word] = true
		if l.spelling != "" {
			f.spell[k] = append(f.spell[k], l)
			continue
		}
		f.full[k] = append(f.full[k], l)
		if len(f.senses(l)) == 0 {
			f.empty[l] = true
		}
		if lang == "de" {
			f.other[l] = slices.Clone(l.en)
		} else {
			f.other[l] = slices.Clone(l.de)
		}
	}
	return f
}

func (f *filler) senses(l *lemma) []sense {
	if f.lang == "de" {
		return l.de
	}
	return l.en
}

// line reads one line of the extract: the senses of every entry are counted, and its Portuguese table lines kept.
func (f *filler) line(b []byte, n int) error {
	f.st.lines++
	var e tEntry
	if err := json.Unmarshal(b, &e); err != nil {
		f.st.bad++
		keepBadLine(&f.st.badLines, b, n, err)
		return nil
	}
	if e.LangCode != f.lang {
		f.st.otherLang++
		return nil
	}
	head := packkit.CleanText(e.Word)
	if head == "" || utf8.RuneCountInString(head) > maxGlossRunes || slices.Contains(skippedPos, e.Pos) {
		return nil
	}
	pos := posName(e.Pos)
	var senses []tSense
	for _, s := range e.Senses {
		if len(s.FormOf) == 0 && len(s.Glosses) > 0 {
			senses = append(senses, s)
		}
	}
	f.counts[head+"|"+pos] += len(senses)
	if len(senses) > 0 {
		f.heads[head+"|"+pos]++
	}
	var pt []tTranslation
	for _, t := range e.Translations {
		if cmp.Or(t.LangCode, t.Code) == "pt" {
			pt = append(pt, t)
		}
	}
	if len(pt) == 0 {
		return nil
	}
	f.st.entries++
	for i, t := range pt {
		f.st.translations++
		word := packkit.CleanText(t.Word)
		if word == "" {
			continue
		}
		if checkTables.MatchString(t.Sense) {
			f.st.checkTable++
			continue
		}
		l := tLine{head: head, pos: pos, word: word, all: len(senses), t: t, order: n, senses: senses,
			impersonal: !slices.ContainsFunc(senses, func(s tSense) bool { return !tagged(s, impersonalTags, impersonalRaws) })}
		idx := senseIndexes(t.SenseIndex)
		if len(idx) > 0 {
			l.senses = nil
			for _, s := range senses {
				if slices.Contains(idx, s.SenseIndex) {
					l.senses = append(l.senses, s)
				}
			}
			l.first = len(senses) > 0 && slices.Contains(idx, senses[0].SenseIndex)
		}
		// The weight: the translations of the line's sense (D22); its place among the Portuguese lines of that sense.
		same := func(u tTranslation) bool {
			if len(idx) > 0 {
				return slices.ContainsFunc(senseIndexes(u.SenseIndex), func(k string) bool { return slices.Contains(idx, k) })
			}
			return u.Sense == t.Sense
		}
		for _, u := range e.Translations {
			if same(u) {
				l.weight++
			}
		}
		if f.lang == "de" {
			for _, u := range e.Translations {
				if u.LangCode == "en" && same(u) {
					if w := packkit.CleanText(u.Word); w != "" && !slices.Contains(l.english, w) {
						l.english = append(l.english, w)
					}
				}
			}
			k := word + "\x00" + head
			for _, w := range l.english {
				if !slices.Contains(f.bridge[k], w) {
					f.bridge[k] = append(f.bridge[k], w)
				}
			}
		}
		for j, u := range pt {
			if j == i || !same(u) {
				continue
			}
			if j < i {
				l.place++
			}
			l.direct = append(l.direct, packkit.CleanText(u.Word))
		}
		f.lines = append(f.lines, l)
	}
	return nil
}

// target is the entry a Portuguese table line means, and whether it came through another spelling; nil when there is
// none (counted, and two entries of one form listed).
func (f *filler) target(ln tLine) (*lemma, bool) {
	word, pos := ln.word, ln.pos
	k := word + "|" + pos
	switch c := f.full[k]; len(c) {
	case 1:
		return c[0], false
	case 0:
	default:
		if l := byEnglish(c, ln.english); l != nil {
			f.st.byEnglish++
			return l, false
		}
		f.st.ambiguous++
		var others []string
		for _, h := range c {
			if o := f.other[h]; len(o) > 0 {
				others = append(others, h.key+": "+o[0].gloss)
			}
		}
		f.listOther(reasonHomographs, word, keysOf(c), "", strings.Join(others, " | "))
		return nil, false
	}
	if sp := f.spell[k]; len(sp) == 1 {
		if hs := f.full[sp[0].spelling+"|"+pos]; len(hs) == 1 {
			f.st.viaSpelling++
			return hs[0], true
		}
	}
	if f.words[word] {
		f.st.otherPos++
	} else {
		f.st.unknown++
	}
	return nil, false
}

func keysOf(ls []*lemma) string {
	var ks []string
	for _, l := range ls {
		ks = append(ks, l.key)
	}
	return strings.Join(ks, " ")
}

// usableGloss is a sense gloss fit for brackets (D17): short, no sense numbers, not the headword again.
func usableGloss(g, head string) bool {
	return g != "" && utf8.RuneCountInString(g) <= maxFillGloss && !strings.ContainsAny(g, "[]") && !strings.EqualFold(g, head)
}

// lineGender is the article a line's gender tags give (o, a), or "".
func lineGender(t tTranslation) string {
	tags := append(slices.Clone(t.Tags), t.RawTags...)
	m, fem := slices.Contains(tags, "masculine") || slices.Contains(tags, "m"), slices.Contains(tags, "feminine") || slices.Contains(tags, "f")
	switch {
	case m && !fem:
		return "o"
	case fem && !m:
		return "a"
	}
	return ""
}

// nounGender is a noun entry's gender (m, f, common) or "" when it has none (it changes with the meaning). A head that
// names both genders, one of them qualified (chiclete: Brazil m, Portugal f), is common here: a table line of either
// gender names the word.
func nounGender(l *lemma) string {
	if g, _ := tagGender(l.entry); g == "common" {
		return g
	}
	var g grammar
	if json.Unmarshal([]byte(l.attrs["grammar"]), &g) != nil {
		return ""
	}
	return g.Gender
}

// candidates turns the kept lines into meanings of the entries they join.
func (f *filler) candidates() {
	for _, ln := range f.lines {
		l, via := f.target(ln)
		if l == nil {
			continue
		}
		if !f.empty[l] {
			f.st.hasMeaning++
			continue
		}
		t := ln.t
		// Gender (D13).
		article := ""
		if l.pos == "noun" {
			lg, eg := lineGender(t), nounGender(l)
			switch {
			case lg != "" && (eg == "m" && lg == "a" || eg == "f" && lg == "o"):
				f.st.gender++
				f.list(reasonGender, l, l.word, l.key, ln.head+" ("+lg+")")
				continue
			case lg != "" && eg == "":
				article = "(" + lg + " " + l.word + ") "
			}
		}
		// Obsolete German senses are left out; dated and regional ones go after the others (D20).
		if len(ln.senses) > 0 && !slices.ContainsFunc(ln.senses, func(s tSense) bool { return !tagged(s, obsoleteTags, obsoleteRaws) }) {
			f.st.obsolete++
			continue
		}
		c := fillCand{variety: senseVariety(t.Tags, t.RawTags), lineReg: registerOf(t.Tags, t.RawTags), headReg: -1,
			weight: ln.weight, place: ln.place, order: ln.order, sense: lineSense(t), viaSpelling: via}
		every := func(test func(tSense) bool) bool {
			return len(ln.senses) > 0 && !slices.ContainsFunc(ln.senses, func(s tSense) bool { return !test(s) })
		}
		if every(func(s tSense) bool { return registerOf(s.Tags, s.RawTags) >= 0 }) {
			c.headReg = len(registers)
			for _, s := range ln.senses {
				c.headReg = min(c.headReg, registerOf(s.Tags, s.RawTags))
			}
		}
		suffix := ""
		for _, r := range regionTags {
			if suffix == "" && every(func(s tSense) bool { return tagged(s, []string{r.tag}, []string{r.word}) }) {
				suffix, c.group = " ("+r.word+")", 1
				if every(func(s tSense) bool { return tagged(s, colloquialTags, colloquialRaws) }) {
					suffix = " (" + r.word + ", umgangssprachlich)"
				}
			}
		}
		if f.lang == "de" && ln.pos == "verb" && !ln.impersonal && every(func(s tSense) bool { return tagged(s, impersonalTags, impersonalRaws) }) {
			f.st.impersonal++
			f.list(reasonImpersonal, l, l.word, l.key, ln.head)
			continue
		}
		if every(func(s tSense) bool { return tagged(s, datedTags, datedRaws) }) {
			c.group = 1
		}
		head := ln.head
		switch {
		case f.lang == "de" && ln.pos == "verb" && every(func(s tSense) bool { return tagged(s, []string{"reflexive"}, []string{"reflexiv"}) }):
			head = "sich " + head
		case f.lang == "en" && ln.pos == "verb" && !slices.Contains(englishModals, strings.ToLower(head)):
			head = "to " + head
		}
		// A sense gloss when the word has senses the line does not name (D16, D17).
		if f.counts[ln.head+"|"+ln.pos] > len(ln.senses) || (f.lang == "en" && f.counts[ln.head+"|"+ln.pos] > 1) {
			g := packkit.CleanText(t.Sense)
			if !usableGloss(g, ln.head) && len(ln.senses) == 1 && len(ln.senses[0].Glosses) > 0 {
				g = packkit.CleanText(ln.senses[0].Glosses[len(ln.senses[0].Glosses)-1])
			}
			mainSense := ln.first && f.heads[ln.head+"|"+ln.pos] == 1
			switch {
			case mainSense && f.lang == "de":
				// The line names the first sense of the German word's only entry: the bare headword reads in that main
				// sense (Tisch for mesa), also when the line has a gloss (Hund, not "Hund (Haustier, …)"; Starter Q1).
				f.st.mainSense++
			case usableGloss(g, ln.head):
				head += " (" + g + ")"
			case mainSense:
				// The line names the first sense of the English word's only entry: the bare headword reads in that main
				// sense.
				f.st.mainSense++
			case slices.ContainsFunc(f.checks, func(c fillCheck) bool { return c.word == l.word && slices.Contains(c.first, ln.head) }):
				// The teachers named the word as the first meaning (saia: Rock, whose other entry is the music).
				f.st.checkSense++
			default:
				f.st.noGloss++
				f.list(reasonNoGloss, l, l.word, l.key, ln.head)
				continue
			}
		}
		c.gloss, c.base = article+head+suffix, ln.head
		// A Brazilian spelling's qualifier named the spelling when the table names the headword beside it (D8).
		if via && slices.Contains(ln.direct, l.word) {
			c.variety = ""
		}
		for _, q := range t.RawTags {
			if lq := strings.ToLower(packkit.CleanText(q)); lq != "" && !slices.Contains(knownQualifiers, lq) &&
				senseVariety(nil, []string{q}) == "" && registerOf(nil, []string{q}) < 0 {
				f.list(reasonQualifier, l, l.word, l.key, q+": "+c.gloss)
			}
		}
		f.st.filled++
		if _, seen := f.cands[l]; !seen {
			f.order = append(f.order, l)
		}
		f.cands[l] = append(f.cands[l], c)
	}
}

// fillFrom reads one edition's extract of its own language's entries and fills the lexicon's meanings in that
// language.
func fillFrom(lx *lexicon, path, lang string, checks []fillCheck) (source, *filler, error) {
	f := newFiller(lx, lang, checks)
	size, sum, err := packkit.FileSHA256(path)
	if err != nil {
		return source{}, nil, err
	}
	r, err := packkit.Open(path)
	if err != nil {
		return source{}, nil, err
	}
	defer r.Close()
	if _, err := packkit.EachLine(r, f.line); err != nil {
		return source{}, nil, fmt.Errorf("%s: %w", path, err)
	}
	if f.st.entries == 0 {
		return source{}, nil, fmt.Errorf("%s: no entry of language %s with a Portuguese translation: is this kaikki.org's extract of %s?",
			path, lang, map[string]string{"de": "German Wiktionary's German entries", "en": "English Wiktionary's English entries"}[lang])
	}
	f.rejoin()
	f.candidates()
	f.apply()
	return source{size: size, sha256: sum}, f, nil
}

// byEnglish is the one homograph among ls whose English meanings name one of the English words of a German table's
// sense (metro|noun|2 "metro, subway, underground" for U-Bahn: subway), or nil when none or several do.
func byEnglish(ls []*lemma, english []string) *lemma {
	if len(english) == 0 {
		return nil
	}
	var found *lemma
	for _, l := range ls {
		if slices.ContainsFunc(l.en, func(s sense) bool {
			return slices.ContainsFunc(english, func(w string) bool { return containsWord(s.gloss, w) })
		}) {
			if found != nil {
				return nil
			}
			found = l
		}
	}
	return found
}

// containsWord reports whether text holds w as a whole word or phrase, case ignored.
func containsWord(text, w string) bool {
	text, w = strings.ToLower(text), strings.ToLower(w)
	letter := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' }
	for i := 0; ; {
		j := strings.Index(text[i:], w)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(w)
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after, _ := utf8.DecodeRuneInString(text[end:])
		if (start == 0 || !letter(before)) && (end == len(text) || !letter(after)) {
			return true
		}
		i = start + 1
	}
}

// germanArticle opens a German gloss that names the word with its article ("die Socke").
var germanArticle = regexp.MustCompile(`^(?:der|die|das) `)

// rejoin moves a German Wiktionary page joined to the first of several Portuguese homographs, because its IPA told
// them not apart (addGerman), to the homograph its German words mean: the English words of the German word's sense in
// German Wiktionary's tables name one homograph's English meanings (meia "die Socke": Socke's table names sock, so
// meia|noun|2 "sock", not meia|noun, the old unit).
func (f *filler) rejoin() {
	if f.lang != "de" {
		return
	}
	for _, g := range f.lx.deGuesses {
		cands := f.full[g.word+"|"+g.pos]
		if len(cands) < 2 || !slices.Contains(cands, g.target) {
			continue
		}
		var english []string
		for _, s := range g.senses {
			text := s.gloss
			if i := strings.Index(text, ") "); strings.HasPrefix(text, "(") && i > 0 {
				text = text[i+2:]
			}
			for _, part := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ';' }) {
				part = strings.TrimSpace(germanArticle.ReplaceAllString(strings.TrimSpace(part), ""))
				english = append(english, f.bridge[g.word+"\x00"+part]...)
			}
		}
		to := byEnglish(cands, english)
		if to == nil || to == g.target {
			continue
		}
		moved := 0
		for _, s := range g.senses {
			if i := slices.IndexFunc(g.target.de, func(x sense) bool { return x.gloss == s.gloss }); i >= 0 {
				g.target.de = slices.Delete(g.target.de, i, i+1)
				if !slices.ContainsFunc(to.de, func(x sense) bool { return x.gloss == s.gloss }) {
					to.de = append(to.de, s)
				}
				moved++
			}
		}
		if moved > 0 {
			f.st.rejoined++
			f.empty[g.target] = len(g.target.de) == 0
			f.empty[to] = len(to.de) == 0
		}
	}
}

// lineSense names the senses of its entry a table line names: its sense indexes, else its table's gloss (#860: two
// lines of one sense repeat each other; two senses of one entry do not).
func lineSense(t tTranslation) string {
	if idx := senseIndexes(t.SenseIndex); len(idx) > 0 {
		slices.Sort(idx)
		return strings.Join(idx, ",")
	}
	return "\x00" + packkit.CleanText(t.Sense)
}
