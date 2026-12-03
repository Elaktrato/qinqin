package pack

import (
	"context"
	"strconv"
	"strings"
	"sync"
)

// Local packs (docs/contracts/yomitan/README.md, "A local pack"): the
// server's own copy of a user's dictionary file. They are never in a data
// package, and a caller without a full session gets none of their data.
//
// Scopes (#318, "Scopes"): a dictionary (and the frequency pack its file
// makes) is installed for everyone (ScopeServer), for a group's members
// (ScopeGroup) or for one user (ScopePersonal). Group and personal packs are
// always local, and only their scope sees them.

type hideLocalKey struct{}

// HideLocal returns ctx marked for a caller who may not see local packs
// (an anonymous caller of a public route).
func HideLocal(ctx context.Context) context.Context {
	return context.WithValue(ctx, hideLocalKey{}, true)
}

// The scopes of a dictionary.
const (
	ScopeServer   = "server"
	ScopeGroup    = "group"
	ScopePersonal = "personal"
)

// Viewer is the signed-in caller a request reads dictionaries for: their
// id and the ids of their active groups.
type Viewer struct {
	UserID int64
	Groups []int64
}

type viewerKey struct{}

// WithViewer returns ctx carrying the request's viewer, resolved by find on
// first use only (nil: an anonymous caller, who sees no local pack).
func WithViewer(ctx context.Context, find func() *Viewer) context.Context {
	return context.WithValue(ctx, viewerKey{}, sync.OnceValue(find))
}

// ViewerOf returns ctx's viewer; known is false when ctx carries none (an
// import, a job), nil with known true for an anonymous caller.
func ViewerOf(ctx context.Context) (v *Viewer, known bool) {
	f, ok := ctx.Value(viewerKey{}).(func() *Viewer)
	if !ok {
		return nil, false
	}
	return f(), true
}

// LocalHidden reports whether ctx is marked by HideLocal or carries an
// anonymous viewer.
func LocalHidden(ctx context.Context) bool {
	if hidden, _ := ctx.Value(hideLocalKey{}).(bool); hidden {
		return true
	}
	v, known := ViewerOf(ctx)
	return known && v == nil
}

// VisibleCondition is the SQL condition, over the registry alias (a table
// with scope, owner_user_id and owner_group_id), that a pack is in the
// scope of ctx's viewer: server packs, the viewer's personal packs and
// their active groups' packs. Without a viewer only server packs. The ids
// are the server's own integers, never input; alias is a fixed identifier.
func VisibleCondition(ctx context.Context, alias string) string {
	v, _ := ViewerOf(ctx)
	if v == nil {
		return alias + ".scope = '" + ScopeServer + "'"
	}
	cond := "(" + alias + ".scope = '" + ScopeServer + "' OR (" + alias + ".scope = '" + ScopePersonal + "' AND " +
		alias + ".owner_user_id = " + strconv.FormatInt(v.UserID, 10) + ")"
	if len(v.Groups) > 0 {
		ids := make([]string, len(v.Groups))
		for i, g := range v.Groups {
			ids[i] = strconv.FormatInt(g, 10)
		}
		cond += " OR (" + alias + ".scope = '" + ScopeGroup + "' AND " + alias + ".owner_group_id IN (" + strings.Join(ids, ", ") + "))"
	}
	return cond + ")"
}

// LocalCondition is the SQL condition, over the registry alias, that
// leaves out the local packs ctx may not see: " AND <alias>.local = 0" for
// an anonymous caller, else the packs outside the viewer's scope
// (VisibleCondition). alias is a fixed identifier, never input.
func LocalCondition(ctx context.Context, alias string) string {
	if LocalHidden(ctx) {
		return " AND " + alias + ".local = 0"
	}
	return " AND " + VisibleCondition(ctx, alias)
}

// ScopedKeyPrefix starts the y: key of a headword a group or personal
// dictionary made: y:~<scope letter><id>.<pack id>:...
const ScopedKeyPrefix = "y:~"

// LocalEntryCondition is the SQL condition, over the entries alias, that
// leaves out the headwords (keys y:...) of the local dictionaries ctx may
// not see: every one for an anonymous caller, else those of a group or
// personal dictionary outside the viewer's scope.
func LocalEntryCondition(ctx context.Context, alias string) string {
	if LocalHidden(ctx) {
		return " AND " + alias + ".ext_key NOT LIKE 'y:%'"
	}
	return " AND (" + alias + ".ext_key NOT LIKE '" + ScopedKeyPrefix + "%' OR EXISTS (SELECT 1 FROM dictionaries dv" +
		" WHERE dv.deleted_at IS NULL AND substr(" + alias + ".ext_key, 3, length(dv.pack_id) + 1) = dv.pack_id || ':'" +
		" AND " + VisibleCondition(ctx, "dv") + "))"
}

// InstallScope is the scope an import installs a dictionary in. The zero
// value is the server scope.
type InstallScope struct {
	Scope       string // ScopeGroup or ScopePersonal
	UserID      int64  // ScopePersonal: the owner
	GroupID     int64  // ScopeGroup: the group
	InstalledBy int64
	Bytes       int64
}

type installScopeKey struct{}

// WithInstallScope returns ctx for an import into scope s.
func WithInstallScope(ctx context.Context, s InstallScope) context.Context {
	return context.WithValue(ctx, installScopeKey{}, s)
}

// InstallScopeOf returns ctx's install scope (ok false: the server scope).
func InstallScopeOf(ctx context.Context) (InstallScope, bool) {
	s, ok := ctx.Value(installScopeKey{}).(InstallScope)
	return s, ok && s.Scope != "" && s.Scope != ScopeServer
}

// ScopedID is the registry pack id of manifest id installed in s:
// ~u<user>.<id> or ~g<group>.<id>. A server pack id never starts with ~.
func ScopedID(s InstallScope, id string) string {
	if s.Scope == ScopeGroup {
		return "~g" + strconv.FormatInt(s.GroupID, 10) + "." + id
	}
	return "~u" + strconv.FormatInt(s.UserID, 10) + "." + id
}

// scopeColumns are the scope columns UpsertRegistry writes on a scoped
// registry (dictionaries, frequency_packs): the server scope unless ctx
// carries an install scope, and then the pack is local.
func scopeColumns(ctx context.Context, table string) []Column {
	if table != "dictionaries" && table != "frequency_packs" {
		return nil
	}
	s, scoped := InstallScopeOf(ctx)
	if !scoped {
		cols := []Column{{Name: "scope", Value: ScopeServer}, {Name: "owner_user_id", Value: nil}, {Name: "owner_group_id", Value: nil}}
		return cols
	}
	var user, group any
	if s.Scope == ScopePersonal {
		user = s.UserID
	} else {
		group = s.GroupID
	}
	cols := []Column{{Name: "scope", Value: s.Scope}, {Name: "owner_user_id", Value: user}, {Name: "owner_group_id", Value: group},
		{Name: "local", Value: 1}}
	if table == "dictionaries" {
		cols = append(cols, Column{Name: "installed_by", Value: s.InstalledBy}, Column{Name: "bytes", Value: s.Bytes})
	}
	return cols
}
