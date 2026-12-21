package lookup

import (
	"context"
	"slices"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lang"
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
// those forms are named: все names весь's plural, not всё.
func formProbes(probes []probe, window []rune, lemmas []lemmaforms.Lemma, budget *Budget) []probe {
	written := string(window)
	plain := lang.StripStress(norm.NFC.String(written))
	variants := caseVariants(written)
	for _, l := range lemmas {
		if len(probes) >= MaxProbes || budget != nil && budget.left < ProbeCost {
			break
		}
		if slices.Contains(variants, l.Lemma) {
			continue
		}
		if budget != nil {
			budget.left -= ProbeCost
		}
		forms := slices.DeleteFunc(slices.Clone(l.Forms), func(f lemmaforms.Form) bool { return f.Form != plain })
		folded := len(forms) == 0
		if folded {
			forms = l.Forms
		}
		var reasons []string
		if !slices.ContainsFunc(forms, func(f lemmaforms.Form) bool { return f.Form == l.Lemma }) {
			reasons = []string{lemmaforms.Reason(forms)}
		}
		probes = append(probes, probe{term: l.Lemma, form: l.Lemma, length: len(window), reasons: reasons, folded: folded, pos: l.POS,
			stressed: stressedForms(written, forms)})
	}
	return probes
}

// withForms adds the form index probes of the window at offset of runes
// (formProbes), when the language has a form index and the window is a
// word; budget is the request's (nil: unlimited).
func (s Service) withForms(ctx context.Context, l Lang, runes []rune, offset int, window []rune, probes []probe, budget *Budget) ([]probe, error) {
	if !l.Forms || len(window) == 0 || !WordMode(l.Code, runes, offset) {
		return probes, nil
	}
	key := lemmaforms.Key(l.Code, string(window))
	got, err := s.formsOf(ctx, l, []string{key})
	if err != nil {
		return nil, err
	}
	return formProbes(probes, window, got[key], budget), nil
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
