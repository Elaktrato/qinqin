package safety

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"qinqin/internal/dbx"
)

// KindUser is the target kind of a report about a person (its id is the
// user's id).
const KindUser = "user"

// reservedKinds are the content kinds the later social features add
// (docs/contracts/safety/rules.json). A kind must be named here (and in the
// contract) before it can be registered, so its name is fixed and can be
// written into SQL (NotHiddenSQL).
var reservedKinds = []string{
	"deck",           // a shared deck (#142)
	"deckRating",     // a rating with its text (#336)
	"deckComment",    // a comment on a shared deck (#336)
	"journalShare",   // a shared journal entry (#59)
	"journalComment", // a peer correction or comment (#59)
	"book",           // a shared book or text (#322)
	"bookHighlight",  // a shared highlight (#322)
	"note",           // a shared note or mnemonic (#332)
	"correction",     // a dictionary correction (#333)
	"challenge",      // a challenge (#334)
	"feedItem",       // an activity feed item or its reaction (#335)
}

// ReservedKinds returns the content kinds later features may register.
func ReservedKinds() []string { return slices.Clone(reservedKinds) }

// Content is what a kind's Lookup says about one item.
type Content struct {
	Owner   int64  // who wrote or shared it (the report's subject)
	GroupID *int64 // the group it lives in (its group admins moderate it), or nil
	Visible bool   // whether the viewer sees it (an invisible item is never reported)
}

// ContentKind is a reportable kind of content.
type ContentKind struct {
	Name string
	// Lookup describes item id as viewer sees it; ErrNotFound for none.
	Lookup func(ctx context.Context, q dbx.Querier, viewer, id int64) (Content, error)
}

var (
	kindsMu sync.RWMutex
	kinds   = map[string]ContentKind{}
)

// RegisterKind makes a content kind reportable; undo removes it again
// (tests). It panics for a name that is not reserved, a missing Lookup or a
// second registration: a programming error.
func RegisterKind(k ContentKind) (undo func()) {
	if !slices.Contains(reservedKinds, k.Name) || k.Lookup == nil {
		panic(fmt.Sprintf("safety: content kind %q is not reserved or has no Lookup", k.Name))
	}
	kindsMu.Lock()
	defer kindsMu.Unlock()
	if _, dup := kinds[k.Name]; dup {
		panic(fmt.Sprintf("safety: content kind %q registered twice", k.Name))
	}
	kinds[k.Name] = k
	return func() {
		kindsMu.Lock()
		delete(kinds, k.Name)
		kindsMu.Unlock()
	}
}

func kindOf(name string) (ContentKind, bool) {
	kindsMu.RLock()
	defer kindsMu.RUnlock()
	k, ok := kinds[name]
	return k, ok
}

// Kinds are the target kinds a report may name now: user and every
// registered content kind, sorted after user.
func Kinds() []string {
	kindsMu.RLock()
	defer kindsMu.RUnlock()
	out := []string{}
	for n := range kinds {
		out = append(out, n)
	}
	slices.Sort(out)
	return append([]string{KindUser}, out...)
}

// IsHidden reports whether a moderator hid an item.
func IsHidden(ctx context.Context, q dbx.Querier, kind string, id int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM hidden_content WHERE content_kind = ? AND content_id = ?`, kind, id).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("read hidden: %w", err)
	}
	return n > 0, nil
}

// NotHiddenSQL is an SQL condition that leaves out hidden items of kind;
// idColumn is the caller's column (such as "d.id"). kind must be reserved
// (it is written into the SQL); anything else panics.
func NotHiddenSQL(kind, idColumn string) string {
	if !slices.Contains(reservedKinds, kind) {
		panic(fmt.Sprintf("safety: NotHiddenSQL of unreserved kind %q", kind))
	}
	return `NOT EXISTS (SELECT 1 FROM hidden_content hc WHERE hc.content_kind = '` + kind + `' AND hc.content_id = ` + idColumn + `)`
}

// ForgetContent removes an item's hidden mark and every report about it:
// the feature calls it in the transaction that deletes the item (deletion
// follows the feature's normal rules; the audit log keeps what moderators
// did).
func ForgetContent(ctx context.Context, ex dbx.Execer, kind string, id int64) error {
	if _, err := ex.ExecContext(ctx, `DELETE FROM hidden_content WHERE content_kind = ? AND content_id = ?`, kind, id); err != nil {
		return fmt.Errorf("forget hidden content: %w", err)
	}
	if _, err := ex.ExecContext(ctx, `DELETE FROM reports WHERE content_kind = ? AND content_id = ?`, kind, id); err != nil {
		return fmt.Errorf("forget content reports: %w", err)
	}
	return nil
}
