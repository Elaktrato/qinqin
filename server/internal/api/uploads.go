package api

import (
	"errors"
	"log"
	"net/http"

	"qinqin/internal/intake"
	"qinqin/internal/storage"
)

// refuseOverQuota checks a received upload against the user's storage
// quota (#317) before anything is stored, and answers 413 quota_exceeded
// with the category, usedBytes and limitBytes when it does not fit (true:
// answered). A rule without a Quota category, and a user with no quota (the
// default), always pass. An upload of no bytes (a web page to fetch) still
// counts as one, so a user at a limit is refused. A profile picture
// replaces the current one: that is not counted.
func (s *server) refuseOverQuota(w http.ResponseWriter, r *http.Request, userID int64, rule intake.Rule, size int64) bool {
	if rule.Quota == "" {
		return false
	}
	err := storage.CheckQuota(r.Context(), s.db, s.dataDir, userID, rule.Quota, max(size, 1), rule.Quota == storage.CatAvatars)
	var over *storage.QuotaExceeded
	switch {
	case errors.As(err, &over):
		// intake.QuotaExceeded's status, code and message (storage_quota_contract_test.go).
		writeError(w, http.StatusRequestEntityTooLarge, "quota_exceeded", "This upload does not fit your storage quota.",
			map[string]any{"category": over.Category, "usedBytes": over.Used, "limitBytes": over.Limit})
		return true
	case err != nil:
		log.Printf("upload %s: storage quota: %v", r.URL.Path, err)
		writeInternal(w, r)
		return true
	}
	return false
}

// writeUploadError answers a failed intake.Receive (#324,
// docs/contracts/uploads/README.md): a refused upload with the rule's own
// status, code and message, a client that went away as such, anything
// else (the disk) as 500 internal.
func writeUploadError(w http.ResponseWriter, r *http.Request, err error) {
	var refused *intake.Error
	switch {
	case errors.As(err, &refused):
		writeError(w, refused.Status, refused.Code, refused.Message)
	case errors.Is(err, intake.ErrClientGone):
		writeClientGone(w)
	default:
		log.Printf("upload %s: %v", r.URL.Path, err)
		writeInternal(w, r)
	}
}

// formField is a small form field of an upload, or the URL query
// parameter of that name (r.FormValue read both before #324).
func formField(up *intake.Upload, r *http.Request, name string) string {
	if v, ok := up.Fields[name]; ok {
		return v
	}
	return r.URL.Query().Get(name)
}

// setFileHeaders marks a stored-file response (#324): the type the server
// recorded, never sniffed by the browser, and never rendered as a page
// (no script, no plugin, no framing of its own) even when opened directly.
func setFileHeaders(h http.Header, contentType string) {
	h.Set("Content-Type", contentType)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
}
