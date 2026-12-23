// Package defaults holds the default profiles of #314
// (docs/contracts/defaults/): what a new account, or a new group member,
// starts with. One profile for the server and one per group; the
// effective default of a user is their groups' profiles in the order
// joined, then the server's (Merge). Defaults are written, never resolved
// at read time: Plan decides which of a user's values are still open (no
// value, or exactly the value a default wrote, kept in a ledger) and the
// store writes only those. A default never overwrites a user's own choice.
package defaults

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"qinqin/internal/features"
	"qinqin/internal/i18n"
	"qinqin/internal/lang"
	"qinqin/internal/themes"
	"qinqin/internal/workspaces"
)

// Version is the profile version this server reads and writes.
const Version = 1

// Limits of a profile.
const (
	MaxProfile    = 64 << 10
	MaxDocument   = 8 << 10 // an appearance, study setup or settings value
	MaxWorkspaces = 20
	MaxDecks      = 50
	maxLevelBytes = 100
)

// SettingsKeys are the workspace settings keys a profile may set: the
// study settings (docs/contracts/settings/README.md). The display choices
// (reader, hiddenDictionaries, masteryMap) and the workspace's own
// interface language are personal and are not defaults.
var SettingsKeys = []string{
	"audioAutoplay", "audioDeviceVoice", "conjugation", "dictation", "gradeHaptics",
	"hints", "romanisation", "starter", "tones", "visualAids",
}

// Deck types.
const (
	DeckLevel   = "level"
	DeckStarter = "starter"
)

// Profile is one default profile in normal form.
type Profile struct {
	Version           int             `json:"version"`
	InterfaceLanguage string          `json:"interfaceLanguage,omitempty"`
	Appearance        json.RawMessage `json:"appearance,omitempty"`
	Features          map[string]bool `json:"features,omitempty"`
	Workspaces        []Workspace     `json:"workspaces,omitempty"`
}

// Workspace is a workspace a profile starts a user with, and what it
// starts with.
type Workspace struct {
	Language   string                     `json:"language"`
	Name       string                     `json:"name"`
	Settings   map[string]json.RawMessage `json:"settings,omitempty"`
	StudySetup json.RawMessage            `json:"studySetup,omitempty"`
	Goal       *Goal                      `json:"goal,omitempty"`
	Decks      []Deck                     `json:"decks,omitempty"`
}

// Goal is a daily goal (docs/contracts/goals/).
type Goal struct {
	Metric string `json:"metric"`
	Target int    `json:"target"`
}

// Deck is a deck a workspace starts with: a level deck of an installed
// level pack, or the language's Starter set. The web client copies it.
type Deck struct {
	Type   string `json:"type"`
	PackID string `json:"packId,omitempty"`
	Level  string `json:"level,omitempty"`
}

// Key names a deck within a workspace: "starter" or "level:<packId>:<level>".
func (d Deck) Key() string {
	if d.Type == DeckStarter {
		return DeckStarter
	}
	return DeckLevel + ":" + d.PackID + ":" + d.Level
}

// Empty reports a profile that sets nothing.
func (p Profile) Empty() bool {
	return p.InterfaceLanguage == "" && len(p.Appearance) == 0 && len(p.Features) == 0 && len(p.Workspaces) == 0
}

// ProfileError refuses a profile; Code is the contract's error code.
type ProfileError struct {
	Code   string
	Detail string
}

// Error names the code, and the detail when there is one.
func (e *ProfileError) Error() string {
	if e.Detail == "" {
		return "defaults: invalid profile: " + e.Code
	}
	return "defaults: invalid profile: " + e.Code + ": " + e.Detail
}

func fail(code, detail string) error { return &ProfileError{Code: code, Detail: detail} }

var (
	packIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	activityType  = regexp.MustCompile(`^activity:.{1,64}$`)
)

// Parse reads and checks a profile (docs/contracts/defaults/profile.json)
// and answers it in normal form.
func Parse(raw []byte) (Profile, error) {
	if len(raw) > MaxProfile {
		return Profile{}, fail("tooLarge", "")
	}
	obj, ok := object(raw)
	if !ok {
		return Profile{}, fail("profile", "")
	}
	if v, ok := integer(obj["version"]); !ok || v != Version {
		return Profile{}, fail("version", "")
	}
	for k := range obj {
		switch k {
		case "version", "interfaceLanguage", "appearance", "features", "workspaces":
		default:
			return Profile{}, fail("unknownMember", k)
		}
	}
	p := Profile{Version: Version}
	if v, ok := obj["interfaceLanguage"]; ok {
		var tag string
		if json.Unmarshal(v, &tag) != nil || tag == "" || !i18n.IsLanguageSetting(tag) {
			return Profile{}, fail("interfaceLanguage", "")
		}
		p.InterfaceLanguage = tag
	}
	if v, ok := obj["appearance"]; ok {
		doc, err := appearance(v)
		if err != nil {
			return Profile{}, err
		}
		p.Appearance = doc
	}
	if v, ok := obj["features"]; ok {
		fs, err := featureSwitches(v)
		if err != nil {
			return Profile{}, err
		}
		p.Features = fs
	}
	if v, ok := obj["workspaces"]; ok {
		var list []json.RawMessage
		if json.Unmarshal(v, &list) != nil || len(list) > MaxWorkspaces {
			return Profile{}, fail("workspaces", "")
		}
		seen := map[[2]string]bool{}
		for _, raw := range list {
			ws, err := workspace(raw)
			if err != nil {
				return Profile{}, err
			}
			id := [2]string{ws.Language, ws.Name}
			if seen[id] {
				return Profile{}, fail("workspaceDuplicate", ws.Language+"/"+ws.Name)
			}
			seen[id] = true
			p.Workspaces = append(p.Workspaces, ws)
		}
	}
	return p, nil
}

func object(raw json.RawMessage) (map[string]json.RawMessage, bool) {
	var obj map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &obj) != nil || obj == nil {
		return nil, false
	}
	return obj, true
}

func integer(raw json.RawMessage) (int64, bool) {
	var f float64
	if len(raw) == 0 || json.Unmarshal(raw, &f) != nil || f != math.Trunc(f) || math.Abs(f) > 1<<53 {
		return 0, false
	}
	return int64(f), true
}

// versioned checks a stored-row document: an object with an integer
// version of at least 1, at most MaxDocument bytes. It answers it compact.
func versioned(raw json.RawMessage) (json.RawMessage, bool) {
	if len(raw) > MaxDocument {
		return nil, false
	}
	obj, ok := object(raw)
	if !ok {
		return nil, false
	}
	if v, ok := integer(obj["version"]); !ok || v < 1 {
		return nil, false
	}
	return compact(raw), true
}

func compact(raw json.RawMessage) json.RawMessage {
	var b bytes.Buffer
	if json.Compact(&b, raw) != nil {
		return raw
	}
	return b.Bytes()
}

func appearance(raw json.RawMessage) (json.RawMessage, error) {
	doc, ok := versioned(raw)
	if !ok {
		return nil, fail("appearance", "")
	}
	obj, _ := object(doc)
	for _, slot := range []string{"light", "dark"} {
		s, ok := object(obj[slot])
		if !ok {
			continue
		}
		var theme string
		if json.Unmarshal(s["theme"], &theme) == nil && themes.IsOwnID(theme) {
			return nil, fail("ownTheme", slot)
		}
	}
	return doc, nil
}

func featureSwitches(raw json.RawMessage) (map[string]bool, error) {
	obj, ok := object(raw)
	if !ok {
		return nil, fail("features", "")
	}
	out := map[string]bool{}
	for id, v := range obj {
		var on bool
		if !slices.Contains(features.IDs, id) || json.Unmarshal(v, &on) != nil || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return nil, fail("features", id)
		}
		out[id] = on
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func workspace(raw json.RawMessage) (Workspace, error) {
	obj, ok := object(raw)
	if !ok {
		return Workspace{}, fail("workspaces", "")
	}
	for k := range obj {
		switch k {
		case "language", "name", "settings", "studySetup", "goal", "decks":
		default:
			return Workspace{}, fail("unknownMember", k)
		}
	}
	var ws Workspace
	var language string
	if json.Unmarshal(obj["language"], &language) != nil {
		return Workspace{}, fail("workspaces", "language")
	}
	code, ok := lang.ValidCode(language)
	if !ok {
		return Workspace{}, fail("workspaces", "language")
	}
	ws.Language = code
	if v, ok := obj["name"]; ok {
		var name string
		if json.Unmarshal(v, &name) != nil {
			return Workspace{}, fail("workspaces", "name")
		}
		clean, err := workspaces.ValidName(name)
		if err != nil {
			return Workspace{}, fail("workspaces", "name")
		}
		ws.Name = clean
	}
	if v, ok := obj["settings"]; ok {
		s, ok := object(v)
		if !ok {
			return Workspace{}, fail("settingsValue", "")
		}
		for k, val := range s {
			if !slices.Contains(SettingsKeys, k) {
				return Workspace{}, fail("settingsKey", k)
			}
			if len(val) > MaxDocument || bytes.Equal(bytes.TrimSpace(val), []byte("null")) || !json.Valid(val) {
				return Workspace{}, fail("settingsValue", k)
			}
			if ws.Settings == nil {
				ws.Settings = map[string]json.RawMessage{}
			}
			ws.Settings[k] = compact(val)
		}
	}
	if v, ok := obj["studySetup"]; ok {
		doc, ok := versioned(v)
		if !ok {
			return Workspace{}, fail("studySetup", "")
		}
		ws.StudySetup = doc
	}
	if v, ok := obj["goal"]; ok {
		g, err := goal(v)
		if err != nil {
			return Workspace{}, err
		}
		ws.Goal = g
	}
	if v, ok := obj["decks"]; ok {
		ds, err := decks(v)
		if err != nil {
			return Workspace{}, err
		}
		ws.Decks = ds
	}
	return ws, nil
}

func goal(raw json.RawMessage) (*Goal, error) {
	obj, ok := object(raw)
	if !ok || len(obj) != 2 {
		return nil, fail("goal", "")
	}
	var g Goal
	if json.Unmarshal(obj["metric"], &g.Metric) != nil {
		return nil, fail("goal", "metric")
	}
	if g.Metric != "flashcards:new" && g.Metric != "flashcards:studyTime" && !activityType.MatchString(g.Metric) {
		return nil, fail("goal", "metric")
	}
	t, ok := integer(obj["target"])
	if !ok || t < 1 || t > 9999 {
		return nil, fail("goal", "target")
	}
	g.Target = int(t)
	return &g, nil
}

func decks(raw json.RawMessage) ([]Deck, error) {
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil || len(list) > MaxDecks {
		return nil, fail("decks", "")
	}
	var out []Deck
	seen := map[string]bool{}
	for _, item := range list {
		obj, ok := object(item)
		if !ok {
			return nil, fail("decks", "")
		}
		var d Deck
		if json.Unmarshal(obj["type"], &d.Type) != nil {
			return nil, fail("decks", "type")
		}
		switch d.Type {
		case DeckStarter:
			if len(obj) != 1 {
				return nil, fail("decks", "starter")
			}
		case DeckLevel:
			if len(obj) != 3 || json.Unmarshal(obj["packId"], &d.PackID) != nil || !packIDPattern.MatchString(d.PackID) ||
				json.Unmarshal(obj["level"], &d.Level) != nil || !validLevel(d.Level) {
				return nil, fail("decks", "level")
			}
		default:
			return nil, fail("decks", "type")
		}
		if seen[d.Key()] {
			return nil, fail("decks", "duplicate")
		}
		seen[d.Key()] = true
		out = append(out, d)
	}
	return out, nil
}

func validLevel(s string) bool {
	return s != "" && len(s) <= maxLevelBytes && strings.TrimSpace(s) == s &&
		!strings.ContainsFunc(s, func(r rune) bool { return unicode.In(r, unicode.Cc, unicode.Cf) })
}

// Canonical is the comparable form of a JSON value: objects with sorted
// keys, no insignificant space, numbers as written. "" for no value or
// text that is not JSON.
func Canonical(raw []byte) string {
	if len(bytes.TrimSpace(raw)) == 0 {
		return ""
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return ""
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

// mustJSON marshals a value that always marshals.
func mustJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("defaults: marshal %T: %v", v, err))
	}
	return b
}
