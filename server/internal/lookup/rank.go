package lookup

import (
	"cmp"
	"slices"
	"strings"

	"qinqin/internal/lexicon"
)

// candidate is one entry as the ranker sees it: the keys of the sort
// chain, precomputed from the entry's best match.
type candidate struct {
	// matchedLen is the length of the matched source text in code points.
	matchedLen int
	// part: the entry is a part of the word (a contraction's part, a clitic
	// pronoun), listed after the word's own entries of the same length;
	// partOrder orders the parts as their probes came (de before o of do; the
	// pronouns in the order the rules took them off).
	part      bool
	partOrder int
	// yields: an exact match of an unwritten expression that is a
	// same-length inflection of a word with at least its priority (すれば
	// of する); set by markYields from the rule table's hints.
	yields bool
	// variantYields: an exact match of an entry whose every meaning only
	// points at another word (lexicon.VariantOnly: "(Brazil) nonstandard
	// form of acabado") when the form index makes the same text an inflected
	// form of a word with meanings of its own (acabo of acabar; #835); set
	// by markVariants.
	variantYields bool
	// nounFormYields: a form index match of a noun (hermano for hermana,
	// "feminine singular") when the same text is the headword of a noun of
	// its own with a meaning (hermana, "sister"); set by markNounForms.
	nounFormYields bool
	// folded: matched with other capitals than written (word mode).
	folded bool
	// expressionSense: a sense of the entry is an expression (an
	// expression never makes another one yield: として and とする).
	expressionSense bool
	// weakKana: matched through a reading that is not the probe text as
	// written (アメ for あめ), or of an entry that has written forms and is
	// not usually kana (揣摩 read しま, 使用 read しよう).
	weakKana bool
	// freqRank is the entry's rank in the ranking pack (see
	// rankingRanks); 0 when that pack has no data for the entry.
	freqRank int
	// primary: the dictionary-side text that matched (the deinflected
	// form for an inflected match, the source text otherwise) equals the
	// entry's first reading (plain-normalized for kana) or first form,
	// or a CC-CEDICT traditional form.
	primary bool
	// chainLen is the length of the inflection chain; 0 for exact.
	chainLen int
	// exactCount is how many of the entry's forms and readings equal the
	// matched dictionary-side text.
	exactCount int
	// dictOrder is the lowest dictionary id among the entry's senses.
	dictOrder int64
	// ukPri and pri are the entry score: usually-kana words carrying a
	// priority first, then priority.
	ukPri    bool
	pri      int
	headword string
	entryID  int64
	// at is the candidate's index in the slice the caller built, which
	// sortCandidates leaves in place so callers can map back.
	at int
}

// compareCandidates is the sort chain, best first. Each key falls
// through to the next on a tie:
//
//  1. matched source text length, longest first;
//  2. expression yields: an unwritten expression that is the inflection
//     of a same-length candidate of at least its priority goes after
//     every inflected candidate (issue #165; before frequency, so the
//     result does not depend on a frequency pack being installed), then
//     variant yields: an exact match of an entry with no meaning of its
//     own, flagged when the form index makes the text a form of a
//     same-length word with a meaning (#835, markVariants), goes after
//     every same-length candidate without the flag, and so does a noun
//     the form index gives for a text that is a noun's own headword
//     (hermano for hermana; markNounForms);
//  3. frequency order: lower rank first, entries with data in the
//     ranking pack before those without (with no frequency data at all
//     every rank is 0 and the key is a no-op);
//  4. primary reading match, true first. It only breaks ties: a word
//     found by an alternative form or reading (子ども for 子供) still
//     beats a shorter headword match (子), and a frequent word that has
//     the matched reading second (行く: いく, ゆく) beats a rarer one
//     reading it first (征く) — merged JMdict entries lack Yomitan's
//     per-reading headwords, so frequency must be able to decide;
//  5. kana fit: a strong match (a form, a usually-kana word, a word
//     without written forms) before a weak one (a kanji word matched only
//     by its kana reading; issue #165);
//  6. inflection chain length, shortest first;
//  7. exact source-term matches, most first;
//  8. dictionary order, lowest dictionary id first;
//  9. entry score: usually kana with priority first, then priority;
//  10. headword text, ascending, then entry id: fully deterministic.
//
// Frequency deliberately outranks the inflection chain (Yomitan puts it
// after), so a frequent deinflected verb beats a rare exact homophone.
func compareCandidates(a, b candidate) int {
	if c := cmp.Compare(b.matchedLen, a.matchedLen); c != 0 {
		return c
	}
	if c := cmpTrueFirst(b.part, a.part); c != 0 {
		return c
	}
	if a.part {
		if c := cmp.Compare(a.partOrder, b.partOrder); c != 0 {
			return c
		}
	}
	if c := cmpTrueFirst(b.yields, a.yields); c != 0 {
		return c
	}
	if c := cmpTrueFirst(b.variantYields, a.variantYields); c != 0 {
		return c
	}
	if c := cmpTrueFirst(b.nounFormYields, a.nounFormYields); c != 0 {
		return c
	}
	if c := cmpTrueFirst(b.folded, a.folded); c != 0 {
		return c
	}
	if c := cmpRank(a.freqRank, b.freqRank); c != 0 {
		return c
	}
	if c := cmpTrueFirst(a.primary, b.primary); c != 0 {
		return c
	}
	if c := cmpTrueFirst(b.weakKana, a.weakKana); c != 0 {
		return c
	}
	if c := cmp.Compare(a.chainLen, b.chainLen); c != 0 {
		return c
	}
	if c := cmp.Compare(b.exactCount, a.exactCount); c != 0 {
		return c
	}
	if c := cmp.Compare(a.dictOrder, b.dictOrder); c != 0 {
		return c
	}
	if c := cmpTrueFirst(a.ukPri, b.ukPri); c != 0 {
		return c
	}
	if c := cmp.Compare(b.pri, a.pri); c != 0 {
		return c
	}
	if c := strings.Compare(a.headword, b.headword); c != 0 {
		return c
	}
	return cmp.Compare(a.entryID, b.entryID)
}

// markYields sets yields on every exact candidate of an unwritten
// expression (expression[i]: every sense tagged with the rule table's
// expressionPos) when a same-length inflected candidate's entry has a
// priority above 0 and at least the expression's, and is no expression
// itself (とする does not make として yield). Particles never yield (#177
// review: にて and たって are not 煮る and 立つ).
func markYields(cs []candidate, expression []bool) {
	for i := range cs {
		c := &cs[i]
		if !expression[i] || c.chainLen != 0 {
			continue
		}
		c.yields = slices.ContainsFunc(cs, func(d candidate) bool {
			return d.matchedLen == c.matchedLen && d.chainLen > 0 && !d.expressionSense && d.pri > 0 && d.pri >= c.pri
		})
	}
}

// markVariants sets variantYields on every exact candidate (no inflection
// chain, not a part) whose entry is variant-only (lexicon.VariantOnly) when
// a same-length candidate came through the form index (probe.indexed) and
// its entry is no part and has a meaning of its own: acabo, "(Brazil)
// nonstandard form of acabado", yields to acabar, of which acabo is the
// present 1st person singular (#835). An entry with a meaning of its own
// never yields this way. A flagged candidate ranks after every same-length
// candidate without the flag (compareCandidates). matches[i] is cs[i]'s
// match.
func markVariants(cs []candidate, matches []*match) {
	lemma := map[int]bool{}
	for _, c := range cs {
		if m := matches[c.at]; m.probe.indexed && !c.part && !lexicon.VariantOnly(m.entry) {
			lemma[c.matchedLen] = true
		}
	}
	if len(lemma) == 0 {
		return
	}
	for i := range cs {
		c := &cs[i]
		if m := matches[c.at]; lemma[c.matchedLen] && c.chainLen == 0 && !c.part && !m.probe.indexed && lexicon.VariantOnly(m.entry) {
			c.variantYields = true
		}
	}
}

// markNounForms sets nounFormYields on every candidate the form index gave
// as a noun (probe.indexed, pos noun, no part) when a same-length exact
// candidate (no inflection chain, not indexed, no part) is a noun with a
// meaning of its own: hermana, "sister", before hermano, of which it is the
// feminine, however much more frequent hermano is (#207, new-learner test).
// A noun the index gives for a verb form (pelo of pelar) or a verb's form
// (estados of estar) is not flagged: frequency still decides those.
func markNounForms(cs []candidate, matches []*match) {
	own := map[int]bool{}
	for _, c := range cs {
		if m := matches[c.at]; c.chainLen == 0 && !c.part && !m.probe.indexed && hasNounSense(m.entry) && !lexicon.VariantOnly(m.entry) {
			own[c.matchedLen] = true
		}
	}
	for i := range cs {
		c := &cs[i]
		if m := matches[c.at]; own[c.matchedLen] && m.probe.indexed && !c.part && m.probe.pos == "noun" {
			c.nounFormYields = true
		}
	}
}

// hasNounSense reports whether an entry has a sense whose part of speech is
// a noun.
func hasNounSense(e lexicon.Entry) bool {
	return slices.ContainsFunc(e.Senses, func(s lexicon.Sense) bool { return slices.Contains(s.POS, "noun") })
}

// sortCandidates orders cs best first by compareCandidates.
func sortCandidates(cs []candidate) {
	slices.SortFunc(cs, compareCandidates)
}

func cmpTrueFirst(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}

// cmpRank orders frequency ranks ascending, 0 (no data) last.
func cmpRank(a, b int) int {
	switch {
	case a == b:
		return 0
	case a == 0:
		return 1
	case b == 0:
		return -1
	}
	return cmp.Compare(a, b)
}

// rankingRanks returns each entry's frequency key: its rank in the
// ranking pack, the first pack in packs (priority order) with data for
// ANY of the entries; 0 for an entry without data there. When no pack
// has data for any entry every key is 0. freqs[i] are entry i's
// frequencies, at most one per pack.
func rankingRanks(packs []int64, freqs [][]Frequency) []int {
	out := make([]int, len(freqs))
	for _, p := range packs {
		found := false
		for i, fs := range freqs {
			for _, f := range fs {
				if f.PackID == p {
					out[i], found = f.Rank, true
				}
			}
		}
		if found {
			return out
		}
	}
	return out
}

// dropLoneParts drops the part candidates (a contraction's parts, a clitic
// pronoun) of a matched length no other candidate has: a part is shown only
// beside the word it is part of. cs is sorted (sortCandidates).
func dropLoneParts(cs []candidate) []candidate {
	whole := map[int]bool{}
	for _, c := range cs {
		if !c.part {
			whole[c.matchedLen] = true
		}
	}
	return slices.DeleteFunc(cs, func(c candidate) bool { return c.part && !whole[c.matchedLen] })
}
