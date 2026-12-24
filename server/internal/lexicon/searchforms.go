package lexicon

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"qinqin/internal/lang"
	"qinqin/internal/lemmaforms"
	"qinqin/internal/pack"
)

// SourceForm is the Source of a search hit found because the query is one
// of its inflected forms: the form index's words of a variant-only query
// (lemmasFirst) and the words the lookup reads the query as a form of, by
// its lemma rules or form index (the search handler, contract 291).
const SourceForm = "form"

// lemmasFirst puts first, in a language with a live form index
// (lemmaforms.Live), the words the query is an inflected form of when the
// query is written as an entry whose every meaning only points at another
// word (VariantOnly, #835): acabo, "(Brazil) nonstandard form of acabado",
// is also the present 1st person singular of acabar, which is what a learner
// typing acabo looks for. So does a query that is no entry's written form at
// all (#207, new-learner test: comí and hablábamos find comer and hablar,
// before the prefix hits cómic and comida). hits are Search's, best first; the query's own
// written hits (those with a form whose key is the query's) keep their
// order, those with a meaning of their own first, then the words of the
// index (Source SourceForm), each an entry with a form whose key is the
// lemma's (writtenAs: the written forms only, of the query's kind and scheme
// level) with a sense of its part of speech (or none with any) and a meaning
// of its own, in the index's order, then the variant-only hits, then the
// rest in their order, also those found before an own hit (a fold of the
// query ranked above another of its spellings: acabô before ACABO). A query
// with written hits that all have a meaning of their own, or that the index
// does not know, keeps its hits. The device's search has no form index and keeps its
// order.
func (s Store) lemmasFirst(ctx context.Context, q SearchQuery, hits []SearchHit) ([]SearchHit, error) {
	text := strings.TrimSpace(q.Text)
	q.Lang = strings.ToLower(q.Lang)
	if text == "" || q.Kind == "character" || !lemmaforms.Live(q.Lang) {
		return hits, nil
	}
	key := lemmaforms.Key(q.Lang, text)
	own := func(h SearchHit) bool {
		return h.Source == "written" && slices.ContainsFunc(h.Entry.Forms, func(f Form) bool { return lemmaforms.Key(q.Lang, f.Text) == key })
	}
	variant, anyOwn := false, false
	for _, h := range hits {
		variant = variant || own(h) && VariantOnly(h.Entry)
		anyOwn = anyOwn || own(h)
	}
	if anyOwn && !variant {
		return hits, nil
	}
	byKey, err := lemmaforms.ByKeys(ctx, s.DB, q.Lang, []string{key})
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	var lemmas []lemmaforms.Lemma
	for _, l := range byKey[key] {
		if !lemmaforms.IsPart(l.Forms) && lemmaforms.Key(q.Lang, l.Lemma) != key {
			lemmas = append(lemmas, l)
		}
	}
	written, err := s.writtenAs(ctx, q, lemmas)
	if err != nil {
		return nil, err
	}
	var words []SearchHit
	for _, l := range lemmas {
		lemmaKey := lemmaforms.Key(q.Lang, l.Lemma)
		for _, e := range written {
			if !slices.ContainsFunc(e.Forms, func(f Form) bool { return lemmaforms.Key(q.Lang, f.Text) == lemmaKey }) ||
				!ofPOS(e, l.POS) || VariantOnly(e) ||
				slices.ContainsFunc(words, func(w SearchHit) bool { return w.Entry.ID == e.ID }) {
				continue
			}
			words = append(words, SearchHit{Entry: e, Source: SourceForm})
		}
	}
	// A word among the query's own hits keeps its place there.
	words = slices.DeleteFunc(words, func(w SearchHit) bool {
		return slices.ContainsFunc(hits, func(h SearchHit) bool { return h.Entry.ID == w.Entry.ID && own(h) })
	})
	if len(words) == 0 {
		return hits, nil
	}
	var meaning, held, rest []SearchHit
	for _, h := range hits {
		switch {
		case own(h) && VariantOnly(h.Entry):
			held = append(held, h)
		case own(h):
			meaning = append(meaning, h)
		case slices.ContainsFunc(words, func(w SearchHit) bool { return w.Entry.ID == h.Entry.ID }):
		default:
			rest = append(rest, h)
		}
	}
	out := slices.Concat(meaning, words, held, rest)
	limit := q.Limit
	if limit <= 0 {
		limit = defaultSearchLimit
	}
	return out[:min(len(out), limit, maxSearchLimit)], nil
}

// writtenLimit caps the entries writtenAs reads: the few words a form
// index row names, each with its entries of every part of speech.
const writtenLimit = 50

// writtenAs returns, best ranked first (rankOrder), the entries of q's
// language, kind and scheme level that the caller may see with a form
// written as one of the lemmas, any spelling of it the search's spelling
// tier tries aside (lang.WrittenSpellings: Acabar, a Russian word without
// its stress marks), at most writtenLimit: one query over the forms, no
// reading or gloss tier. The caller keeps those whose form has the lemma's
// key (lemmaforms.Key).
func (s Store) writtenAs(ctx context.Context, q SearchQuery, lemmas []lemmaforms.Lemma) ([]Entry, error) {
	var texts []string
	for _, l := range lemmas {
		for _, t := range append([]string{l.Lemma}, lang.WrittenSpellings(q.Lang, l.Lemma)...) {
			if !slices.Contains(texts, t) {
				texts = append(texts, t)
			}
		}
	}
	if len(texts) == 0 {
		return nil, nil
	}
	filter, base := candidateFilter(q)
	filter += pack.LocalEntryCondition(ctx, "e")
	ids, err := queryIDs(ctx, s.DB, `SELECT e.id FROM forms f
		CROSS JOIN entries e ON e.id = f.entry_id
		WHERE f.text IN (`+placeholders(len(texts))+`) AND f.deleted_at IS NULL`+filter+`
		GROUP BY e.id`+rankOrder+` LIMIT ?`, append(append(anys(texts), base...), writtenLimit)...)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	found, err := s.GetMany(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	return found, nil
}

// ofPOS reports whether a sense of e has the part of speech pos, or no sense
// of e has any (a dictionary without parts of speech), as a form index probe
// of the lookup holds.
func ofPOS(e Entry, pos string) bool {
	tagged := false
	for _, s := range e.Senses {
		if slices.Contains(s.POS, pos) {
			return true
		}
		tagged = tagged || len(s.POS) > 0
	}
	return !tagged
}
