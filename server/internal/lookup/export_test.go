package lookup

import (
	"context"

	"qinqin/internal/lang"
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

// WordProbe is a word-mode probe as a test sees it.
type WordProbe struct {
	Term    string
	Length  int
	Reasons []string
	Part    bool
	Folded  bool
}

// WordProbes builds the word-mode probes of window in language with rules
// (whole only when the profile reads no compounds), adds the clitic
// pronouns (cliticProbes, no index) and reports them with the Deinflect work.
func WordProbes(language string, rules *lemma.Table, window string) ([]WordProbe, int) {
	l := Lang{Code: language, Rules: rules}
	p := lang.ProfileOf(language)
	ps, work := buildWordProbes(l.Rules, []rune(window), MaxWindowWork+MaxCompoundWork, !p.Compounds, p.Elision, false)
	ps = cliticProbes(l, []rune(window), ps, nil)
	out := make([]WordProbe, len(ps))
	for i, p := range ps {
		out[i] = WordProbe{Term: p.term, Length: p.length, Reasons: p.reasons, Part: p.part, Folded: p.folded}
	}
	return out, work
}

// SetOlderLeft sets how many more distinct words c lets olderParts read.
func SetOlderLeft(c *Cache, n int) { c.olderLeft = n }

// FormsRead reports whether c holds the form index's read of key, rows or
// none.
func FormsRead(c *Cache, key string) bool {
	_, ok := c.lemmaForms[key]
	return ok
}

// AtSentenceStart is atSentenceStart.
var AtSentenceStart = atSentenceStart
