package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Verb forms derived from Wiktionary's tables (#206), for the forms no table holds:
//
//   - negated forms: Lithuanian writes the negation ne- joined to the verb form (nežinau, nebuvo, nežinantis,
//     nežinoti) and nebe- "no longer"; ne- goes before each form but the te- imperative, nebe- only before the finite
//     forms and the infinitive (nebegaliu); yra makes nėra and nebėra. A reflexive verb takes the reflexive particle
//     after the prefix and drops its ending (jaučiuosi: nesijaučiu; jaustis: nesijausti; jautėsi: nesijautė); its
//     participles get no negated form;
//   - a prefixed verb with no table of its own (an entry of lt-words or lt-words-ai) whose entry is a prefix and a verb
//     with one (nueiti: nu + eiti; padaryti: pa + daryti) conjugates as the prefix and the verb's forms (nuėjo,
//     padariau), its participles included; a prefixed reflexive takes -si- after the prefix (susitikti: su + si +
//     tikti; susitikome);
//   - a reflexive verb with no table whose verb without -s has one (tikėtis: tikėti) takes the reflexive endings
//     (tikiuosi, tikiesi, tikisi, tikimės, tikėjausi, tikėsis, tikėkis).
//
// A derived row names its verb (lemma), the grammemes of the form it comes from (and neg), and no accented spelling:
// the stress can move (onto ne-, onto the prefix). A form that is already a row of its verb, or an entry of its own
// (negalima, nebent), is left out.

// verbPrefixes are the verb prefixes a prefixed entry is split by, longest first (ati- before at-: atidaryti).
var verbPrefixes = []string{"api", "ati", "par", "per", "pra", "pri", "ap", "at", "iš", "nu", "pa", "su", "už", "į"}

// vcell is a verb form for derivation: its plain spelling, its accented one ("" for a derived form) and grammemes.
type vcell struct {
	form, stressed string
	tags           []string
}

// deriveStats counts the derived rows.
type deriveStats struct {
	prefixed, prefixedAI, reflexive, reflexiveAI, forms, negated, aiNegated, asEntry, asRow, doubleNeg int
	choiceMisses                                                                                       []string // homographMisses
}

// verbSource is a verb whose forms are derived: its lemma, its cells, whether it is reflexive (its forms end in the
// reflexive particle) and, for a reflexive verb derived from its verb without -s, the cells of that verb (base).
type verbSource struct {
	word      string
	cells     []vcell
	reflexive bool
	base      map[string][]string // a reflexive verb's grammemes -> its verb's forms (jausti for jaustis)
}

func isFinite(tags []string) bool {
	return !slices.Contains(tags, "PRTF") && !slices.Contains(tags, "GRND")
}

// withNeg is tags with neg in its place (gramOrder).
func withNeg(tags []string) []string {
	out := append(slices.Clone(tags), "neg")
	slices.SortStableFunc(out, func(a, b string) int { return slices.Index(gramOrder, a) - slices.Index(gramOrder, b) })
	return out
}

// reflexiveForm is a non-reflexive finite form with the reflexive ending (jaučiu: jaučiuosi; jauti: jautiesi; jaučia:
// jaučiasi; jaučiame: jaučiamės; jaus: jausis; jausk: jauskis; jaustum: jaustumeisi), "" when it has none: the
// short forms (jaučiam, jauskim, jaustume), the te- imperative and the participles.
func reflexiveForm(f string, tags []string) string {
	if !isFinite(tags) || slices.Contains(tags, "impr") && strings.HasPrefix(f, "te") && slices.Contains(tags, "3per") {
		return ""
	}
	sing := slices.Contains(tags, "sing")
	switch {
	case slices.Contains(tags, "1per") && sing:
		if strings.HasSuffix(f, "au") {
			return f + "si"
		}
		if strings.HasSuffix(f, "u") {
			return f + "osi"
		}
	case slices.Contains(tags, "2per") && sing && slices.Contains(tags, "impr"):
		if strings.HasSuffix(f, "k") {
			return f + "is"
		}
		if strings.HasSuffix(f, "ki") {
			return f + "s"
		}
	case slices.Contains(tags, "2per") && sing:
		switch {
		case strings.HasSuffix(f, "tum"):
			return f + "eisi"
		case strings.HasSuffix(f, "ai") || strings.HasSuffix(f, "ei"):
			return f + "si"
		case strings.HasSuffix(f, "i"):
			return f + "esi"
		}
	case slices.Contains(tags, "3per"):
		if r := []rune(f); len(r) > 0 && strings.ContainsRune("aeiouyąęėįųū", r[len(r)-1]) {
			return f + "si"
		}
		if strings.HasSuffix(f, "s") {
			return f + "is"
		}
	case slices.Contains(tags, "cond") && strings.HasSuffix(f, "tume") && !strings.HasSuffix(f, "tumėme"):
	case strings.HasSuffix(f, "me") || strings.HasSuffix(f, "te"):
		return strings.TrimSuffix(f, "e") + "ės"
	}
	return ""
}

// unreflexive is a reflexive finite form without its reflexive ending (jaučiuosi: jaučiu; jautiesi: jauti; jaučiasi:
// jaučia; jaučiamės: jaučiame; jausis: jaus; jauskis: jausk; jaustumeisi: jaustum), "" when it has none (the short
// colloquial forms: jaučiuos).
func unreflexive(f string) string {
	switch {
	case strings.HasSuffix(f, "mės"), strings.HasSuffix(f, "tės"):
		return strings.TrimSuffix(f, "ės") + "e"
	case strings.HasSuffix(f, "umeisi"):
		return strings.TrimSuffix(f, "eisi")
	case strings.HasSuffix(f, "si"):
		s := strings.TrimSuffix(f, "si")
		if strings.HasSuffix(s, "uo") || strings.HasSuffix(s, "ie") {
			s = s[:len(s)-1]
		}
		return s
	case strings.HasSuffix(f, "is"):
		if r := []rune(strings.TrimSuffix(f, "is")); len(r) > 0 && !strings.ContainsRune("aeiouyąęėįųū", r[len(r)-1]) {
			return string(r)
		}
	}
	return ""
}

// isTeForm reports whether a cell is the te- imperative (tejaučia), which takes neither ne- nor a prefix in front.
func isTeForm(c vcell) bool {
	return slices.Contains(c.tags, "impr") && slices.Contains(c.tags, "3per") && strings.HasPrefix(c.form, "te")
}

// verbTables is every verb's tables by its word: one cell list per homograph with a table of its own (minti "to tread":
// mina, mynė; minti "to remember": mena, minė), a table that repeats another's or has no finite form left out.
func verbTables(lx *lexicon) map[string][][]vcell {
	out := map[string][][]vcell{}
	for _, l := range lx.lemmas {
		if l.pos != "verb" || len(l.cells) == 0 {
			continue
		}
		var tab []vcell
		for _, c := range l.cells {
			v := vcell{form: plain(c.form), stressed: c.form, tags: c.tags}
			if !slices.ContainsFunc(tab, v.same) {
				tab = append(tab, v)
			}
		}
		// A page that lists only participles (rišti) is no conjugation: its verb counts as having no table.
		if !slices.ContainsFunc(tab, func(v vcell) bool {
			return !slices.Contains(v.tags, "PRTF") && !slices.Contains(v.tags, "GRND")
		}) {
			continue
		}
		if !slices.ContainsFunc(out[l.word], func(t []vcell) bool { return slices.EqualFunc(t, tab, vcell.equal) }) {
			out[l.word] = append(out[l.word], tab)
		}
	}
	return out
}

// same reports whether two cells are one form with the same grammemes; equal, also with the same accents; cellIn,
// whether a cell is one of a table's.
func (c vcell) same(x vcell) bool  { return x.form == c.form && slices.Equal(x.tags, c.tags) }
func (c vcell) equal(x vcell) bool { return c.same(x) && c.stressed == x.stressed }
func cellIn(tab []vcell) func(vcell) bool {
	return func(c vcell) bool { return slices.ContainsFunc(tab, c.same) }
}

// allCells is the cells of all of a word's tables: both homographs' forms are the verb's own.
func allCells(tabs [][]vcell) []vcell {
	var out []vcell
	for _, t := range tabs {
		for _, c := range t {
			if !slices.ContainsFunc(out, c.same) {
				out = append(out, c)
			}
		}
	}
	return out
}

// homographChoice names, for a verb derived from a verb with several homographs' tables, a present form of the
// homographs whose meaning it has (reviewed by hand; REVIEW-meanings.md): prisiminti, atsiminti, atminti and
// nusiminti are minti "to remember" (prisimena, prisiminė), not minti "to tread" (mina, mynė), which paminti "to
// trample" is; apginti and apsiginti are ginti "to defend" (apgina), not "to drive (cattle)" (gena); nulipti is lipti
// "to climb" (nulipa), not "to stick" (limpa); sugesti is gesti "to spoil, to break down" (sugenda), not "to go out"
// (gęsta); sektis, pasisekti and susekti are sekti "to follow" (sekasi, pasiseka, suseka), not "to run dry" (senka).
var homographChoice = map[string]string{
	"prisiminti": "mena", "atsiminti": "mena", "atminti": "mena", "nusiminti": "mena", "paminti": "mina",
	"apginti": "gina", "apsiginti": "gina", "nulipti": "lipa", "sugesti": "genda",
	"sektis": "seka", "pasisekti": "seka", "susekti": "seka",
}

// baseCells is the cells a verb with no table (word) is derived from, of its verb's tables: the one table, else the
// forms all the tables share that hold homographChoice's form, else the forms all the tables share (the future, the
// conditional and the imperative of minti): a form only one homograph has may be the other meaning's, and a form left
// out is better than a wrong one.
func baseCells(word string, tabs [][]vcell) []vcell {
	if f, ok := homographChoice[word]; ok && len(tabs) > 1 {
		var chosen [][]vcell
		for _, t := range tabs {
			if slices.ContainsFunc(t, func(c vcell) bool { return c.form == f }) {
				chosen = append(chosen, t)
			}
		}
		if len(chosen) > 0 {
			tabs = chosen
		}
	}
	if len(tabs) == 1 {
		return tabs[0]
	}
	var out []vcell
	for _, c := range allCells(tabs) {
		if !slices.ContainsFunc(tabs, func(t []vcell) bool { return !cellIn(t)(c) }) {
			out = append(out, c)
		}
	}
	return out
}

// homographMisses are homographChoice's verbs whose form is in no table of the verb they are built on (prisiminti:
// mena, of minti), in order: baseCells then falls back to the forms the tables share, so the report lists them, for
// the list to be updated.
func homographMisses(tables map[string][][]vcell) []string {
	var out []string
	for _, word := range slices.Sorted(maps.Keys(homographChoice)) {
		f := homographChoice[word]
		var bases []string
		if stem, ok := strings.CutSuffix(word, "tis"); ok {
			bases = append(bases, stem+"ti")
		}
		for _, p := range verbPrefixes {
			if rest, ok := strings.CutPrefix(word, p); ok {
				bases = append(bases, rest)
				if b, ok := strings.CutPrefix(rest, "si"); ok {
					bases = append(bases, b)
				}
			}
		}
		found := slices.ContainsFunc(bases, func(b string) bool {
			return slices.ContainsFunc(tables[b], func(t []vcell) bool {
				return slices.ContainsFunc(t, func(c vcell) bool { return c.form == f })
			})
		})
		if !found {
			out = append(out, word+": "+f)
		}
	}
	return out
}

// prefixed is a prefixed verb's source: the prefix (with -si- for a reflexive) and each form of its verb (baseWord) but
// the te- imperative. A prefixed būti builds its present on būn- (pabūnu, pabūna, pabūnantis), never on es- and y-
// (paesu, payra, paesantis): its present cells and present participles are būti's in būn- when its table has them as
// variants, else none.
func prefixed(word, prefix, baseWord string, base []vcell) *verbSource {
	src := &verbSource{word: word}
	hasBun := baseWord == "būti" && slices.ContainsFunc(base, func(c vcell) bool {
		return slices.Contains(c.tags, "pres") && strings.HasPrefix(c.form, "būn")
	})
	for _, c := range base {
		if isTeForm(c) || baseWord == "būti" && slices.Contains(c.tags, "pres") && (!hasBun || !strings.HasPrefix(c.form, "būn")) {
			continue
		}
		src.cells = append(src.cells, vcell{form: prefix + c.form, tags: c.tags})
	}
	return src
}

// notDerived are the verbs (reviewed by hand) that look like a prefix and a verb but do not conjugate as that verb:
// pažinoti "to know (a person)" is no pa + žinoti (pažino, pažinau are pažinti's past): it borrows pažinti's present,
// pažįstu, pažįsta; pažinotis likewise (pažįstamės).
var notDerived = map[string]bool{"pažinoti": true, "pažinotis": true}

// deriveSource is the source of a verb with no table: the reflexive of its verb without -s (tikėtis: tikėti), or a
// prefix and a verb (nueiti: nu + eiti; susitikti: su + si + tikti; a split without -si- first); nil when neither, and
// for a verb of notDerived.
func deriveSource(word string, tables map[string][][]vcell) *verbSource {
	if notDerived[word] {
		return nil
	}
	if stem, ok := strings.CutSuffix(word, "tis"); ok {
		base := baseCells(word, tables[stem+"ti"])
		if len(base) == 0 {
			return nil
		}
		src := &verbSource{word: word, reflexive: true, base: map[string][]string{}}
		for _, c := range base {
			if r := reflexiveForm(c.form, c.tags); r != "" {
				src.cells = append(src.cells, vcell{form: r, tags: c.tags})
			}
			if isFinite(c.tags) && !isTeForm(c) {
				k := strings.Join(c.tags, ",")
				src.base[k] = append(src.base[k], c.form)
			}
		}
		return src
	}
	var withSi *verbSource
	for _, p := range verbPrefixes {
		rest, ok := strings.CutPrefix(word, p)
		if !ok {
			continue
		}
		if base := baseCells(word, tables[rest]); len(base) > 0 && !strings.HasSuffix(rest, "s") {
			return prefixed(word, p, rest, base)
		}
		if b, ok := strings.CutPrefix(rest, "si"); ok && withSi == nil {
			if base := baseCells(word, tables[b]); len(base) > 0 && !strings.HasSuffix(b, "s") {
				withSi = prefixed(word, p+"si", b, base)
			}
		}
	}
	return withSi
}

// contracts are the verbs whose forms in e-, ė- and y- merge with ne- and nebe-: eiti (neinu, nėjo, neiti, neik),
// būti (nesu, nesame, nėra, nebėra, nesantis) and esti (nesti).
var contracts = map[string]bool{"eiti": true, "būti": true, "esti": true}

// negated is a verb's negated forms: ne- before each form (nebe- too before a finite form and the infinitive),
// merged with an e-, ė- or y- form of eiti, būti and esti (contracts). A reflexive verb's finite forms and infinitive take -si- after the prefix and
// lose their ending (nesijaučiu, nesijausti); its participles are left out.
func negated(src *verbSource) []vcell {
	var out []vcell
	add := func(f string, tags []string, finite bool) {
		ne, nebe := "ne"+f, "nebe"+f
		if contracts[src.word] {
			switch {
			case f == "yra" || f == "yr":
				ne, nebe = "nė"+f[1:], "nebė"+f[1:]
			case strings.HasPrefix(f, "e") || strings.HasPrefix(f, "ė"):
				ne, nebe = "n"+f, "neb"+f // the e of ne merges: neinu, nėjau
			}
		}
		out = append(out, vcell{form: ne, tags: withNeg(tags)})
		if finite {
			out = append(out, vcell{form: nebe, tags: withNeg(tags)})
		}
	}
	if src.reflexive {
		add("si"+strings.TrimSuffix(src.word, "s"), []string{"INFN"}, true)
		for _, c := range src.cells {
			if !isFinite(c.tags) || isTeForm(c) {
				continue
			}
			var bases []string
			if src.base != nil {
				bases = src.base[strings.Join(c.tags, ",")]
			} else if u := unreflexive(c.form); u != "" {
				bases = []string{u}
			}
			for _, b := range bases {
				add("si"+b, c.tags, true)
			}
		}
		return out
	}
	add(src.word, []string{"INFN"}, true)
	for _, c := range src.cells {
		if !isTeForm(c) {
			add(c.form, c.tags, isFinite(c.tags))
		}
	}
	return out
}

// derivedForms is the derived rows: those of lt-words' verbs (for lt-forms) and of lt-words-ai's (for lt-forms-ai).
// rows holds lt-forms' forms and their lemmas, aiForms lt-forms-ai's (whose untagged row of the same verb a derived
// one replaces); entries holds every
// entry's word (both packs); aiVerbs are lt-words-ai's verbs; aiRows are lt-forms-ai's rows, whose verb forms with no
// source are negated as written (tagged neg only). A derived form is left out when it is already a row of its verb; a
// negated one also when it is a row of another word (netekti "to lose", not ne + tekti; nemokamas "free of charge")
// or an entry of its own.
func derivedForms(lx *lexicon, aiVerbs []string, aiRows []formRow, entries map[string]bool, rows, aiForms map[string][]string, st *deriveStats) (wikt, ai []formRow) {
	tables := verbTables(lx)
	st.choiceMisses = homographMisses(tables)
	type job struct {
		src     *verbSource
		out     *[]formRow
		derived bool
	}
	var jobs []job
	done := map[string]bool{}
	for _, l := range lx.lemmas {
		if l.pos != "verb" || done[l.word] {
			continue
		}
		done[l.word] = true
		if cells := allCells(tables[l.word]); len(cells) > 0 {
			jobs = append(jobs, job{&verbSource{word: l.word, cells: cells, reflexive: strings.HasSuffix(l.word, "s")}, &wikt, false})
		} else if src := deriveSource(l.word, tables); src != nil {
			if src.reflexive {
				st.reflexive++
			} else {
				st.prefixed++
			}
			jobs = append(jobs, job{src, &wikt, true})
		}
	}
	for _, w := range aiVerbs {
		if done[w] {
			continue
		}
		done[w] = true
		if src := deriveSource(w, tables); src != nil {
			if src.reflexive {
				st.reflexiveAI++
			} else {
				st.prefixedAI++
			}
			jobs = append(jobs, job{src, &ai, true})
		}
	}
	add := func(form, lemma string) { rows[form] = append(rows[form], lemma) }
	// The derived conjugations first, so that a negated form sees them.
	for _, j := range jobs {
		if !j.derived {
			continue
		}
		for _, c := range j.src.cells {
			if slices.Contains(rows[c.form], j.src.word) {
				st.asRow++
				continue
			}
			add(c.form, j.src.word)
			*j.out = append(*j.out, formRow{form: c.form, lemma: j.src.word, pos: "verb", tags: c.tags})
			st.forms++
		}
	}
	var negs []formRow
	keepNeg := func(out *[]formRow, r formRow) bool {
		switch {
		case strings.HasPrefix(r.form, "nene") && !strings.HasPrefix(r.lemma, "ne"):
			// ne- before a form that has it already (the AI's nepyk: nenepyk); a verb in ne- of its own (nešti,
			// neigti, nerimauti) does make nenešė, neneigia.
			st.doubleNeg++
		case entries[r.form]:
			st.asEntry++
		case len(rows[r.form]) > 0 || slices.ContainsFunc(aiForms[r.form], func(l string) bool { return l != r.lemma }):
			st.asRow++
		default:
			*out = append(*out, r)
			negs = append(negs, r)
			return true
		}
		return false
	}
	isAIVerb := map[string]bool{}
	for _, w := range aiVerbs {
		isAIVerb[w] = true
	}
	// A verb in nebe- (nebenorėti, nebeprisikiškiakopūsteliauti), or in ne- whose verb without it is one (negalėti:
	// galėti), is not negated again.
	negatedVerb := func(w string) bool {
		if strings.HasPrefix(w, "nebe") {
			return true
		}
		rest, ok := strings.CutPrefix(w, "ne")
		return ok && (lx.find(rest, "verb") != nil || len(tables[rest]) > 0 || isAIVerb[rest])
	}
	sourced := map[string]bool{}
	for _, j := range jobs {
		sourced[j.src.word] = true
		if negatedVerb(j.src.word) {
			continue
		}
		for _, c := range negated(j.src) {
			if keepNeg(j.out, formRow{form: c.form, lemma: j.src.word, pos: "verb", tags: c.tags}) {
				st.negated++
			}
		}
	}
	// lt-forms-ai's verb forms of a verb with no table and no source: ne- before each, tagged neg (a reflexive verb's
	// forms, whose particle moves, are left out; so is a form the AI wrote negated already: nepyk of pykti, neneigia of
	// neigti).
	for _, r := range aiRows {
		if r.pos != "verb" || sourced[r.lemma] || strings.HasSuffix(r.lemma, "s") || negatedVerb(r.lemma) {
			continue
		}
		if strings.HasPrefix(r.form, "ne") && !strings.HasPrefix(r.lemma, "ne") || strings.HasPrefix(r.form, "nene") {
			st.doubleNeg++
			continue
		}
		for _, n := range []formRow{{form: "ne" + r.form, tags: []string{"neg"}}, {form: "ne" + r.lemma, tags: []string{"INFN", "neg"}}} {
			n.lemma, n.pos = r.lemma, "verb"
			// The AI wrote this negated form of the verb already (nepykstu of pykti): no second row tagged neg.
			if slices.ContainsFunc(negs, func(x formRow) bool { return x.form == n.form && x.lemma == n.lemma }) ||
				slices.Contains(aiForms[n.form], n.lemma) {
				continue
			}
			if keepNeg(&ai, n) {
				st.aiNegated++
			}
		}
	}
	for _, n := range negs {
		add(n.form, n.lemma)
	}
	return wikt, ai
}

func (st deriveStats) report() string {
	s := fmt.Sprintf("- derived (derive.go): verbs conjugated from their verb's table: prefixed %d (lt-words-ai %d), reflexive %d (lt-words-ai %d); "+
		"their forms %d; negated forms %d (of lt-forms-ai's untagged verb forms %d); left out as an entry of its own %d, as a row of the verb already %d, "+
		"as ne- before a form in ne- already %d\n",
		st.prefixed, st.prefixedAI, st.reflexive, st.reflexiveAI, st.forms, st.negated, st.aiNegated, st.asEntry, st.asRow, st.doubleNeg)
	if len(st.choiceMisses) > 0 {
		s += "- homograph choices (homographChoice) whose form is in no table of their verb, given the forms the tables share " +
			"instead (update the list): " + strings.Join(st.choiceMisses, "; ") + "\n"
	}
	return s
}
