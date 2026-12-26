package main

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/tools/internal/packkit"
)

type glossLine = packkit.GlossLine

// meaningStats counts one meaning pack.
type meaningStats struct {
	words, senses, none, spellings int
	fromDewikt, fromTables         int // German: the words whose meanings come from German Wiktionary, from the tables
	long, cut, cutLong             int
	dropped                        map[string]int // translation lines left out, by reason
}

// maxTargets is how many words of one translation table line a sense shows.
const maxTargets = 6

// maxHintRunes is the longest English sense hint put in front of a translated sense.
const maxHintRunes = 60

// spellingLine is the one-line meaning of an American spelling in each meaning language.
var spellingLine = map[string]string{
	"en": "US spelling of %s",
	"de": "amerikanische Schreibung von %s",
	"hr": "američki pravopis riječi %s",
}

// englishMeanings are enwiktionary-en-en's lines: every entry's English definitions, as Wiktionary writes them.
func englishMeanings(lx *lexicon, st *meaningStats) []glossLine {
	var out []glossLine
	for _, l := range lx.lemmas {
		var senses [][]string
		var pages []int
		for _, s := range l.senses {
			if g, ok := fitGloss(s.gloss, st); ok {
				senses = append(senses, []string{g})
				pages = append(pages, s.page)
			}
		}
		senses = capSenses(senses, pages, st)
		if len(senses) == 0 {
			st.none++
			continue
		}
		if l.spelling != "" {
			st.spellings++
		} else {
			st.words++
		}
		st.senses += len(senses)
		out = append(out, glossLine{Word: l.word, Key: l.key, Senses: senses})
	}
	return out
}

func fitGloss(g string, st *meaningStats) (string, bool) {
	// A newline inside a table's sense (black); soft hyphens in German words.
	g = strings.Join(strings.Fields(strings.ReplaceAll(packkit.CleanText(g), "\u00ad", "")), " ")
	if g == "" {
		return "", false
	}
	if utf8.RuneCountInString(g) > maxGlossRunes {
		// A long definition keeps its first sentences or clauses (autumn, computer, road): cut at the last ". " or
		// "; " before the limit, else at a word with "…".
		rs := string([]rune(g)[:maxGlossRunes-1])
		if i := max(strings.LastIndex(rs, ". "), strings.LastIndex(rs, "; ")); i > 20 {
			g = rs[:i+1]
		} else if i := strings.LastIndex(rs, " "); i > maxGlossRunes/3 {
			g = rs[:i] + "…"
		} else {
			st.long++
			return "", false
		}
		st.cutLong++
	}
	return g, true
}

// translatedMeanings are a meaning pack's lines from the translation tables in lang (de or hr): one sense per table
// (the English sense it translates, shortened, in brackets in front when the word has more than one), its words
// joined by commas. German takes German Wiktionary's meanings for a word with no German table line. An American
// spelling gets one line naming its British headword.
func translatedMeanings(lx *lexicon, lang string, st *meaningStats) []glossLine {
	if st.dropped == nil {
		st.dropped = map[string]int{}
	}
	var out []glossLine
	for _, l := range lx.lemmas {
		line := []string{strings.Replace(spellingLine[lang], "%s", l.spelling, 1)}
		if l.spelling != "" && !l.joined {
			out = append(out, glossLine{Word: l.word, Key: l.key, Senses: [][]string{line}})
			st.spellings++
			st.senses++
			continue
		}
		// The translation tables come first: they give short German words by sense ("(sense) Käse"), where German
		// Wiktionary's English pages often explain a word in a German sentence. Those fill the words with no table.
		senses, pages := tableSenses(l, lang, st)
		switch {
		case len(senses) > 0 && lang == "de":
			st.fromTables++
		case lang == "de" && len(l.de) > 0:
			senses, pages = l.de, nil
			st.fromDewikt++
		}
		if l.joined {
			senses = append([][]string{line}, senses...) // tire: the tyre line, then "a tier"'s own
			if pages != nil {
				pages = append([]int{0}, pages...)
			}
		}
		senses = capSenses(senses, pages, st)
		if len(senses) == 0 {
			st.none++
			continue
		}
		st.words++
		st.senses += len(senses)
		out = append(out, glossLine{Word: l.word, Key: l.key, Senses: senses})
	}
	return out
}

// tableSenses groups a lemma's translation lines in lang by the table they come from, in table order.
func tableSenses(l *lemma, lang string, st *meaningStats) ([][]string, []int) {
	type group struct {
		hint  string
		page  int
		words []string
	}
	var groups []*group
	byHint := map[string]*group{}
	for _, t := range l.translations {
		w, why := targetWord(t, lang, l.pos)
		if why != "" {
			if why != "other language" {
				st.dropped[why]++
			}
			continue
		}
		hint := strings.Join(strings.Fields(packkit.CleanText(t.Sense)), " ")
		g := byHint[hint]
		if g == nil {
			g = &group{hint: hint, page: t.Page}
			byHint[hint] = g
			groups = append(groups, g)
		}
		if len(g.words) < maxTargets && !slices.Contains(g.words, w) {
			g.words = append(g.words, w)
		}
	}
	var out [][]string
	var pages []int
	for _, g := range groups {
		if lang == "hr" {
			g.words = dropEkavian(g.words)
		}
		text := strings.Join(g.words, ", ")
		if len(groups) > 1 && g.hint != "" {
			text = "(" + shortHint(g.hint) + ") " + text
		}
		if t, ok := fitGloss(text, st); ok {
			out = append(out, []string{t})
			pages = append(pages, g.page)
		}
	}
	return out, pages
}

// capSenses cuts a word's meanings to maxSenses. When the word merges several pages (Wiktionary's etymologies: flat,
// level ground, and flat, an apartment), every later page's first meaning stays (a quarter of the cap at most) and the
// other meanings fill the rest in their order, so the cut takes the last unprotected meanings of any page: a long first
// page must not hide the everyday sense of another. pages is each meaning's page (nil: one page).
func capSenses(senses [][]string, pages []int, st *meaningStats) [][]string {
	if len(senses) <= maxSenses {
		return senses
	}
	st.cut += len(senses) - maxSenses
	if pages == nil {
		return senses[:maxSenses]
	}
	// every later page's first meaning is kept (a quarter of the cap at most), the other meanings fill the rest in
	// their order, and the kept meanings stay in their order
	protect := map[int]bool{}
	seen := map[int]bool{}
	for i, p := range pages {
		if !seen[p] {
			seen[p] = true
			if p > 0 && len(protect) < maxSenses/4 {
				protect[i] = true
			}
		}
	}
	room := maxSenses - len(protect)
	keep := make([][]string, 0, maxSenses)
	for i, s := range senses {
		if protect[i] {
			keep = append(keep, s)
		} else if room > 0 {
			keep = append(keep, s)
			room--
		}
	}
	return keep
}

// dropEkavian leaves out the Serbian (ekavian) word of a table line when its Croatian (ijekavian) one is there too:
// smer beside smjer, poverenstvo beside povjerenstvo. Serbo-Croatian tables often list both without a tag.
func dropEkavian(words []string) []string {
	return slices.DeleteFunc(slices.Clone(words), func(w string) bool {
		for i := 0; i < len(w); i++ {
			if w[i] != 'e' {
				continue
			}
			for _, je := range []string{"je", "ije"} {
				if slices.Contains(words, w[:i]+je+w[i+1:]) {
					return true
				}
			}
		}
		return false
	})
}

// shortHint is a table's English sense, cut at a word boundary to maxHintRunes, without brackets of its own.
func shortHint(h string) string {
	h = strings.NewReplacer("(", "", ")", "", "''", "").Replace(h)
	h = strings.TrimSpace(h)
	if utf8.RuneCountInString(h) <= maxHintRunes {
		return h
	}
	rs := []rune(h)[:maxHintRunes]
	if i := strings.LastIndex(string(rs), " "); i > 20 {
		return string(rs)[:i] + "…"
	}
	return string(rs) + "…"
}

// Serbo-Croatian lines that are not Croatian: Cyrillic, Serbian or Bosnian only, ekavian.
var notCroatianTags = []string{"Cyrillic", "Serbia", "Serbian", "Bosnia", "Bosnian", "Montenegro", "Ekavian", "ekavian"}

// skipLineTags are translation lines a learner should not be given.
var skipLineTags = []string{"obsolete", "archaic", "dated", "rare", "dialectal"}

// targetWord is a translation line's word as the meaning shows it, or why it is left out: German nouns get their
// article (der Hund); a Serbo-Croatian line counts as Croatian only in Latin script and not marked Serbian, Bosnian or
// ekavian, with Wiktionary's tone and length marks taken off (kȕća is kuća).
func targetWord(t kTranslation, lang, pos string) (string, string) {
	w := packkit.CleanText(t.Word)
	switch {
	case w == "" || strings.ContainsAny(w, "[]{}<>|="):
		return "", "no word"
	case hasAny(t.Tags, skipLineTags):
		return "", "dated"
	}
	switch lang {
	case "de":
		// kaikki gives Bavarian and the Alemannic, Franconian... lines the code de too (Huus, Chatz).
		if t.Code != "de" || t.Lang != "" && t.Lang != "German" || hasAny(t.Tags, germanDialects) {
			return "", "other language"
		}
		if pos == "noun" {
			if a := germanArticle(t.Tags); a != "" && !strings.Contains(w, " ") {
				w = a + " " + w
			}
		}
		return w, ""
	case "hr":
		if t.Code != "hr" && t.Code != "sh" {
			return "", "other language"
		}
		if hasAny(t.Tags, notCroatianTags) || !latinOnly(w) {
			return "", "not Croatian"
		}
		return stripToneMarks(w), ""
	}
	return "", "other language"
}

// germanDialects are the tags of German translation lines in a dialect, not Standard German.
var germanDialects = []string{"Alemannic-German", "Swiss-German", "Bavarian", "Austro-Bavarian", "Rhine-Franconian",
	"Palatine", "Palatinate", "Franconian", "East-Franconian", "Swabian", "Low-German", "Central-Franconian",
	"Ripuarian", "Kölsch", "Upper-Saxon", "Silesian", "Pennsylvania-German", "Hessian", "Berlinish", "dialectal"}

// germanArticle is the article of a German noun's gender tag; none when the line names more than one gender.
func germanArticle(tags []string) string {
	n := 0
	for _, g := range []string{"masculine", "feminine", "neuter"} {
		if slices.Contains(tags, g) {
			n++
		}
	}
	if n != 1 {
		return ""
	}
	switch {
	case slices.Contains(tags, "masculine"):
		return "der"
	case slices.Contains(tags, "feminine"):
		return "die"
	case slices.Contains(tags, "neuter"):
		return "das"
	}
	return ""
}

// latinOnly reports whether a line is in Latin script: Serbo-Croatian lines also come in Cyrillic, Arabic (Bosnian
// arebica) and Glagolitic.
func latinOnly(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) })
}

// toneMarks are the combining marks Wiktionary's Serbo-Croatian lines put on vowels and syllabic r for tone and
// length (grave, acute, circumflex, tilde, macron, breve, double grave, inverted breve); Croatian writes none. The
// letters' own marks stay: č (caron), ć (an acute on c), đ.
var toneMarks = []rune{'\u0300', '\u0301', '\u0302', '\u0303', '\u0304', '\u0306', '\u030F', '\u0311'}

func stripToneMarks(s string) string {
	d := []rune(norm.NFD.String(s))
	out := make([]rune, 0, len(d))
	for i, r := range d {
		if slices.Contains(toneMarks, r) && i > 0 {
			base := unicode.ToLower(baseRune(d, i))
			if strings.ContainsRune("aeiour", base) {
				continue
			}
		}
		out = append(out, r)
	}
	return norm.NFC.String(string(out))
}

// baseRune is the letter a combining mark at i belongs to.
func baseRune(d []rune, i int) rune {
	for j := i - 1; j >= 0; j-- {
		if !unicode.Is(unicode.Mn, d[j]) {
			return d[j]
		}
	}
	return 0
}

// germanWord keeps the German word of a German Wiktionary meaning that pairs it with an explanation: "Milchprodukt:
// Käse" is Käse, "der Krieger: Person, deren Berufung es ist zu kämpfen" is der Krieger. A meaning without a short
// side stays as it is.
func germanWord(g string) string {
	before, after, ok := strings.Cut(g, ": ")
	if !ok {
		return g
	}
	short := func(s string) bool { return s != "" && len(strings.Fields(s)) <= 3 && !strings.ContainsAny(s, ",;") }
	switch {
	case short(after):
		return after
	case short(before):
		return before
	}
	return g
}

// readGerman joins German Wiktionary's English entries to the lemmas by word and part of speech: their German
// meanings ("die Spezies, die Art") go into the lemma's de senses. Form pages (Konjugierte Form) and pages of words
// en-words lacks are counted, not read.
func (lx *lexicon) readGerman(e kEntry) {
	if formOnly(e) || slices.Contains(e.Tags, "form-of") {
		return
	}
	l := lx.byKey[wpKey(e.Word, packkit.PosName(e.Pos))]
	if l != nil && l.spelling != "" && !l.joined {
		// cozy: its meanings go to the British headword it now spells (cosy), when that has none of its own.
		if b := lx.byKey[wpKey(l.spelling, l.pos)]; b != nil && len(b.de) == 0 {
			l = b
		}
	}
	if l == nil || l.spelling != "" && !l.joined {
		lx.st.deUnmatched++
		return
	}
	n := 0
	for _, s := range e.Senses {
		if len(s.FormOf) > 0 || dated(s.Tags) {
			continue
		}
		if len(s.Glosses) == 0 {
			continue
		}
		if g := germanWord(packkit.CleanText(s.Glosses[len(s.Glosses)-1])); g != "" && utf8.RuneCountInString(g) <= maxGlossRunes {
			l.de = append(l.de, []string{g})
			n++
		}
	}
	if n > 0 {
		lx.st.deMatched++
	}
}

// senseOrder puts a page's translation tables in the order of its senses. A table wiktextract matched to a sense
// stands at that sense; a page-level one stands after it at the sense its label names ("adult male human" at man's first
// sense, before the board-game piece's table), and one whose label names no sense comes last.
//
// The first sense (the first the words keep: firstPlainSense) is the everyday one and nearly always has a table. When
// it has no German or Croatian table, neither its own nor a page-level one placed there, the page-level German or
// Croatian table whose label shares the most words with its gloss (generic words such as "person" left out:
// genericWords; the first in page order on a tie) moves there, wherever the label's match had put it, so a rare
// meaning does not come first: son's "a male person in relation to his parents" (matched to the adopted son's sense),
// star's "celestial body", green's "having green as its colour". Measured on the 3,000 most frequent words, this
// gives the everyday meaning more often than leaving a label at the sense its match chose. The tables of the senses
// before the first one (the senses firstPlainSense skips: dated ones, forms, alternative spellings) come right
// after the first sense's.
func senseOrder(e kEntry) []kTranslation {
	type placed struct{ i, score int }
	at := make([][]kTranslation, len(e.Senses)+1)
	best := map[string]placed{}
	var labels []string         // the page-level labels in page order
	wanted := map[string]bool{} // the labels of tables with a German or Croatian line
	for _, t := range e.Translations {
		if _, ok := best[t.Sense]; !ok {
			i, n := labelSense(e.Senses, t.Sense)
			best[t.Sense] = placed{i, n}
			labels = append(labels, t.Sense)
		}
		if wantedCode(t.Code) {
			wanted[t.Sense] = true
		}
	}
	f := firstPlainSense(e.Senses)
	if f < len(e.Senses) && !hasWantedTable(e.Senses[f]) {
		first, top := "", 0
		gloss := labelWords(glossOf(e.Senses[f]))
		for w := range genericWords {
			delete(gloss, w)
		}
		for _, l := range labels {
			si := best[l].i
			if si == f && wanted[l] {
				first = ""
				break
			}
			if !wanted[l] {
				continue
			}
			if n := sharedWords(gloss, tableLabelWords(l)); n > top {
				first, top = l, n
			}
		}
		if first != "" {
			best[first] = placed{f, best[first].score}
		}
	}
	for _, t := range e.Translations {
		at[best[t.Sense].i] = append(at[best[t.Sense].i], t)
	}
	// Two labels at one sense: the closer first (ask: "request an answer" before "make a request").
	for _, ts := range at {
		slices.SortStableFunc(ts, func(a, b kTranslation) int { return best[b.Sense].score - best[a.Sense].score })
	}
	// The senses before the first one (those firstPlainSense skips) come after it: their tables are no everyday meaning.
	order := make([]int, 0, len(e.Senses))
	for i := range e.Senses {
		if i >= f || f == len(e.Senses) {
			order = append(order, i)
		}
		if i == f {
			for j := range f {
				order = append(order, j)
			}
		}
	}
	var trs []kTranslation
	for _, i := range order {
		s := e.Senses[i]
		for _, t := range s.Translations {
			if t.Sense == "" {
				t.Sense = glossOf(s)
			}
			trs = append(trs, t)
		}
		trs = append(trs, at[i]...) // after the sense's own table (ask: fragen, then "make a request" bitten)
	}
	return append(trs, at[len(e.Senses)]...)
}

// labelSense is the index of the first sense whose gloss shares the most words with a table's label, at least half
// of the label's words, and how many it shares; len(senses) when none does.
func labelSense(senses []kSense, label string) (int, int) {
	want := tableLabelWords(label)
	found, top := len(senses), 0
	for i, s := range senses {
		if n := sharedWords(labelWords(glossOf(s)), want); n > top && 2*n >= len(want) {
			found, top = i, n
		}
	}
	return found, top
}

// sharedWords is how many of a table label's words a gloss's words hold.
func sharedWords(gloss, label map[string]bool) int {
	n := 0
	for w := range label {
		if gloss[w] {
			n++
		}
	}
	return n
}

// tableLabelWords are the words of a table's label without its "see also" tail.
func tableLabelWords(label string) map[string]bool {
	return labelWords(seeAlso.ReplaceAllString(label, ""))
}

// genericWords are the words many glosses share, head nouns such as person, thing and kind and fillers such as used and
// any ("A person who fishes", "A gullible person"): sharing one says nothing about the sense, so they do not count when
// a table moves to the first sense.
var genericWords = map[string]bool{"person": true, "people": true, "thing": true, "things": true, "act": true, "state": true, "quality": true, "kind": true, "type": true, "part": true, "used": true, "any": true}

// firstPlainSense is the index of the page's first sense the words keep and show first: not a form, an alternative
// spelling or a misspelling, with a gloss (words.go), and not dated (obsolete, archaic and the like: datedTags, which
// finish drops); when every plain sense is dated, the first of them; len(senses) when there is none.
func firstPlainSense(senses []kSense) int {
	plain := len(senses)
	for i, s := range senses {
		if len(s.AltOf) > 0 || len(s.FormOf) > 0 || hasAny(s.Tags, []string{"alt-of", "form-of", "misspelling"}) || glossOf(s) == "" {
			continue
		}
		if !dated(s.Tags) {
			return i
		}
		plain = min(plain, i)
	}
	return plain
}

// hasWantedTable says whether wiktextract attached a translation table with a German or Croatian line to the sense.
func hasWantedTable(s kSense) bool {
	return slices.ContainsFunc(s.Translations, func(t kTranslation) bool { return wantedCode(t.Code) })
}

// seeAlso is the cross-reference in a table label ("blue-coloured — see also dark blue, light blue", "—see also",
// "; see also", ", see also", up to the label's end or the first closing bracket; "(see also ...)" with its brackets):
// its words name other entries, not the sense. A hyphen counts only with a space after it, so "blue-coloured" stays
// whole.
var seeAlso = regexp.MustCompile(`(?i)\s*(?:(?:[—–]\s*|-\s+|[;,]\s*)see\s+also\b[^)]*|\(\s*see\s+also\b[^)]*\)?)`)

// labelWords are a text's lower-case words of three letters or more, without the commonest function words.
func labelWords(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if len([]rune(w)) >= 3 && !slices.Contains([]string{"the", "and", "for", "with", "that", "which", "who", "one", "something", "someone", "from"}, w) {
			out[w] = true
		}
	}
	return out
}
