package main

import (
	"regexp"
	"slices"
	"strings"
)

// The variety label of an English Wiktionary sense (native-teacher round 1 on the real build, REVIEW.md: D4, D5,
// D15, D16).

var (
	// brazilRegionTags and portugalRegionTags: kaikki.org's tags for a region of each country (D4).
	brazilRegionTags = []string{"South-Brazil", "Southern-Brazil", "North-Brazil", "Northeast-Brazil", "Northeastern-Brazil",
		"Southeast-Brazil", "Rio-Grande-do-Sul", "Paraná", "Santa-Catarina", "Bahia", "Minas-Gerais", "Rio-de-Janeiro",
		"São-Paulo", "Caipira"}
	portugalRegionTags = []string{"Azores", "Madeira", "Minho", "Douro", "Trás-os-Montes", "Beira", "Alentejo", "Algarve",
		"Estremadura", "Lisbon", "Porto"}
	// brazilRegions and portugalRegions: the same regions as a gloss's leading label names them, lower case, with the
	// Brazilian states the extract's labels name.
	brazilRegions = []string{"rio grande do sul", "paraná", "santa catarina", "bahia", "minas gerais", "rio de janeiro",
		"são paulo", "caipira", "pernambuco", "ceará", "goiás", "amazonas", "rio grande do norte", "porto alegre"}
	portugalRegions = []string{"azores", "madeira", "minho", "douro", "trás-os-montes", "beira", "alentejo", "algarve",
		"estremadura", "lisbon", "porto", "european portuguese"}
	// countryLabelRe: a country, alone or after the points of the compass ("Northeast Brazil", "North and Southeast
	// Brazil", "Northern Portugal").
	countryLabelRe = regexp.MustCompile(`^(?:(?:north|south|east|west|central|northern|southern|eastern|western|northeast|southeast|northwest|southwest|northeastern|southeastern|central-west)(?: and | |, ))*(brazil|brazilian|portugal)$`)
	// labelQualifierRe: the words before a label that leave it the label ("chiefly Portugal", "now Portugal").
	labelQualifierRe = regexp.MustCompile(`^(?:chiefly|now|also|mainly|mostly|especially|specifically|usually) `)
	// representingRe: the region an eye-dialect or pronunciation spelling represents (D16).
	representingRe = regexp.MustCompile(`representing (?:the )?(.+?) Portuguese\b`)
	eyeDialectRe   = regexp.MustCompile(`(?i)^(eye dialect|pronunciation) spelling\b`)
)

// labelCountry is the country one part of a leading label names: Brazil or Portugal, or a region of either (D4). A
// country inside a phrase ("proscribed in Portugal", "dated in Brazil") is none (D5).
func labelCountry(part string) string {
	p := strings.ToLower(strings.TrimSpace(part))
	for {
		q := labelQualifierRe.ReplaceAllString(p, "")
		if q == p {
			break
		}
		p = q
	}
	switch m := countryLabelRe.FindStringSubmatch(p); {
	case m != nil && m[1] == "portugal":
		return varietyPT
	case m != nil:
		return varietyBR
	case slices.Contains(brazilRegions, p):
		return varietyBR
	case slices.Contains(portugalRegions, p):
		return varietyPT
	}
	return ""
}

// regionCountry is the country of the region an eye-dialect spelling represents ("Northern Portugal", "Caipira").
func regionCountry(region string) string {
	r := strings.ToLower(region)
	switch {
	case strings.Contains(r, "brazil") || slices.ContainsFunc(brazilRegions, func(x string) bool { return strings.Contains(r, x) }):
		return varietyBR
	case strings.Contains(r, "portugal") || slices.ContainsFunc(portugalRegions, func(x string) bool { return strings.Contains(r, x) }):
		return varietyPT
	}
	return ""
}

// englishVariety is an English sense's variety: BR for a sense labelled Brazil or a region of Brazil only, PT for one
// labelled Portugal or a region of Portugal only (its tags and its gloss's leading label), else "". An eye-dialect
// spelling takes the country of the region it represents (D16); a misspelling has none (D15). kaikki.org's raw tags
// are not read: in the English extract they are the rest of a phrase ("in Portugal" of "proscribed in Portugal",
// D5). named reports whether the gloss names the variety already (its label or the region it represents), so that
// the line does not say it twice.
func englishVariety(s kSense, gloss string) (variety string, named bool) {
	if slices.Contains(s.Tags, "misspelling") {
		return "", false
	}
	br := slices.ContainsFunc(s.Tags, func(t string) bool { return slices.Contains(brazilTags, t) || slices.Contains(brazilRegionTags, t) })
	pt := slices.ContainsFunc(s.Tags, func(t string) bool { return slices.Contains(portugalTags, t) || slices.Contains(portugalRegionTags, t) })
	if m := leadLabel.FindStringSubmatch(gloss); m != nil {
		for _, part := range strings.Split(m[1], ",") {
			switch labelCountry(part) {
			case varietyBR:
				br, named = true, true
			case varietyPT:
				pt, named = true, true
			}
		}
	}
	if m := representingRe.FindStringSubmatch(gloss); m != nil && (eyeDialectRe.MatchString(leadLabel.ReplaceAllString(gloss, "")) ||
		slices.Contains(s.Tags, "pronunciation-spelling") || slices.Contains(s.Tags, "eye-dialect")) {
		switch regionCountry(m[1]) {
		case varietyBR:
			br, named = true, true
		case varietyPT:
			pt, named = true, true
		}
	}
	switch {
	case br && !pt:
		return varietyBR, named
	case pt && !br:
		return varietyPT, named
	}
	return "", false
}
