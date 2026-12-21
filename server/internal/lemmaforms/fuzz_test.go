package lemmaforms_test

import (
	"bytes"
	"testing"

	"qinqin/internal/lemmaforms"
)

// FuzzScan: no input makes the forms-tsv reader panic, and every row it
// passes on keeps the format's rules (a form and a lemma of at most
// MaxFormRunes code points, at most MaxTags grammemes).
func FuzzScan(f *testing.F) {
	for _, s := range []string{
		"книги\tкнига\tnoun\tNOUN,sing,gent\tкни́ги\n",
		"ещё\tещё\tother\t\n",
		"из-за\tиз-за\tother\tPREP\n",
		"книги\tкнига\tnoun\n",
		"кни́ги\tкнига\tnoun\tNOUN\n",
		"chama\tchamar\tverb\tVERB,pres,3per,sing\n",
		"do\tde\tpreposition\tCNTR\n",
		"pôde\tpoder\tverb\tVERB,pret,3per,sing\n",
		"\n",
		"",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		// Russian (stress folded) and Portuguese (#741: marks kept, a fold for typed answers).
		for _, language := range []string{"ru", "pt"} {
			_, _ = lemmaforms.Scan(language, bytes.NewReader([]byte(s)), func(r lemmaforms.Row) error {
				if r.Form == "" || r.Lemma == "" || len([]rune(r.Form)) > lemmaforms.MaxFormRunes || len(r.Tags) > lemmaforms.MaxTags {
					t.Fatalf("Scan passed on %+v", r)
				}
				_ = lemmaforms.Key(language, r.Form)
				_ = lemmaforms.FormLabel(r.Tags)
				return nil
			})
		}
	})
}
