package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"qinqin/internal/groups"
	"qinqin/internal/i18n"
	"qinqin/internal/keyed"
	"qinqin/internal/model"
	"qinqin/internal/permissions"
	chinsync "qinqin/internal/sync"
	"qinqin/internal/themes"
	"qinqin/internal/workspaces"
)

// Permissions per group (#319, docs/contracts/group-permissions/). The
// server enforces every key; the web only hides what is not granted.
//
//   - gatedRoutes: routes a key gates as a whole. handler() wraps each with
//     gatePermission, which answers 403 permission_denied before the
//     handler reads the body. keys.json lists the same routes (tested).
//   - Parts of routes call requirePermission (or permitted) themselves: a
//     workspace's interfaceLanguage, the appearance row, and every AI call
//     (runAI, SpeakerFor), so an AI route missing from the table still
//     cannot reach the provider.

// gatedRoutes maps each wholly gated route pattern to its key.
var gatedRoutes = map[string]permissions.Key{
	"POST /api/library/upload": permissions.UploadTexts,
	"POST /api/library/import": permissions.UploadTexts,

	"POST /api/account/dictionaries":       permissions.ImportDictionaries,
	"POST /api/account/dictionaries/check": permissions.ImportDictionaries,

	"POST /api/shared-decks": permissions.PublishDecks,

	"PUT /api/ai/keys/{provider}":                                  permissions.AIOwnKey,
	"POST /api/ai/keys/{provider}/test":                            permissions.AIOwnKey,
	"PUT /api/ai/active":                                           permissions.AIOwnKey,
	"POST /api/ai/speech":                                          permissions.AIOwnKey,
	"POST /api/entries/{id}/examples":                              permissions.AIOwnKey,
	"POST /api/entries/{id}/sentences/{sentenceId}/translation/ai": permissions.AIOwnKey,
	"POST /api/journal/review":                                     permissions.AIOwnKey,
	"POST /api/journal/suggestions":                                permissions.AIOwnKey,
	"POST /api/journal/conversations/{id}/turn":                    permissions.AIOwnKey,
	"POST /api/journal/entries/{id}/followups/ask":                 permissions.AIOwnKey,
	"POST /api/journal/conversations/{id}/followups/ask":           permissions.AIOwnKey,
	"POST /api/translation/prompts/ai":                             permissions.AIOwnKey,
	"POST /api/translation/exercises":                              permissions.AIOwnKey,
	"POST /api/translation/exercises/{id}/followups/ask":           permissions.AIOwnKey,

	// Group challenges (#334): every route but the group admins' switch.
	"GET /api/challenges":              permissions.Social,
	"POST /api/groups/{id}/challenges": permissions.Social,
	"GET /api/challenges/{id}":         permissions.Social,
	"DELETE /api/challenges/{id}":      permissions.Social,
	"PUT /api/challenges/{id}/me":      permissions.Social,
	"DELETE /api/challenges/{id}/me":   permissions.Social,
	"POST /api/challenges/{id}/seen":   permissions.Social,

	// Friends (#236): every route; the server default is the administrator's switch.
	"GET /api/friends":                      permissions.Social,
	"GET /api/people/{id}":                  permissions.Social,
	"PUT /api/friends/sharing":              permissions.Social,
	"GET /api/friends/candidates":           permissions.Social,
	"POST /api/friend-requests":             permissions.Social,
	"POST /api/friend-requests/{id}/accept": permissions.Social,
	"DELETE /api/friend-requests/{id}":      permissions.Social,
	"DELETE /api/friends/{userId}":          permissions.Social,
	"PUT /api/friends/{userId}/mute":        permissions.Social,
	"POST /api/friends/{userId}/nudges":     permissions.Social,
	"GET /api/friends/nudges":               permissions.Social,
	"POST /api/friends/nudges/{id}/seen":    permissions.Social,
	"PUT /api/friends/{userId}/goal":        permissions.Social,
	"DELETE /api/friends/{userId}/goal":     permissions.Social,

	// Journal sharing (#59): every route.
	"GET /api/journal/entries/{id}/share":                  permissions.ShareJournal,
	"PUT /api/journal/entries/{id}/share":                  permissions.ShareJournal,
	"DELETE /api/journal/entries/{id}/share":               permissions.ShareJournal,
	"GET /api/journal/shared":                              permissions.ShareJournal,
	"GET /api/journal/shared/{id}":                         permissions.ShareJournal,
	"POST /api/journal/shared/{id}/comments":               permissions.ShareJournal,
	"POST /api/journal/shared/{id}/corrections":            permissions.ShareJournal,
	"PUT /api/journal/shared/{id}/corrections/{commentId}": permissions.ShareJournal,
	"DELETE /api/journal/shared/{id}/comments/{commentId}": permissions.ShareJournal,
	"GET /api/journal/shared/notices":                      permissions.ShareJournal,
	"POST /api/journal/shared/notices/seen":                permissions.ShareJournal,

	// The shared reading library (#322): every route but the group admin's removal.
	"GET /api/library/books/{id}/share":             permissions.ShareTexts,
	"PUT /api/library/books/{id}/share":             permissions.ShareTexts,
	"DELETE /api/library/books/{id}/share":          permissions.ShareTexts,
	"GET /api/library/shared":                       permissions.ShareTexts,
	"POST /api/library/shared/{id}/open":            permissions.ShareTexts,
	"GET /api/library/books/{id}/shared-highlights": permissions.ShareTexts,
	"PUT /api/library/books/{id}/shared-highlights": permissions.ShareTexts,

	// Shared mnemonics and notes (#332): every route.
	"GET /api/entries/{id}/shared-notes":  permissions.ShareNotes,
	"GET /api/shared-notes":               permissions.ShareNotes,
	"POST /api/entries/{id}/shared-notes": permissions.ShareNotes,
	"PUT /api/shared-notes/{id}":          permissions.ShareNotes,
	"DELETE /api/shared-notes/{id}":       permissions.ShareNotes,
	"PUT /api/shared-notes/{id}/vote":     permissions.ShareNotes,

	// The group activity feed (#335): every route.
	"GET /api/activity/sharing":              permissions.ShareActivity,
	"PUT /api/activity/sharing":              permissions.ShareActivity,
	"GET /api/groups/{id}/activity":          permissions.ShareActivity,
	"GET /api/groups/{id}/activity/preview":  permissions.ShareActivity,
	"PUT /api/groups/{id}/activity/reaction": permissions.ShareActivity,

	"PUT /api/me/interface-language": permissions.ChangeLanguage,

	// Your themes (#311): making or importing one; listing, exporting and deleting stay free.
	"PUT /api/themes/own/{id}":    permissions.ChangeTheme,
	"POST /api/themes/own/import": permissions.ChangeTheme,
}

// appearanceKey is the keyed row of the theme (themes/README.md): its theme
// choice is gated by changeTheme.
const appearanceKey = "appearance"

// errPermissionDenied is a permission check that failed inside a call
// chain (runAI); writeAIError answers it like requirePermission.
type errPermissionDenied struct{ key permissions.Key }

func (e *errPermissionDenied) Error() string { return "permission denied: " + string(e.key) }

func writePermissionDenied(w http.ResponseWriter, k permissions.Key) {
	writeError(w, http.StatusForbidden, "permission_denied", "Your group's settings do not allow this.",
		map[string]any{"permission": string(k)})
}

// permitted reports whether u may use k: the one decision every gate
// makes (server admins are always granted).
func (s *server) permitted(ctx context.Context, u *model.User, k permissions.Key) (bool, error) {
	d, err := permissions.Allowed(ctx, s.db, u.ID, u.Admin, k)
	if err != nil {
		return false, err
	}
	return d.Allowed, nil
}

// requirePermission is the enforcement helper: false means a response was
// written (403 permission_denied, or 500).
func (s *server) requirePermission(w http.ResponseWriter, r *http.Request, u *model.User, k permissions.Key) bool {
	ok, err := s.permitted(r.Context(), u, k)
	if err != nil {
		writeInternal(w, r)
		return false
	}
	if !ok {
		writePermissionDenied(w, k)
		return false
	}
	return true
}

// permissionError is permitted for a call chain: an *errPermissionDenied
// when u may not use k.
func (s *server) permissionError(ctx context.Context, userID int64, k permissions.Key) error {
	d, err := permissions.AllowedUser(ctx, s.db, userID, k)
	if err != nil {
		return err
	}
	if !d.Allowed {
		return &errPermissionDenied{key: k}
	}
	return nil
}

// gatePermission wraps a wholly gated route: a caller with a full session
// (or an access token) who may not use k gets 403 permission_denied before
// the handler runs. Anonymous and restricted callers go on to the
// handler, which answers 401 or the restriction's 403.
func (s *server) gatePermission(k permissions.Key, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := s.optionalUser(r) // nil: anonymous or restricted
		if u == nil {
			next(w, r)
			return
		}
		if !s.requirePermission(w, r, u, k) {
			return
		}
		next(w, r)
	}
}

// handleMyPermissions serves GET /api/account/permissions: the caller's
// decision for every key, for the web to hide what is not granted.
func (s *server) handleMyPermissions(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	all, err := permissions.For(r.Context(), s.db, u.ID, u.Admin)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"permissions": all})
}

// keyList is the shipped keys in display order (the answers carry it so a
// client shows them in order).
func keyList() []string {
	out := []string{}
	for _, k := range permissions.Keys() {
		out = append(out, string(k))
	}
	return out
}

func (s *server) permissionStore() *permissions.Store {
	return &permissions.Store{DB: s.db, Now: s.clock}
}

// writePermissionError maps the permissions errors; false when err is
// none of them.
func writePermissionError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, permissions.ErrUnknownKey):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "Unknown permission key.")
	case errors.Is(err, permissions.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "A permission value must be inherit, allow or deny.")
	case errors.Is(err, groups.ErrNotFound):
		writeNoGroup(w)
	default:
		return false
	}
	return true
}

const maxPermissionsBody = 8 << 10

// decodeStrict reads a small JSON body that names only known members.
func decodeStrict(w http.ResponseWriter, r *http.Request, v any) bool {
	body, ok := readBody(w, r, maxPermissionsBody)
	if !ok {
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
		return false
	}
	return true
}

func toKeys[V any](in map[string]V) map[permissions.Key]V {
	out := make(map[permissions.Key]V, len(in))
	for k, v := range in {
		out[permissions.Key(k)] = v
	}
	return out
}

// adminPermissionsOut is GET|PUT /api/admin/permissions.
type adminPermissionsOut struct {
	Keys     []string                 `json:"keys"`
	Defaults map[permissions.Key]bool `json:"defaults"`
}

func (s *server) writeAdminPermissions(w http.ResponseWriter, r *http.Request) {
	defs, err := permissions.Defaults(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, adminPermissionsOut{Keys: keyList(), Defaults: defs})
}

// handleAdminGetPermissions serves GET /api/admin/permissions: the keys
// and the server defaults.
func (s *server) handleAdminGetPermissions(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	s.writeAdminPermissions(w, r)
}

// handleAdminPutPermissions serves PUT /api/admin/permissions
// {defaults: {key: bool}}: the listed defaults change, the rest stay.
func (s *server) handleAdminPutPermissions(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	var in struct {
		Defaults map[string]bool `json:"defaults"`
	}
	if !decodeStrict(w, r, &in) {
		return
	}
	if err := s.permissionStore().SetDefaults(r.Context(), u.ID, toKeys(in.Defaults)); err != nil {
		if !writePermissionError(w, err) {
			writeInternal(w, r)
		}
		return
	}
	s.writeAdminPermissions(w, r)
}

// groupPermissionOut is one key of a group as the server admin and the
// group admin see it.
type groupPermissionOut struct {
	Value     string `json:"value"`     // the server admin's: inherit, allow or deny
	Narrowed  bool   `json:"narrowed"`  // a group admin's narrowing
	Default   bool   `json:"default"`   // the server default
	Given     bool   `json:"given"`     // what the server admin gives the group (inherit: the default)
	Effective bool   `json:"effective"` // what the group gives its members, after the narrowing
}

type groupPermissionsOut struct {
	Keys        []string                               `json:"keys"`
	Permissions map[permissions.Key]groupPermissionOut `json:"permissions"`
}

func (s *server) writeGroupPermissions(w http.ResponseWriter, r *http.Request, groupID int64) {
	defs, err := permissions.Defaults(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	gs, err := permissions.GroupSettings(r.Context(), s.db, groupID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	out := groupPermissionsOut{Keys: keyList(), Permissions: map[permissions.Key]groupPermissionOut{}}
	for k, gv := range gs {
		out.Permissions[k] = groupPermissionOut{Value: gv.Value, Narrowed: gv.Narrowed, Default: defs[k],
			Given: permissions.Given(gv.Value, defs[k]), Effective: gv.Grants(defs[k])}
	}
	writeJSON(w, http.StatusOK, out)
}

// adminGroupID parses {id} and checks the group exists (404 otherwise).
func (s *server) adminGroupID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, ok := groupPathID(w, r, "id", "group")
	if !ok {
		return 0, false
	}
	if _, err := s.groupStore().Get(r.Context(), id); err != nil {
		if !writeGroupError(w, err) {
			writeInternal(w, r)
		}
		return 0, false
	}
	return id, true
}

// handleAdminGetGroupPermissions serves GET /api/admin/groups/{id}/permissions.
func (s *server) handleAdminGetGroupPermissions(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	id, ok := s.adminGroupID(w, r)
	if !ok {
		return
	}
	s.writeGroupPermissions(w, r, id)
}

// handleAdminPutGroupPermissions serves PUT /api/admin/groups/{id}/permissions
// {values: {key: inherit|allow|deny}, narrowed: {key: false}}: the server
// admin sets the group's values and may lift a group admin's narrowing
// (never set one: deny does that).
func (s *server) handleAdminPutGroupPermissions(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	id, ok := s.adminGroupID(w, r)
	if !ok {
		return
	}
	var in struct {
		Values   map[string]string `json:"values"`
		Narrowed map[string]bool   `json:"narrowed"`
	}
	if !decodeStrict(w, r, &in) {
		return
	}
	for _, n := range in.Narrowed {
		if n {
			writeError(w, http.StatusUnprocessableEntity, "invalid_request", "A server admin lifts a narrowing (false); deny restricts the group.")
			return
		}
	}
	if err := s.permissionStore().SetGroup(r.Context(), u.ID, id, toKeys(in.Values), toKeys(in.Narrowed)); err != nil {
		if !writePermissionError(w, err) {
			writeInternal(w, r)
		}
		return
	}
	s.writeGroupPermissions(w, r, id)
}

// handleGroupPermissions serves GET /api/groups/{id}/permissions (group
// admins): what the server admin gives the group and the narrowings.
func (s *server) handleGroupPermissions(w http.ResponseWriter, r *http.Request) {
	_, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	s.writeGroupPermissions(w, r, id)
}

// handlePutGroupPermissions serves PUT /api/groups/{id}/permissions
// {narrowed: {key: bool}}: a group admin narrows (or lifts their
// narrowing); they can never widen what the server admin gives.
func (s *server) handlePutGroupPermissions(w http.ResponseWriter, r *http.Request) {
	u, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	var in struct {
		Narrowed map[string]bool `json:"narrowed"`
	}
	if !decodeStrict(w, r, &in) {
		return
	}
	if err := s.permissionStore().SetNarrowed(r.Context(), u.ID, id, toKeys(in.Narrowed)); err != nil {
		if !writePermissionError(w, err) {
			writeInternal(w, r)
		}
		return
	}
	s.writeGroupPermissions(w, r, id)
}

// refuseUnpermittedRows takes the keyed rows the user may not write out of
// a sync push and returns how many it took: without changeTheme, an
// appearance row that changes the theme choice, or deletes the row.
func (s *server) refuseUnpermittedRows(ctx context.Context, u *model.User, body *chinsync.PushBody) (int, error) {
	if !slices.ContainsFunc(body.Rows, func(d model.KeyedRow) bool { return d.Key == appearanceKey }) {
		return 0, nil
	}
	ok, err := s.permitted(ctx, u, permissions.ChangeTheme)
	if err != nil || ok {
		return 0, err
	}
	kept := body.Rows[:0:0]
	for _, d := range body.Rows {
		if d.Key == appearanceKey && d.WorkspaceID == nil {
			if d.DeletedAt != nil {
				continue
			}
			changes, err := s.themeChoiceChanges(ctx, u.ID, d.Data)
			if err != nil {
				return 0, err
			}
			if changes {
				continue
			}
		}
		kept = append(kept, d)
	}
	refused := len(body.Rows) - len(kept)
	body.Rows = kept
	return refused, nil
}

// themeChoiceChanges reports whether writing data as the appearance row
// changes its theme choice (themes.ParseChoice: the mode and each slot's
// theme and accent). The reading and accessibility settings in the same row
// are not part of it, so they stay free without changeTheme.
func (s *server) themeChoiceChanges(ctx context.Context, userID int64, data json.RawMessage) (bool, error) {
	var stored json.RawMessage
	row, err := keyed.Get(ctx, s.db, userID, nil, appearanceKey)
	switch {
	case err == nil:
		stored = row.Data
	case !errors.Is(err, keyed.ErrNotFound):
		return false, err
	}
	return themes.ParseChoice(data) != themes.ParseChoice(stored), nil
}

// workspaceLanguageChanges reports whether a settings patch (merged with
// json_patch, so null removes) changes the workspace's own interface
// language. An unknown or foreign workspace reports false (the update
// answers 404).
func (s *server) workspaceLanguageChanges(ctx context.Context, userID, wsID int64, patch json.RawMessage) (bool, error) {
	var obj map[string]json.RawMessage
	if json.Unmarshal(patch, &obj) != nil {
		return false, nil
	}
	raw, ok := obj[i18n.WorkspaceLanguageKey]
	if !ok {
		return false, nil
	}
	list, err := workspaces.List(ctx, s.db, userID)
	if err != nil {
		return false, err
	}
	i := slices.IndexFunc(list, func(w workspaces.Workspace) bool { return w.ID == wsID })
	if i < 0 {
		return false, nil
	}
	stored := list[i].Settings
	next, _ := json.Marshal(map[string]json.RawMessage{i18n.WorkspaceLanguageKey: raw})
	return i18n.WorkspaceSetting(next) != i18n.WorkspaceSetting(stored), nil
}
