package main

import _ "embed"

// ccBySA2KR is the CC BY-SA 2.0 KR legal code (Korean, the only official
// text), the LICENSE of every krdict pack: read from the Creative Commons
// legal tools data, docs/licenses/by-sa/2.0/kr/legalcode.ko.html in
// github.com/creativecommons/cc-legal-tools-data (2026-12-23), as plain text.
// The CC BY-SA 4.0 packs (FrequencyWords, Wiktionary) use packkit.CCBySA4.
//
//go:embed templates/CC-BY-SA-2.0-KR.txt
var ccBySA2KR string
