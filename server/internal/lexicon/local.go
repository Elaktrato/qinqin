package lexicon

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// LocalKeyPrefix starts the key of a word or character entry a Yomitan dictionary made
// (docs/contracts/yomitan/README.md, "Headwords"): y:<packId>:<expression>|<reading>.
// The data packages leave such entries out.
const LocalKeyPrefix = "y:"

// LocalCharacterKey is the key of the character entry dictionary packID
// makes for a kanji row of a character no other pack has: local like its
// words, so no filter of LocalKeyPrefix lets the local file's character set
// out. A later re-import finds it again by this key.
func LocalCharacterKey(packID, character string) string {
	return LocalKeyPrefix + packID + ":" + character
}

// LocalKey is the key of the word entry dictionary packID makes for a
// headword it does not find.
func LocalKey(packID, expression, reading string) string {
	return LocalKeyPrefix + packID + ":" + expression + "|" + reading
}

// MatchWordTx finds the live word entry of language a headword attaches
// to: one with a form equal to written and a reading whose plain value is
// plain (plain "": the language has no readings, a form alone matches);
// with kanaOnly, a reading alone matches when the entry has no form. Of
// several, an entry not made by dictionary packID first, then the highest
// pri, then the lowest id. ok is false when none matches.
// apart keeps scoped headwords apart (#318), over the entries alias e with
// the parameters own (the importing pack's y: pattern) and packID: a group
// or personal dictionary attaches only to shared headwords and its own, and
// no other dictionary ever attaches to a group or personal one's.
const apart = ` AND (e.ext_key NOT LIKE 'y:%' OR e.ext_key LIKE ?
	OR (substr(?, 1, 1) <> '~' AND e.ext_key NOT LIKE 'y:~%'))`

func (s Store) MatchWordTx(ctx context.Context, tx *sql.Tx, language, written, plain, packID string, kanaOnly bool) (id int64, key string, ok bool, err error) {
	own := LocalKeyPrefix + packID + ":%"
	var q string
	var args []any
	if plain == "" {
		q = `SELECT e.id, e.ext_key FROM forms f
			CROSS JOIN entries e ON e.id = f.entry_id
			WHERE f.text = ? AND f.deleted_at IS NULL
			  AND e.language = ? AND e.kind = 'word' AND e.deleted_at IS NULL` + apart + `
			ORDER BY (e.ext_key LIKE ?) , e.pri DESC, e.id LIMIT 1`
		args = []any{written, language, own, packID, own}
	} else {
		q = `SELECT e.id, e.ext_key FROM readings r
			CROSS JOIN entries e ON e.id = r.entry_id
			WHERE r.plain = ? AND r.deleted_at IS NULL
			  AND e.language = ? AND e.kind = 'word' AND e.deleted_at IS NULL
			  AND (EXISTS (SELECT 1 FROM forms f WHERE f.entry_id = e.id AND f.deleted_at IS NULL AND f.text = ?)
			       OR (? AND NOT EXISTS (SELECT 1 FROM forms f WHERE f.entry_id = e.id AND f.deleted_at IS NULL)))` + apart + `
			ORDER BY (e.ext_key LIKE ?), e.pri DESC, e.id LIMIT 1`
		args = []any{plain, language, written, boolInt(kanaOnly), own, packID, own}
	}
	err = tx.QueryRowContext(ctx, q, args...).Scan(&id, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, nil
	}
	if err != nil {
		return 0, "", false, fmt.Errorf("match %s/%s: %w", language, written, err)
	}
	return id, key, true, nil
}

// EntryIDTx returns the id of the live entry (language, kind, key).
func (s Store) EntryIDTx(ctx context.Context, tx *sql.Tx, language, kind, key string) (int64, bool, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM entries WHERE language = ? AND kind = ? AND ext_key = ? AND deleted_at IS NULL`,
		strings.ToLower(language), kind, key).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// AppendSenseTx adds sn as the sense of dictionaryID at ord on entry
// entryID, inside the caller's transaction, without touching the entry's
// other senses (a streamed import adds the senses of one dictionary one
// by one, after RetireSensesTx).
func (s Store) AppendSenseTx(ctx context.Context, tx *sql.Tx, entryID, dictionaryID int64, ord int, sn Sense) error {
	row := []string{strconv.Itoa(ord)}
	for _, l := range [][]string{sn.POS, sn.Tags, sn.Glosses, sn.Xrefs} {
		v, err := encodeList(l)
		if err != nil {
			return err
		}
		row = append(row, v)
	}
	stamp := now()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO senses (entry_id, dictionary_id, ord, pos, tags, glosses, xrefs, rich, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entryID, dictionaryID, row[0], row[1], row[2], row[3], row[4], sn.Rich, stamp); err != nil {
		return fmt.Errorf("add sense of entry %d: %w", entryID, err)
	}
	// The entry's stamp moves with its senses, as Put's does (delta sync,
	// the characters version).
	if _, err := tx.ExecContext(ctx, `UPDATE entries SET updated_at = ? WHERE id = ? AND updated_at <> ?`, stamp, entryID, stamp); err != nil {
		return fmt.Errorf("stamp entry %d: %w", entryID, err)
	}
	return nil
}

// RetireSensesTx soft-deletes every live sense of dictionaryID, stamping
// their entries.
func (s Store) RetireSensesTx(ctx context.Context, tx *sql.Tx, dictionaryID int64) error {
	stamp := now()
	if _, err := tx.ExecContext(ctx, `
		UPDATE entries SET updated_at = ? WHERE id IN (
			SELECT entry_id FROM senses WHERE dictionary_id = ? AND deleted_at IS NULL)`, stamp, dictionaryID); err != nil {
		return fmt.Errorf("stamp the entries of dictionary %d: %w", dictionaryID, err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE senses SET deleted_at = ?, updated_at = ? WHERE dictionary_id = ? AND deleted_at IS NULL`,
		stamp, stamp, dictionaryID); err != nil {
		return fmt.Errorf("retire the senses of dictionary %d: %w", dictionaryID, err)
	}
	return nil
}
