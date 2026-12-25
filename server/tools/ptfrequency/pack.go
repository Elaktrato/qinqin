package main

import (
	_ "embed"
	"strings"

	"qinqin/tools/internal/packkit"
)

const (
	freqURL = "https://github.com/hermitdave/FrequencyWords"
)

func short(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}

func frequencyManifest(version string, pin listPin) packkit.Manifest {
	return packkit.Manifest{
		ID: lg.freqPack, Name: lg.freqName, Version: version, Type: "frequency",
		Language: lg.code, License: "CC BY-SA 4.0", Format: "freq-csv",
		Attribution: "FrequencyWords by Hermit Dave (" + freqURL + ", commit " + short(pin.Commit) + "), from the OpenSubtitles 2018 corpus (opus.nlpl.eu); " +
			"word forms grouped by the words and tables of English and German Wiktionary (the " + lg.wordsPack + " pack)",
		Notice: lg.freqNotice,
	}
}

func attribution(m packkit.Manifest, extra ...string) string {
	var b strings.Builder
	b.WriteString("# " + m.Name + "\n\n")
	b.WriteString(strings.ReplaceAll(m.Notice, "\n", " ") + "\n\n")
	b.WriteString("- Licence: " + m.License + " (see LICENSE)\n")
	b.WriteString("- Credit: " + m.Attribution + "\n")
	for _, e := range extra {
		b.WriteString("- " + e + "\n")
	}
	b.WriteString("- Built by server/tools/ptfrequency (docs/wiki/Data-and-licences.md).\n")
	return b.String()
}
