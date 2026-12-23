package api

import (
	"net/http"
	"time"

	"qinqin/internal/update"
)

type bridgeView struct {
	Level    int      `json:"level"`
	Features []string `json:"features"`
}

// handleVersion serves GET /api/version: public, minimal. Only a valid full
// session gets the release version, the commit and the build date, so a
// signed-out visitor cannot tell which release (and its known bugs) runs here;
// the contract and the bridge stay public for the Android shell's checks.
func (s *server) handleVersion(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{
		"app":      "qinqin",
		"contract": ContractVersion,
		"bridge":   bridgeView{BridgeLevel, bridgeFeatures},
	}
	if s.optionalUser(r) != nil {
		out["version"] = s.buildVersion()
		out["commit"] = s.build.Commit
		out["buildDate"] = s.build.BuildDate
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

func (s *server) buildVersion() string {
	if s.build.Version == "" {
		return "dev"
	}
	return s.build.Version
}

type installedView struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"buildDate"`
}

type updateSettingsView struct {
	Enabled     bool `json:"enabled"`
	Prereleases bool `json:"prereleases"`
}

type updateCheckView struct {
	State     string          `json:"state"`
	Error     string          `json:"error,omitempty"`
	Stale     bool            `json:"stale"`
	Latest    *update.Release `json:"latest"`
	Update    string          `json:"update"`
	CheckedAt *string         `json:"checkedAt"`
}

type updateView struct {
	Installed installedView      `json:"installed"`
	Settings  updateSettingsView `json:"settings"`
	Check     updateCheckView    `json:"check"`
}

// updateAnswer builds the admin view; ask lets it contact GitHub (force: check
// now). A disabled check never does.
func (s *server) updateAnswer(r *http.Request, ask, force bool) (updateView, error) {
	set, err := update.LoadSettings(r.Context(), s.db)
	if err != nil {
		return updateView{}, err
	}
	v := updateView{
		Installed: installedView{s.buildVersion(), s.build.Commit, s.build.BuildDate},
		Settings:  updateSettingsView{set.Enabled, set.Prereleases},
		Check:     updateCheckView{State: update.StateDisabled, Update: update.RelUnknown},
	}
	if !set.Enabled || s.updates == nil {
		if set.Enabled {
			v.Check.State = update.StateUnchecked
		}
		return v, nil
	}
	var res update.Result
	if ask {
		res = s.updates.Check(r.Context(), set.Prereleases, force)
	} else {
		res = s.updates.Last(set.Prereleases)
	}
	v.Check.State, v.Check.Error, v.Check.Stale, v.Check.Latest = res.State, res.Error, res.Stale, res.Latest
	if !res.CheckedAt.IsZero() {
		t := res.CheckedAt.UTC().Format(time.RFC3339)
		v.Check.CheckedAt = &t
	}
	if res.Latest != nil {
		v.Check.Update = update.Relation(v.Installed.Version, res.Latest.Version)
	}
	return v, nil
}

// handleGetUpdate serves GET /api/admin/update: asks GitHub only when the
// cache is stale (lazy; never in the background).
func (s *adminAPI) handleGetUpdate(w http.ResponseWriter, r *http.Request) {
	v, err := s.updateAnswer(r, true, false)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}

// handlePatchUpdateSettings serves PATCH /api/admin/update/settings {enabled?, prereleases?}: an
// administrator turns the update check on or off and chooses whether prereleases count.
func (s *adminAPI) handlePatchUpdateSettings(w http.ResponseWriter, r *http.Request) {
	ap := principalOf(r)
	var req struct {
		Enabled     *bool `json:"enabled"`
		Prereleases *bool `json:"prereleases"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if _, err := update.SaveSettings(r.Context(), s.db, ap.User.ID, update.SettingsPatch{Enabled: req.Enabled, Prereleases: req.Prereleases}); err != nil {
		writeInternal(w, r, err)
		return
	}
	v, err := s.updateAnswer(r, req.Enabled != nil || req.Prereleases != nil, false)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}

// handleCheckUpdate serves POST /api/admin/update/check: the administrator's "check now": asks
// GitHub's releases for a newer version (at most once per 30 s; never while the check is off) and
// answers the update state as GET /api/admin/update does.
func (s *adminAPI) handleCheckUpdate(w http.ResponseWriter, r *http.Request) {
	v, err := s.updateAnswer(r, true, true)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}
