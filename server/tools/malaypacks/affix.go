package main

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// The affix rules: Standard Malay builds words with prefixes (meN-, di-,
// ber-, ter-, peN-, per-, ke-, se-), suffixes (-kan, -i, -an), circumfixes
// (ke-...-an, peN-...-an), enclitics (-nya, -ku, -mu, ku-, kau-), particles
// (-lah, -kah, -tah, -pun) and doubling (buku-buku, berlari-lari). The rule
// engine of the server (docs/contracts/lemma/README.md) only rewrites
// suffixes, so the rules run here, at build time, and what they find goes
// into the ms-forms index: a form is led to the nearest word the
// dictionaries have, the one fewest rules away (memberikan to memberi, not
// beri; dimakan to makan).

// step is one rule applied to a form: the form it gives and the grammeme
// it names (formGrammeme), if any.
type step struct {
	form, tag string
}

// minRoot is the shortest root a rule may leave, in letters; a suffix
// leaves at least minSuffixStem.
const (
	minRoot       = 2
	minSuffixStem = 3
	maxSteps      = 4
	maxAnalyses   = 3
)

var (
	particles = []string{"lah", "kah", "tah", "pun"}
	enclitics = []string{"nya", "ku", "mu"}
	suffixes  = []string{"kan", "an", "i"}
	vowels    = "aeiou"
)

func startsVowel(s string) bool { return s != "" && strings.ContainsRune(vowels, rune(s[0])) }

func startsAny(s string, of ...string) bool {
	return slices.ContainsFunc(of, func(p string) bool { return strings.HasPrefix(s, p) })
}

// nasal are the roots the nasal prefix (meN- with tag, peN- without) may
// stand on, by its spelling: membaca is baca, memukul pukul, menulis tulis,
// mengirim kirim, menyapu sapu, mengecat cat, melihat lihat.
func nasal(rest, tag string) []step {
	var out []step
	add := func(r string) {
		if utf8.RuneCountInString(r) >= minRoot {
			out = append(out, step{r, tag})
		}
	}
	if strings.HasPrefix(rest, "nge") {
		add(rest[3:]) // mengecat, pengebom: a root of one syllable
	}
	switch {
	case strings.HasPrefix(rest, "ny"):
		add("s" + rest[2:])
		add(rest) // menyanyi is nyanyi
	case strings.HasPrefix(rest, "ng"):
		r := rest[2:]
		if startsVowel(r) || startsAny(r, "g", "h", "kh") {
			add(r)
		}
		if startsVowel(r) {
			add("k" + r)
		}
	case strings.HasPrefix(rest, "m"):
		r := rest[1:]
		if startsAny(r, "b", "f", "v") {
			add(r)
		}
		if startsVowel(r) {
			add("p" + r)
		}
		add(rest) // memasak is masak
	case strings.HasPrefix(rest, "n"):
		r := rest[1:]
		if startsAny(r, "c", "d", "j", "z", "sy") {
			add(r)
		}
		if startsVowel(r) {
			add("t" + r)
		}
		add(rest) // menanti is nanti too
	case startsAny(rest, "l", "r", "w", "y"):
		add(rest)
	}
	return out
}

// steps is every rule that applies to a form.
func steps(s string) []step {
	var out []step
	n := utf8.RuneCountInString(s)
	// Doubling: buku-buku is buku (a plural); berlari-lari is berlari
	// (and through it, lari), a repeated action, not a plural.
	if a, b, ok := strings.Cut(s, "-"); ok && a != "" && b != "" && !strings.Contains(b, "-") {
		switch {
		case a == b:
			out = append(out, step{a, "plur"})
		case strings.HasSuffix(a, b) || strings.HasSuffix(b, a):
			// berlari-lari, lari-berlari: the affixed half, untagged.
			if len(a) > len(b) {
				out = append(out, step{a, ""})
			} else {
				out = append(out, step{b, ""})
			}
		}
	}
	// A doubled word takes only its enclitics and particles (buku-bukunya).
	hyphen := strings.Contains(s, "-")
	lists := [][]string{particles, enclitics}
	if !hyphen {
		lists = append(lists, suffixes)
	}
	for _, list := range lists {
		for _, suf := range list {
			if strings.HasSuffix(s, suf) && n-utf8.RuneCountInString(suf) >= minSuffixStem {
				out = append(out, step{strings.TrimSuffix(s, suf), ""})
			}
		}
	}
	if hyphen {
		return out
	}
	prefix := func(tag, root string) {
		if utf8.RuneCountInString(root) >= minRoot {
			out = append(out, step{root, tag})
		}
	}
	switch {
	case strings.HasPrefix(s, "memper"):
		prefix("actv", s[6:])
	case strings.HasPrefix(s, "diper"):
		prefix("pssv", s[5:])
	}
	if strings.HasPrefix(s, "me") {
		out = append(out, nasal(s[2:], "actv")...)
	}
	if strings.HasPrefix(s, "pe") {
		out = append(out, nasal(s[2:], "")...)
	}
	if strings.HasPrefix(s, "di") {
		prefix("pssv", s[2:])
	}
	if strings.HasPrefix(s, "kau") {
		prefix("", s[3:])
	}
	if strings.HasPrefix(s, "ku") {
		prefix("", s[2:])
	}
	for _, p := range []string{"ber", "ter", "per"} {
		if strings.HasPrefix(s, p) {
			prefix("", s[3:])
		}
	}
	// be- before r (berehat) and a first syllable with er (bekerja), bel-
	// in belajar; te- before r (terasa).
	if strings.HasPrefix(s, "be") && (strings.HasPrefix(s[2:], "r") || strings.Contains(firstSyllable(s[2:]), "er")) {
		prefix("", s[2:])
	}
	if s == "belajar" || strings.HasPrefix(s, "belajar") {
		prefix("", s[3:])
	}
	// pe- the same way (perasa, pekerja), pel- in pelajar.
	if strings.HasPrefix(s, "pe") && (strings.HasPrefix(s[2:], "r") || strings.Contains(firstSyllable(s[2:]), "er")) {
		prefix("", s[2:])
	}
	if strings.HasPrefix(s, "pelajar") {
		prefix("", s[3:])
	}
	if strings.HasPrefix(s, "te") && strings.HasPrefix(s[2:], "r") {
		prefix("", s[2:])
	}
	for _, p := range []string{"ke", "se"} {
		if strings.HasPrefix(s, p) {
			prefix("", s[2:])
		}
	}
	return out
}

// firstSyllable is a word up to its second vowel group's consonants: kerja
// is "ker".
func firstSyllable(s string) string {
	seen := false
	for i, r := range s {
		v := strings.ContainsRune(vowels, r)
		if seen && v {
			return s[:i]
		}
		seen = seen || v
	}
	return s
}

// analysis is a root a form may come from, and the grammeme of the form.
type analysis struct {
	root, tag string
}

// analyse leads a form to the nearest words known reports, breadth first:
// the roots found with the fewest rules, at most maxAnalyses, longest
// first. The grammeme is that of the outermost rule that names one
// (dimakannya: passive).
func analyse(form string, known func(string) bool) []analysis {
	type node struct {
		form, tag string
	}
	level := []node{{form, ""}}
	seen := map[string]bool{form: true}
	for depth := 0; depth < maxSteps && len(level) > 0; depth++ {
		var next []node
		var found []analysis
		for _, nd := range level {
			for _, st := range steps(nd.form) {
				if seen[st.form] {
					continue
				}
				seen[st.form] = true
				tag := nd.tag
				if tag == "" {
					tag = st.tag
				}
				if known(st.form) {
					found = append(found, analysis{st.form, tag})
					continue
				}
				next = append(next, node{st.form, tag})
			}
		}
		if len(found) > 0 {
			slices.SortStableFunc(found, func(a, b analysis) int { return len(b.root) - len(a.root) })
			if len(found) > maxAnalyses {
				found = found[:maxAnalyses]
			}
			return found
		}
		level = next
	}
	return nil
}
