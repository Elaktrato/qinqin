package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// remotePacksList names the list of the remote packs in a pack root (#421):
// the large bundled packs that are zips on qinqin's `data-*` releases rather
// than git files. A repository checkout gets them with `make data`; the
// image downloads and checks them when it is built.
const remotePacksList = "remote-packs.tsv"

// missingRemotePacks returns the packs root's remote-packs.tsv pins that have
// no directory under root, sorted as listed. A root without the list misses
// nothing.
func missingRemotePacks(root string) []string {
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
		id, _, _ := strings.Cut(line, "\t")
		if id == "" || strings.ContainsAny(id, `/\.`) {
			continue
		}
		if info, err := os.Stat(filepath.Join(root, id)); err != nil || !info.IsDir() {
			missing = append(missing, id)
		}
	}
	return missing
}

// remotePacksWarning is the line seed and the auto-seed print for a root
// that misses remote packs, or "" when it misses none.
func remotePacksWarning(root string) string {
	missing := missingRemotePacks(root)
	if len(missing) == 0 {
		return ""
	}
	return "seed: " + root + " lacks the remote packs " + strings.Join(missing, ", ") +
		" (dictionaries, sentences, frequency and pitch data are not in git): run `make data` in the repository, then seed again"
}
