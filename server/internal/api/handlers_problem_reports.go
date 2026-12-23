package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"qinqin/internal/problemreports"
)

// Problem reports (docs/contracts/problem-reports/): what a person tells this server's administrators about a problem
// in the app, without a GitHub account. Three route families:
//
//   - /api/problem-reports: a person sends a report and lists their own (a full session).
//   - /api/admin/problem-reports...: the administrators' inbox, its statuses, the Markdown export and the reader keys.
//   - /api/problem-reports/reader...: a reader key (problemreports/keys.go) lists the reports and marks them, for
//     the program the administrator chose (an AI that files the issues). Access public: the handler checks the key,
//     like the unsubscribe token; never a session, never an access token.
//
// No route is cached by the service worker.

// maxProblemReportBody caps a report: 4,000 characters of details (up to 4 bytes each) and the diagnostics.
const maxProblemReportBody = 32 << 10

// maxProblemPatchBody caps a status change: a note of 1,000 characters and an issue address.
const maxProblemPatchBody = 16 << 10

func (s *server) problemReportStore() *problemreports.Store {
	return &problemreports.Store{DB: s.db, Now: s.test.clock}
}

// problemReportFail maps the store's errors to responses; any other error is 500 internal.
func problemReportFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, problemreports.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such problem report.")
	case errors.Is(err, problemreports.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	case errors.Is(err, problemreports.ErrLimit):
		writeError(w, http.StatusConflict, "problem_report_limit", "There are as many problem reports or reader keys as can be kept.")
	default:
		writeInternal(w, r, err)
	}
}

// handleSubmitProblemReport serves POST /api/problem-reports: 201 {report} (the author's view). At most
// problemreports.PerHour an account and hour (429 rate_limited); a refused body (400, 413, 422) does not count.
func (s *server) handleSubmitProblemReport(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in problemreports.Input
	if !decodeBody(w, r, &in, maxProblemReportBody, true) {
		return
	}
	if err := in.Clean(); err != nil {
		problemReportFail(w, r, err)
		return
	}
	if ok, wait := s.problemReports.take(u.ID, s.now(), problemreports.PerHour); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(secondsCeil(wait)))
		writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many problem reports this hour. Try again later.")
		return
	}
	own, err := s.problemReportStore().Submit(r.Context(), u.ID, in)
	if err != nil {
		problemReportFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"report": own})
}

// handleOwnProblemReports serves GET /api/problem-reports: the caller's own reports, newest first.
func (s *server) handleOwnProblemReports(w http.ResponseWriter, r *http.Request) {
	list, err := s.problemReportStore().Mine(r.Context(), userOf(r).ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reports": list})
}

// problemReportQuery reads ?status= (open, done, all or one status; default open), ?before= and ?limit=; false: a
// 400 was written.
func problemReportQuery(w http.ResponseWriter, r *http.Request) (problemreports.Query, bool) {
	q := problemreports.Query{Filter: r.URL.Query().Get("status")}
	if !problemreports.ValidFilter(q.Filter) {
		writeError(w, http.StatusBadRequest, "bad_request", "Unknown status filter.")
		return q, false
	}
	if v := r.URL.Query().Get("before"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n <= 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "before must be a positive id.")
			return q, false
		}
		q.Before = n
	}
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 || n > problemreports.MaxPage {
			writeError(w, http.StatusBadRequest, "bad_request", "limit must be 1 to 500.")
			return q, false
		}
		q.Limit = n
	}
	return q, true
}

// ---- the administrators' inbox ----

// handleAdminProblemReports serves GET /api/admin/problem-reports: a page of the inbox, newest first, with reporters.
func (s *adminAPI) handleAdminProblemReports(w http.ResponseWriter, r *http.Request) {
	q, ok := problemReportQuery(w, r)
	if !ok {
		return
	}
	list, err := s.problemReportStore().Inbox(r.Context(), q)
	if err != nil {
		problemReportFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reports": list})
}

// handleAdminPatchProblemReport serves PATCH /api/admin/problem-reports/{id}: sets a problem report's
// status, issue address or note and answers 200 {report}.
func (s *adminAPI) handleAdminPatchProblemReport(w http.ResponseWriter, r *http.Request) {
	id, ok := groupPathID(w, r, "id", "problem report")
	if !ok {
		return
	}
	var p problemreports.Patch
	if !decodeBody(w, r, &p, maxProblemPatchBody, true) {
		return
	}
	ir, err := s.problemReportStore().Update(r.Context(), problemreports.Actor{UserID: userOf(r).ID}, id, p)
	if err != nil {
		problemReportFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"report": ir})
}

// handleAdminDeleteProblemReport serves DELETE /api/admin/problem-reports/{id}: deletes a problem report for
// good (204).
func (s *adminAPI) handleAdminDeleteProblemReport(w http.ResponseWriter, r *http.Request) {
	id, ok := groupPathID(w, r, "id", "problem report")
	if !ok {
		return
	}
	if err := s.problemReportStore().Delete(r.Context(), problemreports.Actor{UserID: userOf(r).ID}, id); err != nil {
		problemReportFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleAdminExportProblemReports serves GET /api/admin/problem-reports/export: the page as one Markdown document
// (problemreports.Markdown: no reporter, email addresses replaced), as a download.
func (s *adminAPI) handleAdminExportProblemReports(w http.ResponseWriter, r *http.Request) {
	q, ok := problemReportQuery(w, r)
	if !ok {
		return
	}
	if q.Limit == 0 {
		q.Limit = problemreports.MaxPage
	}
	list, err := s.problemReportStore().List(r.Context(), q)
	if err != nil {
		problemReportFail(w, r, err)
		return
	}
	now := s.now()
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+downloadName("qinqin-problem-reports", "", now, "md")+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write([]byte(problemreports.Markdown(list, now.UTC().Format("2006-01-02T15:04:05Z"))))
}

// handleAdminProblemReportKeys serves GET /api/admin/problem-reports/keys: the reader keys, never a key itself.
func (s *adminAPI) handleAdminProblemReportKeys(w http.ResponseWriter, r *http.Request) {
	list, err := s.problemReportStore().Keys(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"keys": list})
}

// handleAdminCreateProblemReportKey serves POST /api/admin/problem-reports/keys {name, ...proof}: 201 {key, info};
// the key is in this answer only. A key outlives sessions, so the acting administrator re-authenticates
// (admin-reauth.json).
func (s *adminAPI) handleAdminCreateProblemReportKey(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
		adminProof
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	u := userOf(r)
	if !s.requireAdminReauth(w, r, u.ID, in.adminProof) {
		return
	}
	key, info, err := s.problemReportStore().CreateKey(r.Context(), u.ID, in.Name)
	if err != nil {
		problemReportFail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, map[string]any{"key": key, "info": info})
}

// handleAdminRevokeProblemReportKey serves DELETE /api/admin/problem-reports/keys/{id}: revokes a reader key
// at once, so a program holding it can no longer read the reports (204).
func (s *adminAPI) handleAdminRevokeProblemReportKey(w http.ResponseWriter, r *http.Request) {
	id, ok := groupPathID(w, r, "id", "reader key")
	if !ok {
		return
	}
	if err := s.problemReportStore().RevokeKey(r.Context(), userOf(r).ID, id); err != nil {
		problemReportFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- reader keys ----

// readerKey checks "Authorization: Bearer <reader key>": the key's id, or false when a 401 (or 429) was written.
// Wrong keys are throttled per client address with the sign-in budget; a good key gives its token back.
func (s *server) readerKey(w http.ResponseWriter, r *http.Request) (int64, bool) {
	l := s.authLimiter("problem-reader")
	ip := clientKeyString(s.clientIP(r))
	if allowed, retry := l.Allow(ip); !allowed {
		writeRateLimitedAs(w, retry, "reader key attempts")
		return 0, false
	}
	raw := ""
	if scheme, rest, ok := strings.Cut(r.Header.Get("Authorization"), " "); ok && strings.EqualFold(scheme, "Bearer") {
		raw = strings.TrimSpace(rest)
	}
	id, err := s.problemReportStore().Authenticate(r.Context(), raw)
	if errors.Is(err, problemreports.ErrNotFound) {
		w.Header().Set("WWW-Authenticate", `Bearer realm="problem-reports"`)
		writeError(w, http.StatusUnauthorized, "reader_key_invalid", "A reader key is needed: Authorization: Bearer qq_prk_….")
		return 0, false
	}
	if err != nil {
		writeInternal(w, r, err)
		return 0, false
	}
	// Only a wrong key spends the budget.
	if rf, ok := l.(refunder); ok {
		rf.Refund(ip)
	}
	return id, true
}

// handleReaderProblemReports serves GET /api/problem-reports/reader: a page of the reports for a reader key, newest
// first, without reporters and with email addresses replaced.
func (s *server) handleReaderProblemReports(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.readerKey(w, r); !ok {
		return
	}
	q, ok := problemReportQuery(w, r)
	if !ok {
		return
	}
	list, err := s.problemReportStore().List(r.Context(), q)
	if err != nil {
		problemReportFail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"reports": list})
}

// handleReaderPatchProblemReport serves PATCH /api/problem-reports/reader/{id}: a reader key sets the status, the
// issue address or the note; 200 {report} as the key sees it.
func (s *server) handleReaderPatchProblemReport(w http.ResponseWriter, r *http.Request) {
	keyID, ok := s.readerKey(w, r)
	if !ok {
		return
	}
	id, ok := groupPathID(w, r, "id", "problem report")
	if !ok {
		return
	}
	var p problemreports.Patch
	if !decodeBody(w, r, &p, maxProblemPatchBody, true) {
		return
	}
	ir, err := s.problemReportStore().Update(r.Context(), problemreports.Actor{KeyID: keyID}, id, p)
	if err != nil {
		problemReportFail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"report": problemreports.Redact(ir.Report)})
}
