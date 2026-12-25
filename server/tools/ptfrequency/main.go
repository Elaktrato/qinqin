// Command ptfrequency builds pt-frequency (#737, Portuguese plan P5a): the
// frequency ranks of European Portuguese words that give a Portuguese
// workspace its Top 500/1000/2000 decks. With --language es it builds
// es-frequency (and, with the levels command, es-levels) for the Spanish of
// Spain the same way (#207, #203; lang.go: es-words, es-forms and the files
// of es/); the Portuguese defaults below are then the files of es/. With --language it it builds it-frequency and it-levels
// from romancepacks' it-words and it-forms and the files of it/ (Italian plan I3; finalaccent.go: subtitles' missing
// last accents, pronominal verbs, names). Run it
// from server/:
//
//	go run ./tools/ptfrequency --words <dir>/pt-words --list pt_full.txt --version <version> --out <dir>
//	    [--forms <dir>/pt-forms] [--glosses <dir>/enwiktionary-pt-en] [--rules ../plugins/data/pt-lemma/rules.json]
//	    [--list-pin tools/ptfrequency/pin.json] [--stoplist tools/ptfrequency/stoplist.tsv]
//	    [--spellings tools/ptfrequency/spellings.tsv] [--brazilian tools/ptfrequency/brazilian.tsv]
//
// It reads Hermit Dave's FrequencyWords list for Portuguese (OpenSubtitles
// 2018, European Portuguese; checked against pin.json) and the pt-words
// pack as the portuguesepacks build writes it (P2, #736), and adds each
// listed form's count to every pt-words word it is a form of:
//
//   - a headword or a form of its tables (frequency.go, tableAttrs), or, with
//     --forms, a form of the pt-forms index (P3, #741: the form pages of
//     Wiktionary too, minha for meu);
//   - a spelling from before the 1990 agreement counts for today's word
//     (óptimo for ótimo, acção for ação: lang.CurrentSpellings, and the
//     reviewed spellings.tsv for the accents the agreement dropped, pára);
//   - a verb with clitic pronouns (deixa-me, fazê-lo, dar-lhe-ei) counts
//     for its verb, as the pt-lemma pack's clitic rules read it (clitics.go,
//     #741);
//   - an entry that is a form of another word (vamos, pais, velha, é: formentries.go, #743) takes no count of its
//     own: the form counts for that word (ir, pai, velho, ser);
//   - a form written without the accents of a more frequent listed form counts for that form's word when its own
//     words have, from their other forms, under a twentieth of its count as evidence (historia, numero for
//     história, número, not historiar, numerar: unaccented.go, #812);
//   - the words and listed forms of stoplist.tsv (a stoplisted name's lower-case form too: jack for Jack) (names, subtitle junk,
//     vulgar words; REVIEW.md) take no count, and so do the Brazilian-only
//     words of brazilian.tsv that pt-words does not mark as Brazilian.
//
// Words pt-words marks as Brazilian (attr variety BR) keep their own rank,
// so a lookup still shows it; the Top decks skip them and pre-1990
// spellings (server/internal/freq/top.go, docs/contracts/frequency/
// starter-variety.json). It writes pt-frequency and REPORT-frequency.md
// (the counts and the Top 500 as the decks will show it) into <dir>.
//
// Its levels command (P5b, #743, levels.go) builds pt-levels from pt-words,
// pt-frequency and the teachers' placements (levels-placements.tsv):
//
//	go run ./tools/ptfrequency levels --words <dir>/pt-words --frequency <dir>/pt-frequency --version <version> --out <dir>
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ptfrequency:", err)
		os.Exit(1)
	}
}

const usage = `usage (from server/):
  go run ./tools/ptfrequency [--language pt|es|it] --words <pt-words dir> --list <pt_full.txt> --version <version> --out <dir> [--forms <pt-forms dir>] [--glosses <enwiktionary-pt-en dir>] [--rules <rules.json>] [--list-pin <json>] [--stoplist <tsv>] [--spellings <tsv>] [--brazilian <tsv>]
  go run ./tools/ptfrequency levels [--language pt|es|it] --words <pt-words dir> --frequency <pt-frequency dir> --version <version> --out <dir> [--glosses <enwiktionary-pt-en dir>] [--placements <tsv>] [--brazilian <tsv>] [--b1 <words>] [--b2 <words>]`

type config struct {
	words, forms, glosses, rules, list, listPin, stoplist, spellings, brazilian, version, out, language string
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	if args[0] == "levels" {
		return runLevels(args[1:], out)
	}
	fs := flag.NewFlagSet("ptfrequency", flag.ContinueOnError)
	fs.SetOutput(out)
	var c config
	fs.StringVar(&c.language, "language", "pt", "the language: pt (European Portuguese) es (the Spanish of Spain, #207), it (standard Italian) or fr (the French of France); it sets the packs and the defaults below")
	fs.StringVar(&c.words, "words", "", "the words pack (pt-words, es-words: a directory with dictionary.json), as portuguesepacks or spanishpacks build writes it")
	fs.StringVar(&c.forms, "forms", "", "the form index pack (pt-forms, es-forms: a directory with forms.tsv.gz or forms.tsv); optional")
	fs.StringVar(&c.glosses, "glosses", "", "the English meanings pack (enwiktionary-pt-en, enwiktionary-es-en: a directory with glosses.json): its senses say which entries are a form of another word (formentries.go); optional")
	fs.StringVar(&c.rules, "rules", "", "the clitic rules (the verb a hyphenated form counts for; Portuguese default ../plugins/data/pt-lemma/rules.json, Spanish none)")
	fs.StringVar(&c.list, "list", "", "FrequencyWords' list (pt_full.txt, es_full.txt) at the pinned commit")
	fs.StringVar(&c.listPin, "list-pin", "", "the pin of the list (its commit, size and SHA-256; default tools/ptfrequency/pin.json, es/pin.json)")
	fs.StringVar(&c.stoplist, "stoplist", "", "the words and forms that take no count (REVIEW.md; default tools/ptfrequency/stoplist.tsv, es/stoplist.tsv)")
	fs.StringVar(&c.spellings, "spellings", "", "older spellings and the word they count for (REVIEW.md; Portuguese default tools/ptfrequency/spellings.tsv)")
	fs.StringVar(&c.brazilian, "brazilian", "", "the other variety's words kept out of the decks unless the words pack marks them (REVIEW.md; default tools/ptfrequency/brazilian.tsv, es/latam.tsv)")
	fs.StringVar(&c.brazilian, "other-words", "", "the same as --brazilian")
	fs.StringVar(&c.version, "version", "", "the pack's version")
	fs.StringVar(&c.out, "out", "", "the directory to write the frequency pack and REPORT-frequency.md into")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("ptfrequency takes no arguments, only flags\n%s", usage)
	}
	if err := pickLanguage(fs, c.language, []pathFlag{
		{[]string{"rules"}, &c.rules, func(l language) string { return l.rules }},
		{[]string{"list-pin"}, &c.listPin, func(l language) string { return l.listPin }},
		{[]string{"stoplist"}, &c.stoplist, func(l language) string { return l.stoplist }},
		{[]string{"spellings"}, &c.spellings, func(l language) string { return l.spellings }},
		{[]string{"brazilian", "other-words"}, &c.brazilian, func(l language) string { return l.otherList }},
	}); err != nil {
		return err
	}
	if c.words == "" || c.list == "" || c.listPin == "" || c.version == "" || c.out == "" {
		return fmt.Errorf("ptfrequency needs --words, --list, --list-pin, --version and --out\n%s", usage)
	}
	return build(c, out)
}
