package api

import (
	"context"
	"errors"
	"net/http"

	"qinqin/internal/auth"
	"qinqin/internal/metrics"
	chinsync "qinqin/internal/sync"
)

// handleSyncPull serves GET
// /api/sync/pull?v=2&since=&limit=&collections=&workspace=&tombstones=&page=: one page of the
// caller's synced rows changed since a cursor (handleSyncPullV2, docs/contracts/sync/README.md). A
// request without v=2 is 404 not_found: the legacy streaming form of the v0.3.x web shells was
// removed in #198. Authenticated.
func (s *studyAPI) handleSyncPull(w http.ResponseWriter, r *http.Request) {
	p := principalOf(r)
	if r.URL.Query().Get("v") != "2" {
		writeError(w, http.StatusNotFound, "not_found", "The pull is GET /api/sync/pull?v=2 (docs/contracts/sync/); the legacy form was removed.")
		return
	}
	s.handleSyncPullV2(w, r, p)
}

// handleSyncPullV2 serves GET /api/sync/pull?v=2: one page of the caller's
// own rows (docs/contracts/sync/). Errors are JSON {error, message}:
// sync_page_invalid and sync_collection_moved 400, not_found 404 for a
// workspace= the caller does not own, sync_cursor_expired 410. Pages are
// never kept by shared caches and always revalidated (pageCacheControl),
// but they may be stored: the service worker keeps its own copies for
// offline study (a no-store answer it would never save).
func (s *server) handleSyncPullV2(w http.ResponseWriter, r *http.Request, p *auth.Principal) {
	outcome := "client_error"
	defer func() { metrics.SyncRound("pull", outcome, 0) }()
	req, err := chinsync.ParsePageRequest(r.URL.Query())
	if err == nil {
		var page chinsync.Page
		page, err = chinsync.PullPage(r.Context(), s.db, p.User.ID, req, s.syncCatalogueETag(p))
		if err == nil {
			w.Header().Set("Cache-Control", pageCacheControl)
			writeJSON(w, http.StatusOK, page)
			outcome = "ok"
			return
		}
	}
	switch {
	case errors.Is(err, chinsync.ErrMoved):
		writeError(w, http.StatusBadRequest, "sync_collection_moved", "The lexicon collections moved to data packages: read GET /api/packages. Moved: "+errDetail(err, chinsync.ErrMoved))
	case errors.Is(err, chinsync.ErrPageInvalid):
		writeError(w, http.StatusBadRequest, "sync_page_invalid", "Start the round again without page. "+errDetail(err, chinsync.ErrPageInvalid))
	case errors.Is(err, chinsync.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such workspace.")
	case errors.Is(err, chinsync.ErrCursorExpired):
		writeError(w, http.StatusGone, "sync_cursor_expired", "Discard local user data and pull again without since.")
	default:
		outcome = "error"
		writeInternal(w, r, err)
	}
}

// syncCatalogueETag is the scope.catalogue of a paged pull: the ETag of the
// catalogue GET /api/packages gives the same caller by default (its
// workspace languages, the same registry, the same catalogueAdmin rule).
func (s *server) syncCatalogueETag(p *auth.Principal) chinsync.CatalogueFunc {
	reg, admin := s.packageRegistry(), catalogueAdmin(p)
	return func(ctx context.Context, languages []string) (string, error) {
		c, err := reg.Catalogue(ctx, languages, admin)
		return c.ETag, err
	}
}

// writeStoredUnreadable answers a write onto a stored study row this server
// cannot read back (study.ErrUnreadableStored): 409 study_row_unreadable,
// nothing applied (docs/contracts/sync/README.md, "Reading rows").
func writeStoredUnreadable(w http.ResponseWriter) {
	writeError(w, http.StatusConflict, "study_row_unreadable",
		"A stored study row this write would replace was saved in a form this server version cannot read; it is kept unchanged. Update the server or leave the row alone.")
}

// handleSyncPush serves POST /api/sync/push: a client's offline events,
// keyed rows and typed study rows. Events are idempotent by id; keyed and
// typed rows are last-write-wins. A malformed item is 400, a foreign or
// unknown workspace is 404, and then nothing in the
// push is applied; an item above 256 KiB is 413. Authenticated.
func (s *studyAPI) handleSyncPush(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	// Counted once signed in: "client_error" unless the push is applied.
	outcome, items := "client_error", 0
	defer func() { metrics.SyncRound("push", outcome, items) }()
	var body chinsync.PushBody
	// Ruling (#411): lenient. A push carries rows a client queued while
	// offline, possibly under another app version: a member it adds must
	// not refuse the whole round (docs/contracts/sync/).
	if !decodeBody(w, r, &body, maxPushBody, false) {
		return
	}
	for _, d := range body.Rows {
		if len(d.Data) > maxRowValue {
			writeTooLarge(w) // the per-value cap of PUT /api/rows/{key}
			return
		}
	}
	// A typed study row: the same per-item cap.
	for _, coll := range body.Typed() {
		for _, item := range coll.Items {
			if len(item) > maxRowValue {
				writeTooLarge(w)
				return
			}
		}
	}
	// #319: without changeTheme an appearance row is refused alone, like a
	// row of an unknown key (dataRefused); the rest of the push applies.
	refused, err := s.refuseUnpermittedRows(r.Context(), u, &body)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	res, err := chinsync.Push(r.Context(), s.db, u.ID, body)
	res.DataRefused += refused
	switch {
	case errors.Is(err, chinsync.ErrInvalid):
		writeError(w, http.StatusBadRequest, "bad_request", errDetail(err, chinsync.ErrInvalid))
	case errors.Is(err, chinsync.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such workspace.")
	case errors.Is(err, chinsync.ErrStoredUnreadable):
		writeStoredUnreadable(w)
	case err != nil:
		outcome = "error"
		writeInternal(w, r, err)
	default:
		outcome, items = "ok", len(body.Events)+len(body.Rows)
		for _, coll := range body.Typed() {
			items += len(coll.Items)
		}
		writeJSON(w, http.StatusOK, res)
	}
}
