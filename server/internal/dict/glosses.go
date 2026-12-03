package dict

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// glossesFile is the data file of a glosses-json dictionary (#373).
const glossesFile = "glosses.json"

// Limits of a glosses-json line.
const (
	maxGlossLines   = 100000
	maxGlossesLine  = 20
	maxGlossRunes   = 300
	maxGlossWordLen = 100
)

// glossLine is one line of glosses.json: a word, its reading and its short
// meanings, most important first.
type glossLine struct {
	Word    string   `json:"word"`
	Reading string   `json:"reading"`
	Glosses []string `json:"glosses"`
}

// readGlossesPack reads and checks the glosses.json in dir before anything
// is written: every line needs a word and 1 to 20 non-blank glosses of at
// most 300 characters without control characters; the reading is optional.
func readGlossesPack(dir string) ([]glossLine, error) {
	data, err := os.ReadFile(filepath.Join(dir, glossesFile))
	if err != nil {
		return nil, fmt.Errorf("%w: read %s of %s: %v", pack.ErrInvalidPack, glossesFile, dir, err)
	}
	var p struct {
		Entries []glossLine `json:"entries"`
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("%w: parse %s of %s: %v", pack.ErrInvalidPack, glossesFile, dir, err)
	}
	if len(p.Entries) == 0 || len(p.Entries) > maxGlossLines {
		return nil, fmt.Errorf("%w: %s of %s: want 1 to %d lines", pack.ErrInvalidPack, glossesFile, dir, maxGlossLines)
	}
	bad := func(s string, max int) bool {
		return strings.TrimSpace(s) == "" || utf8.RuneCountInString(s) > max || strings.ContainsFunc(s, unicode.IsControl)
	}
	for i, l := range p.Entries {
		if bad(l.Word, maxGlossWordLen) || (l.Reading != "" && bad(l.Reading, maxGlossWordLen)) {
			return nil, fmt.Errorf("%w: %s of %s: line %d needs a word (and a reading, if any) of at most %d characters", pack.ErrInvalidPack, glossesFile, dir, i, maxGlossWordLen)
		}
		if n := len(l.Glosses); n < 1 || n > maxGlossesLine {
			return nil, fmt.Errorf("%w: %s of %s: line %d (%s): want 1 to %d glosses", pack.ErrInvalidPack, glossesFile, dir, i, l.Word, maxGlossesLine)
		}
		for j, g := range l.Glosses {
			if bad(g, maxGlossRunes) {
				return nil, fmt.Errorf("%w: %s of %s: line %d (%s): gloss %d is blank, longer than %d characters or holds a control character", pack.ErrInvalidPack, glossesFile, dir, i, l.Word, j, maxGlossRunes)
			}
			p.Entries[i].Glosses[j] = strings.TrimSpace(g)
		}
		p.Entries[i].Word, p.Entries[i].Reading = strings.TrimSpace(l.Word), strings.TrimSpace(l.Reading)
	}
	return p.Entries, nil
}

// importGlosses attaches each line to the word entry with its form and
// reading (lexicon.Store.BestWordReadingID; local entries never) as one sense
// of dictionary dictID tagged short and with the line's reading
// (docs/contracts/senses/, "Short senses"). It never makes an entry: a line
// no word matches is counted in Unknown. Lines resolving to one entry give one
// sense each, in order (identical glosses once). Per entry, the stored senses
// of the dictionary are compared with the wanted ones and only a changed
// entry is rewritten, so an identical re-import writes nothing.
func importGlosses(ctx context.Context, tx *sql.Tx, store lexicon.Store, dictID int64, m pack.Manifest, lines []glossLine) (Result, error) {
	store.NoLocal = true
	wanted := map[int64][]lexicon.Sense{}
	var order []int64
	var result Result
	for _, l := range lines {
		id, err := store.BestWordReadingID(ctx, m.Language, l.Word, l.Reading)
		if errors.Is(err, lexicon.ErrNotFound) {
			result.Unknown++
			continue
		}
		if err != nil {
			return Result{}, err
		}
		tags := []string{lexicon.TagShort}
		if l.Reading != "" {
			tags = append(tags, lexicon.TagReading+l.Reading)
		}
		sense := lexicon.Sense{Tags: tags, Glosses: l.Glosses}
		if _, ok := wanted[id]; !ok {
			order = append(order, id)
		}
		if !slices.ContainsFunc(wanted[id], func(s lexicon.Sense) bool { return slices.Equal(s.Glosses, sense.Glosses) }) {
			wanted[id] = append(wanted[id], sense)
		}
	}

	// The dictionary's live senses as stored: entry -> [tags, glosses] in ord order.
	type stored struct {
		tags, glosses string
	}
	have := map[int64][]stored{}
	rows, err := tx.QueryContext(ctx, `
		SELECT entry_id, tags, glosses FROM senses
		WHERE dictionary_id = ? AND deleted_at IS NULL ORDER BY entry_id, ord, id`, dictID)
	if err != nil {
		return Result{}, fmt.Errorf("read the senses of dictionary %d: %w", dictID, err)
	}
	for rows.Next() {
		var id int64
		var s stored
		if err := rows.Scan(&id, &s.tags, &s.glosses); err != nil {
			rows.Close()
			return Result{}, err
		}
		have[id] = append(have[id], s)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return Result{}, err
	}

	retire := func(id int64) error {
		stamp := pack.Now()
		if _, err := tx.ExecContext(ctx, `UPDATE senses SET deleted_at = ?, updated_at = ? WHERE dictionary_id = ? AND entry_id = ? AND deleted_at IS NULL`,
			stamp, stamp, dictID, id); err != nil {
			return fmt.Errorf("retire the short senses of entry %d: %w", id, err)
		}
		_, err := tx.ExecContext(ctx, `UPDATE entries SET updated_at = ? WHERE id = ? AND updated_at <> ?`, stamp, id, stamp)
		return err
	}
	for _, id := range order {
		senses := wanted[id]
		result.Entries++
		result.Senses += len(senses)
		same := len(have[id]) == len(senses)
		for i := 0; same && i < len(senses); i++ {
			tags, _ := json.Marshal(senses[i].Tags)
			glosses, _ := json.Marshal(senses[i].Glosses)
			same = have[id][i].tags == string(tags) && have[id][i].glosses == string(glosses)
		}
		if same {
			continue
		}
		if len(have[id]) > 0 {
			if err := retire(id); err != nil {
				return Result{}, err
			}
		}
		for ord, s := range senses {
			if err := store.AppendSenseTx(ctx, tx, id, dictID, ord, s); err != nil {
				return Result{}, err
			}
		}
	}
	for id := range have {
		if _, ok := wanted[id]; !ok {
			if err := retire(id); err != nil {
				return Result{}, err
			}
		}
	}
	return result, nil
}
