package profiles

import "qinqin/internal/friends"

// View is one profile as its viewer sees it (docs/contracts/profiles/api.json).
// A part the viewer may not see is empty: name, about, languages, tint,
// avatarUrl and joined (the about part), and each shared item (null).
type View struct {
	UserID       int64          `json:"userId"`
	Username     string         `json:"username"`
	Name         string         `json:"name"`
	About        string         `json:"about"`
	Languages    []string       `json:"languages"`
	Tint         *int           `json:"tint"`
	AvatarURL    *string        `json:"avatarUrl"`
	Joined       string         `json:"joined"`
	Relation     Relation       `json:"relation"`
	FriendsSince *string        `json:"friendsSince"`
	Request      *Request       `json:"request"`
	Shared       friends.Shared `json:"shared"`
	Groups       []GroupRef     `json:"groups"`
}

// MineAnswer is GET /api/profile (and PUT /api/profile): the caller's own
// profile, their audience table and the languages they may show.
type MineAnswer struct {
	Profile            View     `json:"profile"`
	Privacy            Privacy  `json:"privacy"`
	WorkspaceLanguages []string `json:"workspaceLanguages"`
}

// PersonAnswer is GET /api/people/{id} and the preview.
type PersonAnswer struct {
	Profile View `json:"profile"`
}

// Sharing is the friends.Sharing that a viewer with relation r may see of
// a person with privacy p: the items whose audience lets r see them.
func Sharing(p Privacy, r Relation) friends.Sharing {
	return friends.Sharing{Streak: Visible(p.Streak, r), Goal: Visible(p.Goal, r), Week: Visible(p.Week, r), Course: Visible(p.Course, r)}
}
