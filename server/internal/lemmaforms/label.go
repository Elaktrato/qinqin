package lemmaforms

import (
	"slices"
	"strings"
)

// The words a form's grammemes are named by in a lookup's reason (README
// "Form index packs", Reasons; forms.json and pt-forms.json "labels"). Russian
// packs use OpenCorpora's grammemes; those that name the word rather than the
// form (animacy, aspect, transitivity, a proper name) are not named.
// Portuguese packs (#741) use the project's: PINF, GER, PCP, CNTR, dimin, augm, pret,
// imperf, plupf, cond, subj, neg, beside the shared ones (pres, futr, impr,
// the persons, genders and numbers). Lithuanian packs (#206) use the shared
// ones, loc2 for the locative and freq for the past frequentative. Each group is named in this order: the
// kind of form, tense, mood, voice, person, case, gender, number.
var labelGroups = [][][2]string{
	{{"INFN", "infinitive"}, {"PRTF", "participle"}, {"PRTS", "short participle"}, {"GRND", "adverbial participle"},
		{"ADJS", "short form"}, {"COMP", "comparative"}, {"Supr", "superlative"},
		{"PINF", "personal infinitive"}, {"GER", "gerund"}, {"PCP", "past participle"}, {"CNTR", "part of a contraction"},
		{"dimin", "diminutive"}, {"augm", "augmentative"}},
	{{"pres", "present"}, {"past", "past"}, {"futr", "future"},
		{"pret", "preterite"}, {"imperf", "imperfect"}, {"plupf", "pluperfect"}, {"cond", "conditional"},
		{"freq", "past frequentative"}},
	{{"neg", "negative"}, {"subj", "subjunctive"}, {"impr", "imperative"}},
	{{"actv", "active"}, {"pssv", "passive"}},
	{{"1per", "1st person"}, {"2per", "2nd person"}, {"3per", "3rd person"}},
	{{"nomn", "nominative"}, {"gent", "genitive"}, {"gen2", "partitive"}, {"datv", "dative"}, {"accs", "accusative"},
		{"ablt", "instrumental"}, {"loct", "prepositional"}, {"loc2", "locative"}, {"voct", "vocative"}},
	{{"masc", "masculine"}, {"femn", "feminine"}, {"neut", "neuter"}},
	{{"sing", "singular"}, {"plur", "plural"}},
}

// PartTag marks a form index row whose lemma is a part of the form, not its
// dictionary form: a contraction's parts (do: de, o). A lookup lists such a
// lemma after the word's own entries (lookup "Parts").
const PartTag = "CNTR"

// IsPart reports whether every form is a part (PartTag): the lemma is a part
// of the word.
func IsPart(forms []Form) bool {
	return len(forms) > 0 && !slices.ContainsFunc(forms, func(f Form) bool { return !slices.Contains(f.Tags, PartTag) })
}

// FormLabel names a form by its grammemes: "instrumental plural",
// "past feminine singular"; "inflected form" when none of them is named.
func FormLabel(tags []string) string {
	var words []string
	for _, group := range labelGroups {
		for _, l := range group {
			if slices.Contains(tags, l[0]) {
				words = append(words, l[1])
			}
		}
	}
	if len(words) == 0 {
		return "inflected form"
	}
	return strings.Join(words, " ")
}

// MaxReasonLabels is how many form labels one reason names; more end in "…".
const MaxReasonLabels = 3

// Reason is the reason a lookup gives for the forms of one lemma a word
// matched: their distinct labels in order, " / " between them, at most
// MaxReasonLabels and then "…".
func Reason(forms []Form) string {
	var labels []string
	more := false
	for _, f := range forms {
		l := FormLabel(f.Tags)
		if slices.Contains(labels, l) {
			continue
		}
		if len(labels) == MaxReasonLabels {
			more = true
			break
		}
		labels = append(labels, l)
	}
	s := strings.Join(labels, " / ")
	if more {
		s += " / …"
	}
	return s
}
