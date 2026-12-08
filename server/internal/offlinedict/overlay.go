package offlinedict

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"

	"qinqin/internal/corrections"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// OverlayItem is one correction of the overlay (docs/contracts/offline/corrections.json itemKeys).
type OverlayItem struct {
	ID        int64             `json:"id"`
	EntryID   int64             `json:"entryId"`
	Kind      string            `json:"kind"`
	GroupID   *int64            `json:"groupId"`
	GroupName *string           `json:"groupName"`
	Patch     corrections.Patch `json:"patch"`
	DecidedAt string            `json:"decidedAt"`
}

// Overlay is GET /api/offline/corrections?language=. ETag is the quoted entity tag of its JSON.
type Overlay struct {
	Format      int           `json:"format"`
	Language    string        `json:"language"`
	Corrections []OverlayItem `json:"corrections"`
	ETag        string        `json:"-"`
}

// overlayBatch is how many corrected entries one load reads.
const overlayBatch = 200

// BuildOverlay is the correction layer ctx's viewer sees on the entries of a language (#333): the server's approved
// corrections and those of their active groups, not hidden, that apply now. A correction whose pack value changed
// (a conflict, corrections.Current) is left out, and so is an added sense of a dictionary the viewer has no sense of
// on the entry, so the device applies every item in order without a base check: by entry id, then in layer order
// (corrections.Order: the server's, then each group's by group id, each in approval order).
func BuildOverlay(ctx context.Context, db *sql.DB, language string) (Overlay, error) {
	var groups []int64
	if v, _ := pack.ViewerOf(ctx); v != nil {
		groups = v.Groups
	}
	list, err := (&corrections.Store{DB: db}).ApprovedForLanguage(ctx, language, groups)
	if err != nil {
		return Overlay{}, err
	}
	byEntry := map[int64][]corrections.Correction{}
	var ids []int64
	for _, c := range list {
		if len(byEntry[c.EntryID]) == 0 {
			ids = append(ids, c.EntryID)
		}
		byEntry[c.EntryID] = append(byEntry[c.EntryID], c)
	}
	o := Overlay{Format: CatalogueFormat, Language: language, Corrections: []OverlayItem{}}
	lex := lexicon.Store{DB: db}
	for start := 0; start < len(ids); start += overlayBatch {
		entries, err := lex.GetMany(ctx, ids[start:min(start+overlayBatch, len(ids))])
		if err != nil {
			return Overlay{}, err
		}
		for _, e := range entries {
			_, applied, _ := corrections.Apply(e, byEntry[e.ID])
			for _, a := range applied {
				it := OverlayItem{ID: a.ID, EntryID: e.ID, Kind: a.Kind, GroupID: a.GroupID, Patch: a.Patch, DecidedAt: a.DecidedAt}
				if a.GroupID != nil {
					n := a.GroupName
					it.GroupName = &n
				}
				o.Corrections = append(o.Corrections, it)
			}
		}
	}
	body, err := json.Marshal(o)
	if err != nil {
		return Overlay{}, err
	}
	sum := sha256.Sum256(body)
	o.ETag = `"` + hex.EncodeToString(sum[:16]) + `"`
	return o, nil
}
