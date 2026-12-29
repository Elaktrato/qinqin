package lexicon

import (
	"cmp"
	"database/sql"
	"slices"
)

// meaningHit is an entry the gloss tier found and the rude mark of its
// match ("" when a plain meaning matched).
type meaningHit struct {
	id   int64
	mark string
}

// rudeLast reads the gloss tier's rows (entry id, sense tags, sense
// glosses, dictionary id; best ranked first) and returns their entries in
// that order, those
// found only by a rude meaning (GlossRudeMark: a slur, vulgar, obscene,
// derogatory, offensive; #789) after all the others, each with the strongest
// mark of its matching glosses. A gloss matches when it holds text, ASCII
// letters compared without case as SQLite's LIKE does.
func rudeLast(rows *sql.Rows, text string, dictOrder []int64) ([]meaningHit, error) {
	// match is what an entry's matching glosses say so far: dict is the
	// place in dictOrder of the dictionary of its best fit.
	type match struct {
		plain bool
		rude  string
		fit   int
		dict  int
	}
	place := func(id int64) int {
		if i := slices.Index(dictOrder, id); i >= 0 {
			return i
		}
		return len(dictOrder)
	}
	var ids []int64
	seen := map[int64]*match{}
	want := text
	err := eachRow(rows, func() error {
		var (
			id, dictID    int64
			tags, glosses string
			sense         Sense
		)
		if err := rows.Scan(&id, &tags, &glosses, &dictID); err != nil {
			return err
		}
		if err := decodeList(tags, &sense.Tags); err != nil {
			return err
		}
		if err := decodeList(glosses, &sense.Glosses); err != nil {
			return err
		}
		m := seen[id]
		if m == nil {
			m = &match{fit: fitPartial, dict: len(dictOrder)}
			seen[id] = m
			ids = append(ids, id)
		}
		for _, g := range sense.Glosses {
			if !GlossHolds(g, want) {
				continue
			}
			if r := GlossRudeMark(sense, g); r != "" {
				m.rude = stronger(m.rude, r)
			} else {
				m.plain = true
				fit, d := glossFit(g, want), place(dictID)
				if fit < m.fit || (fit == m.fit && d < m.dict) {
					m.fit, m.dict = fit, d
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]meaningHit, 0, len(ids))
	var rude []meaningHit
	for _, id := range ids {
		// A match only LIKE's folding finds (no gloss judged here) counts
		// as plain.
		if m := seen[id]; m.plain || m.rude == "" {
			out = append(out, meaningHit{id: id})
		} else {
			rude = append(rude, meaningHit{id: id, mark: m.rude})
		}
	}
	// A whole meaning before a labelled one before whole words before a mere
	// substring (hola, "hello, hi, hey", before ese, "(Mexico, informal)
	// hello", before sí, "hello? (used when answering a phone call)", before
	// a word whose gloss only holds the letters, "othello"; for "eat", 먹다
	// before 외식하다, "eat out", before 가열하다, "heat"); within each, the
	// words found in an earlier dictionary of dictOrder first, then rank order.
	slices.SortStableFunc(out, func(a, b meaningHit) int {
		return cmp.Or(cmp.Compare(seen[a.id].fit, seen[b.id].fit), cmp.Compare(seen[a.id].dict, seen[b.id].dict))
	})
	return append(out, rude...), nil
}
