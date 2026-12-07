package api

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/backup"
	"qinqin/internal/model"
	"qinqin/internal/storage"
)

// storageFresh is how long a storage report is answered without a new scan
// (docs/contracts/storage/).
const storageFresh = 10 * time.Minute

// storageTopUsers is how many users GET /api/admin/storage lists;
// storageUsersPage and storageUsersMax the default and largest page of
// GET /api/admin/storage/users.
const (
	storageTopUsers  = 20
	storageUsersPage = 50
	storageUsersMax  = 200
)

// storageState is the last storage report (kept in memory: a cache of what
// the disk says) and the scan running, if any. One scan at a time.
type storageState struct {
	mu       sync.Mutex
	report   *storage.Report
	at       time.Time
	stale    bool // an action changed the disk since
	failed   bool // the last scan failed
	running  bool
	started  time.Time
	progress *storage.Progress
	done     chan struct{} // test hook: receives once per finished scan
}

// requireStorageAdmin is requireAdmin for the storage routes and the user
// overview (#315) (accAdminSignedIn): an anonymous caller is told to sign in (401), a
// signed-in non-admin, a restricted session or an access token is refused
// (403).
func (s *server) requireStorageAdmin(w http.ResponseWriter, r *http.Request) *model.User {
	p := s.storageAdminPrincipal(w, r)
	if p == nil {
		return nil
	}
	return &p.User
}

// storageAdminPrincipal is the check of requireStorageAdmin, the access of
// the admin-signed-in routes (enforceAccess): it returns the principal.
func (s *server) storageAdminPrincipal(w http.ResponseWriter, r *http.Request) *auth.Principal {
	p := s.requirePrincipal(w, r)
	if p == nil {
		return nil
	}
	if p.ViaToken() {
		writeError(w, http.StatusForbidden, "token_not_allowed", "Access tokens cannot be used on this route.")
		return nil
	}
	if !p.User.Admin {
		writeError(w, http.StatusForbidden, "forbidden", "Administrator access is required.")
		return nil
	}
	return p
}

// storageStatus is the scan part of an answer.
type storageStatus struct {
	Running   bool                      `json:"running"`
	StartedAt *string                   `json:"startedAt"`
	Progress  *storage.ProgressSnapshot `json:"progress"`
	Failed    bool                      `json:"failed"`
}

// startStorageScan starts a scan unless one runs; without force only when
// the report is missing, stale or older than storageFresh. The caller holds
// st.mu.
func (s *server) startStorageScan(force bool) {
	st := &s.storage
	if st.running {
		return
	}
	if !force && st.report != nil && !st.stale && s.now().Sub(st.at) < storageFresh {
		return
	}
	st.running, st.started, st.progress = true, s.now(), &storage.Progress{}
	p := st.progress
	s.goBackground(func() {
		r, err := storage.Scan(s.bg, storage.Deps{DB: s.db, DataDir: s.dataDir, Now: s.now}, p)
		st.mu.Lock()
		st.running = false
		if err != nil {
			st.failed = true
			if !errors.Is(err, context.Canceled) {
				log.Printf("storage: scan failed: %v", err)
			}
		} else {
			st.report, st.at, st.stale, st.failed = r, s.now(), false, false
		}
		done := st.done
		st.mu.Unlock()
		if done != nil {
			done <- struct{}{}
		}
	})
}

// status reads the scan state. The caller holds st.mu.
func (st *storageState) status() storageStatus {
	out := storageStatus{Running: st.running, Failed: st.failed}
	if st.running {
		at := st.started.UTC().Format(time.RFC3339)
		snap := st.progress.Snapshot()
		out.StartedAt, out.Progress = &at, &snap
	}
	return out
}

// storageUser is a user's storage with the name, at answer time.
type storageUser struct {
	storage.User
	Username string `json:"username"`
}

// storageItem is one of the largest items with its owner's name ("" when
// the user is gone since the scan).
type storageItem struct {
	storage.Item
	Username string `json:"username"`
}

// usernames reads the names of ids (missing: deleted since the scan).
func usernames(ctx context.Context, db *sql.DB, ids []int64) (map[int64]string, error) {
	out := map[int64]string{}
	for _, id := range ids {
		name, err := auth.Username(ctx, db, id)
		if errors.Is(err, auth.ErrUserNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, nil
}

// namedUsers adds the names; users deleted since the scan are left out.
func namedUsers(ctx context.Context, db *sql.DB, users []storage.User) ([]storageUser, error) {
	ids := make([]int64, len(users))
	for i, u := range users {
		ids[i] = u.ID
	}
	names, err := usernames(ctx, db, ids)
	if err != nil {
		return nil, err
	}
	out := make([]storageUser, 0, len(users))
	for _, u := range users {
		if n, ok := names[u.ID]; ok {
			out = append(out, storageUser{User: u, Username: n})
		}
	}
	return out, nil
}

// handleAdminStorage serves GET /api/admin/storage: the last report (the
// largest users, the largest items, packs, the database) and the scan
// state; a missing or stale report starts a scan in the background.
func (s *server) handleAdminStorage(w http.ResponseWriter, r *http.Request) {
	if s.requireStorageAdmin(w, r) == nil {
		return
	}
	st := &s.storage
	st.mu.Lock()
	s.startStorageScan(false)
	rep, at, stale, status := st.report, st.at, st.stale, st.status()
	st.mu.Unlock()
	body := map[string]any{"scan": status, "report": nil, "freshSeconds": int(storageFresh.Seconds())}
	if rep == nil {
		writeJSON(w, http.StatusOK, body)
		return
	}
	top, err := namedUsers(r.Context(), s.db, rep.Users[:min(len(rep.Users), storageTopUsers)])
	if err != nil {
		writeInternal(w, r)
		return
	}
	ids := make([]int64, 0, len(rep.Largest))
	for _, it := range rep.Largest {
		ids = append(ids, it.UserID)
	}
	names, err := usernames(r.Context(), s.db, ids)
	if err != nil {
		writeInternal(w, r)
		return
	}
	items := make([]storageItem, 0, len(rep.Largest))
	for _, it := range rep.Largest {
		items = append(items, storageItem{Item: it, Username: names[it.UserID]})
	}
	body["report"] = map[string]any{
		"computedAt": rep.ComputedAt, "durationMs": rep.DurationMs, "disk": rep.Disk, "totalBytes": rep.TotalBytes,
		"files": rep.Files, "categories": rep.Categories, "database": rep.Database, "packs": rep.Packs,
		"orphans": rep.Orphans, "largest": items, "users": top, "userCount": len(rep.Users),
		"stale": stale || s.now().Sub(at) >= storageFresh,
	}
	writeJSON(w, http.StatusOK, body)
}

// handleAdminStorageRefresh serves POST /api/admin/storage/refresh: starts a
// scan now unless one runs (202 with the scan state).
func (s *server) handleAdminStorageRefresh(w http.ResponseWriter, r *http.Request) {
	if s.requireStorageAdmin(w, r) == nil {
		return
	}
	st := &s.storage
	st.mu.Lock()
	s.startStorageScan(true)
	status := st.status()
	st.mu.Unlock()
	writeJSON(w, http.StatusAccepted, map[string]any{"scan": status})
}

// handleAdminStorageUsers serves GET /api/admin/storage/users?offset=&limit=:
// every user of the last report, largest first. It never starts a scan.
func (s *server) handleAdminStorageUsers(w http.ResponseWriter, r *http.Request) {
	if s.requireStorageAdmin(w, r) == nil {
		return
	}
	offset, limit := 0, storageUsersPage
	q := r.URL.Query()
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "offset must be 0 or more.")
			return
		}
		offset = n
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > storageUsersMax {
			writeError(w, http.StatusBadRequest, "bad_request", "limit must be between 1 and 200.")
			return
		}
		limit = n
	}
	st := &s.storage
	st.mu.Lock()
	rep := st.report
	st.mu.Unlock()
	if rep == nil {
		writeJSON(w, http.StatusOK, map[string]any{"computedAt": nil, "total": 0, "users": []storageUser{}})
		return
	}
	page := rep.Users[min(offset, len(rep.Users)):min(offset+limit, len(rep.Users))]
	users, err := namedUsers(r.Context(), s.db, page)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"computedAt": rep.ComputedAt, "total": len(rep.Users), "users": users})
}

// markStorageStale makes the next GET measure again.
func (s *server) markStorageStale() {
	s.storage.mu.Lock()
	s.storage.stale = true
	s.storage.mu.Unlock()
}

// handleAdminClearAIAudio serves DELETE /api/admin/storage/users/{id}/ai-audio:
// the user's AI voice clips go, rows and files (a cache, made again on
// demand); audited as ai_audio_cleared with the counts. 404 for an unknown
// user.
func (s *server) handleAdminClearAIAudio(w http.ResponseWriter, r *http.Request) {
	admin := s.requireStorageAdmin(w, r)
	if admin == nil {
		return
	}
	id, ok := userTarget(w, r)
	if !ok {
		return
	}
	// Someone's files go: the acting administrator re-authenticates (#367).
	if !s.requireAdminReauthBody(w, r, admin.ID) {
		return
	}
	var clips int
	var bytes int64
	err := s.users.WithUserLock(func() error {
		if _, err := auth.Username(r.Context(), s.db, id); err != nil {
			return err
		}
		var err error
		if bytes, clips, err = s.speech.Usage(r.Context(), id); err != nil {
			return err
		}
		if err := s.speech.Clear(r.Context(), id); err != nil {
			return err
		}
		return auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "ai_audio_cleared", ActorID: admin.ID, TargetID: &id,
			Detail: map[string]any{"count": clips, "bytes": bytes}})
	})
	switch {
	case errors.Is(err, auth.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such user.")
		return
	case err != nil:
		log.Printf("storage: clear the AI audio of user %d: %v", id, err)
		writeInternal(w, r)
		return
	}
	s.markStorageStale()
	writeJSON(w, http.StatusOK, map[string]any{"clips": clips, "bytes": bytes})
}

// handleAdminPruneBackups serves POST /api/admin/storage/backups/prune:
// every pre-restore safety export goes except each user's newest (the one
// the user can download); audited as safety_exports_pruned with the counts.
func (s *server) handleAdminPruneBackups(w http.ResponseWriter, r *http.Request) {
	admin := s.requireStorageAdmin(w, r)
	if admin == nil {
		return
	}
	// People's safety copies go: the acting administrator re-authenticates (#367).
	if !s.requireAdminReauthBody(w, r, admin.ID) {
		return
	}
	files, bytes := pruneOlderSafetyExports(s.dataDir)
	if err := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "safety_exports_pruned", ActorID: admin.ID,
		Detail: map[string]any{"count": files, "bytes": bytes}}); err != nil {
		writeInternal(w, r)
		return
	}
	s.markStorageStale()
	writeJSON(w, http.StatusOK, map[string]any{"files": files, "bytes": bytes})
}

// pruneOlderSafetyExports removes every safety export but each user's
// newest and answers how many files and bytes went. A restore writing a
// new copy meanwhile keeps it and the one before.
func pruneOlderSafetyExports(dataDir string) (int, int64) {
	root := filepath.Join(dataDir, "backups", "pre-restore")
	dirs, _ := os.ReadDir(root)
	files, bytes := 0, int64(0)
	for _, d := range dirs {
		uid, err := strconv.ParseInt(d.Name(), 10, 64)
		if err != nil || !d.IsDir() {
			continue
		}
		newest, ok := backup.LatestSafetyExport(dataDir, uid)
		if !ok {
			continue
		}
		dir := backup.SafetyDir(dataDir, uid)
		entries, _ := os.ReadDir(dir)
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if e.Type().IsRegular() && strings.HasSuffix(e.Name(), ".zip") {
				names = append(names, e.Name())
			}
		}
		slices.Sort(names)
		for _, n := range names {
			// Names are timestamps: only those older than the newest seen
			// go, so a copy a restore writes meanwhile stays.
			if n >= filepath.Base(newest) {
				continue
			}
			p := filepath.Join(dir, n)
			info, err := os.Lstat(p)
			if err != nil {
				continue
			}
			if os.Remove(p) == nil {
				files++
				bytes += info.Size()
			}
		}
	}
	return files, bytes
}
