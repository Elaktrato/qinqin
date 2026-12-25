package main

// listedForm is a form of the list, its count and the words it counts for (resolve).
type listedForm struct {
	form  string
	count int64
	words []int
	// groups: the words of each piece of a hyphenated form (hyphen.go); the evidence rule holds within a piece, not
	// across pieces. Nil for any other form.
	groups [][]int
}

// homographShare: a headword several entries share (quarto, the room and the ordinal) is their evidence only when
// no other word of the form has a fifth of its count as evidence (#743).
const homographShare = 5

// evidence is each word's evidence (rank): the counts of the forms that are its alone (none an entry that takes no
// count shares: formentries.go), of the forms it is the one word of with no other form (para), and of its headword.
// A headword one entry has is that entry's evidence. A headword several entries share is their evidence only when no
// other word of the form has a fifth of its count as evidence, counting that word's own headword: quarto is the
// room's and the ordinal's, not the rare verb quartar's (whose forms quarto and quarta are); toda, the noun and the
// adjective, is not theirs beside todo, whose feminine it is.
func (ix *index) evidence(mapped []listedForm) map[int]int64 {
	evidence := map[int]int64{}
	headOf := map[int]int64{} // a word's headword count, where several entries share the headword
	var shared []listedForm
	for _, m := range mapped {
		heads := 0
		for _, i := range m.words {
			if ix.isHead(i, m.form) {
				heads++
			}
		}
		for _, i := range m.words {
			switch {
			case (len(m.words) == 1 && !ix.hidden[m.form]) || ix.formless(i) || (heads == 1 && ix.isHead(i, m.form)):
				evidence[i] += m.count
			case ix.isHead(i, m.form):
				headOf[i] += m.count
			}
		}
		if heads > 1 {
			shared = append(shared, m)
		}
	}
	add := map[int]int64{}
	for _, m := range shared {
		best := int64(0)
		for _, i := range m.words {
			if !ix.isHead(i, m.form) {
				best = max(best, evidence[i]+headOf[i])
			}
		}
		if best*homographShare >= m.count {
			continue
		}
		for _, i := range m.words {
			if ix.isHead(i, m.form) {
				add[i] += m.count
			}
		}
	}
	for i, n := range add {
		evidence[i] += n
	}
	return evidence
}
