package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed overrides.tsv
var overridesTSV string

// override is one line of overrides.tsv: a pack's sense of a key replaced
// (glosses) or dropped (nil).
type override struct {
	pack, key string
	sense     int
	glosses   []string
	used      bool
}

// readOverrides parses overrides.tsv; a malformed line is an error.
func readOverrides(text string) ([]*override, error) {
	var out []*override
	seen := map[string]bool{}
	for i, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 4 {
			return nil, fmt.Errorf("overrides.tsv line %d: want 4 tab-separated columns", i+1)
		}
		p, k := strings.TrimSpace(cols[0]), strings.TrimSpace(cols[1])
		if p != idMeaningEN && p != idMeaningES {
			return nil, fmt.Errorf("overrides.tsv line %d: pack %q is not %s or %s", i+1, p, idMeaningEN, idMeaningES)
		}
		if !strings.HasPrefix(k, keyPrefix) || !validID(strings.TrimPrefix(k, keyPrefix)) {
			return nil, fmt.Errorf("overrides.tsv line %d: key %q is not krdict:<id>", i+1, k)
		}
		n, err := strconv.Atoi(strings.TrimSpace(cols[2]))
		if err != nil || n < 1 {
			return nil, fmt.Errorf("overrides.tsv line %d: sense %q is not a number from 1", i+1, cols[2])
		}
		id := p + "|" + k + "|" + strconv.Itoa(n)
		if seen[id] {
			return nil, fmt.Errorf("overrides.tsv line %d: %s sense %d of %s twice", i+1, p, n, k)
		}
		seen[id] = true
		o := &override{pack: p, key: k, sense: n}
		if g := strings.TrimSpace(cols[3]); g != "-" {
			for _, s := range strings.Split(g, "|") {
				if s = strings.TrimSpace(s); s != "" {
					o.glosses = append(o.glosses, s)
				}
			}
			if len(o.glosses) == 0 || len(o.glosses) > maxGlosses {
				return nil, fmt.Errorf("overrides.tsv line %d: want 1 to %d glosses or -", i+1, maxGlosses)
			}
		}
		out = append(out, o)
	}
	return out, nil
}

// applyOverrides applies a pack's overrides to its lines; a line left with
// no sense is removed. It returns how many applied.
func applyOverrides(pack string, lines []glossLine, ovs []*override) ([]glossLine, int) {
	byKey := map[string][]*override{}
	for _, o := range ovs {
		if o.pack == pack {
			byKey[o.key] = append(byKey[o.key], o)
		}
	}
	applied := 0
	out := lines[:0]
	for _, l := range lines {
		os := byKey[l.Key]
		if len(os) == 0 {
			out = append(out, l)
			continue
		}
		drop := map[int]bool{}
		for _, o := range os {
			if o.sense > len(l.Senses) {
				continue
			}
			o.used = true
			applied++
			if o.glosses == nil {
				drop[o.sense-1] = true
			} else {
				l.Senses[o.sense-1] = o.glosses
			}
		}
		var senses [][]string
		var origin []int
		for i, s := range l.Senses {
			if !drop[i] {
				senses = append(senses, s)
				if i < len(l.origin) {
					origin = append(origin, l.origin[i])
				}
			}
		}
		if len(senses) > 0 {
			l.Senses, l.origin = senses, origin
			out = append(out, l)
		}
	}
	return out, applied
}

// unusedOverrides lists the overrides that matched no sense (stale lines).
func unusedOverrides(ovs []*override) []string {
	var out []string
	for _, o := range ovs {
		if !o.used {
			out = append(out, fmt.Sprintf("%s %s sense %d", o.pack, o.key, o.sense))
		}
	}
	return out
}
