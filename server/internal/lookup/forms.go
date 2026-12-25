package lookup

import (
	"context"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lang"
	"qinqin/internal/lemma"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/lexicon"
)

// The form index (docs/contracts/lemma/README.md, "Form index packs", #716):
// in a language with a live lemma-forms pack (Lang.Forms) a word-mode window
// — the word from the offset to its end — is also looked up by its key
// (lemmaforms.Key: lower case, stress marks stripped, ё as е), and every
// lemma the index lists for it becomes a probe: книгами → книга, пошла →
// пойти, лучше → хороший, стали → сталь and стать. Only the whole window is
// looked up, not its shorter prefixes: a word the index knows is read whole,
// and a word nothing matches is not cut into forms of other words.

// formProbes are the probes of the lemmas the index gives a window: one per
// (lemma, part of speech), in the index's order, after the probes already
// there. A lemma the window's own spellings name (the word itself, in lower
// case or capitalised) adds nothing: the exact probes find it. Each probe
// costs ProbeCost of budget (nil: unlimited) and counts against MaxProbes;
// once either is spent the rest are dropped.
//
// A probe's reasons name the matched forms (lemmaforms.Reason), none when one
// of them is the lemma itself (ещё for еще). It is folded unless one of the
// lemma's forms is the window as written (stress marks aside), and then only
// those forms are named: все names весь's plural, not всё. A lemma whose forms
// are all parts (lemmaforms.PartTag: de and o of the contraction do) is a
// part probe: it ranks after the word's own entries.
func formProbes(language string, probes []probe, window []rune, lemmas []lemmaforms.Lemma, budget *Budget) []probe {
	written := string(window)
	if lang.ProfileOf(language).Elision {
		written = plainApostrophes(written) // as the pack writes it (dev’ is dev')
	}
	plain := lang.StripReading(language, norm.NFC.String(written))
	variants := caseVariants(written)
	// The parts in the order the pack's file names them for this form (lho: lhe, then o), after the other lemmas.
	lemmas = slices.Clone(lemmas)
	slices.SortStableFunc(lemmas, func(a, b lemmaforms.Lemma) int {
		pa, pb := lemmaforms.IsPart(a.Forms), lemmaforms.IsPart(b.Forms)
		switch {
		case pa != pb && pa:
			return 1
		case pa != pb:
			return -1
		case pa:
			return a.Forms[0].Ord - b.Forms[0].Ord
		}
		return 0
	})
	for _, l := range lemmas {
		if !spend(probes, budget) {
			break
		}
		if slices.Contains(variants, l.Lemma) {
			continue
		}
		if budget != nil {
			budget.left -= ProbeCost
		}
		forms, folded := namedForms(l.Forms, plain)
		probes = append(probes, probe{term: l.Lemma, form: l.Lemma, length: len(window), reasons: formReasons(nil, forms, l.Lemma),
			folded: folded, pos: l.POS, part: lemmaforms.IsPart(forms), stressed: stressedForms(written, forms), indexed: true})
	}
	return probes
}

// spend reports whether one more index probe fits: fewer than MaxProbes
// probes and ProbeCost of budget left (nil: unlimited).
func spend(probes []probe, budget *Budget) bool {
	return len(probes) < MaxProbes && (budget == nil || budget.left >= ProbeCost)
}

// namedForms are the forms of a lemma that are written as plain (stress marks
// aside); all of them, folded, when none is.
func namedForms(forms []lemmaforms.Form, plain string) ([]lemmaforms.Form, bool) {
	named := slices.DeleteFunc(slices.Clone(forms), func(f lemmaforms.Form) bool { return f.Form != plain })
	if len(named) == 0 {
		return forms, true
	}
	return named, false
}

// formReasons is chain followed by the reason naming forms (lemmaforms.Reason),
// or chain alone when one of them is lemma itself; nil for neither.
func formReasons(chain []string, forms []lemmaforms.Form, lemma string) []string {
	if slices.ContainsFunc(forms, func(f lemmaforms.Form) bool { return f.Form == lemma }) {
		return chain
	}
	return append(slices.Clone(chain), lemmaforms.Reason(forms))
}

// hopProbes are the probes of the lemmas the index gives a deinflection via of
// the whole window (#741: a rule table's candidate, chama for chama-se, darei
// for dar-lhe-ei): one per (lemma, part of speech) the candidate's word class
// admits, after the probes already there, with the rule chain and then the
// form's reason (chamar: pronoun se, present 3rd person singular). A lemma that
// is the candidate itself adds nothing (the candidate's own probe finds it),
// nor does a part (a contraction's parts are not a verb's lemma). Bounds as
// formProbes.
func hopProbes(probes []probe, rules *lemma.Table, via probe, lemmas []lemmaforms.Lemma, length int, budget *Budget) []probe {
	for _, l := range lemmas {
		if !spend(probes, budget) {
			break
		}
		if l.Lemma == via.form || lemmaforms.IsPart(l.Forms) || via.class != "" && (rules == nil || !rules.ClassMatches(via.class, []string{l.POS})) {
			continue
		}
		if budget != nil {
			budget.left -= ProbeCost
		}
		forms, folded := namedForms(l.Forms, via.form)
		probes = append(probes, probe{term: l.Lemma, form: l.Lemma, length: length, reasons: formReasons(via.reasons, forms, l.Lemma),
			folded: via.folded || folded, pos: l.POS, indexed: true})
	}
	return probes
}

// hops are the window's deinflections of its full length (a rule's candidate
// of the whole word, not an exact probe, a compound stem or a probe of the
// index), whose keys the index is also asked for.
func hops(window []rune, probes []probe) []probe {
	var out []probe
	for _, p := range probes {
		if p.reasons != nil && p.length == len(window) && !p.compound && p.pos == "" && !p.part {
			out = append(out, p)
		}
	}
	return out
}

// formKey is a word's form index key (lemmaforms.Key); in a language with
// elision (lang.Profile.Elision) a typographic apostrophe is keyed as the
// typewriter one, as the packs write forms (di’ is di').
func formKey(code, s string) string {
	if lang.ProfileOf(code).Elision {
		s = plainApostrophes(s)
	}
	return lemmaforms.Key(code, s)
}

// indexKeys are the keys a window asks the index for: the window's own, then
// its hops', each once.
func indexKeys(code string, window []rune, probes []probe) []string {
	keys := []string{formKey(code, string(window))}
	for _, h := range hops(window, probes) {
		if k := formKey(code, h.form); !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}
	return keys
}

// indexProbes adds to the window's own probes those of the index: the
// window's lemmas (formProbes), then each hop's (hopProbes).
func indexProbes(l Lang, window []rune, probes []probe, byKey map[string][]lemmaforms.Lemma, budget *Budget) []probe {
	own := hops(window, probes)
	probes = formProbes(l.Code, probes, window, byKey[formKey(l.Code, string(window))], budget)
	for _, h := range own {
		probes = hopProbes(probes, l.Rules, h, byKey[formKey(l.Code, h.form)], len(window), budget)
	}
	return probes
}

// withForms adds the form index probes of the window at offset of runes
// (indexProbes), when the language has a form index and the window is a
// word; budget is the request's (nil: unlimited).
func (s Service) withForms(ctx context.Context, l Lang, runes []rune, offset int, window []rune, probes []probe, budget *Budget) ([]probe, error) {
	if !l.Forms || len(window) == 0 || !WordMode(l.Code, runes, offset) {
		return probes, nil
	}
	got, err := s.formsOf(ctx, l, indexKeys(l.Code, window, probes))
	if err != nil {
		return nil, err
	}
	return indexProbes(l, window, probes, got, budget), nil
}

// cliticReason is the reason of a clitic pronoun's probe.
const cliticReason = "attached pronoun"

// cliticProbes add, in a language whose profile lists clitics (Portuguese,
// #741), the pronouns the rules took off the whole word (chama-se,
// dar-lhe-ei, dá-no-lo): the pronoun a rule's reason names (the first word of
// the reason that the profile lists: "pronoun o (written lo)" names o,
// "pronoun lhe (inside the verb)" lhe), for each candidate of the whole word
// of a dictionary class (not an intermediate form), the longest chains
// first, in the order the pronouns stand in the word (the rule applied first
// took off the last), each once.
// Each is a part probe of the whole word, held to the profile's part of
// speech, with the reason "attached pronoun", after the probes already
// there; bounds as formProbes.
func cliticProbes(l Lang, window []rune, probes []probe, budget *Budget) []probe {
	clitics := lang.ProfileOf(l.Code).Clitics
	if len(clitics) == 0 || l.Rules == nil || !slices.ContainsFunc(window, joiner) {
		return probes
	}
	// The deepest readings first: their chains hold every pronoun (dá-no-lo: dá, after dá-nos).
	hs := hops(window, probes)
	slices.SortStableFunc(hs, func(a, b probe) int { return len(b.reasons) - len(a.reasons) })
	var pronouns []string
	for _, h := range hs {
		if c, ok := l.Rules.Classes[h.class]; !ok || !c.Any && len(c.Tags) == 0 && len(c.Prefixes) == 0 {
			continue
		}
		for i := len(h.reasons) - 1; i >= 0; i-- {
			for _, w := range strings.Fields(h.reasons[i]) {
				if _, ok := clitics[w]; ok {
					if !slices.Contains(pronouns, w) {
						pronouns = append(pronouns, w)
					}
					break
				}
			}
		}
	}
	for _, p := range pronouns {
		if !spend(probes, budget) {
			break
		}
		if budget != nil {
			budget.left -= ProbeCost
		}
		probes = append(probes, probe{term: p, form: p, length: len(window), reasons: []string{cliticReason}, pos: clitics[p], part: true})
	}
	return probes
}

// formsOf is lemmaforms.ByKeys through the request cache.
func (s Service) formsOf(ctx context.Context, l Lang, keys []string) (map[string][]lemmaforms.Lemma, error) {
	if l.Cache == nil {
		return lemmaforms.ByKeys(ctx, s.DB, l.Code, keys)
	}
	var missing []string
	for _, k := range keys {
		if _, ok := l.Cache.lemmaForms[k]; !ok && !slices.Contains(missing, k) {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		got, err := lemmaforms.ByKeys(ctx, s.DB, l.Code, missing)
		if err != nil {
			return nil, err
		}
		for _, k := range missing {
			l.Cache.lemmaForms[k] = got[k]
		}
	}
	out := make(map[string][]lemmaforms.Lemma, len(keys))
	for _, k := range keys {
		if ls := l.Cache.lemmaForms[k]; len(ls) > 0 {
			out[k] = ls
		}
	}
	return out, nil
}

// posMatches reports whether e may be the lemma of a probe of part of
// speech pos: any entry for "", else an entry with a sense of that part of
// speech or with no part of speech on any sense (a dictionary without
// them).
func posMatches(e lexicon.Entry, pos string) bool {
	if pos == "" {
		return true
	}
	tagged := false
	for _, s := range e.Senses {
		if slices.Contains(s.POS, pos) {
			return true
		}
		tagged = tagged || len(s.POS) > 0
	}
	return !tagged
}

// stressedForms are the stressed spellings of forms that spell the window
// as written (its case aside), written in its case: one per distinct
// spelling in the forms' order, each with the reason of its forms; forms
// the index gives no stress for, or that spell another word (ещё for еще),
// add none. Nil when none does.
func stressedForms(written string, forms []lemmaforms.Form) []StressedForm {
	var texts []string
	var groups [][]lemmaforms.Form
	for _, f := range forms {
		if f.Stressed == "" {
			continue
		}
		text, ok := lang.ApplyStress(written, f.Stressed)
		if !ok {
			continue
		}
		if i := slices.Index(texts, text); i >= 0 {
			groups[i] = append(groups[i], f)
			continue
		}
		texts = append(texts, text)
		groups = append(groups, []lemmaforms.Form{f})
	}
	var out []StressedForm
	for i, text := range texts {
		out = append(out, StressedForm{Text: text, Reason: lemmaforms.Reason(groups[i])})
	}
	return out
}
