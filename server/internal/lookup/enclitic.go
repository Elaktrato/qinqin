package lookup

import (
	"context"
	"slices"
	"strings"

	"qinqin/internal/lang"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/lexicon"
)

// encliticVerbPOS is the part of speech of a verb in the form index.
const encliticVerbPOS = "verb"

// encliticPronounPOS is the part of speech of a pronoun's entry, the one
// the profile's Clitics give each of Spanish's.
const encliticPronounPOS = "pronoun"

// encliticForm reports whether a form index form is one Spanish joins the
// pronouns to: an infinitive or a gerund (dar, dando), or an affirmative
// imperative (da; not the negative imperative des) whose person takes them.
// os is a vosotros' only (sentad + os: sentaos; not di + os: dios, nor den +
// os: denos); nos joins every person's (danos, dénoslo, vámonos, dadnos,
// dennos). Nil pronouns ask whether the form takes any.
func encliticForm(f lemmaforms.Form, pronouns []string) bool {
	switch {
	case slices.Contains(f.Tags, "INFN"), slices.Contains(f.Tags, "GER"):
		return true
	case !slices.Contains(f.Tags, "impr") || slices.Contains(f.Tags, "neg"):
		return false
	}
	vosotros := slices.Contains(f.Tags, "2per") && slices.Contains(f.Tags, "plur")
	return vosotros || !slices.Contains(pronouns, "os")
}

// encliticProbes add, in a language that joins its object pronouns to the
// verb without a hyphen (Spanish, #207: lang.EncliticReadings), the verb and
// the pronouns of the window's first reading whose stem the form index knows
// as an infinitive, a gerund or an affirmative imperative that takes those
// pronouns (encliticForm; dámelo: da, the imperative of dar, then me and lo;
// levantarse: levantar and se; diciéndole: decir and le). The verb's probe
// is held to verbs, with the chain "pronoun me", "pronoun lo" and the form's
// reason; a verb the index already gives the window as such a form (it lists
// dámelo as dar's imperative) has that chain put before its reasons instead.
// Each pronoun is a part probe of the whole word with the reason "attached
// pronoun", held to pronouns, and so is a pronoun the index leads it to (os:
// vosotros).
//
// A window the index knows only as other forms is no clitic form: vela is
// velar's present, not ve + la; estados a participle and a noun, not estad +
// os; medios a noun. Nor is a window the dictionary has as a headword of no
// verb, when the index does not give it as a verb form (dios, adios), or one
// no reading's stem is a verb form of (pelo, hola, dimes). Bounds as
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
	// The verbs the index gives the window as a form pronouns join to.
	var ownVerbs []string
	for _, lm := range byKey[own] {
		if lm.POS == encliticVerbPOS && slices.ContainsFunc(lm.Forms, func(f lemmaforms.Form) bool { return encliticForm(f, nil) }) {
			ownVerbs = append(ownVerbs, lm.Lemma)
		}
	}
	if len(byKey[own]) > 0 && len(ownVerbs) == 0 {
		return probes, nil
	}
	for _, r := range readings {
		var verbs []lemmaforms.Lemma
		for _, lm := range byKey[lemmaforms.Key(l.Code, r.Stem)] {
			if lm.POS != encliticVerbPOS || len(ownVerbs) > 0 && !slices.Contains(ownVerbs, lm.Lemma) {
				continue
			}
			forms := slices.DeleteFunc(slices.Clone(lm.Forms), func(f lemmaforms.Form) bool {
				return f.Form != r.Stem || !encliticForm(f, r.Pronouns)
			})
			if len(forms) > 0 {
				verbs = append(verbs, lemmaforms.Lemma{Lemma: lm.Lemma, POS: lm.POS, Forms: forms})
			}
		}
		if len(verbs) == 0 {
			continue
		}
		if len(ownVerbs) == 0 {
			if noun, err := s.headwordOfNoVerb(ctx, l, window, probes); err != nil || noun {
				return probes, err
			}
		}
		return s.addEnclitics(ctx, l, window, probes, r, verbs, budget)
	}
	return probes, nil
}

// headwordOfNoVerb reports whether the dictionary has the window, as its
// own probes spell it, as a headword with no verb sense (dios, adios).
func (s Service) headwordOfNoVerb(ctx context.Context, l Lang, window []rune, probes []probe) (bool, error) {
	var terms []string
	for _, p := range probes {
		if p.length == len(window) && p.reasons == nil && !p.indexed && !p.part && !p.compound && !slices.Contains(terms, p.term) {
			terms = append(terms, p.term)
		}
	}
	byForm, err := s.byForm(ctx, l, terms)
	if err != nil {
		return false, err
	}
	for _, t := range terms {
		for _, e := range byForm[t] {
			if !strings.HasSuffix(e.Key, "|"+encliticVerbPOS) && !slices.ContainsFunc(e.Senses, func(sn lexicon.Sense) bool {
				return slices.Contains(sn.POS, encliticVerbPOS)
			}) {
				return true, nil
			}
		}
	}
	return false, nil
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
