package lookup

import (
	"context"
	"slices"

	"qinqin/internal/lang"
	"qinqin/internal/lemmaforms"
)

// encliticVerbPOS is the part of speech of a verb in the form index.
const encliticVerbPOS = "verb"

// encliticPronounPOS is the part of speech of a pronoun's entry, the one
// the profile's Clitics give each of Spanish's.
const encliticPronounPOS = "pronoun"

// encliticForm reports whether a form index form is one Spanish joins its
// pronouns to: an infinitive, a gerund or an affirmative imperative (dar,
// dando, da; not the negative imperative des).
func encliticForm(f lemmaforms.Form) bool {
	switch {
	case slices.Contains(f.Tags, "INFN"), slices.Contains(f.Tags, "GER"):
		return true
	case slices.Contains(f.Tags, "impr"):
		return !slices.Contains(f.Tags, "neg")
	}
	return false
}

// encliticProbes add, in a language that joins its object pronouns to the
// verb without a hyphen (Spanish, #207: lang.EncliticReadings), the verb and
// the pronouns of the window's first reading whose stem the form index knows
// as an infinitive, a gerund or an affirmative imperative (dámelo: da, the
// imperative of dar, then me and lo; levantarse: levantar and se;
// diciéndole: decir and le). The verb's probe is held to verbs, with the
// chain "pronoun me", "pronoun lo" and the form's reason; a verb the index
// already gives the window (it lists dámelo as a form of dar) has that chain
// put before its reasons instead. Each pronoun is a part probe of the whole
// word with the reason "attached pronoun", held to pronouns, and so is a
// pronoun the index leads it to (os: vosotros). A window the index gives
// other verbs only is no clitic form (vela is velar's, not ve + la), nor is
// one no reading's stem is a verb form of (pelo, hola, dimes). Bounds as
// formProbes.
func (s Service) encliticProbes(ctx context.Context, l Lang, window []rune, probes []probe, budget *Budget) ([]probe, error) {
	readings := lang.EncliticReadings(l.Code, string(window))
	if len(readings) == 0 || !l.Forms {
		return probes, nil
	}
	own := lemmaforms.Key(l.Code, string(window))
	keys := []string{own}
	for _, r := range readings {
		if k := lemmaforms.Key(l.Code, r.Stem); !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}
	byKey, err := s.formsOf(ctx, l, keys)
	if err != nil {
		return nil, err
	}
	var ownVerbs []string
	for _, lm := range byKey[own] {
		if lm.POS == encliticVerbPOS {
			ownVerbs = append(ownVerbs, lm.Lemma)
		}
	}
	for _, r := range readings {
		var verbs []lemmaforms.Lemma
		for _, lm := range byKey[lemmaforms.Key(l.Code, r.Stem)] {
			if lm.POS != encliticVerbPOS || len(ownVerbs) > 0 && !slices.Contains(ownVerbs, lm.Lemma) {
				continue
			}
			forms := slices.DeleteFunc(slices.Clone(lm.Forms), func(f lemmaforms.Form) bool { return f.Form != r.Stem || !encliticForm(f) })
			if len(forms) > 0 {
				verbs = append(verbs, lemmaforms.Lemma{Lemma: lm.Lemma, POS: lm.POS, Forms: forms})
			}
		}
		if len(verbs) == 0 {
			continue
		}
		return s.addEnclitics(ctx, l, window, probes, r, verbs, budget)
	}
	return probes, nil
}

// addEnclitics adds the probes of a reading whose stem is a form of verbs
// (encliticProbes).
func (s Service) addEnclitics(ctx context.Context, l Lang, window []rune, probes []probe, r lang.Enclitic, verbs []lemmaforms.Lemma, budget *Budget) ([]probe, error) {
	chain := make([]string, len(r.Pronouns))
	for i, p := range r.Pronouns {
		chain[i] = "pronoun " + p
	}
	for _, v := range verbs {
		if i := slices.IndexFunc(probes, func(p probe) bool { return p.indexed && p.term == v.Lemma && p.pos == encliticVerbPOS }); i >= 0 {
			probes[i].reasons = append(slices.Clone(chain), probes[i].reasons...)
			continue
		}
		if !spend(probes, budget) {
			return probes, nil
		}
		if budget != nil {
			budget.left -= ProbeCost
		}
		probes = append(probes, probe{term: v.Lemma, form: v.Lemma, length: len(window), reasons: formReasons(chain, v.Forms, v.Lemma),
			pos: encliticVerbPOS, indexed: true})
	}
	// The pronouns, and the pronouns the index leads them to (os: vosotros).
	keys := make([]string, len(r.Pronouns))
	for i, p := range r.Pronouns {
		keys[i] = lemmaforms.Key(l.Code, p)
	}
	byKey, err := s.formsOf(ctx, l, keys)
	if err != nil {
		return nil, err
	}
	var terms []string
	add := func(t string) {
		if !slices.Contains(terms, t) {
			terms = append(terms, t)
		}
	}
	for i, p := range r.Pronouns {
		add(p)
		for _, lm := range byKey[keys[i]] {
			if lm.POS == encliticPronounPOS {
				add(lm.Lemma)
			}
		}
	}
	for _, t := range terms {
		if !spend(probes, budget) {
			break
		}
		if budget != nil {
			budget.left -= ProbeCost
		}
		probes = append(probes, probe{term: t, form: t, length: len(window), reasons: []string{cliticReason}, pos: encliticPronounPOS, part: true})
	}
	return probes, nil
}
