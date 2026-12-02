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
	} {
		socialRoutes[pattern] = other
	}
}
