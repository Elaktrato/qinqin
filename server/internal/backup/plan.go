package backup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"qinqin/internal/dbx"
	"qinqin/internal/grammar"
	"qinqin/internal/journal"
	"qinqin/internal/lang"
	"qinqin/internal/study"
)

// Counts is a set of row counts shown before a restore.
type Counts struct {
	Workspaces int `json:"workspaces"`
	Events     int `json:"events"`
	Cards      int `json:"cards"`
	Rows       int `json:"rows"`
	Overlays   int `json:"overlays"`
	Sentences  int `json:"sentences"`
	Books      int `json:"books"`
	Bookmarks  int `json:"bookmarks"`
	Highlights int `json:"highlights"`
}

// UnresolvedEntry is a word the archive refers to that this server cannot
// identify; what refers to it is dropped.
type UnresolvedEntry struct {
	Written  string `json:"written"`
	Language string `json:"language"`
	Cards    int    `json:"cards"`
	Overlays int    `json:"overlays"`
	Notes    int    `json:"notes"` // personal notes (qinqin-core note:<entryId>)
}

// Unresolved lists what a restore would drop for lack of a counterpart.
type Unresolved struct {
	Entries     []UnresolvedEntry `json:"entries"` // the first maxListed, by written form
	EntryCount  int               `json:"entryCount"`
	Sentences   int               `json:"sentences"`
	DroppedRows int               `json:"droppedRows"` // card rows, notes, overlays and sentences that go with them
}

// ReportBackup describes the archive.
type ReportBackup struct {
	Username   string `json:"username"`
	CreatedAt  string `json:"createdAt"`
	AppVersion string `json:"appVersion"`
}

// Report is the dry run of a restore: what it replaces, what it brings back
// and what it cannot. Blocking problems make the stage invalid.
type Report struct {
	Backup             ReportBackup `json:"backup"`
	Replaces           Counts       `json:"replaces"`
	Restores           Counts       `json:"restores"`
	Unresolved         Unresolved   `json:"unresolved"`
	ReidentifiedEvents int          `json:"reidentifiedEvents"`
	Blocking           []string     `json:"blocking"` // problems that forbid the restore
	Warnings           []string     `json:"warnings"`
	Bytes              int64        `json:"bytes"`
}

const maxListed = 100

// resolveEntries maps archive entry refs to this server's entries: by
// (language, kind, ext_key), else by the unique live entry of that language
// and kind whose first form equals the written text. Two sources that land on
// one target keep it only when exactly one of them matched by ext_key.
func resolveEntries(ctx context.Context, q dbx.Querier, refs []EntryRef) (map[int64]int64, error) {
	type cand struct {
		src   int64
		exact bool
	}
	byTarget := map[int64][]cand{}
	for _, r := range refs {
		var id int64
		err := q.QueryRowContext(ctx, `SELECT id FROM entries WHERE language = ? AND kind = ? AND ext_key = ? AND deleted_at IS NULL`,
			r.Language, r.Kind, r.ExtKey).Scan(&id)
		switch {
		case err == nil:
			byTarget[id] = append(byTarget[id], cand{r.ID, true})
			continue
		case !errors.Is(err, sql.ErrNoRows):
			return nil, fmt.Errorf("resolve entry: %w", err)
		}
		if r.Written == "" {
			continue
		}
		rs, err := q.QueryContext(ctx, `SELECT e.id FROM entries e JOIN forms f ON f.entry_id = e.id
			WHERE e.language = ?1 AND e.kind = ?2 AND e.deleted_at IS NULL AND f.deleted_at IS NULL AND f.text = ?3
			AND f.ord = (SELECT MIN(ord) FROM forms WHERE entry_id = e.id AND deleted_at IS NULL) LIMIT 2`,
			r.Language, r.Kind, r.Written)
		if err != nil {
			return nil, fmt.Errorf("resolve entry by form: %w", err)
		}
		var ids []int64
		for rs.Next() {
			var id int64
			if err := rs.Scan(&id); err != nil {
				rs.Close()
				return nil, err
			}
			ids = append(ids, id)
		}
		if err := rs.Err(); err != nil {
			rs.Close()
			return nil, err
		}
		rs.Close()
		if len(ids) == 1 {
			byTarget[ids[0]] = append(byTarget[ids[0]], cand{r.ID, false})
		}
	}
	out := map[int64]int64{}
	for target, cs := range byTarget {
		if len(cs) == 1 {
			out[cs[0].src] = target
			continue
		}
		var exact []cand
		for _, c := range cs {
			if c.exact {
				exact = append(exact, c)
			}
		}
		if len(exact) == 1 {
			out[exact[0].src] = target
		}
	}
	return out, nil
}

// Plan resolves every reference of the archive against the database and
// returns the dry-run report and the maps a restore will use. It writes
// nothing. Workspace, book and own-sentence entries of the maps are
// placeholders (the old id) until the restore inserts the rows.
func Plan(ctx context.Context, db *sql.DB, a *Archive, userID int64) (Report, *Maps, error) {
	var rep Report
	rep.Backup = ReportBackup{Username: a.Manifest.User.Username, CreatedAt: a.Manifest.CreatedAt, AppVersion: a.Manifest.AppVersion}
	rep.Bytes = a.Total
	rep.Blocking, rep.Warnings = []string{}, []string{}
	rep.Unresolved.Entries = []UnresolvedEntry{}
	m := NewMaps()

	var uname string
	if err := db.QueryRowContext(ctx, `SELECT username FROM users WHERE id = ?`, userID).Scan(&uname); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return rep, nil, ErrUserGone
		}
		return rep, nil, fmt.Errorf("plan: read user: %w", err)
	}
	if a.Manifest.User.Username != uname {
		rep.Warnings = append(rep.Warnings, "This backup comes from another account ("+a.Manifest.User.Username+"). Its data replaces everything of "+uname+".")
	}

	missing, err := planLanguages(ctx, db, a, m)
	if err != nil {
		return rep, nil, err
	}
	for _, code := range missing {
		rep.Blocking = append(rep.Blocking, "The language "+code+" is not set up on this server.")
	}
	sort.Strings(rep.Blocking)

	if m.Entries, err = resolveEntries(ctx, db, a.Entries); err != nil {
		return rep, nil, err
	}
	if err := resolveDicts(ctx, db, a, m); err != nil {
		return rep, nil, err
	}
	ownPresent, ownDropped, err := planSentences(ctx, db, a, m, &rep)
	if err != nil {
		return rep, nil, err
	}

	// rows: cards decide the card id map first, then everything is counted
	if err := a.Rows(func(r Row) error {
		if strings.HasPrefix(r.Key, cardKeyPrefix) {
			m.RegisterCard(r.Key, r.Data)
		}
		m.RegisterNote(r)
		return nil
	}); err != nil {
		return rep, nil, err
	}

	// what comes back, and what does not
	unres := newUnresolvedSet(a.Entries)
	rep.Restores.Workspaces = len(a.Workspaces)
	rep.Restores.Books = len(a.Books)
	collisions, err := planRows(a, m, &rep, unres)
	if err != nil {
		return rep, nil, err
	}
	if err := a.Overlays(func(o Overlay) error {
		if _, ok := m.Entries[o.EntryID]; ok {
			rep.Restores.Overlays++
		} else {
			rep.Unresolved.DroppedRows++
			unres.note(o.EntryID, false, true, false)
		}
		return nil
	}); err != nil {
		return rep, nil, err
	}
	if collisions > 0 {
		rep.Blocking = append(rep.Blocking, fmt.Sprintf("%d cards would get the same id on this server, so the backup cannot be restored here as it is.", collisions))
	}
	rep.Restores.Sentences = ownPresent
	rep.Unresolved.DroppedRows += ownDropped
	rep.Restores.Bookmarks = a.Manifest.Counts["bookmarks"]
	rep.Restores.Highlights = a.Manifest.Counts["highlights"]
	rep.Restores.Events = a.Manifest.Counts["events"]
	// entries that nothing refers to by card/overlay but are unresolved still count
	for _, e := range a.Entries {
		if _, ok := m.Entries[e.ID]; !ok {
			if _, seen := unres.byEntry[e.ID]; !seen {
				unres.note(e.ID, false, false, false)
			}
		}
	}
	list := unres.sorted()
	rep.Unresolved.EntryCount = len(list)
	rep.Unresolved.Entries = list[:min(len(list), maxListed)]

	if rep.ReidentifiedEvents, err = reidentifiedEvents(ctx, db, a, userID); err != nil {
		return rep, nil, err
	}
	// what is replaced
	rep.Replaces, err = CurrentCounts(ctx, db, userID)
	if err != nil {
		return rep, nil, err
	}
	return rep, m, nil
}

// planLanguages checks the language every workspace and book needs, maps
// the workspaces and books to themselves (placeholders), and answers the
// languages this server lacks. A language is usable when it is a
// compiled-in pack, a registered language or has dictionary entries here
// (the same sources workspace creation uses).
func planLanguages(ctx context.Context, db *sql.DB, a *Archive, m *Maps) ([]string, error) {
	missing := map[string]bool{}
	langOK := map[string]bool{}
	checkLang := func(code string) error {
		if langOK[code] || missing[code] {
			return nil
		}
		if lang.Registered(code) {
			langOK[code] = true
			return nil
		}
		var one int
		err := db.QueryRowContext(ctx, `SELECT 1 FROM languages WHERE code = ?
			UNION ALL SELECT 1 FROM entries WHERE language = ? AND deleted_at IS NULL LIMIT 1`, code, code).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			missing[code] = true
			return nil
		}
		if err != nil {
			return err
		}
		langOK[code] = true
		return nil
	}
	for _, w := range a.Workspaces {
		if err := checkLang(w.Language); err != nil {
			return nil, err
		}
		m.Workspaces[w.ID] = w.ID
	}
	for _, b := range a.Books {
		if err := checkLang(b.Language); err != nil {
			return nil, err
		}
		m.Books[b.ID] = b.ID
	}
	out := make([]string, 0, len(missing))
	for code := range missing {
		out = append(out, code)
	}
	return out, nil
}

// resolveDicts maps the archive's dictionaries by pack id.
func resolveDicts(ctx context.Context, db *sql.DB, a *Archive, m *Maps) error {
	for _, d := range a.Dicts {
		var id int64
		err := db.QueryRowContext(ctx, `SELECT id FROM dictionaries WHERE pack_id = ? AND deleted_at IS NULL`, d.PackID).Scan(&id)
		if err == nil {
			m.Dicts[d.ID] = id
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	return nil
}

// planSentences maps the sentences: pack ones by (source pack, new entry,
// hanzi); own ones follow their entry. It answers how many own sentences
// come back and how many are dropped, and counts the unresolved references.
func planSentences(ctx context.Context, db *sql.DB, a *Archive, m *Maps, rep *Report) (present, dropped int, err error) {
	ownPresent := map[int64]bool{}
	if err := a.OwnSentences(func(s OwnSentence) error {
		if _, ok := m.Entries[s.EntryID]; ok {
			ownPresent[s.ID] = true
		} else {
			dropped++
		}
		return nil
	}); err != nil {
		return 0, 0, err
	}
	for _, s := range a.SentRefs {
		if s.Own {
			if ownPresent[s.ID] {
				m.Sentences[s.ID] = s.ID
			} else {
				rep.Unresolved.Sentences++
			}
			continue
		}
		ne, ok := m.Entries[s.EntryID]
		if !ok {
			rep.Unresolved.Sentences++
			continue
		}
		id, ok, err := packSentence(ctx, db, s.SourcePack, ne, s.Hanzi)
		if err != nil {
			return 0, 0, err
		}
		if ok {
			m.Sentences[s.ID] = id
		} else {
			rep.Unresolved.Sentences++
		}
	}
	return len(ownPresent), dropped, nil
}

// packSentence finds the one pack sentence of (pack, entry, hanzi), if
// exactly one matches.
func packSentence(ctx context.Context, db *sql.DB, sourcePack string, entryID int64, hanzi string) (int64, bool, error) {
	rs, err := db.QueryContext(ctx, `SELECT id FROM sentences WHERE source_pack = ? AND entry_id = ? AND hanzi = ? AND user_id IS NULL AND deleted_at IS NULL LIMIT 2`,
		sourcePack, entryID, hanzi)
	if err != nil {
		return 0, false, err
	}
	var ids []int64
	for rs.Next() {
		var id int64
		if err := rs.Scan(&id); err != nil {
			rs.Close()
			return 0, false, err
		}
		ids = append(ids, id)
	}
	rs.Close()
	if len(ids) == 1 {
		return ids[0], true, nil
	}
	return 0, false, nil
}

// unresolvedSet collects, per archive entry that does not resolve, what of
// the user's data it takes with it.
type unresolvedSet struct {
	refs    map[int64]EntryRef
	byEntry map[int64]*UnresolvedEntry
}

func newUnresolvedSet(entries []EntryRef) *unresolvedSet {
	u := &unresolvedSet{refs: map[int64]EntryRef{}, byEntry: map[int64]*UnresolvedEntry{}}
	for _, e := range entries {
		u.refs[e.ID] = e
	}
	return u
}

func (u *unresolvedSet) note(entryID int64, card, overlay, personal bool) {
	e := u.byEntry[entryID]
	if e == nil {
		ref := u.refs[entryID]
		e = &UnresolvedEntry{Written: ref.Written, Language: ref.Language}
		u.byEntry[entryID] = e
	}
	if card {
		e.Cards++
	}
	if overlay {
		e.Overlays++
	}
	if personal {
		e.Notes++
	}
}

// sorted lists the unresolved entries by written form, then language.
func (u *unresolvedSet) sorted() []UnresolvedEntry {
	list := make([]UnresolvedEntry, 0, len(u.byEntry))
	for _, e := range u.byEntry {
		list = append(list, *e)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Written != list[j].Written {
			return list[i].Written < list[j].Written
		}
		return list[i].Language < list[j].Language
	})
	return list
}

// planRows counts the rows that come back and the ones dropped (noting
// what an unresolved entry takes with it), and answers how many rows would
// get an id another row already has.
func planRows(a *Archive, m *Maps, rep *Report, unres *unresolvedSet) (int, error) {
	taken := map[string]bool{}
	collisions := 0
	err := a.Rows(func(r Row) error {
		nr, drop := m.Row(r)
		if !drop {
			drop = planDrops(nr)
		}
		noteID, isNote := noteEntryID(r)
		_, isKeyed := entryKeyedID(r)
		// notes and known marks never collide: RegisterNote picked one winner per target
		if !drop && !isKeyed {
			var ws int64
			if nr.WorkspaceID != nil {
				ws = *nr.WorkspaceID
			}
			k := strconv.FormatInt(ws, 10) + "\x00" + nr.Key
			if taken[k] {
				collisions++
			}
			taken[k] = true
		}
		isCard := strings.HasPrefix(r.Key, cardKeyPrefix)
		if drop {
			rep.Unresolved.DroppedRows++
			if isCard {
				if id, ok := intMember(r.Data, "entryId"); ok {
					if _, resolved := m.Entries[id]; !resolved {
						unres.note(id, true, false, false)
					}
				}
			}
			if isNote {
				if _, resolved := m.Entries[noteID]; !resolved {
					unres.note(noteID, false, false, true)
				}
			}
			return nil
		}
		rep.Restores.Rows++
		if isCard {
			rep.Restores.Cards++
		}
		return nil
	})
	return collisions, err
}

// reidentifiedEvents counts the events whose id already belongs to another
// user: they get a new ULID on restore.
func reidentifiedEvents(ctx context.Context, db *sql.DB, a *Archive, userID int64) (int, error) {
	st, err := db.PrepareContext(ctx, `SELECT 1 FROM study_events WHERE id = ? AND user_id <> ?`)
	if err != nil {
		return 0, err
	}
	defer st.Close()
	n := 0
	err = a.Events(func(e Event) error {
		var one int
		err := st.QueryRowContext(ctx, e.ID, userID).Scan(&one)
		if err == nil {
			n++
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		return ctx.Err()
	})
	return n, err
}

// typedLiveCount adds the user's live typed study rows and journal
// documents (?1) to a count.
var typedLiveCount = func() string {
	out := ""
	for _, t := range study.Tables() {
		out += ` + (SELECT COUNT(*) FROM ` + t + ` WHERE user_id = ?1 AND deleted_at IS NULL)`
	}
	for _, t := range journal.Tables() {
		out += ` + (SELECT COUNT(*) FROM ` + t + ` WHERE user_id = ?1)`
	}
	return out
}()

// CurrentCounts counts the user's rows a restore replaces.
func CurrentCounts(ctx context.Context, db *sql.DB, userID int64) (Counts, error) {
	var c Counts
	for _, q := range []struct {
		dst *int
		sql string
	}{
		{&c.Workspaces, `SELECT COUNT(*) FROM workspaces WHERE user_id = ?`},
		{&c.Events, `SELECT COUNT(*) FROM study_events WHERE user_id = ?`},
		// cards and the other typed study rows live in their tables
		{&c.Cards, `SELECT COUNT(*) FROM study_cards WHERE user_id = ? AND deleted_at IS NULL`},
		{&c.Rows, `SELECT (SELECT COUNT(*) FROM keyed_rows WHERE user_id = ?1 AND deleted_at IS NULL)` + typedLiveCount},
		{&c.Overlays, `SELECT COUNT(*) FROM user_edits WHERE user_id = ?`},
		{&c.Sentences, `SELECT COUNT(*) FROM sentences WHERE user_id = ? AND deleted_at IS NULL`},
		{&c.Books, `SELECT COUNT(*) FROM library_books WHERE user_id = ?`},
		{&c.Bookmarks, `SELECT COUNT(*) FROM library_bookmarks WHERE user_id = ?`},
		{&c.Highlights, `SELECT COUNT(*) FROM library_highlights WHERE user_id = ?`},
	} {
		if err := db.QueryRowContext(ctx, q.sql, userID).Scan(q.dst); err != nil {
			return c, fmt.Errorf("count: %w", err)
		}
	}
	return c, nil
}

// planDrops reports whether the restore drops a row the maps kept, as
// restore_apply.go decides: a row no store takes, a typed study row the codec
// cannot read, a journal row without a workspace, and an old grammar
// progress row without a workspace or that does not convert to an event.
func planDrops(nr Row) bool {
	kind := kindOf(nr)
	if _, typed, ok := typedRow(nr); kind == kindDrop || (typed && !ok) {
		return true
	}
	if kind == kindGrammar {
		// an old lesson progress row becomes an event only when it converts (#277)
		_, _, converts := grammar.LegacyEvent(nr.Key, nr.Data, nr.UpdatedAt)
		return nr.WorkspaceID == nil || !converts
	}
	return kind == kindJournal && nr.WorkspaceID == nil
}
