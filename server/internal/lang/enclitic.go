package lang

import (
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Spanish enclitic pronouns (#207, Spanish plan S8). Spanish writes the object
// pronouns of an infinitive, a gerund or an affirmative imperative joined to
// the verb, without a hyphen: dámelo (da + me + lo), levantarse (levantar +
// se), diciéndole (diciendo + le), hazlo (haz + lo), comérselo (comer + se +
// lo). EncliticReadings lists the ways a word splits into a verb form and such
// pronouns; the lookup (lookup.encliticProbes) keeps a reading only when the
// form index knows its stem as an infinitive, a gerund or an affirmative
// imperative, so pelo, hola and dimes stay as they are.

// esClitics are the Spanish object pronouns a verb form may end with
// (lookup.encliticProbes looks each up as a pronoun), the profile's Clitics.
var esClitics = map[string]string{"me": "pronoun", "te": "pronoun", "se": "pronoun", "nos": "pronoun", "os": "pronoun",
	"lo": "pronoun", "la": "pronoun", "los": "pronoun", "las": "pronoun", "le": "pronoun", "les": "pronoun"}

// esFirstClitics are the pronouns that may stand before another one: se, then
// a person (se me, se te, se nos, se os, se lo), a person before a third
// person (me lo, te la, nos los, os las).
var esFirstClitics = []string{"me", "te", "se", "nos", "os"}

// maxEnclitics is the most pronouns read off one word: two (dámelo,
// comérselo); three (llévatemelo) is rare enough to leave unread.
const maxEnclitics = 2

// minEncliticStem is the shortest verb form a pronoun is read off (di in
// dime, id in idos).
const minEncliticStem = 2

// Enclitic is one reading of a word as a verb form and its pronouns: Stem
// the verb form as the form index writes it (da for dámelo, vamos for
// vámonos, sentad for sentaos), Pronouns the pronouns in the order the word
// writes them (me, lo).
type Enclitic struct {
	Stem     string
	Pronouns []string
}

// EncliticReadings returns, in Spanish, the readings of word (any case) as a
// verb form with one or two pronouns joined: the most pronouns first, then
// the longer stem. A reading's stem is the word without its pronouns, written
// as the form index writes the verb form: without the accent the pronouns
// made it take (dámelo is da + me + lo, diciéndole diciendo + le), with an
// accent it writes anyway (oírlo is oír + lo), with the s a first person
// plural drops before nos and se (vámonos is vamos + nos, démoselo demos +
// se + lo) and the d a second person plural drops before os (sentaos is
// sentad + os, idos id + os, vestíos vestid + os). A reading whose accent
// breaks the spelling rules is left out: hablase is no habla + se (that is
// háblase), and comérse no comer + se; so is a d before os (estados is no
// estad + os). Nil in other languages, and when no reading fits.
func EncliticReadings(language, word string) []Enclitic {
	if primary, _, _ := strings.Cut(strings.ToLower(language), "-"); primary != "es" {
		return nil
	}
	w := strings.ToLower(norm.NFC.String(word))
	var out []Enclitic
	var split func(rest string, pronouns []string)
	split = func(rest string, pronouns []string) {
		if len(pronouns) == maxEnclitics {
			return
		}
		for p := range esClitics {
			stem, ok := strings.CutSuffix(rest, p)
			if !ok || len([]rune(stem)) < minEncliticStem || len(pronouns) > 0 && !slices.Contains(esFirstClitics, p) {
				continue
			}
			ps := append([]string{p}, pronouns...)
			for _, s := range encliticStems(stem, ps) {
				out = append(out, Enclitic{Stem: s, Pronouns: ps})
			}
			split(stem, ps)
		}
	}
	split(w, nil)
	slices.SortStableFunc(out, func(a, b Enclitic) int {
		if len(a.Pronouns) != len(b.Pronouns) {
			return len(b.Pronouns) - len(a.Pronouns)
		}
		if la, lb := len([]rune(a.Stem)), len([]rune(b.Stem)); la != lb {
			return lb - la
		}
		return strings.Compare(a.Stem, b.Stem)
	})
	return slices.CompactFunc(out, func(a, b Enclitic) bool {
		return a.Stem == b.Stem && slices.Equal(a.Pronouns, b.Pronouns)
	})
}

// encliticStems are the verb forms written stem may stand for before
// pronouns, whose spelling with them follows the accent rules.
func encliticStems(written string, pronouns []string) []string {
	accented := strings.ContainsAny(written, "áéíóú")
	plain := stripAcute(written)
	// A second person plural drops its d before os (sentaos is sentad + os):
	// a word written with it is a participle or a noun (estados, dados), id
	// + os (idos) aside.
	if pronouns[0] == "os" && strings.HasSuffix(written, "d") && written != "id" {
		return nil
	}
	var out []string
	// An accent the verb form writes alone (oír, reír): kept with the pronouns.
	if accented {
		out = append(out, written)
	}
	// An accent the pronouns made the word take, or none.
	if acuteCount(written) <= 1 {
		var cands []string
		switch pronouns[0] {
		case "nos":
			// The s of a first person plural is dropped before nos (vámonos, sentémonos).
			if strings.HasSuffix(plain, "mo") {
				cands = append(cands, plain+"s")
			}
		case "os":
			// The d of a second person plural is dropped before os (sentaos,
			// idos); an -ir verb's i takes the accent that keeps it a syllable
			// of its own (vestíos is vestid + os, reíos reíd + os).
			if strings.HasSuffix(written, "í") {
				for _, c := range []string{written + "d", plain + "d"} {
					if !slices.Contains(out, c) {
						out = append(out, c)
					}
				}
			}
			cands = append(cands, plain+"d")
		case "se":
			// The s of a first person plural is dropped before se too
			// (démoselo is demos + se + lo).
			if strings.HasSuffix(plain, "mo") {
				cands = append(cands, plain+"s")
			}
		}
		cands = append(cands, plain)
		for _, c := range cands {
			if encliticSpelling(c, len(pronouns)) == accented && !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
	}
	return out
}

// acuteCount is the number of acute accents on a, e, i, o and u in s.
func acuteCount(s string) int {
	n := 0
	for _, c := range s {
		if strings.ContainsRune("áéíóú", c) {
			n++
		}
	}
	return n
}

// stripAcute takes the acute accents off a, e, i, o and u.
func stripAcute(s string) string {
	return strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u").Replace(s)
}

// encliticSpelling reports whether the verb form stem (written without an
// accent the pronouns could have added, or with its own) takes a written
// accent with n pronouns joined: each pronoun adds a syllable after the
// stressed one, and a word stressed on its third syllable from the end or
// earlier writes the accent (da-me-lo, di-cien-do-le). A form with its own
// accent keeps it (oír-se, re-ír-se).
func encliticSpelling(stem string, n int) bool {
	if strings.ContainsAny(stem, "áéíóú") {
		return true
	}
	return stressFromEnd(stem)+n >= 3
}

// stressFromEnd is the syllable a Spanish word written without an accent is
// stressed on, counted from its end (1 the last): the next to last when it
// ends in a vowel, n or s and has two syllables or more, else the last.
func stressFromEnd(word string) int {
	r := []rune(word)
	if len(r) == 0 || spanishSyllables(r) < 2 {
		return 1
	}
	if last := r[len(r)-1]; strings.ContainsRune("aeiouns", last) {
		return 2
	}
	return 1
}

// spanishSyllables counts the syllables of an unaccented Spanish word: its
// vowel groups, two strong vowels (a, e, o) side by side counting two (le-e,
// ca-er), the u of qu, and of gu before e or i, counting none (si-gue).
func spanishSyllables(r []rune) int {
	strong := func(c rune) bool { return c == 'a' || c == 'e' || c == 'o' }
	vowel := func(i int) bool {
		switch r[i] {
		case 'a', 'e', 'o', 'i', 'ü':
			return true
		case 'u':
			silent := i > 0 && (r[i-1] == 'q' || r[i-1] == 'g' && i+1 < len(r) && (r[i+1] == 'e' || r[i+1] == 'i'))
			return !silent
		}
		return false
	}
	n := 0
	for i := range r {
		if !vowel(i) {
			continue
		}
		if i > 0 && vowel(i-1) && !(strong(r[i]) && strong(r[i-1])) {
			continue
		}
		n++
	}
	return n
}
