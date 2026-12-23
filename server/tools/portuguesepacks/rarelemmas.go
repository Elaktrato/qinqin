package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"

	"qinqin/tools/internal/packkit"
)

// False lemmas of the form index (the Portuguese course's follow-up): Wiktionary conjugates every verb it lists, so a
// rare verb's forms are written like common words of another part of speech (aquela, a form of aquelar; quarto of
// quartar; humana of humanar; começo of comedir), and an obsolete form of another verb gets a table of invented forms
// (far, "obsolete form of fazer": fada, fado, fava). A reader then names the rare verb beside the word, and
// Tatoeba's sentences are filed under it. Two rules leave such rows out of pt-forms; pt-words keeps the verbs and their
// tables:
//
//   - an entry every sense of which is an obsolete form of another word (far, durmir|verb|2) gives no forms: the
//     word it is a form of has its own;
//   - a verb's form that is also another part of speech's word (a headword of pt-words, or a form of a noun, an
//     adjective, a determiner, a pronoun, a contraction) is left out for that verb when the verb's own forms (those
//     that are no other word's) are counted, in the subtitle list pt-frequency is built from, under a hundredth of
//     that form's count: aquela 69,918 against aquelar's 9, quarto 63,295 against quartar's 31. A form the list does
//     not count stays, and so does every form of a verb in use: nada of nadar (7,554 against 438,483), casa of
//     casar, sobre of sobrar, bomba of bombar, vela of velar.

// rareVerbShare: a verb's own forms must be counted at least a hundredth of a shared form's count for that form to stay
// the verb's.
const rareVerbShare = 100

// formsPrune is what writeForms leaves out of pt-forms: the tables of the keys in noTables, and with counts (the
// frequency list's counts by lower-case form) the rare verbs' forms that are another part of speech's word.
type formsPrune struct {
	noTables map[string]bool
	counts   map[string]int64
}

// rareVerbRow is a row left out: the form, its count in the list, the verb and the count of the verb's own forms.
type rareVerbRow struct {
	form, verb string
	count, own int64
}

// obsoleteFormKeys are the keys of the entries every sense of which is an obsolete form of another word.
func (lx *lexicon) obsoleteFormKeys() map[string]bool {
	keys := map[string]bool{}
	for _, l := range lx.lemmas {
		if l.obsoleteForm && l.spelling == "" {
			keys[l.key] = true
		}
	}
	return keys
}

// dropRareVerbForms leaves out the rows of a verb whose form is also another part of speech's word and whose own forms
// the list counts under a hundredth of the form's count (above). It keeps the rows' order and counts what it leaves
// out in st.
func dropRareVerbForms(rows []formRow, lines []dictLine, counts map[string]int64, st *formsStats) []formRow {
	key := func(s string) string { return strings.ToLower(s) }
	// The words of each lower-case form: its rows' lemma and part of speech, and pt-words' headwords written so.
	type word struct{ lemma, pos string }
	words := map[string][]word{}
	addWord := func(form string, w word) {
		if !slices.Contains(words[form], w) {
			words[form] = append(words[form], w)
		}
	}
	for _, r := range rows {
		addWord(key(r.form), word{r.lemma, r.pos})
	}
	for _, l := range lines {
		if len(l.POS) > 0 {
			addWord(key(l.Written), word{l.Written, l.POS[0]})
		}
	}
	// A verb's own count: the forms that are its alone, each once.
	own := map[string]int64{}
	counted := map[string]bool{}
	for _, r := range rows {
		f := key(r.form)
		if r.pos != "verb" || counted[f+"\t"+r.lemma] {
			continue
		}
		counted[f+"\t"+r.lemma] = true
		if ws := words[f]; len(ws) == 1 && ws[0] == (word{r.lemma, "verb"}) {
			own[r.lemma] += counts[f]
		}
	}
	otherPOS := func(f string) bool {
		return slices.ContainsFunc(words[f], func(w word) bool { return w.pos != "verb" })
	}
	dropped := map[string]bool{}
	kept := rows[:0]
	for _, r := range rows {
		f := key(r.form)
		if r.pos == "verb" && f != key(r.lemma) && otherPOS(f) && own[r.lemma]*rareVerbShare < counts[f] {
			st.rows--
			if !dropped[f+"\t"+r.lemma] {
				dropped[f+"\t"+r.lemma] = true
				st.rareVerbRows = append(st.rareVerbRows, rareVerbRow{form: r.form, verb: r.lemma, count: counts[f], own: own[r.lemma]})
			}
			continue
		}
		kept = append(kept, r)
	}
	slices.SortStableFunc(st.rareVerbRows, func(a, b rareVerbRow) int { return cmp.Compare(b.count, a.count) })
	return kept
}

// report is the REPORT.md lines of what prune left out.
func (p formsPrune) report(st formsStats) string {
	var b strings.Builder
	if st.obsoleteFormRows > 0 {
		fmt.Fprintf(&b, "- forms of the tables of entries that are an obsolete form of another word, left out: %d\n", st.obsoleteFormRows)
	}
	if p.counts == nil {
		return b.String()
	}
	verbs := map[string]bool{}
	for _, r := range st.rareVerbRows {
		verbs[r.verb] = true
	}
	var top []string
	for _, r := range st.rareVerbRows[:min(len(st.rareVerbRows), 40)] {
		top = append(top, fmt.Sprintf("%s %d → %s %d", r.form, r.count, r.verb, r.own))
	}
	fmt.Fprintf(&b, "- forms of a rare verb that are another part of speech's word, left out for the verb (its own forms counted "+
		"under a %dth of the form's): %d forms of %d verbs; the most frequent (form count → verb, its own forms' count): %s\n",
		rareVerbShare, len(st.rareVerbRows), len(verbs), strings.Join(top, ", "))
	return b.String()
}

// frequencyPin is the part of tools/ptfrequency/pin.json the build checks the list against.
type frequencyPin struct {
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// readFrequencyList reads FrequencyWords' list (a form and its count per line, space-separated) after checking its
// size and SHA-256 against the pin pt-frequency is built with; the counts are summed by lower-case form.
func readFrequencyList(path, pinPath string) (map[string]int64, error) {
	raw, err := os.ReadFile(pinPath)
	if err != nil {
		return nil, err
	}
	var pin frequencyPin
	if err := json.Unmarshal(raw, &pin); err != nil {
		return nil, fmt.Errorf("%s: %w", pinPath, err)
	}
	size, sum, err := packkit.FileSHA256(path)
	if err != nil {
		return nil, err
	}
	if size != pin.Bytes || sum != pin.SHA256 {
		return nil, fmt.Errorf("%s: %d bytes, sha256 %s; %s pins %d bytes, sha256 %s", path, size, sum, pinPath, pin.Bytes, pin.SHA256)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	counts := map[string]int64{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		form, count, ok := strings.Cut(strings.TrimSpace(sc.Text()), " ")
		if !ok {
			continue
		}
		c, err := strconv.ParseInt(strings.TrimSpace(count), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		counts[strings.ToLower(norm.NFC.String(form))] += c
	}
	return counts, sc.Err()
}
