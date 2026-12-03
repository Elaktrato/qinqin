package api

// The social routes of shared decks (#142): each shows what another person
// shared, so each makes the interaction check (#329). Declared here, not in
// the socialRoutes literal, so parallel features edit separate files.
func init() {
	for pattern, other := range map[string]string{
		"GET /api/shared-decks":              "the decks' authors (list: blockedPeers + safety.NotBlockedSQL)",
		"GET /api/shared-decks/{id}":         "the deck's author",
		"POST /api/shared-decks/{id}/import": "the deck's author",
		"GET /api/shared-decks/{id}/file":    "the deck's author",
		// Ratings and comments (#336).
		"PUT /api/shared-decks/{id}/rating":               "the deck's author",
		"GET /api/shared-decks/{id}/comments":             "the deck's author; list: each commenter (blockedPeers)",
		"POST /api/shared-decks/{id}/comments":            "the deck's author and the writer replied to",
		"PUT /api/shared-decks/{id}/comments/{commentId}": "the deck's author",
	} {
		socialRoutes[pattern] = other
	}
	for pattern, why := range map[string]string{
		"DELETE /api/shared-decks/{id}/comments/{commentId}": "removing one's own comment ends contact, also across a block",
	} {
		notSocial[pattern] = why
	}
}
