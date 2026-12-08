package backup

import (
	"bytes"
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"time"
)

// Maps translate the archive's source ids into this server's ids. An id
// that is absent is unresolved: whatever refers to it is dropped (never
// guessed). Workspace and book ids are always new rows.
type Maps struct {
	Entries    map[int64]int64
	Sentences  map[int64]int64 // pack sentences resolved by the plan; own ones are added as they are inserted
	Workspaces map[int64]int64
	Books      map[int64]int64
	Dicts      map[int64]int64
	// Cards maps every old card id of the archive to its new id, or to
	// "orphan:<old>" for a dropped card. Filled by RegisterCard.
	Cards map[string]string
	// noteWinner names, per (row kind, source workspace, target entry), the
	// archive note or known mark row that is restored there. Filled by
	// RegisterNote.
	noteWinner map[string]noteCandidate
}

type noteCandidate struct {
	sourceID int64
	at       time.Time
}

// NewMaps returns Maps with every table allocated.
func NewMaps() *Maps {
	return &Maps{Entries: map[int64]int64{}, Sentences: map[int64]int64{}, Workspaces: map[int64]int64{},
		Books: map[int64]int64{}, Dicts: map[int64]int64{}, Cards: map[string]string{},
		noteWinner: map[string]noteCandidate{}}
}

const (
	cardKeyPrefix     = "card:"
	vacationKeyPrefix = "vacation:"
	orphanPrefix      = "orphan:"
	noteKeyPrefix     = "note:"
	knownKeyPrefix    = "known:"
)

type kv struct {
	key string
	raw json.RawMessage
}

// parseObject splits a JSON object into its members in order, keeping the
// bytes of every value untouched.
func parseObject(raw json.RawMessage) ([]kv, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, false
	}
	var out []kv
	for dec.More() {
		t, err := dec.Token()
		key, ok := t.(string)
		if err != nil || !ok {
			return nil, false
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, false
		}
		out = append(out, kv{key, v})
	}
	if t, err := dec.Token(); err != nil || t != json.Delim('}') {
		return nil, false
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, false
	}
	return out, true
}

func buildObject(members []kv) json.RawMessage {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, m := range members {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(m.key)
		b.Write(k)
		b.WriteByte(':')
		b.Write(m.raw)
	}
	b.WriteByte('}')
	return b.Bytes()
}

// rewriteObject applies repl to the top-level members of raw: a non-nil
// value replaces the member, a nil value removes it. Member order and the
// bytes of every other value are kept. A non-object is returned unchanged.
func rewriteObject(raw json.RawMessage, repl map[string]json.RawMessage) json.RawMessage {
	members, ok := parseObject(raw)
	if !ok || len(repl) == 0 {
		return raw
	}
	out := members[:0:0]
	for _, m := range members {
		if r, has := repl[m.key]; has {
			if r == nil {
				continue
			}
			m.raw = r
		}
		out = append(out, m)
	}
	return buildObject(out)
}

func num(n int64) json.RawMessage { return json.RawMessage(strconv.FormatInt(n, 10)) }

func member(raw json.RawMessage, key string) (json.RawMessage, bool) {
	members, ok := parseObject(raw)
	if !ok {
		return nil, false
	}
	for _, m := range members {
		if m.key == key {
			return m.raw, true
		}
	}
	return nil, false
}

func intMember(raw json.RawMessage, key string) (int64, bool) {
	v, ok := member(raw, key)
	if !ok {
		return 0, false
	}
	var n json.Number
	if json.Unmarshal(v, &n) != nil {
		return 0, false
	}
	i, err := n.Int64()
	return i, err == nil
}

// mapCard decides one card row: its new id and data, or a drop. A card id
// c-<kind>-<n> whose number is the card's own entryId is DERIVED and follows
// the entry; any other id (a ULID) is kept.
func (m *Maps) mapCard(oldID string, data json.RawMessage) (newID string, newData json.RawMessage, drop bool) {
	entryID, hasEntry := intMember(data, "entryId")
	sentID, hasSent := intMember(data, "sentenceId")
	repl := map[string]json.RawMessage{}
	newID = oldID
	if hasEntry && entryID > 0 {
		ne, ok := m.Entries[entryID]
		if !ok {
			return "", nil, true
		}
		repl["entryId"] = num(ne)
		if kind, n, derived := ParseDerivedCardID(oldID); derived && n == entryID {
			newID = "c-" + kind + "-" + strconv.FormatInt(ne, 10)
		}
	}
	if hasSent && sentID > 0 {
		ns, ok := m.Sentences[sentID]
		if !ok {
			return "", nil, true
		}
		repl["sentenceId"] = num(ns)
	}
	if v, ok := member(data, "id"); ok && newID != oldID {
		var s string
		if json.Unmarshal(v, &s) == nil && s == oldID {
			b, _ := json.Marshal(newID)
			repl["id"] = b
		}
	}
	return newID, rewriteObject(data, repl), false
}

// RegisterCard records the old -> new id of a card row (call it for every
// card row before remapping events, so every id is decided in one pass over
// the OLD ids and swapped ids never chain).
func (m *Maps) RegisterCard(key string, data json.RawMessage) {
	old := strings.TrimPrefix(key, cardKeyPrefix)
	newID, _, drop := m.mapCard(old, data)
	if drop {
		m.Cards[old] = orphanPrefix + old
		return
	}
	m.Cards[old] = newID
}

// Card remaps one card row (key card:<id>).
func (m *Maps) Card(key string, data json.RawMessage) (newKey string, newData json.RawMessage, drop bool) {
	old := strings.TrimPrefix(key, cardKeyPrefix)
	newID, nd, drop := m.mapCard(old, data)
	if drop {
		return "", nil, true
	}
	return cardKeyPrefix + newID, nd, false
}

// A review-ahead or cram answer (#303, docs/contracts/study/practice.json) names its card like a review.
const practiceEvent = "practice"

// The mistake notebook's mark event and the prefix of a card item (docs/contracts/notebook/).
const (
	notebookEvent      = "notebook"
	notebookCardPrefix = "card:"
)

// cardID maps the cardId of a review or practice event (and of a notebook mark's card item).
func (m *Maps) cardID(old string) string {
	if n, ok := m.Cards[old]; ok {
		return n
	}
	if kind, n, derived := ParseDerivedCardID(old); derived {
		// No row in the archive (the card was deleted): the id still names a word.
		if ne, ok := m.Entries[n]; ok {
			return "c-" + kind + "-" + strconv.FormatInt(ne, 10)
		}
		return orphanPrefix + old
	}
	return old
}

// Event remaps an event's workspace and the ids inside its payload. It
// returns drop when the workspace is not in the archive's map.
func (m *Maps) Event(e Event) (Event, bool) {
	ws, ok := m.Workspaces[e.WorkspaceID]
	if !ok {
		return e, true
	}
	e.WorkspaceID = ws
	switch e.Type {
	case "review", practiceEvent:
		if v, ok := member(e.Payload, "cardId"); ok {
			var id string
			if json.Unmarshal(v, &id) == nil {
				b, _ := json.Marshal(m.cardID(id))
				e.Payload = rewriteObject(e.Payload, map[string]json.RawMessage{"cardId": b})
			}
		}
	case notebookEvent:
		// A notebook mark of a card item names the card (#227, docs/contracts/notebook/): it follows the review's map.
		if v, ok := member(e.Payload, "item"); ok {
			var item string
			if json.Unmarshal(v, &item) == nil && strings.HasPrefix(item, notebookCardPrefix) {
				b, _ := json.Marshal(notebookCardPrefix + m.cardID(strings.TrimPrefix(item, notebookCardPrefix)))
				e.Payload = rewriteObject(e.Payload, map[string]json.RawMessage{"item": b})
			}
		}
	case "read":
		if old, ok := intMember(e.Payload, "bookId"); ok {
			var r json.RawMessage // nil: removed when the book is unknown
			if nb, found := m.Books[old]; found {
				r = num(nb)
			}
			e.Payload = rewriteObject(e.Payload, map[string]json.RawMessage{"bookId": r})
		}
	case "view":
		if old, ok := intMember(e.Payload, "entryId"); ok {
			var r json.RawMessage
			if ne, found := m.Entries[old]; found {
				r = num(ne)
			}
			e.Payload = rewriteObject(e.Payload, map[string]json.RawMessage{"entryId": r})
		}
	}
	return e, false
}

// dictionaryListKeys are the workspace-settings keys holding a list of
// dictionary ids: hiddenDictionaries, and the person's order and lookup
// switch (#397, docs/contracts/settings/dictionary-prefs.json).
var dictionaryListKeys = []string{"hiddenDictionaries", "dictionaryOrder", "lookupHiddenDictionaries"}

// numericIDs reads a JSON list's integer members (strings and fractions are
// skipped); ok is false when raw is not a list.
func numericIDs(raw json.RawMessage) (ids []int64, ok bool) {
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil {
		return nil, false
	}
	for _, item := range list {
		if id, err := strconv.ParseInt(string(item), 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids, true
}

// dictionaryNamesKey holds the person's own dictionary names by id (#397).
const dictionaryNamesKey = "dictionaryNames"

// WorkspaceSettings remaps the dictionary ids of a workspace's settings (by
// dictionary pack, through Dicts): hiddenDictionaries, dictionaryOrder and
// lookupHiddenDictionaries, and the keys of dictionaryNames. Ids this server
// has no dictionary for are dropped; a member of another shape is kept as
// stored (readers treat it as not set).
func (m *Maps) WorkspaceSettings(raw json.RawMessage) json.RawMessage {
	repl := map[string]json.RawMessage{}
	for _, key := range dictionaryListKeys {
		v, ok := member(raw, key)
		if !ok {
			continue
		}
		ids, ok := numericIDs(v)
		if !ok {
			continue
		}
		mapped := []int64{}
		for _, id := range ids {
			if nd, found := m.Dicts[id]; found {
				mapped = append(mapped, nd)
			}
		}
		b, _ := json.Marshal(mapped)
		repl[key] = b
	}
	if v, ok := member(raw, dictionaryNamesKey); ok {
		var names map[string]json.RawMessage
		if json.Unmarshal(v, &names) == nil && names != nil {
			mapped := map[string]json.RawMessage{}
			for key, name := range names {
				if id, err := strconv.ParseInt(key, 10, 64); err == nil {
					if nd, found := m.Dicts[id]; found {
						mapped[strconv.FormatInt(nd, 10)] = name
					}
				}
			}
			b, _ := json.Marshal(mapped)
			repl[dictionaryNamesKey] = b
		}
	}
	if len(repl) == 0 {
		return raw
	}
	return rewriteObject(raw, repl)
}

// vacationScope remaps scope.workspaces of a vacation row. "all" is kept; a
// period whose workspace list becomes empty is dropped (widening it to "all"
// would be wrong).
func (m *Maps) vacationScope(data json.RawMessage) (json.RawMessage, bool) {
	scope, ok := member(data, "scope")
	if !ok {
		return data, false
	}
	wsRaw, ok := member(scope, "workspaces")
	if !ok {
		return data, false // "all" or a shape this build does not know: untouched
	}
	var ids []json.Number
	if json.Unmarshal(wsRaw, &ids) != nil {
		return data, false
	}
	mapped := []int64{}
	for _, n := range ids {
		if id, err := n.Int64(); err == nil {
			if nw, found := m.Workspaces[id]; found {
				mapped = append(mapped, nw)
			}
		}
	}
	if len(mapped) == 0 {
		return nil, true
	}
	b, _ := json.Marshal(mapped)
	newScope := rewriteObject(scope, map[string]json.RawMessage{"workspaces": b})
	return rewriteObject(data, map[string]json.RawMessage{"scope": newScope}), false
}

// Row remaps one archive row: its workspace (null stays null), card rows,
// vacation periods, notes and known marks. Every other row is restored as it
// is (or dropped by the restore, kindOf). drop is true for a row
// of an unknown workspace, a card of an unresolved entry or sentence, a
// vacation with no workspace left, a note or known mark of an unresolved
// entry or one that loses its target to a newer row (RegisterNote), a
// note: / known: row that is not valid (key not canonical, entryId missing
// or different; a known: row without a workspace), and a
// lookups row that is not a version 1 object or has no workspace (its items
// follow their entries and books, see lookups).
func (m *Maps) Row(r Row) (Row, bool) {
	src := r
	if r.WorkspaceID != nil {
		nw, ok := m.Workspaces[*r.WorkspaceID]
		if !ok {
			return r, true
		}
		r.WorkspaceID = &nw
	}
	if isLookupsRow(r) {
		return m.lookups(r)
	}
	switch {
	case strings.HasPrefix(r.Key, noteKeyPrefix):
		return m.note(src, r)
	case strings.HasPrefix(r.Key, knownKeyPrefix):
		if r.WorkspaceID == nil {
			// Marks are workspace rows: a user-global one is never read, so it is dropped.
			return r, true
		}
		return m.note(src, r)
	case strings.HasPrefix(r.Key, cardKeyPrefix):
		nk, nd, drop := m.Card(r.Key, r.Data)
		if drop {
			return r, true
		}
		r.Key, r.Data = nk, nd
	case strings.HasPrefix(r.Key, vacationKeyPrefix):
		nd, drop := m.vacationScope(r.Data)
		if drop {
			return r, true
		}
		r.Data = nd
	}
	return r, false
}

// entryKeyedPrefix names the rows whose key is <prefix><entryId>: notes
// (note:) and known marks (known:); "" for
// every other row.
func entryKeyedPrefix(r Row) string {
	switch {
	case strings.HasPrefix(r.Key, noteKeyPrefix):
		return noteKeyPrefix
	case strings.HasPrefix(r.Key, knownKeyPrefix):
		return knownKeyPrefix
	}
	return ""
}

// noteEntryID is the entry id of a note row: the key is
// note:<n> with n canonical decimal (positive, no sign, no leading zero)
// and data.entryId is the same n. Anything else is not a note.
func noteEntryID(r Row) (int64, bool) {
	if entryKeyedPrefix(r) != noteKeyPrefix {
		return 0, false
	}
	return entryKeyedID(r)
}

// knownEntryID is noteEntryID for a known:<n> mark.
func knownEntryID(r Row) (int64, bool) {
	if entryKeyedPrefix(r) != knownKeyPrefix {
		return 0, false
	}
	return entryKeyedID(r)
}

// entryKeyedID is the entry id of a valid note or known mark (see
// noteEntryID); false for an invalid one and for every other row.
func entryKeyedID(r Row) (int64, bool) {
	prefix := entryKeyedPrefix(r)
	if prefix == "" {
		return 0, false
	}
	digits := strings.TrimPrefix(r.Key, prefix)
	if digits == "" || digits[0] < '1' || digits[0] > '9' {
		return 0, false
	}
	for _, c := range digits {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0, false
	}
	// entryId must be a JSON number literal ("1201" as a string is not one)
	if v, ok := member(r.Data, "entryId"); !ok || len(v) == 0 || v[0] == '"' {
		return 0, false
	}
	if id, ok := intMember(r.Data, "entryId"); !ok || id != n {
		return 0, false
	}
	return n, true
}

// noteSlot is the winner-map key of a note's or mark's target: the row
// kind, the source workspace (workspaces map one to one) and the target
// entry.
func noteSlot(r Row, target int64) string {
	ws := "null"
	if r.WorkspaceID != nil {
		ws = strconv.FormatInt(*r.WorkspaceID, 10)
	}
	return entryKeyedPrefix(r) + "\x00" + ws + "\x00" + strconv.FormatInt(target, 10)
}

func noteTime(r Row) time.Time {
	s := r.UpdatedAt
	if r.ModifiedAt != nil && *r.ModifiedAt != "" {
		s = *r.ModifiedAt
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// RegisterNote records, per target note or known mark, the archive row that
// wins it: the newest modifiedAt ?? updatedAt, ties to the smaller source
// entry id. Call it for every archive row (other rows are ignored) before
// Row; without it every note and mark is its own winner.
func (m *Maps) RegisterNote(r Row) {
	src, ok := entryKeyedID(r)
	if !ok {
		return
	}
	target, ok := m.Entries[src]
	if !ok {
		return
	}
	if m.noteWinner == nil {
		m.noteWinner = map[string]noteCandidate{}
	}
	cand := noteCandidate{sourceID: src, at: noteTime(r)}
	slot := noteSlot(r, target)
	cur, has := m.noteWinner[slot]
	if !has || cand.at.After(cur.at) || (cand.at.Equal(cur.at) && cand.sourceID < cur.sourceID) {
		m.noteWinner[slot] = cand
	}
}

// isNoteLoser reports a note or mark row that maps to a resolved entry but
// loses that target to another archive row of its kind (see RegisterNote).
func (m *Maps) isNoteLoser(r Row) bool {
	src, ok := entryKeyedID(r)
	if !ok {
		return false
	}
	target, ok := m.Entries[src]
	if !ok {
		return false
	}
	w, has := m.noteWinner[noteSlot(r, target)]
	return has && w.sourceID != src
}

// note remaps a note row or a known: row (src as in the
// archive, r with its workspace already mapped): an invalid note: / known:
// row is dropped; a valid one follows its entry (key and entryId rewritten
// together, other bytes kept), is dropped when the entry is unresolved or
// another row of its kind wins the target; any other core row is restored
// as it is.
func (m *Maps) note(src, r Row) (Row, bool) {
	prefix := entryKeyedPrefix(src)
	id, ok := entryKeyedID(src)
	if !ok {
		// Any other note: / known: row is dropped: kept verbatim it would
		// annotate (or mark) whatever entry its key names here, or collide
		// with a remapped row.
		return r, prefix != ""
	}
	target, ok := m.Entries[id]
	if !ok {
		return r, true
	}
	if m.isNoteLoser(src) {
		return r, true
	}
	r.Key = prefix + strconv.FormatInt(target, 10)
	r.Data = rewriteObject(r.Data, map[string]json.RawMessage{"entryId": num(target)})
	return r, false
}
