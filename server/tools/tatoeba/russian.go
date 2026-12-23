package main

import (
	"compress/bzip2"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"qinqin/internal/lemma"
)

// The russian command (#720) builds ru-sentences-tatoeba-en and
// ru-sentences-tatoeba-de: Tatoeba's Russian sentences with one translation
// language each, filed under the ru-words entries their words are forms
// of, through the ru-forms index. Unlike zh and ja it reads files the
// russian-packs workflow downloads on the day it builds (Tatoeba's
// per-language sentences and pair links, the export's tags, user languages
// and reviews) with the downloads page as read then, and the pack zips are
// what remote-packs.tsv pins; the filter is the same (rules.json, filter.go).

const russianUsage = `  go run ./tools/tatoeba russian --sentences rus.tsv --sentences eng.tsv --sentences deu.tsv
      [--cc0 rus_cc0.tsv ...] --links rus-eng_links.tsv [--links rus-deu_links.tsv] --tags tags.tsv --user-languages user_languages.tsv --reviews users_sentences.tsv
      --forms <ru-forms dir> --words <ru-words dir> [--words <ru-words-wiktionary dir>]
      --licence-page <tatoeba.org/en/downloads as read> --export-date YYYY-MM-DD --version <version> --out <dir> --reports <dir>
      [--rules rules.json] [--skip skip-ru.tsv]`

// filedConfig is one run of the russian or the portuguese command.
type filedConfig struct {
	Rules                            Rules
	Sentences, CC0                   []string
	Links                            []string
	Tags, UserLanguages, Reviews     string
	Forms, Words                     []string
	Skip                             string
	LicencePage, ExportDate, Version string
	OutDir, ReportDir                string
	Log                              io.Writer
	// Lemma is the clitic rules pack (pt-lemma) of a language that has one.
	Lemma            string
	licenceStatement string       // the licence lines of the page, set by checkLicencePage
	lang             *filedLang   // set by buildRussian or buildPortuguese
	clitics          *lemma.Table // Lemma's rules, set by buildPortuguese
	table            *lemma.Table // Lemma's rules of a lemmaTable language, set by buildKorean
	tablePack        string       // "<id> <version>" of the Lemma pack, set by buildKorean
}

// fileList is a flag that may be given several times.
type fileList []string

func (l *fileList) String() string     { return strings.Join(*l, ",") }
func (l *fileList) Set(s string) error { *l = append(*l, s); return nil }

func runRussian(args []string, log io.Writer) error {
	return runFiled(args, log, russianLang, russianUsage, "russian", nil, buildRussian)
}

// buildRussian builds the Russian packs and their reports.
func buildRussian(c filedConfig) error {
	c.lang = russianLang
	return buildFiled(c)
}

// runFiled parses the flags of the russian or portuguese command (cmd)
// and builds with build; extra adds the language's own flags, and the
// function it returns, run after the common checks, finishes the config.
func runFiled(args []string, log io.Writer, l *filedLang, usage, cmd string, extra func(fs *flag.FlagSet, root *string) func(*filedConfig) error, build func(filedConfig) error) error {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(log)
	root := fs.String("root", "..", "repository root")
	rules := fs.String("rules", "", "rules file (default <root>/server/tools/tatoeba/rules.json)")
	var c filedConfig
	fs.Var((*fileList)(&c.Sentences), "sentences", "a sentences_detailed file ("+l.name+", and each translation language; repeat the flag)")
	fs.Var((*fileList)(&c.CC0), "cc0", "a sentences_CC0 file (repeat the flag; optional)")
	fs.Var((*fileList)(&c.Links), "links", "the links between the "+l.name+" sentences and their translations, two ids a line (repeat the flag)")
	fs.StringVar(&c.Tags, "tags", "", "the export's tags file")
	fs.StringVar(&c.UserLanguages, "user-languages", "", "the export's user_languages file")
	fs.StringVar(&c.Reviews, "reviews", "", "the export's users_sentences file")
	fs.Var((*fileList)(&c.Forms), "forms", "the "+l.code+"-forms pack (repeat the flag for several form index packs)")
	fs.Var((*fileList)(&c.Words), "words", "a words pack: "+l.code+"-words, then any other words pack of the language (repeat the flag)")
	fs.StringVar(&c.Skip, "skip", "", "the skip list (default <root>/server/tools/tatoeba/skip-"+l.code+".tsv)")
	fs.StringVar(&c.LicencePage, "licence-page", "", "Tatoeba's downloads page as read when the files were downloaded")
	fs.StringVar(&c.ExportDate, "export-date", "", "the day the files were downloaded (YYYY-MM-DD)")
	fs.StringVar(&c.Version, "version", "", "the packs' version")
	fs.StringVar(&c.OutDir, "out", "", "the directory the packs are written into")
	fs.StringVar(&c.ReportDir, "reports", "", "the directory of report-"+l.code+".txt and review-"+l.code+".tsv")
	var finish func(*filedConfig) error
	if extra != nil {
		finish = extra(fs, root)
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	switch {
	case fs.NArg() > 0:
		return fmt.Errorf("%s: unexpected %q\n%s", cmd, fs.Arg(0), usage)
	case len(c.Sentences) == 0 || len(c.Links) == 0 || c.Tags == "" || c.UserLanguages == "" || c.Reviews == "":
		return fmt.Errorf("%s needs --sentences, --links, --tags, --user-languages and --reviews\n%s", cmd, usage)
	case len(c.Words) == 0 || len(c.Forms) == 0 && !l.lemmaTable:
		return fmt.Errorf("%s needs --forms and --words\n%s", cmd, usage)
	case len(c.Forms) > 0 && l.lemmaTable:
		return fmt.Errorf("%s reads no form index (its words are led by the lemma rules, --lemma)\n%s", cmd, usage)
	case c.LicencePage == "" || !validDate(c.ExportDate) || c.Version == "" || c.OutDir == "" || c.ReportDir == "":
		return fmt.Errorf("%s needs --licence-page, --export-date YYYY-MM-DD, --version, --out and --reports\n%s", cmd, usage)
	}
	if *rules == "" {
		*rules = filepath.Join(*root, "server", "tools", "tatoeba", "rules.json")
	}
	if c.Skip == "" {
		c.Skip = filepath.Join(*root, "server", "tools", "tatoeba", "skip-"+l.code+".tsv")
	}
	var err error
	if c.Rules, err = loadRules(*rules); err != nil {
		return err
	}
	if l.section(c.Rules) == nil {
		return fmt.Errorf("rules %s have no %s section", *rules, cmd)
	}
	c.Log = log
	if finish != nil {
		if err := finish(&c); err != nil {
			return err
		}
	}
	return build(c)
}

// licenceLine matches the licence Tatoeba states for its sentences.
var licenceLine = regexp.MustCompile(`(?i)CC[ -]?BY[ -]2\.0[ -]FR`)

// checkLicencePage reads the downloads page as read at download time and
// refuses to build unless it states CC BY 2.0 FR: the packs say what the
// page said on that day (docs/sources.md, "Russian"). It keeps the
// sentences that name a licence for ATTRIBUTION.md and the report.
func (c *filedConfig) checkLicencePage() error {
	raw, err := os.ReadFile(c.LicencePage)
	if err != nil {
		return fmt.Errorf("licence page: %w", err)
	}
	text := pageText(string(raw))
	if !licenceLine.MatchString(text) {
		return fmt.Errorf("licence page %s does not state CC BY 2.0 FR: read Tatoeba's downloads page and terms of use again, and stop if the licence changed", c.LicencePage)
	}
	var kept []string
	for _, s := range strings.Split(text, "\n") {
		s = strings.TrimSpace(s)
		if s != "" && (licenceLine.MatchString(s) || strings.Contains(s, "CC0")) && len(strings.Join(kept, " "))+len(s) < 1200 {
			kept = append(kept, s)
		}
	}
	c.licenceStatement = strings.Join(kept, " ")
	return nil
}

var (
	dropRe  = regexp.MustCompile(`(?is)<script.*?</script>|<style.*?</style>`)
	blockRe = regexp.MustCompile(`(?i)</?(p|div|h[1-6]|li|ul|ol|tr|td|th|br|section|article|header|footer|table|title)\b[^>]*>`)
	tagRe   = regexp.MustCompile(`<[^>]*>`)
	spaceRe = regexp.MustCompile(`[ \t\r]+`)
	blankRe = regexp.MustCompile(`\n\s*\n+`)
	punctRe = regexp.MustCompile(` +([.,;:!?])`)
)

// pageText is an HTML page's text: tags removed, one block a line.
func pageText(html string) string {
	s := dropRe.ReplaceAllString(html, "\n")
	s = blockRe.ReplaceAllString(s, "\n")
	s = tagRe.ReplaceAllString(s, " ")
	for _, e := range [][2]string{{"&nbsp;", " "}, {"&amp;", "&"}, {"&quot;", `"`}, {"&#39;", "'"}, {"&lt;", "<"}, {"&gt;", ">"}} {
		s = strings.ReplaceAll(s, e[0], e[1])
	}
	s = spaceRe.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(strings.ReplaceAll(s, " \n", "\n"), "\n ", "\n")
	s = punctRe.ReplaceAllString(s, "$1")
	return strings.TrimSpace(blankRe.ReplaceAllString(s, "\n"))
}

// opener gives the rows of an archive name from the files the run was
// given: several sentences or CC0 files are read one after another, as
// one file (readExport reads the pack language and the translations from
// the same name).
func (c *filedConfig) opener() func(name string) (io.ReadCloser, error) {
	files := map[string][]string{
		nameSentences: c.Sentences, nameCC0: c.CC0, nameLinks: c.Links, nameTags: {c.Tags},
		nameUserLanguages: {c.UserLanguages}, nameReviews: {c.Reviews},
	}
	return func(name string) (io.ReadCloser, error) {
		return openFiles(files[name])
	}
}

// openFiles opens files (plain, .bz2 or .gz) as one stream, a line feed
// between them so a file without a final one does not join two rows.
func openFiles(names []string) (io.ReadCloser, error) {
	var (
		readers []io.Reader
		closers []io.Closer
	)
	closeAll := func() {
		for _, c := range closers {
			c.Close()
		}
	}
	for _, name := range names {
		f, err := os.Open(name)
		if err != nil {
			closeAll()
			return nil, err
		}
		closers = append(closers, f)
		var r io.Reader = f
		switch {
		case strings.HasSuffix(name, ".bz2"):
			r = bzip2.NewReader(f)
		case strings.HasSuffix(name, ".gz"):
			gz, err := gzip.NewReader(f)
			if err != nil {
				closeAll()
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			r = gz
		}
		readers = append(readers, r, strings.NewReader("\n"))
	}
	return multiCloser{io.MultiReader(readers...), closeAll}, nil
}

type multiCloser struct {
	io.Reader
	close func()
}

func (m multiCloser) Close() error { m.close(); return nil }
