package ankiimport

import (
	"crypto/sha256"
	"slices"
	"strconv"
	"time"

	"github.com/oklog/ulid/v2"
)

// earliest is the first instant a review may have (Anki 2 began in 2012;
// older revlog ids are damaged rows).
var earliest = time.Date(2006, 1, 1, 0, 0, 0, 0, time.UTC)

// maxDurationMs caps a review's answer time.
const maxDurationMs = 3_600_000

// Revlog types (Anki's revlog.type).
const (
	revLearn       = 0
	revReview      = 1
	revRelearn     = 2
	revFiltered    = 3
	revManual      = 4
	revRescheduled = 5
)

// Review is one imported review of a card.
type Review struct {
	At         time.Time
	Grade      int
	DurationMs int
	RevlogID   int64
}

// History is what an Anki card's review log gives a qinqin card.
type History struct {
	Reviews []Review
	// Reset is the card's reset mark (#305): the schedule starts over after it.
	Reset *time.Time
}

// MapRevlog maps one Anki card's revlog rows (reviews.json): reviews in id
// order with their grades (the v1 scheduler's three learning buttons
// remapped), manual and rescheduling rows left out (a Forget, manual with
// interval 0, sets the reset mark), filtered rows without rescheduling left
// out, rows outside 2006..now left out. A card Anki shows as new after
// reviews resets after its last review unless a Forget already followed it.
func MapRevlog(rows []Revlog, schedV1, cardNew bool, now time.Time) History {
	sorted := slices.Clone(rows)
	slices.SortFunc(sorted, func(a, b Revlog) int { return int(min(max(a.ID-b.ID, -1), 1)) })
	h := History{Reviews: []Review{}}
	for _, r := range sorted {
		at := time.UnixMilli(r.ID).UTC()
		if at.Before(earliest) || at.After(now) {
			continue
		}
		if r.Type == revManual || r.Type == revRescheduled || r.Ease == 0 {
			if r.Type == revManual && r.Ivl == 0 {
				t := at
				h.Reset = &t
			}
			continue
		}
		if r.Type < revLearn || r.Type > revFiltered || (r.Type == revFiltered && r.Factor == 0) || r.Ease < 1 || r.Ease > 4 {
			continue
		}
		grade := r.Ease
		if schedV1 && (r.Type == revLearn || r.Type == revRelearn) && (grade == 2 || grade == 3) {
			grade++
		}
		h.Reviews = append(h.Reviews, Review{At: at, Grade: grade, DurationMs: min(max(r.Time, 0), maxDurationMs), RevlogID: r.ID})
	}
	if cardNew && len(h.Reviews) > 0 {
		last := h.Reviews[len(h.Reviews)-1].At
		if h.Reset == nil || h.Reset.Before(last) {
			h.Reset = &last
		}
	}
	return h
}

// EventID is the id of the review event revlog row revlogID of template ord
// of the note guid becomes (event-ids.json): the same row imported again by
// the same user into the same workspace gets the same id.
func EventID(userID, workspaceID int64, guid string, ord int, revlogID int64) string {
	sum := sha256.Sum256([]byte("qinqin-anki-review\x00" + strconv.FormatInt(userID, 10) + "\x00" +
		strconv.FormatInt(workspaceID, 10) + "\x00" + guid + "\x00" + strconv.Itoa(ord) + "\x00" + strconv.FormatInt(revlogID, 10)))
	var id ulid.ULID
	_ = id.SetTime(uint64(min(max(revlogID, 0), int64(ulid.MaxTime()))))
	_ = id.SetEntropy(sum[:10])
	return id.String()
}

// stampMs is t as RFC 3339 with milliseconds (a card's createdAt, the fixtures).
func stampMs(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }
