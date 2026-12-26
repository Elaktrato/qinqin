package main

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/csv"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"qinqin/tools/internal/packkit"
)

// en-frequency: how often English words occur in film and TV subtitles, FrequencyWords' list grouped by en-words'
// headwords through their forms (en-forms).
const (
	idFrequency = "en-frequency"
	freqURL     = "https://github.com/hermitdave/FrequencyWords"
	// maxPrior caps the evidence every candidate word of a shared form starts from, so a word with a few counts of
	// its own cannot take all of a common form (saw: see, not the tool), while a word with much takes nearly all.
	maxPrior = 100.0
)

// minNameLines is how many German and Croatian translation lines a lower-case word spelled like a first name needs
// to take the list's count of that spelling.
const minNameLines = 3

// minHeadLines is how many German and Croatian translation lines a headword needs to keep half of an inflected
// form of another word spelled like it.
const minHeadLines = 3

// freqStats counts the list's rows.
type freqStats struct {
	lines, bad, matched, shared, unmatched int
	all, matchedCount                      int64
	topUnmatched                           []string
}

// contractionParts are the first parts of negative contractions as the list splits them, with their verb.
var contractionParts = map[string]string{
	"don": "do", "didn": "do", "doesn": "do", "isn": "be", "wasn": "be", "aren": "be", "weren": "be",
	"haven": "have", "hasn": "have", "hadn": "have", "wouldn": "would", "couldn": "could", "shouldn": "should",
	"mustn": "must", "needn": "need", "shan": "shall", "ain": "be",
	// won't: won, t. The list's won is mostly won't, not the past of win.
	"won": "will",
}

// contractionTails are the parts after the apostrophe as the list splits contractions (don't: t; it's: s; I'll: ll):
// they count for no word (not the letter t).
var contractionTails = []string{"t", "s", "m", "d", "ll", "re", "ve"}

// freqForm is what a lower-case form of the list stands for: the headwords spelled so, in the case that wins (to,
// not the initialism TO), and the headwords it is a form of (went: go).
type freqForm struct {
	heads, of []string
}

// caseRank orders the spellings of one lower-case form that weigh the same (bestSpelling): lower case, then a
// capital first letter (January), then anything else (TO, IT).
func caseRank(w string) int {
	switch {
	case w == strings.ToLower(w):
		return 0
	case w == strings.ToUpper(w[:1])+strings.ToLower(w[1:]):
		return 1
	}
	return 2
}

// bestSpelling is the spelling of one lower-case form that takes the list's count, "" for none. A spelling weighs its
// English senses and German and Croatian translation lines. An initialism (TO, BRO) yields to any other spelling
// that weighs anything; another spelling takes the count from the lower-case one only when it weighs more than twice
// as much (China, August, English; but death, not the personified Death; march, may); a capitalised spelling that
// weighs nothing takes none.
func bestSpelling(sp []string, weight map[string]int) string {
	if slices.ContainsFunc(sp, func(w string) bool { return caseRank(w) < 2 && weight[w] > 0 }) {
		sp = slices.DeleteFunc(slices.Clone(sp), func(w string) bool { return caseRank(w) == 2 })
	}
	best := slices.MinFunc(sp, func(a, b string) int {
		return cmp.Or(cmp.Compare(weight[b], weight[a]), cmp.Compare(caseRank(a), caseRank(b)))
	})
	if i := slices.IndexFunc(sp, func(w string) bool { return caseRank(w) == 0 }); i >= 0 && weight[best] <= 2*weight[sp[i]] {
		best = sp[i]
	}
	if caseRank(best) > 0 && weight[best] == 0 {
		return ""
	}
	return best
}

// freqTargets maps a lower-case form to what it stands for. A US spelling counts for its British headword (color:
// colour), which is the word taught. The pronoun I, not the letter or numeral i, takes the list's "i".
func freqTargets(lx *lexicon) map[string]*freqForm {
	out := map[string]*freqForm{}
	at := func(form string) *freqForm {
		k := strings.ToLower(form)
		if out[k] == nil {
			out[k] = &freqForm{}
		}
		return out[k]
	}
	headOf := func(l *lemma) string {
		if l.variety == "US" && l.spelling != "" { // not story, a word of its own beside storey
			return l.spelling
		}
		return l.word
	}
	// The list is in lower case: bestSpelling picks the spelling of a form that takes its count.
	spellings := map[string][]string{}
	weight, lines := map[string]int{}, map[string]int{}
	for _, l := range lx.lemmas {
		k := strings.ToLower(l.word)
		if !slices.Contains(spellings[k], l.word) {
			spellings[k] = append(spellings[k], l.word)
		}
		weight[l.word] += len(l.translations) + len(l.senses)
		lines[l.word] += len(l.translations)
	}
	// The list splits a negative contraction at its apostrophe (don't: don, t): the first part counts for its verb,
	// not for the headword spelled so (to don a coat).
	for frag, verb := range contractionParts {
		if lx.byKey[wpKey(verb, "verb")] != nil {
			at(frag).of = []string{verb}
		}
	}
	for _, l := range lx.lemmas {
		k := strings.ToLower(l.word)
		if _, ok := contractionParts[k]; ok {
			continue
		}
		best := bestSpelling(spellings[k], weight)
		if k == "i" {
			best = "I"
		}
		// The list's count of a first name (john, harry, eric) is the name's, not a rare word's spelled so; a word
		// with a few German and Croatian lines (tom, ray, will, hope) keeps it.
		if lx.names[k] && best == k && lines[headOf(l)] < minNameLines {
			best = ""
		}
		// A single letter other than a and I is list noise (l for a misread I, o, c), not the letter's name.
		if l.word == best && (utf8.RuneCountInString(l.word) > 1 || k == "a" || k == "i") {
			f := at(l.word)
			if w := headOf(l); !slices.Contains(f.heads, w) {
				f.heads = append(f.heads, w)
			}
		}
		if !formsLead(l) {
			continue // cum's forms (came) are come's
		}
		for _, r := range l.forms {
			if _, ok := contractionParts[strings.ToLower(r.form)]; ok {
				continue
			}
			f := at(r.form)
			if w := headOf(l); !slices.Contains(f.of, w) {
				f.of = append(f.of, w)
			}
		}
	}
	// An initialism does not take an inflected form of another word (MET: met is meet's; CATS), and a headword keeps
	// half of an inflected form spelled like it only with a few German and Croatian lines of its own (people, left;
	// not were, the fandom noun, or came, the glazing strip): otherwise it shares the form like the words it is a
	// form of.
	for _, f := range out {
		if len(f.of) == 0 {
			continue
		}
		f.heads = slices.DeleteFunc(f.heads, func(w string) bool { return caseRank(w) == 2 })
		for _, w := range f.heads {
			if lines[w] < minHeadLines && !slices.Contains(f.of, w) {
				f.of = append(f.of, w)
			}
		}
		f.heads = slices.DeleteFunc(f.heads, func(w string) bool { return lines[w] < minHeadLines })
	}
	return out
}

// countFrequency reads a FrequencyWords list ("form count" per line) and gives each headword its count: the counts of
// the forms that are only its own, and its share of a form several words have, in proportion to the counts of their
// own forms. A form that is a headword keeps at least half of its count (people, the plural of person, is a word
// of its own; left is more than the past of leave), unless freqTargets moved it among the shared words.
func countFrequency(path string, targets map[string]*freqForm, st *freqStats) (map[string]float64, error) {
	r, err := packkit.Open(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	type row struct {
		heads, ws []string
		n         float64
	}
	var rows []row
	evidence := map[string]float64{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		st.lines++
		form, num, ok := strings.Cut(strings.TrimSpace(sc.Text()), " ")
		n, err := strconv.ParseInt(num, 10, 64)
		if !ok || err != nil || n <= 0 {
			st.bad++
			continue
		}
		st.all += n
		var heads, ws []string
		if f := targets[strings.ToLower(form)]; f != nil && !slices.Contains(contractionTails, form) {
			heads = f.heads
			ws = slices.Clone(f.heads)
			for _, w := range f.of {
				if !slices.Contains(ws, w) {
					ws = append(ws, w)
				}
			}
		}
		if len(ws) == 0 {
			st.unmatched++
			if len(st.topUnmatched) < 30 {
				st.topUnmatched = append(st.topUnmatched, form)
			}
			continue
		}
		st.matched++
		st.matchedCount += n
		if len(ws) == 1 {
			evidence[ws[0]] += float64(n)
		} else {
			st.shared++
			for _, w := range heads {
				evidence[w] += float64(n) / 2 / float64(len(heads)) // the half a headword keeps (yes, not ye)
			}
		}
		rows = append(rows, row{heads, ws, float64(n)})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	counts := map[string]float64{}
	for _, r := range rows {
		if len(r.ws) == 1 {
			counts[r.ws[0]] += r.n
			continue
		}
		n := r.n
		if len(r.heads) > 0 {
			for _, w := range r.heads {
				counts[w] += n / 2 / float64(len(r.heads))
			}
			n /= 2
		}
		prior := min(n/float64(len(r.ws)), maxPrior)
		total := 0.0
		for _, w := range r.ws {
			total += evidence[w] + prior
		}
		for _, w := range r.ws {
			counts[w] += n * (evidence[w] + prior) / total
		}
	}
	return counts, nil
}

// frequencyCSV is the pack's freq.csv: term (the headword), an empty reading (it matches every entry of the word),
// rank; most frequent first.
func frequencyCSV(words []string) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"term", "reading", "rank"}); err != nil {
		return nil, err
	}
	for i, word := range words {
		if err := w.Write([]string{word, "", strconv.Itoa(i + 1)}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func frequencyManifest(version, commit string) packkit.Manifest {
	return packkit.Manifest{
		ID: idFrequency, Name: "English word frequency (subtitles)", Version: version, Type: "frequency",
		Language: "en", License: "CC BY-SA 4.0", Format: "freq-csv",
		Attribution: "FrequencyWords by Hermit Dave (" + freqURL + ", commit " + commit[:min(7, len(commit))] + "), from the OpenSubtitles 2018 corpus (opus.nlpl.eu); " +
			"word forms grouped by the words and forms of en-words and en-forms (" + enCredit + ")",
		Notice: "How often English words occur in film and TV subtitles: Hermit Dave's [FrequencyWords](" + freqURL + ") list for " +
			"English (OpenSubtitles 2018, [CC BY-SA 4.0](" + packkit.BySA4URI + ")). qinqin added the counts of every form of a word to " +
			"its dictionary form (went and gone to go), using the words and forms of the en-words and en-forms packs (Wiktionary, " +
			"CC BY-SA 4.0), and the counts of an American spelling to its British headword (color to colour); a form of several words " +
			"is shared among them by how often each word's own forms occur. This was done automatically and may contain errors.",
	}
}

// writeFrequency writes en-frequency from the full list and returns its report.
func writeFrequency(c buildConfig, lx *lexicon, inputs []string) (string, []string, error) {
	var st freqStats
	counts, err := countFrequency(c.freq, freqTargets(lx), &st)
	if err != nil {
		return "", nil, fmt.Errorf("%s: %w", c.freq, err)
	}
	ranked := make([]string, 0, len(counts))
	for w, n := range counts {
		if n > 0 {
			ranked = append(ranked, w)
		}
	}
	if len(ranked) == 0 {
		return "", nil, fmt.Errorf("%s: no form matched a word", c.freq)
	}
	slices.SortFunc(ranked, func(a, b string) int { return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b)) })
	data, err := frequencyCSV(ranked)
	if err != nil {
		return "", nil, err
	}
	m := frequencyManifest(c.version, c.freqCommit)
	if err := packkit.WritePack(filepath.Join(c.out, idFrequency), m, map[string][]byte{
		"freq.csv": data,
		"LICENSE": []byte(packkit.BySALicence("the frequency list in this directory (freq.csv), from Hermit Dave's FrequencyWords (" + freqURL +
			"), grouped by the words and forms of en-words and en-forms (English Wiktionary via kaikki.org).")),
		"ATTRIBUTION.md": []byte(attribution(m, append(slices.Clone(inputs), fmt.Sprintf("%d words ranked", len(ranked)))...)),
	}); err != nil {
		return "", nil, err
	}
	pct := strconv.FormatFloat(100*float64(st.matchedCount)/float64(max(st.all, 1)), 'f', 1, 64)
	return fmt.Sprintf("\n## en-frequency\n\n- list lines: %d (malformed %d); a word or a form of one: %d (%s%% of the running words; "+
		"shared among several words %d); no word: %d\n- words ranked: %d\n- the first 40: %s\n- the most frequent forms with no word: %s\n",
		st.lines, st.bad, st.matched, pct, st.shared, st.unmatched, len(ranked), strings.Join(ranked[:min(40, len(ranked))], ", "),
		strings.Join(st.topUnmatched, ", ")), ranked, nil
}

// freqInput is the list's line in ATTRIBUTION.md.
func freqInput(c buildConfig) string {
	size, sum, err := packkit.FileSHA256(c.freq)
	if err != nil {
		return "FrequencyWords' English list at commit " + c.freqCommit
	}
	return fmt.Sprintf("FrequencyWords' English list (%s at commit %s, %d bytes, SHA-256 %s; server/tools/englishpacks/pin.json)", freqURL, c.freqCommit, size, sum)
}
