package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"qinqin/internal/lemmaforms"
)

// addForms adds the forms of the pt-forms pack in dir (forms.tsv.gz, else forms.tsv; #741) to the words of pt-words
// they are a form of: the words written as the row's lemma whose key names its part of speech (colher|verb). A
// contraction's parts (CNTR: do of de) are no forms of them and add nothing.
func (ix *index) addForms(dir string) error {
	f, name, err := openForms(dir)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = lemmaforms.Scan("pt", f, func(r lemmaforms.Row) error {
		if slices.Contains(r.Tags, lemmaforms.PartTag) {
			return nil
		}
		for _, i := range ix.byWritten[formKey(r.Lemma)] {
			w := ix.words[i]
			if w.written == r.Lemma && (w.key == r.Lemma+"|"+r.POS || strings.HasPrefix(w.key, r.Lemma+"|"+r.POS+"|")) {
				ix.add(r.Form, i)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// openForms opens a pt-forms pack's data file, the gzip one first.
func openForms(dir string) (io.ReadCloser, string, error) {
	gzPath := filepath.Join(dir, lemmaforms.FileGz)
	if f, err := os.Open(gzPath); err == nil {
		zr, err := gzip.NewReader(f)
		if err != nil {
			f.Close()
			return nil, gzPath, fmt.Errorf("%s: %w", gzPath, err)
		}
		return struct {
			io.Reader
			io.Closer
		}{zr, f}, gzPath, nil
	}
	path := filepath.Join(dir, lemmaforms.File)
	f, err := os.Open(path)
	return f, path, err
}
