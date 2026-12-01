package search

import (
	"context"
	"slices"
	"strings"

	"qinqin/internal/conjugation"
	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/lookup"
	"qinqin/internal/segment"
)

// Expansion is a dictionary entry a query also stands for (the answer's
// expanded list).
type Expansion struct {
	EntryID int64    `json:"entryId"`
	Written string   `json:"written"`
	Reading *Reading `json:"reading"`
}

// Reading is an entry's first reading: its type and display value.
type Reading struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Expand is the terms of a normalised query in a language
// (docs/contracts/search/README.md, Terms): the query itself and, for at
// most MaxExpanded dictionary entries it means, their spellings, readings
// and (Japanese verbs and い-adjectives) conjugated forms and stems, after
// the term rule.
func Expand(ctx context.Context, svc lookup.Service, language, query string) ([]Expansion, []string, error) {
	terms := []string{query}
	entries, err := meanings(ctx, svc, language, query)
	if err != nil {
		return nil, nil, err
	}
	exp := []Expansion{}
	for _, e := range entries {
		x := Expansion{EntryID: e.ID, Written: e.Headword()}
		if len(e.Readings) > 0 {
			x.Reading = &Reading{Type: e.Readings[0].Type, Value: e.Readings[0].Value}
		}
		exp = append(exp, x)
		terms = append(terms, spellings(e, language)...)
	}
	return exp, Terms(terms), nil
}

// meanings are the entries a query means, best first, at most MaxExpanded:
// Japanese, the entries of the one word the segmenter reads the whole query
// as (inflected or not, written or in kana); otherwise the entries written
// exactly as the query or read exactly so (kana, romaji, pinyin as the
// language's search form).
func meanings(ctx context.Context, svc lookup.Service, language, query string) ([]lexicon.Entry, error) {
	var ids []int64
	if language == "ja" {
		m, err := segment.Service{Lookup: svc}.MatchAt(ctx, language, query, 0)
		if err != nil {
			return nil, err
		}
		if m != nil && m.Start == 0 && m.End == len([]rune(query)) {
			for _, c := range m.Entries {
				ids = append(ids, c.ID)
			}
		}
	}
	if len(ids) == 0 {
		hits, err := svc.Lexicon.Search(ctx, lexicon.SearchQuery{Text: query, Lang: language, Limit: 20})
		if err != nil {
			return nil, err
		}
		plain := lang.For(language).SearchPlain(query)
		for _, h := range hits {
			if exactly(h.Entry, query, plain) {
				ids = append(ids, h.Entry.ID)
			}
		}
	}
	if len(ids) > MaxExpanded {
		ids = ids[:MaxExpanded]
	}
	if len(ids) == 0 {
		return nil, nil
	}
	found, err := svc.Lexicon.GetMany(ctx, ids)
	if err != nil {
		return nil, err
	}
	var out []lexicon.Entry
	for _, id := range ids {
		i := slices.IndexFunc(found, func(e lexicon.Entry) bool { return e.ID == id })
		if i >= 0 && found[i].Language == language {
			out = append(out, found[i])
		}
	}
	return out, nil
}

// exactly reports whether an entry is written as the query or read as its
// search form.
func exactly(e lexicon.Entry, query, plain string) bool {
	for _, f := range e.Forms {
		if f.Text == query {
			return true
		}
	}
	for _, r := range e.Readings {
		if plain != "" && r.Plain == plain {
			return true
		}
	}
	return false
}

// spellings are what an entry is written as in a text: its forms (not the
// search-only ones), its kana readings (Japanese), and for a Japanese verb
// or い-adjective every conjugated form of each spelling with the stems that
// begin the rest (the polite form without ます, an adjective's て form
// without て) when at least two code points long.
func spellings(e lexicon.Entry, language string) []string {
	var written []string
	for _, f := range e.Forms {
		if !slices.Contains(f.Flags, "sK") {
			written = append(written, f.Text)
		}
	}
	if language != "ja" {
		return written
	}
	var kana []string
	for _, r := range e.Readings {
		if r.Type == "kana" && !slices.Contains(r.Flags, "sk") {
			kana = append(kana, lang.ToHiragana(r.Value))
		}
	}
	out := append(slices.Clone(written), kana...)
	var pos [][]string
	for _, s := range e.Senses {
		pos = append(pos, s.POS)
	}
	class := conjugation.Classify(pos)
	if class == "" || len(kana) == 0 {
		return out
	}
	adjective := strings.HasPrefix(class, "adj-")
	for _, sp := range append(written, kana...) {
		w, ok := conjugation.Conjugate(class, sp, kana[0])
		if !ok {
			continue
		}
		var forms []string
		for _, id := range w.Families {
			for _, form := range conjugation.FormsOf(id) {
				for _, a := range w.Forms[form] {
					forms = append(forms, spelled(a, sp, kana[0]))
				}
			}
		}
		for _, id := range []string{conjugation.Polite, conjugation.Te} {
			for _, a := range w.Forms[id] {
				f := spelled(a, sp, kana[0])
				stem, cut := strings.CutSuffix(f, "ます")
				if id == conjugation.Te {
					stem, cut = strings.CutSuffix(f, "て")
					cut = cut && adjective
				}
				if cut && len([]rune(stem)) >= 2 {
					out = append(out, stem)
				}
			}
		}
		out = append(out, forms...)
	}
	return out
}

// spelled is an answer as the spelling writes it: the kana answer for the
// kana spelling, the written one otherwise.
func spelled(a conjugation.Answer, spelling, reading string) string {
	if spelling == reading {
		return a.Reading
	}
	return a.Written
}
