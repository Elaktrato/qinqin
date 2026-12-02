package api

import (
	"cmp"
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"

	"qinqin/internal/auth"
	"qinqin/internal/storage"
)

// Storage quotas, the file browser and orphaned files (#317,
// docs/contracts/storage/quotas.json). Quotas are off by default; a quota
// only refuses new uploads (refuseOverQuota) and never deletes.

// quotaBodyMax caps a quota request body.
const quotaBodyMax = 4 << 10

// storageFilesPage and storageFilesMax are the default and largest page of
// GET /api/admin/storage/files.
const (
	storageFilesPage = 50
	storageFilesMax  = 200
)

type namedQuota struct {
	ID     int64          `json:"id"`
	Name   string         `json:"name"`
	Limits storage.Limits `json:"limits"`
}

// handleAdminStorageQuotas serves GET /api/admin/storage/quotas: the server
// default, every group's quota and every user's override, with names.
func (s *server) handleAdminStorageQuotas(w http.ResponseWriter, r *http.Request) {
	if s.requireStorageAdmin(w, r) == nil {
		return
	}
	ctx := r.Context()
	def, err := storage.ServerQuota(ctx, s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	named := func(rows map[int64]storage.Limits, q string) ([]namedQuota, error) {
		out := []namedQuota{}
		for id, l := range rows {
			var name string
			if err := s.db.QueryRowContext(ctx, q, id).Scan(&name); err != nil {
				return nil, err
			}
			out = append(out, namedQuota{ID: id, Name: name, Limits: l})
		}
		slices.SortFunc(out, func(a, b namedQuota) int { return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID)) })
		return out, nil
	}
	gq, err := storage.GroupQuotas(ctx, s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	groups, err := named(gq, `SELECT name FROM user_groups WHERE id = ?`)
	if err != nil {
		writeInternal(w, r)
		return
	}
	uq, err := storage.UserQuotas(ctx, s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	users, err := named(uq, `SELECT username FROM users WHERE id = ?`)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"server": def, "groups": groups, "users": users,
		"categories": storage.QuotaCategories, "nearShare": storage.NearShare})
}

// readLimits decodes a quota body {"limits": {...}}: every set limit 0 or more.
func readLimits(w http.ResponseWriter, r *http.Request) (storage.Limits, bool) {
	var body struct {
		Limits storage.Limits `json:"limits"`
	}
	if !decodeBody(w, r, &body, quotaBodyMax, true) {
		return storage.Limits{}, false
	}
	if !body.Limits.Valid() {
		writeError(w, http.StatusBadRequest, "bad_request", "A limit is 0 (no limit) or more bytes, or null (not set).")
		return storage.Limits{}, false
	}
	return body.Limits, true
}

// handleAdminPutStorageQuota serves PUT /api/admin/storage/quotas/server,
// /groups/{id} and /users/{id}: replaces that quota (all limits null removes
// it); audited as storage_quota_changed. 404 for an unknown group or user.
func (s *server) handleAdminPutStorageQuota(scope string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		admin := s.requireStorageAdmin(w, r)
		if admin == nil {
			return
		}
		var id int64
		if scope != "server" {
			n, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
			if err != nil || n <= 0 {
				writeError(w, http.StatusNotFound, "not_found", "No such "+scope+".")
				return
			}
			id = n
		}
		l, ok := readLimits(w, r)
		if !ok {
			return
		}
		ctx := r.Context()
		var err error
		switch scope {
		case "server":
			err = storage.SetServerQuota(ctx, s.db, l, s.now())
		case "group":
			err = storage.SetGroupQuota(ctx, s.db, id, l, s.now())
		default:
			err = storage.SetUserQuota(ctx, s.db, id, l, s.now())
		}
		switch {
		case errors.Is(err, storage.ErrNoSuchGroup), errors.Is(err, storage.ErrNoSuchUser):
			writeError(w, http.StatusNotFound, "not_found", "No such "+scope+".")
			return
		case err != nil:
			log.Printf("storage: set a %s quota: %v", scope, err)
			writeInternal(w, r)
			return
		}
		detail := map[string]any{"scope": scope}
		for _, k := range storage.QuotaKeys {
			if v := l.Get(k); v != nil {
				detail[k] = *v
			}
		}
		ev := auth.AuditEvent{Action: "storage_quota_changed", ActorID: admin.ID, Detail: detail}
		switch scope {
		case "group":
			detail["groupId"] = id
		case "user":
			ev.TargetID = &id
		}
		if err := auth.Audit(ctx, s.db, ev); err != nil {
			writeInternal(w, r)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"limits": l})
	}
}

// handleAdminStorageFiles serves GET /api/admin/storage/files: the user
// items of the last scan (metadata only: category, owner, size, file count,
// modification time; never a name, title or content, and nothing to open),
// filtered by category and user, sorted by size or date, paged. It never
// starts a scan.
func (s *server) handleAdminStorageFiles(w http.ResponseWriter, r *http.Request) {
	if s.requireStorageAdmin(w, r) == nil {
		return
	}
	q := r.URL.Query()
	offset, limit := 0, storageFilesPage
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
		if err != nil || n < 1 || n > storageFilesMax {
			writeError(w, http.StatusBadRequest, "bad_request", "limit must be between 1 and 200.")
			return
		}
		limit = n
	}
	category := q.Get("category")
	if category != "" && !slices.Contains(storage.UserCategories, category) {
		writeError(w, http.StatusBadRequest, "bad_request", "Unknown category.")
		return
	}
	var user int64
	if v := q.Get("user"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n <= 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "user must be a user id.")
			return
		}
		user = n
	}
	sort := q.Get("sort")
	if sort != "" && sort != "size" && sort != "date" {
		writeError(w, http.StatusBadRequest, "bad_request", "sort is size or date.")
		return
	}
	st := &s.storage
	st.mu.Lock()
	rep := st.report
	st.mu.Unlock()
	type fileRow struct {
		storage.FileItem
		Username string `json:"username"`
	}
	if rep == nil {
		writeJSON(w, http.StatusOK, map[string]any{"computedAt": nil, "total": 0, "files": []fileRow{}})
		return
	}
	items := make([]storage.FileItem, 0, len(rep.Items))
	for _, it := range rep.Items {
		if (category == "" || it.Category == category) && (user == 0 || it.UserID == user) {
			items = append(items, it)
		}
	}
	if sort == "date" {
		slices.SortStableFunc(items, func(a, b storage.FileItem) int { return cmp.Compare(b.ModifiedAt, a.ModifiedAt) })
	}
	page := items[min(offset, len(items)):min(offset+limit, len(items))]
	ids := make([]int64, len(page))
	for i, it := range page {
		ids[i] = it.UserID
	}
	names, err := usernames(r.Context(), s.db, ids)
	if err != nil {
		writeInternal(w, r)
		return
	}
	out := make([]fileRow, 0, len(page))
	for _, it := range page {
		out = append(out, fileRow{FileItem: it, Username: names[it.UserID]})
	}
	writeJSON(w, http.StatusOK, map[string]any{"computedAt": rep.ComputedAt, "total": len(items), "files": out})
}

// handleAdminStorageOrphans serves GET /api/admin/storage/orphans: the files
// no row points to, measured now (the preview of the removal).
func (s *server) handleAdminStorageOrphans(w http.ResponseWriter, r *http.Request) {
	if s.requireStorageAdmin(w, r) == nil {
		return
	}
	orphans, err := storage.FindOrphanFiles(r.Context(), s.db, s.dataDir, s.now())
	if err != nil {
		log.Printf("storage: list orphaned files: %v", err)
		writeInternal(w, r)
		return
	}
	if orphans == nil {
		orphans = []storage.OrphanFiles{}
	}
	var files, bytes int64
	for _, o := range orphans {
		files += o.Files
		bytes += o.Bytes
	}
	writeJSON(w, http.StatusOK, map[string]any{"orphans": orphans, "files": files, "bytes": bytes})
}

// handleAdminRemoveStorageOrphans serves POST /api/admin/storage/orphans/remove:
// lists the orphans again and removes exactly those; audited as
// storage_orphans_removed with the counts.
func (s *server) handleAdminRemoveStorageOrphans(w http.ResponseWriter, r *http.Request) {
	admin := s.requireStorageAdmin(w, r)
	if admin == nil {
		return
	}
	var files, bytes int64
	err := s.users.WithUserLock(func() error {
		var err error
		files, bytes, err = storage.RemoveOrphanFiles(r.Context(), s.db, s.dataDir, s.now())
		return err
	})
	if err != nil {
		log.Printf("storage: remove orphaned files: %v", err)
	}
	if aerr := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "storage_orphans_removed", ActorID: admin.ID,
		Detail: map[string]any{"count": files, "bytes": bytes}}); aerr != nil || err != nil {
		writeInternal(w, r)
		return
	}
	s.markStorageStale()
	writeJSON(w, http.StatusOK, map[string]any{"files": files, "bytes": bytes})
}

// handleMyStorage serves GET /api/account/storage: the caller's own files by
// category, measured now, with the limits that apply (0: none) and whether
// the caller is near (NearShare) or at a limit.
func (s *server) handleMyStorage(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	limits, err := storage.EffectiveLimits(r.Context(), s.db, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	files := storage.UserFiles(s.dataDir, u.ID)
	used := storage.QuotaUsed(files)
	type cat struct {
		ID         string `json:"id"`
		Bytes      int64  `json:"bytes"`
		Files      int64  `json:"files"`
		LimitBytes int64  `json:"limitBytes"`
		Counted    bool   `json:"counted"`
	}
	cats := make([]cat, 0, len(storage.UserCategories))
	for _, c := range storage.UserCategories {
		cats = append(cats, cat{ID: c, Bytes: files[c].Bytes, Files: files[c].Files, LimitBytes: limits[c],
			Counted: slices.Contains(storage.QuotaCategories, c)})
	}
	type state struct {
		Key        string `json:"key"`
		UsedBytes  int64  `json:"usedBytes"`
		LimitBytes int64  `json:"limitBytes"`
	}
	near, over := []state{}, []state{}
	for _, k := range storage.QuotaKeys {
		l := limits[k]
		if l <= 0 {
			continue
		}
		st := state{Key: k, UsedBytes: used[k], LimitBytes: l}
		switch {
		case used[k] >= l:
			over = append(over, st)
		case float64(used[k]) >= storage.NearShare*float64(l):
			near = append(near, st)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": cats, "totalBytes": used[storage.QuotaTotal],
		"totalLimitBytes": limits[storage.QuotaTotal], "near": near, "full": over})
}
