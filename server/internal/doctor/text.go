package doctor

import (
	"fmt"
	"io"
	"strings"
)

// bytesText is a size in decimal units (kB, MB, GB), as the web shows it.
func bytesText(n int64) string {
	const k = 1000
	switch {
	case n < k:
		return fmt.Sprintf("%d B", n)
	case n < k*k:
		return fmt.Sprintf("%.1f kB", float64(n)/k)
	case n < k*k*k:
		return fmt.Sprintf("%.1f MB", float64(n)/(k*k))
	}
	return fmt.Sprintf("%.1f GB", float64(n)/(k*k*k))
}

// WikiBase is where a fix's Docs page lives.
const WikiBase = "https://github.com/Elaktrato/qinqin/wiki/"

// areaOf is the part of a check's name before the dot.
func areaOf(check string) string {
	a, _, _ := strings.Cut(check, ".")
	return a
}

// WriteText writes the report for a terminal: a heading, then per area its
// findings, one line each with the level, the check and the message, and
// the fix on the next line.
func WriteText(w io.Writer, r *Report, title string) {
	fmt.Fprintf(w, "%s: %d ok, %d warning(s), %d problem(s) (%s checks, %d ms)\n", title,
		r.Summary.OK, r.Summary.Warning, r.Summary.Problem, r.Mode, r.DurationMs)
	area := ""
	for _, f := range r.Findings {
		if a := areaOf(f.Check); a != area {
			area = a
			fmt.Fprintf(w, "\n%s\n", area)
		}
		_, name, _ := strings.Cut(f.Check, ".")
		fmt.Fprintf(w, "  %-8s %-12s %s\n", f.Level, name, f.Message)
		if f.Fix == nil || f.Level == OK {
			continue
		}
		switch {
		case f.Fix.Repair != "":
			fmt.Fprintf(w, "  %-8s %-12s fix: qinqin doctor --fix (%s)\n", "", "", f.Fix.Repair)
		case f.Fix.Command != "":
			fmt.Fprintf(w, "  %-8s %-12s fix: %s\n", "", "", f.Fix.Command)
		case f.Fix.Settings != "":
			fmt.Fprintf(w, "  %-8s %-12s fix: Settings → Admin → %s\n", "", "", f.Fix.Settings)
		case f.Fix.Docs != "":
			fmt.Fprintf(w, "  %-8s %-12s fix: see %s%s\n", "", "", WikiBase, f.Fix.Docs)
		}
	}
}
