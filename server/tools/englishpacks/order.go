package main

// lemmaWeight is how much an entry has to say: its English senses and German and Croatian translation lines.
func lemmaWeight(l *lemma) int { return len(l.senses) + len(l.translations) }

// firstPos is the main part of speech of frequent words whose senses and lines point elsewhere.
var firstPos = map[string]string{
	"well": "adverb", "up": "adverb", "down": "adverb", "off": "adverb", "back": "adverb", "out": "adverb",
	"one": "numeral", "kind": "noun", "help": "verb", "love": "verb", "this": "determiner", "what": "pronoun",
	"over": "preposition", "after": "preposition", "before": "preposition", "since": "conjunction", "as": "conjunction",
	"no": "determiner", "all": "determiner", "much": "determiner", "more": "determiner", "some": "determiner",
	"need": "verb", "must": "verb", "might": "verb", "talk": "verb", "stop": "verb", "show": "verb", "stay": "verb",
	"watch": "verb", "really": "adverb", "even": "adverb", "still": "adverb", "first": "adjective", "name": "noun",
	"phone": "noun", "mine": "pronoun", "inside": "preposition", "yeah": "interjection", "okay": "interjection",
	"uh": "interjection", "nobody": "pronoun",
	"two": "numeral", "three": "numeral", "four": "numeral", "five": "numeral", "six": "numeral", "seven": "numeral",
	"eight": "numeral", "nine": "numeral", "ten": "numeral", "hundred": "numeral", "thousand": "numeral",
	"million": "numeral",
	"pick":    "verb", "wake": "verb", "drive": "verb", "travel": "verb", "lead": "verb", "count": "verb",
	"second": "adjective", "third": "adjective", "fair": "adjective", "single": "adjective", "white": "adjective",
	"red": "adjective", "blue": "adjective", "green": "adjective", "black": "adjective", "best": "adjective",
	"own": "adjective", "past": "adjective", "hero": "noun", "cop": "noun", "ship": "noun", "stuff": "noun",
	"buddy": "noun", "days": "noun", "going": "verb", "please": "interjection", "ok": "interjection",
	"care": "verb", "hope": "verb", "ah": "interjection", "fucking": "adjective", "damn": "interjection",
	"promise": "verb", "trust": "verb", "wonder": "verb",
	"sum": "noun", "fur": "noun", "sufficient": "adjective", "daily": "adjective", "submarine": "noun",
}

// firstPosRank puts firstPos's part of speech first.
func firstPosRank(l *lemma) int {
	if firstPos[l.word] == l.pos {
		return 1
	}
	return 0
}
