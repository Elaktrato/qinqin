package main

import (
	"slices"
	"strings"
)

// The clitic split (Portuguese plan, P3's rule in small): a listed form
// written with hyphens that is no word of pt-words is a verb with clitic
// pronouns after it (enclisis: deixa-me, fazê-lo, sentemo-nos) or inside
// its future or conditional (mesoclisis: dar-lhe-ei, far-se-ia). Its count
// goes to the verb form, rebuilt as written without the pronouns. pt-lemma
// (P3) replaces this once its rules exist; until then the frequency pack
// cannot wait for them: a quarter of the list's lines (2% of its running
// words, deixa-me alone 52,829) are such forms.

// clitics are the unstressed object and reflexive pronouns written after a
// verb, and their contractions (mo = me + o, lho = lhe + o) and the forms
// o, a, os, as take after r, s, z (lo) and after a nasal (no).
var clitics = []string{
	"me", "te", "se", "lhe", "lhes", "nos", "vos",
	"o", "a", "os", "as", "lo", "la", "los", "las", "no", "na", "nas",
	"mo", "ma", "mos", "mas", "to", "ta", "tos", "tas", "lho", "lha", "lhos", "lhas",
}

// mesoclisisEndings are the endings of the future and the conditional
// that follow the pronouns in mesoclisis (dar-lhe-ei is darei).
var mesoclisisEndings = []string{"ei", "ás", "á", "emos", "eis", "ão", "ia", "ias", "íamos", "íeis", "iam"}

// cliticHosts returns the verb forms a hyphenated form may be with its
// clitics taken off, the likelier first; nil when it is not a verb with
// clitics. The form before lo, la, los, las lost an r, s or z (fazê-lo is
// fazer, fazemo-lo fazemos, fá-lo faz) and wrote an accent the full form
// does not (ajudá-lo is ajudar, pô-lo pôr keeps it); 1st person plural
// loses its s before nos (sentemo-nos is sentemos).
func cliticHosts(form string) []string {
	parts := strings.Split(form, "-")
	if len(parts) < 2 || slices.Contains(parts, "") {
		return nil
	}
	host, rest := parts[0], parts[1:]
	ending := ""
	if len(rest) >= 2 && slices.Contains(mesoclisisEndings, rest[len(rest)-1]) && !slices.Contains(clitics, rest[len(rest)-1]) {
		ending, rest = rest[len(rest)-1], rest[:len(rest)-1]
	}
	for _, c := range rest {
		if !slices.Contains(clitics, c) {
			return nil
		}
	}
	if ending != "" {
		// Mesoclisis: the infinitive (or the stem of fazer, dizer, trazer:
		// far-, dir-, trar-) and the ending.
		return []string{host + ending}
	}
	out := []string{host}
	add := func(s string) {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	switch rest[0] {
	case "lo", "la", "los", "las":
		r := []rune(host)
		last := r[len(r)-1]
		stem := string(r[:len(r)-1])
		switch last {
		case 'á':
			add(stem + "ar")
			add(stem + "az") // fá-lo, trá-lo: faz, traz
			add(stem + "ás")
		case 'ê':
			add(stem + "er")
			add(stem + "ês")
		case 'í':
			add(stem + "ir")
			add(stem + "iz")
		case 'ô':
			add(host + "r") // pô-lo, compô-lo: pôr, compor
			add(stem + "or")
		case 'i':
			add(host + "r") // parti-lo: partir
			add(host + "z") // di-lo, fi-lo: diz, fiz
			add(host + "s")
		case 'u':
			add(host + "z") // condu-lo: conduz
			add(host + "s")
		case 'e':
			add(host + "s") // rare: a form in -es or -ez
			add(host + "z")
		case 'o':
			add(host + "s") // fazemo-lo: fazemos
		case 'a':
			add(host + "s") // amava-lo: amavas
			add(host + "z")
		}
	case "nos":
		if strings.HasSuffix(host, "mo") {
			add(host + "s") // sentemo-nos, vemo-nos: sentemos, vemos
		}
	}
	return out
}
