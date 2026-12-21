package lexicon

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// The labels of a gloss (#789, docs/contracts/senses "Marks"): the
// parenthesised notes at its start or at its end ("(vulgar, slang) to come",
// "to fuck (vulgar)", "(Brasilien, abwertend) Prostituierte"), read in
// English and German, the languages of the packs' meanings. A note in the
// middle ("Hintern, (derb) Arsch") describes the word after it, not the
// headword, and is no label. The word lists are the fixture's labelWords.

// Label words: a word of a note that starts with one of them, ignoring
// case, names the label ("(ethnic slur)", "(umgangssprachlich, vulgär)";
// "(inoffensive)" names none).
var (
	SlurLabelWords       = []string{"slur", "ethnophaulism", "homophob", "racist", "diskriminierend", "rassistisch"}
	VulgarLabelWords     = []string{"vulgar", "expletive", "obscen", "vulgär", "obszön", "ordinär"}
	DerogatoryLabelWords = []string{"derog", "pejorativ", "offensive", "disparag", "contemptu", "insult", "abwertend", "beleidigend", "abschätzig", "verächtlich", "schimpfwort"}
	// NotLabelWords start like a label word and are none: the Latin of a
	// species name ("chard (Beta vulgaris)", "fennel (Foeniculum vulgare)").
	NotLabelWords = []string{"vulgaris", "vulgare"}
	// QualifierWords before a vulgar or derogatory label word in the same
	// item of a note (items are separated by commas and semicolons) make it
	// no rude label ("(sometimes derog.)", "(originally pejorative)"); a slur
	// stays one ("(sometimes a slur)").
	QualifierWords = []string{"sometimes", "often", "can", "originally", "formerly", "occasionally", "manchmal", "oft", "teilweise", "ursprünglich", "mitunter"}
	// NegationWords before any label word in its item make it none ("(not
	// derogatory)", "(non-offensive)", "(nicht abwertend)").
	NegationWords = []string{"not", "non", "nicht", "kein", "keine"}
	// DiminutiveWords in a note, or starting the gloss's text ("diminutive of
	// дом"), make its derogatory labels none: a diminutive or augmentative
	// "pejorative" is a form, not an insult (домишко, городишко, livreco).
	DiminutiveWords = []string{"diminutive", "augmentative", "diminutiv", "augmentativ", "verkleinerungsform", "vergrößerungsform"}
	// EuphemismWords in a note keep the explicit words off ("(euphemistic)").
	EuphemismWords = []string{"euphemis", "verhüllend"}
)

// glossLabels is what the label notes of a gloss say.
type glossLabels struct {
	mark  string // the strongest rude label, "" for none
	named bool   // a label word was named, whether it counted or not
}

// wordsOf splits a text into its words: runs of letters and marks, lower
// case.
func wordsOf(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) })
}

// startsWithAny reports whether word starts with one of stems.
func startsWithAny(word string, stems []string) bool {
	for _, s := range stems {
		if strings.HasPrefix(word, s) {
			return true
		}
	}
	return false
}

// labelNotePattern is a parenthesised note without nested parentheses.
var labelNotePattern = regexp.MustCompile(`\(([^()]*)\)`)

// labelNotes are the notes of g at its start and at its end: a run of
// notes with only white space before it (from the start), and one with only
// white space after it (to the end).
func labelNotes(g string) []string {
	found := labelNotePattern.FindAllStringSubmatchIndex(g, -1)
	label := make([]bool, len(found))
	at := 0
	for i, f := range found {
		if strings.TrimSpace(g[at:f[0]]) != "" {
			break
		}
		label[i], at = true, f[1]
	}
	at = len(g)
	for i := len(found) - 1; i >= 0; i-- {
		if strings.TrimSpace(g[found[i][1]:at]) != "" {
			break
		}
		label[i], at = true, found[i][0]
	}
	var out []string
	for i, f := range found {
		if label[i] {
			out = append(out, g[f[2]:f[3]])
		}
	}
	return out
}

// noteLabels reads the label notes of g: the strongest rude label (slur,
// then vulg, then derog), whether any label word was named, and whether a
// note calls it a euphemism.
func noteLabels(g string) (glossLabels, bool) {
	var out glossLabels
	euph := false
	text := strings.TrimSpace(labelNotePattern.ReplaceAllString(g, ""))
	formOf := false
	if w := wordsOf(text); len(w) > 0 && startsWithAny(w[0], DiminutiveWords) {
		formOf = true
	}
	for _, n := range labelNotes(g) {
		all := wordsOf(n)
		diminutive := formOf
		for _, w := range all {
			diminutive = diminutive || startsWithAny(w, DiminutiveWords)
			euph = euph || startsWithAny(w, EuphemismWords)
		}
		for item := range strings.FieldsFuncSeq(n, func(r rune) bool { return r == ',' || r == ';' }) {
			words := wordsOf(item)
			for i, w := range words {
				mark := ""
				switch {
				case slices.Contains(NotLabelWords, w):
					continue
				case startsWithAny(w, SlurLabelWords):
					mark = MarkSlur
				case startsWithAny(w, VulgarLabelWords):
					mark = MarkVulgar
				case startsWithAny(w, DerogatoryLabelWords):
					mark = MarkDerogatory
				default:
					continue
				}
				out.named = true
				before := words[:i]
				switch {
				case anyWord(before, NegationWords):
				case mark != MarkSlur && anyWord(before, QualifierWords):
				case mark == MarkDerogatory && diminutive:
				default:
					out.mark = stronger(out.mark, mark)
				}
			}
		}
	}
	return out, euph
}

// anyWord reports whether one of words is one of list.
func anyWord(words, list []string) bool {
	return slices.ContainsFunc(words, func(w string) bool { return slices.Contains(list, w) })
}
