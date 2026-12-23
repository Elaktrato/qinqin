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

// Limits of a glosses-json line. maxGlossLines leaves room for the largest
// Wiktionary meaning pack (enwiktionary-es-en: 128,087 lines, #207); the
// 64 MiB cap still bounds the file.
const (
	maxGlossLines   = 250000
	maxGlossesLine  = 20
	maxGlossRunes   = 300
	maxGlossWordLen = 100
	maxGlossSenses  = 32
	maxGlossesBytes = 64 << 20
)

// glossLine is one line of glosses.json: a word, its reading, optionally the
// key of the entry it belongs to, and its meanings: Glosses (short meanings,
// most important first: one short sense) or Senses (several senses, each its
// glosses, in order; #710).
type glossLine struct {
	Word    string     `json:"word"`
	Reading string     `json:"reading"`
	Key     string     `json:"key"`
	Glosses []string   `json:"glosses"`
	Senses  [][]string `json:"senses"`
}

// readGlossesPack reads the glosses.json in dir and checks it (ParseGlosses)
// before anything is written.
func readGlossesPack(dir string) ([]glossLine, error) {
	data, err := os.ReadFile(filepath.Join(dir, glossesFile))
	if err != nil {
		return nil, fmt.Errorf("%w: read %s of %s: %v", pack.ErrInvalidPack, glossesFile, dir, err)
	}
	lines, err := parseGlosses(data)
	if err != nil {
		return nil, fmt.Errorf("%s of %s: %w", glossesFile, dir, err)
	}
	return lines, nil
}

// ParseGlosses checks a glosses.json and returns its line count: every line
// needs a word and either 1 to 20 glosses or 1 to 32 senses of 1 to 20
// glosses each, never both; a gloss is non-blank, at most 300 characters and
// free of control characters; the reading and the key are optional, and
// non-blank when given. A file over 64 MiB is refused. The fuzz target's
// entry point.
func ParseGlosses(data []byte) (int, error) {
	lines, err := parseGlosses(data)
	return len(lines), err
}

func parseGlosses(data []byte) ([]glossLine, error) {
	if len(data) > maxGlossesBytes {
		return nil, fmt.Errorf("%w: %d bytes, more than %d", pack.ErrInvalidPack, len(data), maxGlossesBytes)
	}
	var p struct {
		Entries []glossLine `json:"entries"`
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("%w: parse: %v", pack.ErrInvalidPack, err)
	}
	if len(p.Entries) == 0 || len(p.Entries) > maxGlossLines {
		return nil, fmt.Errorf("%w: want 1 to %d lines", pack.ErrInvalidPack, maxGlossLines)
	}
	bad := func(s string, max int) bool {
		return strings.TrimSpace(s) == "" || utf8.RuneCountInString(s) > max || strings.ContainsFunc(s, unicode.IsControl)
	}
	// glosses checks and trims one gloss list.
	glosses := func(i int, word string, list []string) error {
		if n := len(list); n < 1 || n > maxGlossesLine {
			return fmt.Errorf("%w: line %d (%s): want 1 to %d glosses", pack.ErrInvalidPack, i, word, maxGlossesLine)
		}
		for j, g := range list {
			if bad(g, maxGlossRunes) {
				return fmt.Errorf("%w: line %d (%s): gloss %d is blank, longer than %d characters or holds a control character", pack.ErrInvalidPack, i, word, j, maxGlossRunes)
			}
			list[j] = strings.TrimSpace(g)
		}
		return nil
	}
	for i, l := range p.Entries {
		if bad(l.Word, maxGlossWordLen) || (l.Reading != "" && bad(l.Reading, maxGlossWordLen)) || (l.Key != "" && bad(l.Key, maxGlossWordLen)) {
			return nil, fmt.Errorf("%w: line %d needs a word (and a reading and a key, if any) of at most %d characters", pack.ErrInvalidPack, i, maxGlossWordLen)
		}
		switch {
		case l.Glosses != nil && l.Senses != nil:
			return nil, fmt.Errorf("%w: line %d (%s): glosses or senses, not both", pack.ErrInvalidPack, i, l.Word)
		case l.Senses != nil:
			if n := len(l.Senses); n < 1 || n > maxGlossSenses {
				return nil, fmt.Errorf("%w: line %d (%s): want 1 to %d senses", pack.ErrInvalidPack, i, l.Word, maxGlossSenses)
			}
			for _, s := range l.Senses {
				if err := glosses(i, l.Word, s); err != nil {
					return nil, err
				}
			}
		default:
			if err := glosses(i, l.Word, l.Glosses); err != nil {
				return nil, err
			}
		}
		p.Entries[i].Word, p.Entries[i].Reading, p.Entries[i].Key = strings.TrimSpace(l.Word), strings.TrimSpace(l.Reading), strings.TrimSpace(l.Key)
	}
	return p.Entries, nil
}

// importGlosses attaches each line to its word entry: the word entry with
// the line's key when it has one (#710), else the one with its form and
// reading (lexicon.Store.BestWordReadingID); local entries never. A line's
// glosses become one sense of dictionary dictID tagged short (#373,
// docs/contracts/senses/, "Short senses"), its senses one sense each, in
// order; every sense is tagged with the line's reading. It never makes an
// entry: a line no word matches is counted in Unknown. Lines resolving to one
// entry give their senses in order (identical glosses once). Per entry, the
// stored senses of the dictionary are compared with the wanted ones and only
// a changed entry is rewritten, so an identical re-import writes nothing.
func importGlosses(ctx context.Context, tx *sql.Tx, store lexicon.Store, dictID int64, m pack.Manifest, lines []glossLine) (Result, error) {
	store.NoLocal = true
	wanted := map[int64][]lexicon.Sense{}
	var order []int64
	var result Result
	for _, l := range lines {
		var (
			id  int64
			err error
		)
		if l.Key != "" {
			id, err = keyedWordID(ctx, tx, m.Language, l.Key)
		} else {
			id, err = store.BestWordReadingID(ctx, m.Language, l.Word, l.Reading)
		}
		if errors.Is(err, lexicon.ErrNotFound) {
			result.Unknown++
			continue
		}
		if err != nil {
			return Result{}, err
		}
		var senses []lexicon.Sense
		if l.Senses != nil {
			for _, g := range l.Senses {
				senses = append(senses, lexicon.Sense{Tags: readingTags(l.Reading), Glosses: g})
			}
		} else {
			senses = []lexicon.Sense{{Tags: append([]string{lexicon.TagShort}, readingTags(l.Reading)...), Glosses: l.Glosses}}
		}
		tagLabelled(senses, m.RudeLabels)
		if _, ok := wanted[id]; !ok {
			order = append(order, id)
		}
		for _, sense := range senses {
			if !slices.ContainsFunc(wanted[id], func(s lexicon.Sense) bool { return slices.Equal(s.Glosses, sense.Glosses) }) {
				wanted[id] = append(wanted[id], sense)
			}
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

// readingTags is the reading tag of a glosses line's senses: none without a
// reading.
func readingTags(reading string) []string {
	if reading == "" {
		return nil
	}
	return []string{lexicon.TagReading + reading}
}

// keyedWordID is the live word entry of language with key (a server
// dictionary's, never a local one: LocalKeyPrefix keys are not matched),
// lexicon.ErrNotFound when there is none.
func keyedWordID(ctx context.Context, tx *sql.Tx, language, key string) (int64, error) {
	if strings.HasPrefix(key, lexicon.LocalKeyPrefix) {
		return 0, lexicon.ErrNotFound
	}
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM entries WHERE language = ? AND kind = 'word' AND ext_key = ? AND deleted_at IS NULL`,
		language, key).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, lexicon.ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("word %s/%s: %w", language, key, err)
	}
	return id, nil
}
