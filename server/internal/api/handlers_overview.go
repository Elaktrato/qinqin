package api

import (
	"errors"
	"net/http"
	"sync"
	"time"

	"qinqin/internal/overview"
)

// overviewFresh is how long the activity part of the user overview is
// answered from memory (#315, docs/contracts/user-overview/). The account,
// security and membership parts are read on every request.
const overviewFresh = 60 * time.Second

// overviewState caches every user's activity (the only part that reads
// study_events).
type overviewState struct {
	mu       sync.Mutex
	activity map[int64]overview.Activity
	at       time.Time
}

// activities answers the cached activity, computing it when missing or
// older than overviewFresh. One computation at a time; a caller waits for
// it (a few hundred milliseconds on a large server).
func (s *server) activities(r *http.Request) (map[int64]overview.Activity, time.Time, error) {
	st := &s.overview
	st.mu.Lock()
	defer st.mu.Unlock()
	now := s.now()
	if st.activity != nil && now.Sub(st.at) < overviewFresh && !now.Before(st.at) {
		return st.activity, st.at, nil
	}
	a, err := overview.Activities(r.Context(), s.db, now)
	if err != nil {
		return nil, time.Time{}, err
	}
	st.activity, st.at = a, now
	return a, now, nil
}

// overviewQuery parses the page query; false: a 400 was written.
func overviewQuery(w http.ResponseWriter, r *http.Request, admin bool) (overview.Query, bool) {
	q, err := overview.ParseQuery(r.URL.Query(), admin)
	var bad *overview.QueryError
	if errors.As(err, &bad) {
		writeError(w, http.StatusBadRequest, "bad_request", bad.Msg)
		return overview.Query{}, false
	}
	return q, true
}

// storageTotals is every user's total from the last storage report (#310)
// and when it was computed (nil before any). It starts a scan when the
// report is missing or stale, in the background, as the Storage section
// does.
func (s *server) storageTotals() (map[int64]int64, *string) {
	st := &s.storage
	st.mu.Lock()
	s.startStorageScan(false)
	rep := st.report
	st.mu.Unlock()
	if rep == nil {
		return nil, nil
	}
	out := make(map[int64]int64, len(rep.Users))
	for _, u := range rep.Users {
		out[u.ID] = u.Total
	}
	at := rep.ComputedAt
	return out, &at
}

func overviewStamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// handleAdminUserOverview serves GET /api/admin/user-overview: every user's
// numbers (account, groups, activity, storage, security), filtered, sorted
// and paged.
func (s *server) handleAdminUserOverview(w http.ResponseWriter, r *http.Request) {
	if s.requireStorageAdmin(w, r) == nil { // admin-signed-in: anonymous 401, non-admin 403
		return
	}
	q, ok := overviewQuery(w, r, true)
	if !ok {
		return
	}
	acts, at, err := s.activities(r)
	if err != nil {
		writeInternal(w, r)
		return
	}
	users, err := overview.Users(r.Context(), s.db, s.now(), s.hideStoredEmail(r))
	if err != nil {
		writeInternal(w, r)
		return
	}
	sizes, storageAt := s.storageTotals()
	for i := range users {
		users[i].Activity = acts[users[i].ID]
		if n, ok := sizes[users[i].ID]; ok {
			users[i].StorageBytes = &n
		}
	}
	page, total := overview.FilterUsers(users, q)
	writeJSON(w, http.StatusOK, map[string]any{
		"computedAt": overviewStamp(at), "storageComputedAt": storageAt, "total": total, "offset": q.Offset, "limit": q.Limit,
		"users": page,
	})
}

// handleAdminUserOverviewDetail serves GET /api/admin/user-overview/{id}:
// one user's row, the last 30 learner days, the live sessions and the
// unexpired tokens.
func (s *server) handleAdminUserOverviewDetail(w http.ResponseWriter, r *http.Request) {
	if s.requireStorageAdmin(w, r) == nil { // admin-signed-in: anonymous 401, non-admin 403
		return
	}
	id, ok := userTarget(w, r)
	if !ok {
		return
	}
	acts, at, err := s.activities(r)
	if err != nil {
		writeInternal(w, r)
		return
	}
	now := s.now()
	users, err := overview.Users(r.Context(), s.db, now, s.hideStoredEmail(r))
	if err != nil {
		writeInternal(w, r)
		return
	}
	var row *overview.User
	for i := range users {
		if users[i].ID == id {
			row = &users[i]
		}
	}
	if row == nil {
		writeError(w, http.StatusNotFound, "not_found", "No such user.")
		return
	}
	row.Activity = acts[id]
	sizes, storageAt := s.storageTotals()
	if n, ok := sizes[id]; ok {
		row.StorageBytes = &n
	}
	days, active, err := overview.Days(r.Context(), s.db, id, now)
	if err != nil {
		writeInternal(w, r)
		return
	}
	sessions, err := overview.Sessions(r.Context(), s.db, id, now)
	if err != nil {
		writeInternal(w, r)
		return
	}
	tokens, err := overview.Tokens(r.Context(), s.db, id, now)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"computedAt": overviewStamp(at), "storageComputedAt": storageAt, "user": row, "days": days, "activeDays30": active,
		"sessions": sessions, "tokens": tokens,
	})
}

// handleGroupOverview serves GET /api/groups/{id}/overview: the group's
// active members (accounts not disabled) with their activity numbers, for
// its group admins only (not in the group: 404; a member: 403).
func (s *server) handleGroupOverview(w http.ResponseWriter, r *http.Request) {
	_, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	q, ok := overviewQuery(w, r, false)
	if !ok {
		return
	}
	members, err := overview.Members(r.Context(), s.db, id)
	if err != nil {
		writeInternal(w, r)
		return
	}
	acts, at, err := s.activities(r)
	if err != nil {
		writeInternal(w, r)
		return
	}
	for i := range members {
		members[i].Activity = acts[members[i].ID]
	}
	page, total := overview.FilterMembers(members, q)
	writeJSON(w, http.StatusOK, map[string]any{
		"computedAt": overviewStamp(at), "total": total, "offset": q.Offset, "limit": q.Limit, "members": page,
	})
}
