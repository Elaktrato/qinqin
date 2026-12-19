package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"qinqin/internal/seedchoice"
)

// remotePacksList names the list of the remote packs in a pack root (#421):
// the large bundled packs that are zips on qinqin's `data-*` releases rather
// than git files. A repository checkout gets them with `make data`; the
// image downloads and checks them when it is built.
const remotePacksList = "remote-packs.tsv"

// missingRemotePacks returns the packs root's remote-packs.tsv pins that
// choice wants and that have no directory under root, sorted as listed. A
// root without the list misses nothing. A pin's sixth and seventh columns
// are its language (several: comma-separated; "-": none) and the language
// of its meanings ("-": English); a line without them is always wanted.
func missingRemotePacks(root string, choice seedchoice.Choice) []string {
	f, err := os.Open(filepath.Join(root, remotePacksList))
	if err != nil {
		return nil
	}
	defer f.Close()
	var missing []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		id := fields[0]
		if id == "" || strings.ContainsAny(id, `/\.`) {
			continue
		}
		if len(fields) >= 7 && !choice.Wants("", pinLanguages(fields[5]), pinLanguage(fields[6])) {
			continue
		}
		if info, err := os.Stat(filepath.Join(root, id)); err != nil || !info.IsDir() {
			missing = append(missing, id)
		}
	}
	return missing
}

// pinLanguage reads a language column of the list: "-" is none.
func pinLanguage(col string) string {
	if col == "-" {
		return ""
	}
	return col
}

// pinLanguages reads the language column, which may name several.
func pinLanguages(col string) []string {
	if col = pinLanguage(col); col == "" {
		return nil
	}
	return strings.Split(col, ",")
}

// remotePacksWarning is the line seed and the auto-seed print for a root
// that misses remote packs choice wants, or "" when it misses none.
func remotePacksWarning(root string, choice seedchoice.Choice) string {
	missing := missingRemotePacks(root, choice)
	if len(missing) == 0 {
		return ""
	}
	return "seed: " + root + " lacks the remote packs " + strings.Join(missing, ", ") +
		" (dictionaries, sentences, frequency and pitch data are not in git): run `make data` in the repository, then seed again"
}
