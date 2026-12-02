package defaults

import (
	"encoding/json"
	"slices"
)

// Merge is the effective default of profiles in precedence order (the
// user's groups in the order joined, then the server's;
// docs/contracts/defaults/precedence.json): per member the first profile
// that has it wins; decks are a union in order.
func Merge(ps ...Profile) Profile {
	out := Profile{Version: Version}
	for _, p := range ps {
		if out.InterfaceLanguage == "" {
			out.InterfaceLanguage = p.InterfaceLanguage
		}
		if len(out.Appearance) == 0 {
			out.Appearance = p.Appearance
		}
		for id, on := range p.Features {
			if out.Features == nil {
				out.Features = map[string]bool{}
			}
			if _, ok := out.Features[id]; !ok {
				out.Features[id] = on
			}
		}
		for _, w := range p.Workspaces {
			i := slices.IndexFunc(out.Workspaces, func(o Workspace) bool { return o.Language == w.Language && o.Name == w.Name })
			if i < 0 {
				out.Workspaces = append(out.Workspaces, Workspace{Language: w.Language, Name: w.Name})
				i = len(out.Workspaces) - 1
			}
			mergeWorkspace(&out.Workspaces[i], w)
		}
	}
	return out
}

func mergeWorkspace(into *Workspace, w Workspace) {
	for k, v := range w.Settings {
		if into.Settings == nil {
			into.Settings = map[string]json.RawMessage{}
		}
		if _, ok := into.Settings[k]; !ok {
			into.Settings[k] = v
		}
	}
	if len(into.StudySetup) == 0 {
		into.StudySetup = w.StudySetup
	}
	if into.Goal == nil {
		into.Goal = w.Goal
	}
	for _, d := range w.Decks {
		if !slices.ContainsFunc(into.Decks, func(o Deck) bool { return o.Key() == d.Key() }) {
			into.Decks = append(into.Decks, d)
		}
	}
}

// Mask keeps of eff only what shape sets: what applying shape's profile
// (one group's, or the server's) may write, at its effective value.
func Mask(eff, shape Profile) Profile {
	out := Profile{Version: Version}
	if shape.InterfaceLanguage != "" {
		out.InterfaceLanguage = eff.InterfaceLanguage
	}
	if len(shape.Appearance) != 0 {
		out.Appearance = eff.Appearance
	}
	for id := range shape.Features {
		if on, ok := eff.Features[id]; ok {
			if out.Features == nil {
				out.Features = map[string]bool{}
			}
			out.Features[id] = on
		}
	}
	for _, sw := range shape.Workspaces {
		i := slices.IndexFunc(eff.Workspaces, func(o Workspace) bool { return o.Language == sw.Language && o.Name == sw.Name })
		if i < 0 {
			continue
		}
		ew := eff.Workspaces[i]
		w := Workspace{Language: sw.Language, Name: sw.Name}
		for k := range sw.Settings {
			if v, ok := ew.Settings[k]; ok {
				if w.Settings == nil {
					w.Settings = map[string]json.RawMessage{}
				}
				w.Settings[k] = v
			}
		}
		if len(sw.StudySetup) != 0 {
			w.StudySetup = ew.StudySetup
		}
		if sw.Goal != nil {
			w.Goal = ew.Goal
		}
		w.Decks = slices.Clone(sw.Decks)
		out.Workspaces = append(out.Workspaces, w)
	}
	return out
}
