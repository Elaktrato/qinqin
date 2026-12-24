package api

import (
	"net/http"

	"qinqin/internal/dashboard"
	"qinqin/internal/doctor"
	"qinqin/internal/inactivity"
	"qinqin/internal/metrics"
)

// dashboardStorage is the storage part of the dashboard: totals of #310's
// last report.
type dashboardStorage struct {
	ComputedAt    string              `json:"computedAt"`
	TotalBytes    int64               `json:"totalBytes"`
	DatabaseBytes int64               `json:"databaseBytes"`
	WALBytes      int64               `json:"walBytes"`
	Categories    []dashboardCategory `json:"categories"`
}

type dashboardCategory struct {
	ID    string `json:"id"`
	Bytes int64  `json:"bytes"`
}

// dashboardJobs is the state of the background work.
type dashboardJobs struct {
	Maintenance      bool                     `json:"maintenance"`
	InactivityPolicy bool                     `json:"inactivityPolicy"`
	MailQueue        *int                     `json:"mailQueue"` // nil: mail is not set up
	Offsite          *dashboard.OffsiteRun    `json:"offsite"`
	Update           *dashboard.UpdateAttempt `json:"update"`
}

// dashboardSinceStart are #158's domain counters since the process started.
type dashboardSinceStart struct {
	StartedAt         string `json:"startedAt"`
	MailSent          int64  `json:"mailSent"`
	MailFailed        int64  `json:"mailFailed"`
	MailDropped       int64  `json:"mailDropped"`
	BackupsOK         int64  `json:"backupsOk"`
	BackupsFailed     int64  `json:"backupsFailed"`
	SyncErrors        int64  `json:"syncErrors"`
	AIErrors          int64  `json:"aiErrors"`
	UpdateCheckErrors int64  `json:"updateCheckErrors"`
	LoginFailures     int64  `json:"loginFailures"`
}

// dashboardAnswer is GET /api/admin/dashboard (docs/contracts/dashboard/).
type dashboardAnswer struct {
	ComputedAt string            `json:"computedAt"`
	Days       int               `json:"days"`
	Users      dashboard.Users   `json:"users"`
	Usage      []dashboard.Day   `json:"usage"`
	Storage    *dashboardStorage `json:"storage"`
	Health     doctor.Summary    `json:"health"`
	// HealthRecent: Health holds the counts of a recent run; false: zeros, and
	// the page asks the Health route (an older app shows the zeros).
	HealthRecent bool                    `json:"healthRecent"`
	Jobs         dashboardJobs           `json:"jobs"`
	SinceStart   dashboardSinceStart     `json:"sinceStart"`
	Queues       dashboard.Queues        `json:"queues"`
	AdminActions []dashboard.ActionCount `json:"adminActions"`
}

func counter(name string, labels map[string]string) int64 { return int64(metrics.Sum(name, labels)) }

// handleAdminDashboard serves GET /api/admin/dashboard?days=30|90 (#338):
// server-wide totals only, never a per-user value or a name.
// Administrators only (anonymous 401, others 403), no tokens, no-store.
func (s *adminAPI) handleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	days, ok := dashboard.ParseDays(r.URL.Query().Get("days"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "days must be 30 or 90.")
		return
	}
	ctx := r.Context()
	now := s.now()
	d, err := dashboard.Compute(ctx, s.db, now, days)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	acts, _, err := s.activities(r)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	for _, a := range acts {
		if a.DaysSinceActive != nil && *a.DaysSinceActive < 7 {
			d.Users.Active7++
		}
		if a.DaysSinceActive != nil && *a.DaysSinceActive < 30 {
			d.Users.Active30++
		}
	}
	policy, err := inactivity.Load(ctx, s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := dashboardAnswer{ComputedAt: overviewStamp(now), Days: days, Users: d.Users, Usage: d.Days, Queues: d.Queues,
		AdminActions: d.AdminActions}
	out.Jobs = dashboardJobs{Maintenance: s.maint.sw.Active(ctx), InactivityPolicy: policy.Enabled, Offsite: d.Offsite, Update: d.Update}
	if s.mail != nil {
		n := s.mail.Pending()
		out.Jobs.MailQueue = &n
	}

	st := &s.storage
	st.mu.Lock()
	s.startStorageScan(false)
	rep := st.report
	st.mu.Unlock()
	if rep != nil {
		ds := &dashboardStorage{ComputedAt: rep.ComputedAt, TotalBytes: rep.TotalBytes, DatabaseBytes: rep.Database.FileBytes,
			WALBytes: rep.Database.WALBytes, Categories: []dashboardCategory{}}
		for _, c := range rep.Categories {
			ds.Categories = append(ds.Categories, dashboardCategory{ID: c.ID, Bytes: c.Bytes})
		}
		out.Storage = ds
	}

	// The Health section's quick checks: their counts only, those of a run of
	// the last few minutes when there is one (dashboardHealthFresh); else
	// zeros with healthRecent false, and the page asks the Health route itself
	// (a run takes seconds on a large server, so the dashboard does not wait).
	if sum, ok := s.recentCounts(*s.requestView(r), s.now()); ok {
		out.Health, out.HealthRecent = sum, true
	}

	out.SinceStart = dashboardSinceStart{
		StartedAt:         overviewStamp(metrics.StartedAt()),
		MailSent:          counter("qinqin_mail_deliveries_total", map[string]string{"result": "sent"}),
		MailFailed:        counter("qinqin_mail_deliveries_total", map[string]string{"result": "failed"}),
		MailDropped:       counter("qinqin_mail_deliveries_total", map[string]string{"result": "dropped"}),
		BackupsOK:         counter("qinqin_backup_runs_total", map[string]string{"result": "ok"}),
		BackupsFailed:     counter("qinqin_backup_runs_total", map[string]string{"result": "error"}),
		SyncErrors:        counter("qinqin_sync_rounds_total", map[string]string{"result": "error"}),
		AIErrors:          counter("qinqin_ai_calls_total", map[string]string{"result": "error"}),
		UpdateCheckErrors: counter("qinqin_update_checks_total", nil) - counter("qinqin_update_checks_total", map[string]string{"result": "ok"}),
		LoginFailures:     counter("qinqin_auth_login_failures_total", nil),
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}
