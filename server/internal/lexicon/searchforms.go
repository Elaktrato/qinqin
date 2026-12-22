package lexicon

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"qinqin/internal/lemmaforms"
)

// SourceForm is the Source of a search hit found because the query is one
// of its inflected forms (the form index; lemmasFirst).
const SourceForm = "form"

// lemmasFirst puts first, in a language with a live form index
// (lemmaforms.Live), the words the query is an inflected form of when the
// query is written as an entry whose every meaning only points at another
// word (VariantOnly, #835): acabo, "(Brazil) nonstandard form of acabado",
// is also the present 1st person singular of acabar, which is what a learner
// typing acabo looks for. hits are Search's, best first; the query's own
// written hits (those with a form whose key is the query's) keep their
// order, those with a meaning of their own first, then the words of the
// index (Source SourceForm), each an entry written as the lemma with a sense
// of its part of speech (or none with any) and a meaning of its own, in the
// index's order, then the variant-only hits, then the rest. A query whose
// written hits all have a meaning of their own, or that the index does not
// know, keeps its hits. The device's search has no form index and keeps its
// order.
func (s Store) lemmasFirst(ctx context.Context, q SearchQuery, hits []SearchHit) ([]SearchHit, error) {
	text := strings.TrimSpace(q.Text)
	if q.Kind == "character" || !lemmaforms.Live(q.Lang) {
		return hits, nil
	}
	key := lemmaforms.Key(q.Lang, text)
	own := func(h SearchHit) bool {
		return h.Source == "written" && slices.ContainsFunc(h.Entry.Forms, func(f Form) bool { return lemmaforms.Key(q.Lang, f.Text) == key })
	}
	last := -1
	variant := false
	for i, h := range hits {
		if own(h) {
			last = i
			variant = variant || VariantOnly(h.Entry)
		}
	}
	if !variant {
		return hits, nil
	}
	byKey, err := lemmaforms.ByKeys(ctx, s.DB, q.Lang, []string{key})
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	var words []SearchHit
	for _, l := range byKey[key] {
		if lemmaforms.IsPart(l.Forms) || lemmaforms.Key(q.Lang, l.Lemma) == key {
			continue
		}
		found, err := s.search(ctx, SearchQuery{Text: l.Lemma, Lang: q.Lang, Kind: q.Kind, SchemeID: q.SchemeID, LevelName: q.LevelName})
		if err != nil {
			return nil, err
		}
		for _, h := range found {
			if h.Source != "written" || !slices.ContainsFunc(h.Entry.Forms, func(f Form) bool { return f.Text == l.Lemma }) ||
				!ofPOS(h.Entry, l.POS) || VariantOnly(h.Entry) ||
				slices.ContainsFunc(words, func(w SearchHit) bool { return w.Entry.ID == h.Entry.ID }) {
				continue
			}
			words = append(words, SearchHit{Entry: h.Entry, Source: SourceForm})
		}
	}
	// A word already among the query's own hits keeps its place.
	words = slices.DeleteFunc(words, func(w SearchHit) bool {
		return slices.ContainsFunc(hits[:last+1], func(h SearchHit) bool { return h.Entry.ID == w.Entry.ID })
	})
	if len(words) == 0 {
		return hits, nil
	}
	out := make([]SearchHit, 0, len(hits)+len(words))
	var held []SearchHit
	for i, h := range hits {
		switch {
		case i <= last && own(h) && VariantOnly(h.Entry):
			held = append(held, h)
		case slices.ContainsFunc(words, func(w SearchHit) bool { return w.Entry.ID == h.Entry.ID }):
		default:
			out = append(out, h)
		}
		if i == last {
			out = append(append(out, words...), held...)
		}
	}
	limit := q.Limit
	if limit <= 0 {
		limit = defaultSearchLimit
	}
	return out[:min(len(out), limit, maxSearchLimit)], nil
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
