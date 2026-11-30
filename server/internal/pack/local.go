package pack

import "context"

// Local packs (docs/contracts/yomitan/README.md, "A local pack"): the
// server's own copy of a user's dictionary file. They are never in a data
// package, and a caller without a full session gets none of their data.

type hideLocalKey struct{}

// HideLocal returns ctx marked for a caller who may not see local packs
// (an anonymous caller of a public route).
func HideLocal(ctx context.Context) context.Context {
	return context.WithValue(ctx, hideLocalKey{}, true)
}

// LocalHidden reports whether ctx is marked by HideLocal.
func LocalHidden(ctx context.Context) bool {
	hidden, _ := ctx.Value(hideLocalKey{}).(bool)
	return hidden
}

// LocalCondition is the SQL condition, over the registry alias, that
// leaves local packs out when ctx hides them: " AND <alias>.local = 0",
// else "". alias is a fixed identifier, never input.
func LocalCondition(ctx context.Context, alias string) string {
	if LocalHidden(ctx) {
		return " AND " + alias + ".local = 0"
	}
	return ""
}
