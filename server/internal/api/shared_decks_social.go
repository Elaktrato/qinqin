package api

// The social routes of shared decks (#142): each shows what another person
// shared, so each makes the interaction check (#329). Declared here, not in
// the socialRoutes literal, so parallel features edit separate files.
func init() {
	for pattern, other := range map[string]string{
		"GET /api/shared-decks":              "the decks' authors (list: safety.NotBlockedSQL, then reachOf for the contact rule)",
		"GET /api/shared-decks/{id}":         "the deck's author",
		"POST /api/shared-decks/{id}/import": "the deck's author",
		"GET /api/shared-decks/{id}/file":    "the deck's author",
		// Ratings and comments (#336).
		"PUT /api/shared-decks/{id}/rating":               "the deck's author",
		"GET /api/shared-decks/{id}/comments":             "the deck's author; list: each commenter (reachOf: blocks and the contact rule)",
		"POST /api/shared-decks/{id}/comments":            "the deck's author and the writer replied to",
		"PUT /api/shared-decks/{id}/comments/{commentId}": "the deck's author",
	} {
		socialRoutes[pattern] = other
	}
	for pattern, why := range map[string]string{
		"DELETE /api/shared-decks/{id}/comments/{commentId}": "removing one's own comment ends contact, also across a block",
		// #330 review authz-2: found once the guard saw "shared-decks".
		"POST /api/shared-decks":                    "publishing one's own deck reaches nobody; each reader's view makes the check",
		"POST /api/shared-decks/file":               "a deck file read and resolved for the caller; nothing is stored, nobody is reached",
		"DELETE /api/shared-decks/{id}":             "removing one's own deck ends contact, also across a block",
		"DELETE /api/shared-decks/{id}/rating":      "removing one's own rating ends contact, also across a block",
		"GET /api/admin/shared-decks":               "the server administrators' approval queue; the contact rule does not bind administrators",
		"PUT /api/admin/shared-decks/settings":      "a server setting; reaches nobody",
		"POST /api/admin/shared-decks/{id}/approve": "the server administrators' approval; reaches nobody (readers' views make the check)",
		"DELETE /api/admin/shared-decks/{id}":       "an administrator removing content ends contact, also across a block",
	} {
		notSocial[pattern] = why
	}
}
