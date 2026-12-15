package api

import (
	"net/http"

	"qinqin/internal/dashboard"
	"qinqin/internal/model"
	"qinqin/internal/safety"
)

// groupDashboardAnswer is GET /api/groups/{id}/dashboard (#382,
// docs/contracts/dashboard/README.md "A group's dashboard"): totals over
// the group's active members, never a member's own number or name.
type groupDashboardAnswer struct {
	ComputedAt      string                 `json:"computedAt"`
	Days            int                    `json:"days"`
	Members         dashboard.GroupMembers `json:"members"`
	Usage           []dashboard.GroupDay   `json:"usage"`
	Queues          dashboard.GroupQueues  `json:"queues"`
	DictionaryBytes int64                  `json:"dictionaryBytes"`
}

// handleGroupDashboard serves GET /api/groups/{id}/dashboard?days=30|90 for
// the group's admins (anonymous 401, a plain member 403, anyone else 404,
// as the activity board), no tokens, no-store.
func (s *adminAPI) handleGroupDashboard(w http.ResponseWriter, r *http.Request) {
	days, ok := dashboard.ParseDays(r.URL.Query().Get("days"))
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "days must be 30 or 90.")
		return
	}
	now := s.now()
	u, group := userOf(r), groupOf(r)
	d, err := dashboard.ComputeGroup(r.Context(), s.db, group, now, days, !s.maint.sw.Active(r.Context()))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	queues, err := s.groupQueues(r, u, group)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	acts, _, err := s.activities(r)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	for _, id := range d.MemberIDs {
		a := acts[id]
		if a.DaysSinceActive != nil && *a.DaysSinceActive < 7 {
			d.Members.Active7++
		}
		if a.DaysSinceActive != nil && *a.DaysSinceActive < 30 {
			d.Members.Active30++
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, groupDashboardAnswer{ComputedAt: overviewStamp(now), Days: days, Members: d.Members, Usage: d.Days,
		Queues: queues, DictionaryBytes: d.DictionaryBytes})
}

// groupQueues counts what waits for the viewing group admin as their own
// queues list it: reports never about themselves (safety), suggestions
// never from someone they blocked or who blocked them (corrections).
func (s *server) groupQueues(r *http.Request, me *model.User, group int64) (dashboard.GroupQueues, error) {
	var q dashboard.GroupQueues
	open, err := s.safetyStore().CountOpen(r.Context(), safety.GroupScope(group, me.ID))
	if err != nil {
		return q, err
	}
	blocked, err := s.blockedPeers(r, me)
	if err != nil {
		return q, err
	}
	pending, err := s.correctionsStore().Queue(r.Context(), &group, "pending", func(author int64) bool { return !blocked[author] })
	if err != nil {
		return q, err
	}
	q.OpenReports, q.PendingCorrections = open, int64(len(pending))
	return q, nil
}
