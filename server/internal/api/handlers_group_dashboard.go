package api

import (
	"net/http"

	"qinqin/internal/dashboard"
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
	d, err := dashboard.ComputeGroup(r.Context(), s.db, groupOf(r), now, days)
	if err != nil {
		writeInternal(w, r)
		return
	}
	acts, _, err := s.activities(r)
	if err != nil {
		writeInternal(w, r)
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
		Queues: d.Queues, DictionaryBytes: d.DictionaryBytes})
}
