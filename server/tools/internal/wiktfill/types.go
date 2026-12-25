// Package wiktfill fills the meanings of a Wiktionary dictionary's words that have none in a language from the
// translation tables of that language's own Wiktionary (Portuguese plan P4, #742; Spanish plan S2, #207): German
// Wiktionary has far fewer entries of most languages than English Wiktionary, so a word with no German meaning takes
// the German words whose translation table lists it (Frühstück → Portugiesisch: pequeno-almoço), and a word with no
// English meaning the English words whose table lists it. portuguesepacks and spanishpacks build their meaning packs
// with it; the rules are the Portuguese teachers' (portuguesepacks/REVIEW.md, "P4", decisions D1–D26).
package wiktfill

// Sense is one meaning of a word in one language: its text and its variety label (Lang.Taught, Lang.Other or "").
type Sense struct {
	Gloss, Variety string
}

// Entry is one word of the dictionary being filled. The fill reads its words and meanings and writes the meanings of
// the language it fills (EN or DE) of the entries that had none.
type Entry struct {
	Word, Pos, Key string
	// Spelling is the headword this entry is another spelling of ("" for a full entry): a table line naming it leads
	// to that headword.
	Spelling string
	// Variety is the entry's variety (Lang.Taught, Lang.Other or "").
	Variety string
	// Gender is a noun's gender: m, f, common (a line of either gender names it), or "" when it changes with the
	// meaning.
	Gender string
	EN, DE []Sense
}

func (e *Entry) meanings(lang string) *[]Sense {
	if lang == "de" {
		return &e.DE
	}
	return &e.EN
}

// Guess is a German Wiktionary page joined to the first of several homographs because nothing told them apart: the
// German tables' English words may move its senses to the homograph they mean (Filler.rejoin).
type Guess struct {
	Word, Pos string
	Target    *Entry
	Senses    []Sense
}

// Lang is what the fill knows of the dictionary's language.
type Lang struct {
	// Code is the language code of the translation lines read (pt, es).
	Code string
	// Name is its English name, for messages and the report (Portuguese).
	Name string
	// WordsPack is the language-only pack the entries are of (pt-words), for the report.
	WordsPack string
	// Taught and Other are the variety values of the variety taught and of the other one (PT and BR).
	Taught, Other string
	// TaughtName and OtherName name them in filled.tsv's reasons ("Portugal", "Brazilian").
	TaughtName, OtherName string
	// Variety is the variety a line's or sense's tags give (Taught, Other or "").
	Variety func(tags, raw []string) string
	// Labels are the labels put in front of a meaning of each variety, per meaning language ("Brasilien").
	Labels map[string]map[string]string
	// Masculine and Feminine are the articles a line's gender shows when the entry has no one gender ("(a capital)").
	Masculine, Feminine string
	// Elide, when set, writes an article before a word where the language joins them (French l'arbre); else the two
	// are written with a space.
	Elide func(article, word string) string
	// OtherColumn is the column of fill-checks.tsv that lists the meanings to label as the other variety (brazil).
	OtherColumn string
}

// Filled is the entries the fill gave meanings, in order.
func (f *Filler) Filled() []*Entry { return f.filled }

// Counts is how many words the fill gave meanings, with how many meanings.
func (f *Filler) Counts() (words, senses int) { return f.st.words, f.st.senses }

// articled is an article before a word ("o livro", French "l'arbre").
func (lg Lang) articled(article, word string) string {
	if lg.Elide != nil {
		return lg.Elide(article, word)
	}
	return article + " " + word
}
