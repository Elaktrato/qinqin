package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// ipaOverride is one line of ipa-overrides.tsv (#750, the decks' review): the IPA of Portugal of a word whose
// Wiktionary transcription is not Portugal's (camião /kaˈmjɐ̃w̃/, an unreduced a) or opens with a fast-speech form
// (dezassete [d͡zɐˈsɛt]). Reviewed by agents acting as native European Portuguese teachers (REVIEW.md); the extracts
// are never edited.
type ipaOverride struct {
	word, pos, reason string
	ipa               []string
	line              int
}

// maxIPAOverrides bounds the file.
const maxIPAOverrides = 1000

// readIPAOverrides reads ipa-overrides.tsv: a header line, then word, part of speech (one the build writes), the
// transcriptions in order ("; " between two, each in /…/ or […], at most maxIPA) and the reason, tab-separated. Lines
// starting with # are comments. "" reads none.
func readIPAOverrides(path string) ([]ipaOverride, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	ov, err := parseIPAOverrides(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return ov, nil
}

func parseIPAOverrides(r io.Reader) ([]ipaOverride, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<16)
	var out []ipaOverride
	header := false
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if !header {
			if line != "word\tpos\tipa\treason" {
				return nil, fmt.Errorf("line %d: want the header word, pos, ipa, reason", n)
			}
			header = true
			continue
		}
		if len(f) != 4 {
			return nil, fmt.Errorf("line %d: want 4 tab-separated fields, got %d", n, len(f))
		}
		o := ipaOverride{word: strings.TrimSpace(f[0]), pos: strings.TrimSpace(f[1]), reason: strings.TrimSpace(f[3]), line: n}
		for ipa := range strings.SplitSeq(f[2], ";") {
			if ipa = strings.TrimSpace(ipa); ipa != "" {
				o.ipa = append(o.ipa, ipa)
			}
		}
		switch {
		case o.word == "" || o.pos == "" || o.reason == "" || len(o.ipa) == 0:
			return nil, fmt.Errorf("line %d: a word, a part of speech, a transcription and a reason are required", n)
		case !knownPos(o.pos):
			return nil, fmt.Errorf("line %d: part of speech %q is none the build writes (%s)", n, o.pos, strings.Join(allPos(), ", "))
		case len(o.ipa) > maxIPA:
			return nil, fmt.Errorf("line %d: more than %d transcriptions", n, maxIPA)
		case len(out) == maxIPAOverrides:
			return nil, fmt.Errorf("more than %d lines", maxIPAOverrides)
		}
		for _, ipa := range o.ipa {
			if !bracketed(ipa) {
				return nil, fmt.Errorf("line %d: %q: want a transcription in /…/ or […]", n, ipa)
			}
		}
		out = append(out, o)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func bracketed(ipa string) bool {
	return len(ipa) > 2 && (strings.HasPrefix(ipa, "/") && strings.HasSuffix(ipa, "/") ||
		strings.HasPrefix(ipa, "[") && strings.HasSuffix(ipa, "]"))
}

// applyIPAOverrides gives each word a line names (every entry of that word and part of speech) the line's
// transcriptions. It runs after German Wiktionary's pages are joined by IPA, so the join reads the extract's. It
// returns the lines that found no entry (word|pos), for REPORT.md.
func (lx *lexicon) applyIPAOverrides(ovs []ipaOverride) (missed []string) {
	for _, o := range ovs {
		found := false
		for _, l := range lx.byWord[o.word] {
			if l.pos == o.pos {
				l.ipa = append([]string(nil), o.ipa...)
				found = true
			}
		}
		if !found {
			missed = append(missed, o.word+"|"+o.pos)
		}
	}
	return missed
}

// ipaOverridesReport is the REPORT.md section of the IPA overrides.
func ipaOverridesReport(ovs []ipaOverride, missed []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n## IPA overrides (ipa-overrides.tsv, #750)\n\n- applied: %d; finding no entry: %d\n", len(ovs)-len(missed), len(missed))
	for _, m := range missed {
		fmt.Fprintf(&b, "  - %s\n", m)
	}
	return b.String()
}
