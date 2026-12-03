package themes

import (
	"encoding/json"
	"math"
)

// ThemeChoice is the theme part of the appearance row (docs/contracts/themes/
// README.md, "The appearance row"): the mode and each slot's theme and
// accent, parsed by the contract's rules. The rest of the row (adjustments,
// reading settings) is not part of it. Permissions per group (#319) compare
// two choices: changeTheme gates a change of these members only, so the
// reading and accessibility settings in the same row stay free.
type ThemeChoice struct {
	Mode  string
	Light SlotChoice
	Dark  SlotChoice
}

// SlotChoice is one slot's theme and accent ("" accent: null, the theme's
// default accent).
type SlotChoice struct {
	Theme  string
	Accent string
}

var (
	defaultLight = SlotChoice{Theme: "qinqin-day", Accent: "azure"}
	defaultDark  = SlotChoice{Theme: "qinqin-night", Accent: "cyan"}
)

// ParseChoice reads the theme choice of a stored appearance value (nil or
// empty: no row, the defaults).
func ParseChoice(raw json.RawMessage) ThemeChoice {
	def := ThemeChoice{Mode: "system", Light: defaultLight, Dark: defaultDark}
	var obj map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &obj) != nil || obj == nil {
		return def
	}
	var version float64
	if v, ok := obj["version"]; !ok || json.Unmarshal(v, &version) != nil || version < 1 || version != math.Trunc(version) {
		return def
	}
	out := def
	var mode string
	if json.Unmarshal(obj["mode"], &mode) == nil && (mode == "system" || mode == "light" || mode == "dark") {
		out.Mode = mode
	}
	out.Light = parseSlot(obj["light"], defaultLight)
	out.Dark = parseSlot(obj["dark"], defaultDark)
	return out
}

func parseSlot(raw json.RawMessage, def SlotChoice) SlotChoice {
	var slot map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &slot) != nil || slot == nil {
		return def
	}
	out := SlotChoice{Theme: def.Theme}
	var theme, accent string
	if json.Unmarshal(slot["theme"], &theme) == nil && ValidID(theme) {
		out.Theme = theme
	}
	if json.Unmarshal(slot["accent"], &accent) == nil && ValidAccentKey(accent) {
		out.Accent = accent
	}
	return out
}
