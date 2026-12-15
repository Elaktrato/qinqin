package lookup

import (
	"context"

	"qinqin/internal/lemma"
)

// ProbeStats builds the probes of window with rules and reports how many
// there are, how many are compound stem probes, whether two compound
// probes share a (stem, class), and the Deinflect work the window spent.
func ProbeStats(rules *lemma.Table, window string) (probes, compounds int, duplicate bool, work int) {
	ps, w := buildProbes(rules, []rune(window), MaxWindowWork+MaxCompoundWork)
	seen := map[compoundKey]bool{}
	for _, p := range ps {
		if p.compound {
			compounds++
			k := compoundKey{p.term, p.class, p.length}
			duplicate = duplicate || seen[k]
			seen[k] = true
		}
	}
	return len(ps), compounds, duplicate, w
}

// RememberedProbes is how many windows' probes c still holds.
func RememberedProbes(c *Cache) int {
	return len(c.probes)
}

// RetiredAmong is Service.retiredAmong.
func RetiredAmong(ctx context.Context, s Service, ids []int64) (map[int64]bool, error) {
	return s.retiredAmong(ctx, ids)
}

// LoadNames is Service.loadNames into a new map.
func LoadNames(ctx context.Context, s Service, ids []int64) (map[int64]string, error) {
	names := map[int64]string{}
	return names, s.loadNames(ctx, names, ids)
}
