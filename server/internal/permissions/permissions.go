// Package permissions is what members of a group may do (#319,
// docs/contracts/group-permissions/): the permission keys, the rule that
// combines a user's groups, and the stored server defaults, group values
// and group admins' narrowings.
//
// The rule: a server admin is always granted. Otherwise any of the user's
// active groups that denies (the server admin's deny, or a group admin's
// narrowing) wins; else any group that allows grants; else the server
// default decides. A user in no group gets the server default.
//
// The API enforces every key (internal/api, permissions.go); the web only
// hides what is not granted.
package permissions

import "slices"

// Key names one permission.
type Key string

// The keys shipped, in display order (keys.json).
const (
	UploadTexts Key = "uploadTexts"
	AIOwnKey    Key = "aiOwnKey"
	// AIServerKey lets a person without a key of their own send AI requests
	// with the key the administrator stored for the server, within their
	// monthly budget (#342). Off by default: the administrator pays.
	AIServerKey    Key = "aiServerKey"
	ChangeLanguage Key = "changeLanguage"
	ChangeTheme    Key = "changeTheme"
	// ImportDictionaries gates importing personal dictionaries (#318).
	ImportDictionaries Key = "importDictionaries"
	// Social gates friends, sharing with friends and nudges (#236). Its
	// server default is the administrator's switch for the whole feature.
	Social Key = "social"
	// DirectContact is the contact rule (#329, shipped by #236): denied, a
	// member reaches and is reached by only the group admins of their
	// groups and server admins (safety.CanInteract).
	DirectContact Key = "directContact"
	// ShareJournal gates journal sharing (#59): sharing one's entries and
	// reading, commenting and correcting what others shared.
	ShareJournal Key = "shareJournal"
	// ShareTexts gates the shared reading library (#322): sharing one's books
	// with groups and reading what others shared.
	ShareTexts Key = "shareTexts"
	// ShareNotes gates shared mnemonics and notes on entries (#332):
	// publishing, reading and voting.
	ShareNotes Key = "shareNotes"
	// PublishDecks gates publishing shared decks (#142).
	PublishDecks Key = "publishDecks"
	// ShareActivity gates the group activity feed (#335): sharing one's
	// milestones with groups, reading the feed and reacting.
	ShareActivity Key = "shareActivity"
)

var keys = []Key{UploadTexts, AIOwnKey, AIServerKey, ChangeLanguage, ChangeTheme, ImportDictionaries, Social, DirectContact, ShareJournal, ShareTexts, ShareNotes, PublishDecks, ShareActivity}

// reserved names belong to features still to come; they are refused until
// their issue adds them. None is reserved since #142 shipped publishDecks.
var reserved = []Key{}

// Keys returns the shipped keys in display order.
func Keys() []Key { return slices.Clone(keys) }

// Known reports a shipped key.
func Known(name string) bool { return slices.Contains(keys, Key(name)) }

// Reserved reports a name kept for a later feature.
func Reserved(name string) bool { return slices.Contains(reserved, Key(name)) }

// BuiltinDefault is a key's server default until an administrator changes
// it: every key is allowed, as before permissions existed, except
// aiServerKey (#342), which spends the administrator's account and is
// given per group.
func BuiltinDefault(k Key) bool { return k != AIServerKey }

// The server admin's value of a key in a group.
const (
	ValueInherit = "inherit"
	ValueAllow   = "allow"
	ValueDeny    = "deny"
)

// ValidValue reports one of the three values.
func ValidValue(v string) bool { return v == ValueInherit || v == ValueAllow || v == ValueDeny }

// Why a decision came out as it did.
const (
	ReasonDefault     = "default"     // no group allowed or denied: the server default
	ReasonGroup       = "group"       // a group allows
	ReasonDenied      = "denied"      // a group denies (or its group admin narrowed it)
	ReasonServerAdmin = "serverAdmin" // server admins are always granted
)

// GroupValue is one group's setting of one key.
type GroupValue struct {
	Value    string `json:"value"`    // ValueInherit, ValueAllow or ValueDeny
	Narrowed bool   `json:"narrowed"` // a group admin turned it into a deny
}

// Effective is the group's value after the narrowing.
func (g GroupValue) Effective() string {
	if g.Narrowed {
		return ValueDeny
	}
	if g.Value == "" {
		return ValueInherit
	}
	return g.Value
}

// Given is what the server admin gives the group: allow, deny, or the
// default for inherit.
func Given(value string, def bool) bool {
	switch value {
	case ValueAllow:
		return true
	case ValueDeny:
		return false
	}
	return def
}

// Grants is what the group gives its members after the narrowing.
func (g GroupValue) Grants(def bool) bool { return !g.Narrowed && Given(g.Value, def) }

// Decision is whether a user may, and why.
type Decision struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

// Resolve applies the rule to the user's active groups (any order).
func Resolve(serverAdmin bool, def bool, groups []GroupValue) Decision {
	if serverAdmin {
		return Decision{Allowed: true, Reason: ReasonServerAdmin}
	}
	allow := false
	for _, g := range groups {
		switch g.Effective() {
		case ValueDeny:
			return Decision{Allowed: false, Reason: ReasonDenied}
		case ValueAllow:
			allow = true
		}
	}
	if allow {
		return Decision{Allowed: true, Reason: ReasonGroup}
	}
	return Decision{Allowed: def, Reason: ReasonDefault}
}
