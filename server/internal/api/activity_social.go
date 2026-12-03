package api

// The social routes of the group activity feed (#335): the feed shows what
// other members shared and a reaction reaches an item's author, so each
// makes the interaction check (#329). Declared here, not in the
// socialRoutes literal, so parallel features edit separate files.
func init() {
	for pattern, other := range map[string]string{
		"GET /api/groups/{id}/activity":          "list: each item's author (blockedPeers + activityReach)",
		"PUT /api/groups/{id}/activity/reaction": "the item's author (activityReach)",
	} {
		socialRoutes[pattern] = other
	}
	for pattern, why := range map[string]string{
		"GET /api/activity/sharing":             "the caller's own switches; reaches nobody",
		"PUT /api/activity/sharing":             "the caller's own switches; each reader's feed checks reach",
		"GET /api/groups/{id}/activity/preview": "the caller's own items; reaches nobody",
	} {
		notSocial[pattern] = why
	}
}
