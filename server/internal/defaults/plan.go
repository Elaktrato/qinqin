package defaults

import (
	"encoding/json"
	"slices"
	"sort"
	"strconv"
	"time"
)

// Fields are what an apply may write (docs/contracts/defaults/apply.json).
var Fields = []string{"interfaceLanguage", "appearance", "features", "workspaces", "settings", "studySetup", "goal", "decks"}

// ValidField reports a known field.
func ValidField(f string) bool { return slices.Contains(Fields, f) }

// Write kinds.
const (
	KindInterfaceLanguage = "interfaceLanguage"
	KindAppearance        = "appearance"
	KindFeature           = "feature"
	KindWorkspace         = "workspace"
	KindSetting           = "setting"
	KindRow               = "row"
	KindDeck              = "deck"
)

// The workspace keyed rows a default writes.
const (
	RowStudySetup = "study-setup"
	RowGoal       = "goals:workspace"
)

// RowState is a stored keyed row: its data, and whether it is a tombstone.
type RowState struct {
	Data    json.RawMessage `json:"data"`
	Deleted bool            `json:"deleted"`
	// Raw is the stored text (the guard of a replacing write); not in the contract.
	Raw string `json:"-"`
}

// WorkspaceState is one of the user's workspaces.
type WorkspaceState struct {
	ID       int64                      `json:"id"`
	Language string                     `json:"language"`
	Name     string                     `json:"name"`
	Settings map[string]json.RawMessage `json:"settings"`
	Rows     map[string]*RowState       `json:"rows"`
}

// State is what Plan needs of a user: their stored values and the ledger
// of what defaults wrote (target -> value).
type State struct {
	InterfaceLanguage string                     `json:"interfaceLanguage"`
	Appearance        *RowState                  `json:"appearance"`
	Features          map[string]bool            `json:"features"`
	Workspaces        []WorkspaceState           `json:"workspaces"`
	Marks             map[string]json.RawMessage `json:"marks"`
}

// Write is one value a default writes.
type Write struct {
	Kind        string          `json:"kind"`
	Target      string          `json:"target,omitempty"`
	WorkspaceID int64           `json:"workspaceId,omitempty"`
	Key         string          `json:"key,omitempty"`
	Language    string          `json:"language,omitempty"`
	Name        string          `json:"name,omitempty"`
	Value       json.RawMessage `json:"value,omitempty"`
	// Replace: the target held a default's value (the ledger's).
	Replace bool `json:"replace,omitempty"`
	// Expect is the stored value a replacing write overwrites (its guard).
	Expect string `json:"-"`
}

func wsTarget(id int64, part string) string {
	return "ws:" + strconv.FormatInt(id, 10) + ":" + part
}

// planner holds one plan's inputs.
type planner struct {
	st     State
	fields map[string]bool
	out    []Write
}

// open decides a target: it has no mark and no value, or its value is
// still exactly its mark. present: there is a value (a tombstone counts).
func (p *planner) open(target string, present bool, current json.RawMessage) (open, replace bool) {
	if mark, ok := p.st.Marks[target]; ok {
		if present && current != nil && Canonical(current) == Canonical(mark) {
			return true, true
		}
		return false, false
	}
	return !present, false
}

// consider adds w when its target is open and holds another value.
func (p *planner) consider(w Write, present bool, current json.RawMessage, raw string) {
	open, replace := p.open(w.Target, present, current)
	if !open || (present && Canonical(current) == Canonical(w.Value)) {
		return
	}
	w.Replace = replace
	if replace {
		w.Expect = raw
	}
	p.out = append(p.out, w)
}

func rowPresent(r *RowState) (bool, json.RawMessage, string) {
	if r == nil {
		return false, nil, ""
	}
	if r.Deleted {
		return true, nil, r.Raw
	}
	return true, r.Data, r.Raw
}

// Plan lists what applying the effective profile eff writes for a user in
// state st: only open targets, only the given fields (nil: all). today is
// the UTC date (YYYY-MM-DD) a goal row is written relative to. A missing
// workspace gets only its creation; the rest follows on a plan made once
// it exists.
func Plan(eff Profile, st State, fields []string, today string) []Write {
	p := &planner{st: st, fields: map[string]bool{}}
	if fields == nil {
		fields = Fields
	}
	for _, f := range fields {
		p.fields[f] = true
	}
	if p.fields["interfaceLanguage"] && eff.InterfaceLanguage != "" {
		var cur json.RawMessage
		if st.InterfaceLanguage != "" {
			cur = mustJSON(st.InterfaceLanguage)
		}
		p.consider(Write{Kind: KindInterfaceLanguage, Target: "interfaceLanguage", Value: mustJSON(eff.InterfaceLanguage)},
			st.InterfaceLanguage != "", cur, st.InterfaceLanguage)
	}
	if p.fields["appearance"] && len(eff.Appearance) != 0 {
		present, cur, raw := rowPresent(st.Appearance)
		p.consider(Write{Kind: KindAppearance, Target: "appearance", Value: eff.Appearance}, present, cur, raw)
	}
	if p.fields["features"] {
		ids := make([]string, 0, len(eff.Features))
		for id := range eff.Features {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			on, present := st.Features[id]
			var cur json.RawMessage
			if present {
				cur = mustJSON(on)
			}
			p.consider(Write{Kind: KindFeature, Target: "feature:" + id, Key: id, Value: mustJSON(eff.Features[id])}, present, cur, string(cur))
		}
	}
	for _, w := range eff.Workspaces {
		i := slices.IndexFunc(st.Workspaces, func(s WorkspaceState) bool { return s.Language == w.Language && s.Name == w.Name })
		if i < 0 {
			if p.fields["workspaces"] {
				p.out = append(p.out, Write{Kind: KindWorkspace, Language: w.Language, Name: w.Name})
			}
			continue
		}
		p.workspace(w, st.Workspaces[i], today)
	}
	return p.out
}

func (p *planner) workspace(w Workspace, ws WorkspaceState, today string) {
	if p.fields["settings"] {
		keys := make([]string, 0, len(w.Settings))
		for k := range w.Settings {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			cur, present := ws.Settings[k]
			p.consider(Write{Kind: KindSetting, Target: wsTarget(ws.ID, "setting:"+k), WorkspaceID: ws.ID, Key: k, Value: w.Settings[k]},
				present, cur, string(cur))
		}
	}
	if p.fields["studySetup"] && len(w.StudySetup) != 0 {
		present, cur, raw := rowPresent(ws.Rows[RowStudySetup])
		p.consider(Write{Kind: KindRow, Target: wsTarget(ws.ID, "row:"+RowStudySetup), WorkspaceID: ws.ID, Key: RowStudySetup, Value: w.StudySetup},
			present, cur, raw)
	}
	if p.fields["goal"] && w.Goal != nil {
		present, cur, raw := rowPresent(ws.Rows[RowGoal])
		p.consider(Write{Kind: KindRow, Target: wsTarget(ws.ID, "row:"+RowGoal), WorkspaceID: ws.ID, Key: RowGoal, Value: GoalRow(*w.Goal, today)},
			present, cur, raw)
	}
	if p.fields["decks"] {
		for _, d := range w.Decks {
			target := wsTarget(ws.ID, "deck:"+d.Key())
			if _, granted := p.st.Marks[target]; granted {
				continue
			}
			p.out = append(p.out, Write{Kind: KindDeck, Target: target, WorkspaceID: ws.ID, Key: d.Key(), Value: mustJSON(d)})
		}
	}
}

// GoalRow is the goals:workspace row of a default goal: one history entry
// from the day before today (so it is in effect today in every time zone).
func GoalRow(g Goal, today string) json.RawMessage {
	from := today
	if t, err := time.Parse(time.DateOnly, today); err == nil {
		from = t.AddDate(0, 0, -1).Format(time.DateOnly)
	}
	return mustJSON(map[string]any{
		"version":    1,
		"showStreak": true,
		"history":    []any{map[string]any{"from": from, "metric": g.Metric, "target": g.Target}},
	})
}
