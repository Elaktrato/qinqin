// Package exampacks stores exam packs (#659): a collection of practice-exam questions for one level of one language
// (ja-exam-n1 to ja-exam-n5: JLPT N1 to N5, zh-exam-hsk1 to zh-exam-hsk6: HSK 1 to 6, de-exam-a1 to de-exam-b2: CEFR A1
// to B2, ko-exam-topik1 and ko-exam-topik2: the reading parts of TOPIK I and II, es-exam-a1 and es-exam-a2,
// fr-exam-a1 and fr-exam-a2, it-exam-a1 and it-exam-a2, en-exam-a1 and en-exam-a2, ru-exam-a1 and ru-exam-a2: CEFR
// A1 and A2), each tagged with its section,
// question type and the word or grammar lesson it tests, and the paper the level's exam follows (minutes, items per
// question type). The pack's exam.json is stored as imported, like a deck pack; an exam is drawn from it when one is
// started. A reading text and its questions are one item, so they are always drawn together. Format:
// docs/contracts/exam-packs/README.md.
package exampacks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Limits of exam.json (docs/contracts/exam-packs/README.md, "Limits").
const (
	// MaxFileBytes caps exam.json.
	MaxFileBytes = 16 << 20
	// MaxItems caps the items of a pack.
	MaxItems = 20000
	// MaxQuestions caps the questions of one text item.
	MaxQuestions = 10
	// MaxTexts caps the texts of one passage.
	MaxTexts = 4
	// MinBank and MaxBank bound the options of a bank item.
	MinBank             = 3
	MaxBank             = 7
	maxAccept           = 4
	maxStemBytes        = 2000
	maxChoiceBytes      = 1000
	maxExplanationBytes = 4000
	maxTextBytes        = 16000
	maxLabelBytes       = 200
	maxFieldBytes       = 200
	maxInstructionBytes = 1000
)

// Sections in exam order.
const (
	SectionVocab   = "vocab"
	SectionGrammar = "grammar"
	SectionReading = "reading"
	SectionWriting = "writing"
)

// Scorings: how a report scores an exam of the paper (docs/contracts/exam-packs/README.md, "Scores").
const (
	ScoringJLPT = "jlpt"
	ScoringHSK  = "hsk"
	ScoringCEFR = "cefr"
	// ScoringTOPIK: a reading paper scored 0–100 that estimates the TOPIK level reached (TOPIK I: 1–2, TOPIK II: 3–6).
	ScoringTOPIK = "topik"
)

// Shape is how a question type's items are written.
type Shape int

const (
	// ShapeUnderline: one question whose stem underlines one part (__…__).
	ShapeUnderline Shape = iota + 1
	// ShapeGap: one question whose stem holds one gap （　）.
	ShapeGap
	// ShapeWord: one question whose stem is the word whose use is asked.
	ShapeWord
	// ShapeOrder: one question whose stem holds four blanks ＿＿＿, one of them ＿★＿, with the parts' order.
	ShapeOrder
	// ShapeBlanks: a text with numbered blanks [1], [2], … and one question per blank, in order.
	ShapeBlanks
	// ShapeText: a text (or several) with its questions.
	ShapeText
	// ShapeBank: a bank of options and questions that each choose one of them, each option at most once.
	ShapeBank
	// ShapeBankGap: ShapeBank whose stems each hold one gap （　）.
	ShapeBankGap
	// ShapePinyin: one question whose stem holds one gap with the pinyin of the character to write, （yě）; the
	// answer is typed and right when it is one of accept.
	ShapePinyin
	// ShapeBankBlanks: ShapeBank with a text whose numbered blanks [1], [2], … the questions fill in order (sentences
	// into a passage); a question's stem may be empty.
	ShapeBankBlanks
	// ShapeBankOrder: ShapeBank whose options are the parts of a text out of order and whose questions, one per
	// option, take the places 1, 2, … in turn (paragraph order); each option is used once, the bank's own order is
	// not the right one, and a question's stem may be empty.
	ShapeBankOrder
)

// QuestionType is one question type: its section and shape.
type QuestionType struct {
	ID      string
	Section string
	Shape   Shape
	// MinTexts is the fewest texts a passage of the type holds (compare-texts: 2).
	MinTexts int
}

// Types are the question types, in exam order. The Node build (scripts/build-exam-pack.mjs) holds the same list.
var Types = []QuestionType{
	{ID: "kanji-reading", Section: SectionVocab, Shape: ShapeUnderline},
	{ID: "orthography", Section: SectionVocab, Shape: ShapeUnderline},
	{ID: "word-formation", Section: SectionVocab, Shape: ShapeGap},
	{ID: "context", Section: SectionVocab, Shape: ShapeGap},
	{ID: "paraphrase", Section: SectionVocab, Shape: ShapeUnderline},
	{ID: "usage", Section: SectionVocab, Shape: ShapeWord},
	{ID: "grammar-form", Section: SectionGrammar, Shape: ShapeGap},
	{ID: "sentence-order", Section: SectionGrammar, Shape: ShapeOrder},
	{ID: "text-grammar", Section: SectionGrammar, Shape: ShapeBlanks, MinTexts: 1},
	{ID: "short-text", Section: SectionReading, Shape: ShapeText, MinTexts: 1},
	{ID: "medium-text", Section: SectionReading, Shape: ShapeText, MinTexts: 1},
	{ID: "long-text", Section: SectionReading, Shape: ShapeText, MinTexts: 1},
	{ID: "compare-texts", Section: SectionReading, Shape: ShapeText, MinTexts: 2},
	{ID: "opinion-text", Section: SectionReading, Shape: ShapeText, MinTexts: 1},
	{ID: "info-search", Section: SectionReading, Shape: ShapeText, MinTexts: 1},
	{ID: "match-reply", Section: SectionReading, Shape: ShapeBank},
	{ID: "word-bank", Section: SectionReading, Shape: ShapeBankGap},
	{ID: "passage-sentences", Section: SectionReading, Shape: ShapeBankBlanks, MinTexts: 1},
	{ID: "cloze", Section: SectionReading, Shape: ShapeBlanks, MinTexts: 1},
	{ID: "paragraph-order", Section: SectionReading, Shape: ShapeBankOrder},
	{ID: "match-texts", Section: SectionReading, Shape: ShapeBank},
	{ID: "write-character", Section: SectionWriting, Shape: ShapePinyin},
	// The TOPIK types (reading only; the paper sets their order).
	{ID: "topic", Section: SectionReading, Shape: ShapeText, MinTexts: 1},
	{ID: "blank", Section: SectionReading, Shape: ShapeGap},
	{ID: "similar-meaning", Section: SectionReading, Shape: ShapeUnderline},
	{ID: "main-idea", Section: SectionReading, Shape: ShapeText, MinTexts: 1},
	{ID: "sentence-sequence", Section: SectionReading, Shape: ShapeText, MinTexts: 1},
	{ID: "insert-sentence", Section: SectionReading, Shape: ShapeText, MinTexts: 1},
	{ID: "headline", Section: SectionReading, Shape: ShapeText, MinTexts: 1},
	{ID: "cloze-long", Section: SectionReading, Shape: ShapeBlanks, MinTexts: 1},
}

// TypeOf returns the question type id.
func TypeOf(id string) (QuestionType, bool) {
	for _, t := range Types {
		if t.ID == id {
			return t, true
		}
	}
	return QuestionType{}, false
}

// IsText reports whether items of the shape are text items (a passage with questions).
func (s Shape) IsText() bool { return s == ShapeBlanks || s == ShapeText }

// IsBank reports whether items of the shape are bank items (options and the questions that choose from them).
func (s Shape) IsBank() bool {
	return s == ShapeBank || s == ShapeBankGap || s == ShapeBankBlanks || s == ShapeBankOrder
}

var (
	languageRe = regexp.MustCompile(`^[a-z]{2,3}$`)
	levelRe    = regexp.MustCompile(`^[a-z0-9]{1,8}$`)
	textLang   = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})?$`)
	grammarRef = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}:[a-z0-9][a-z0-9-]{0,127}$`)
	underline  = regexp.MustCompile(`__([^_]+?)__`)
	gapRe      = regexp.MustCompile(`（[ 　]*）`)
	blankRe    = regexp.MustCompile(`＿＿＿|＿★＿`)
	numberedRe = regexp.MustCompile(`\[(\d+)\]`)
	pinyinGap  = regexp.MustCompile(`（[A-Za-zÜüĀāÁáǍǎÀàĒēÉéĚěÈèĪīÍíǏǐÌìŌōÓóǑǒÒòŪūÚúǓǔÙùǕǖǗǘǙǚǛǜ ]+）`)
)

// Text is one text of a passage; Label names it when the passage holds several ("A", "B").
type Text struct {
	Label string `json:"label,omitempty"`
	Text  string `json:"text"`
}

// Passage is the text (or texts) a text item's questions are about.
type Passage struct {
	Texts []Text `json:"texts"`
}

// Word is the dictionary word a question tests: its written form and, optionally, its reading.
type Word struct {
	Form    string `json:"form"`
	Reading string `json:"reading,omitempty"`
}

// Tests is what a question tests: a dictionary word or a grammar lesson ("ja-grammar:n1-…"), at most one.
type Tests struct {
	Word    *Word  `json:"word,omitempty"`
	Grammar string `json:"grammar,omitempty"`
}

// Question is one question: its stem, three or four choices, the answer (the right choice's index), an explanation
// per language ("en" required) and what it tests. Order is a sentence-order question's parts in their right order.
// A bank item's question has no choices (it chooses from the bank); a write-character question has none and no
// answer, but the typed answers it accepts.
type Question struct {
	ID          string            `json:"id"`
	Stem        string            `json:"stem"`
	Choices     []string          `json:"choices,omitempty"`
	Answer      *int              `json:"answer,omitempty"`
	Order       []int             `json:"order,omitempty"`
	Accept      []string          `json:"accept,omitempty"`
	Explanation map[string]string `json:"explanation"`
	Tests       *Tests            `json:"tests,omitempty"`
}

// Item is one unit an exam draws: a single question (Question's fields at the top), a text item (Passage with
// its Questions) or a bank item (Bank with its Questions).
type Item struct {
	ID      string `json:"id"`
	Section string `json:"section"`
	Type    string `json:"type"`
	// A single question's fields.
	Stem        string            `json:"stem,omitempty"`
	Choices     []string          `json:"choices,omitempty"`
	Answer      *int              `json:"answer,omitempty"`
	Order       []int             `json:"order,omitempty"`
	Accept      []string          `json:"accept,omitempty"`
	Explanation map[string]string `json:"explanation,omitempty"`
	Tests       *Tests            `json:"tests,omitempty"`
	// A text item's fields.
	Passage *Passage `json:"passage,omitempty"`
	// A bank item's options.
	Bank      []string   `json:"bank,omitempty"`
	Questions []Question `json:"questions,omitempty"`
}

// QuestionsOf returns the questions of an item: itself as one question, or its text's questions.
func (it Item) QuestionsOf() []Question {
	if it.Passage != nil || it.Bank != nil {
		return it.Questions
	}
	return []Question{{ID: it.ID, Stem: it.Stem, Choices: it.Choices, Answer: it.Answer, Order: it.Order,
		Accept: it.Accept, Explanation: it.Explanation, Tests: it.Tests}}
}

// PaperType is one question type of the paper: how many items a full and a short exam draw, and the instruction
// the paper prints above it, per language (the studied language's required, e.g. "ja").
type PaperType struct {
	Type        string            `json:"type"`
	Items       int               `json:"items"`
	Short       int               `json:"short"`
	Instruction map[string]string `json:"instruction"`
}

// Paper is the exam a level follows: the full exam's and the short exam's minutes, its question types in order, how
// it is scored ("jlpt", the default when absent, "hsk", "cefr" or "topik") and how many choices its questions offer (4, the default
// when absent, or 3; a sentence-order question always has 4). Absent and empty differ: an empty value is refused.
type Paper struct {
	Scoring      *string     `json:"scoring,omitempty"`
	Choices      *int        `json:"choices,omitempty"`
	Pinyin       *bool       `json:"pinyin,omitempty"`
	Minutes      int         `json:"minutes"`
	ShortMinutes int         `json:"shortMinutes"`
	Types        []PaperType `json:"types"`
}

// File is a parsed exam.json.
type File struct {
	Version  int    `json:"version"`
	Language string `json:"language"`
	Level    string `json:"level"`
	Paper    Paper  `json:"paper"`
	Items    []Item `json:"items"`
}

// Parse reads and checks exam.json (docs/contracts/exam-packs/README.md): version 1, the paper, and every item
// by the rules of its question type; unknown members, members in another letter case and null members are refused.
func Parse(raw []byte) (*File, error) {
	if len(raw) > MaxFileBytes {
		return nil, errors.New("exam: exam.json is larger than 16 MiB")
	}
	if !utf8.Valid(raw) {
		return nil, errors.New("exam: exam.json is not UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var f File
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("exam: %v", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("exam: data after the exam")
	}
	if err := strictMembers(raw, reflect.TypeFor[File]()); err != nil {
		return nil, fmt.Errorf("exam: %w", err)
	}
	if err := f.check(); err != nil {
		return nil, fmt.Errorf("exam: %w", err)
	}
	return &f, nil
}

func (f *File) check() error {
	if f.Version != 1 {
		return fmt.Errorf("version %d, want 1", f.Version)
	}
	if !languageRe.MatchString(f.Language) {
		return fmt.Errorf("language %q", f.Language)
	}
	if !levelRe.MatchString(f.Level) {
		return fmt.Errorf("level %q is not 1 to 8 of a-z and 0-9", f.Level)
	}
	if err := f.Paper.check(f.Language); err != nil {
		return fmt.Errorf("paper: %w", err)
	}
	if len(f.Items) > MaxItems {
		return fmt.Errorf("%d items, at most %d", len(f.Items), MaxItems)
	}
	seen := map[string]bool{}
	for i := range f.Items {
		it := &f.Items[i]
		if err := CheckItem(*it, f.Level, f.Paper.ChoicesOf()); err != nil {
			return fmt.Errorf("item %d (%s): %w", i+1, it.ID, err)
		}
		if err := CheckPinyin(*it, f.Paper.PinyinOf()); err != nil {
			return fmt.Errorf("item %d (%s): %w", i+1, it.ID, err)
		}
		for _, id := range append([]string{it.ID}, questionIDs(*it)...) {
			if seen[id] {
				return fmt.Errorf("id %s twice", id)
			}
			seen[id] = true
		}
	}
	return nil
}

func questionIDs(it Item) []string {
	if it.Passage == nil && it.Bank == nil {
		return nil
	}
	ids := make([]string, len(it.Questions))
	for i, q := range it.Questions {
		ids[i] = q.ID
	}
	return ids
}

// sectionOrder is the order of the sections on a paper; a paper keeps each section's types together in this order.
var sectionOrder = map[string]int{SectionVocab: 0, SectionGrammar: 1, SectionReading: 2, SectionWriting: 3}

// ScoringOf is how the paper is scored: ScoringJLPT unless it says otherwise.
func (p Paper) ScoringOf() string {
	if p.Scoring == nil {
		return ScoringJLPT
	}
	return *p.Scoring
}

// ChoicesOf is how many choices the paper's choice questions offer: 4 unless it says otherwise.
func (p Paper) ChoicesOf() int {
	if p.Choices == nil {
		return 4
	}
	return *p.Choices
}

func (p Paper) check(language string) error {
	if p.Minutes < 1 || p.Minutes > 300 || p.ShortMinutes < 1 || p.ShortMinutes > p.Minutes {
		return fmt.Errorf("minutes %d and short %d: want 1 to 300, the short exam no longer", p.Minutes, p.ShortMinutes)
	}
	if s := p.ScoringOf(); s != ScoringJLPT && s != ScoringHSK && s != ScoringCEFR && s != ScoringTOPIK {
		return fmt.Errorf("scoring %q, want jlpt, hsk, cefr or topik", s)
	}
	if c := p.ChoicesOf(); c != 3 && c != 4 {
		return fmt.Errorf("choices %d, want 3 or 4", c)
	}
	if p.PinyinOf() && p.ScoringOf() != ScoringHSK {
		return errors.New("pinyin belongs to an hsk paper")
	}
	if len(p.Types) == 0 {
		return errors.New("no question types")
	}
	seen := map[string]bool{}
	last := 0
	for _, pt := range p.Types {
		t, ok := TypeOf(pt.Type)
		if !ok {
			return fmt.Errorf("unknown question type %q", pt.Type)
		}
		// The HSK scores reading and writing, the JLPT language knowledge and reading, a CEFR paper vocabulary,
		// grammar and reading, the TOPIK practice exam reading only (its writing is free writing): no other section is
		// scored.
		hskSection := t.Section == SectionReading || t.Section == SectionWriting
		if p.ScoringOf() == ScoringHSK && !hskSection || p.ScoringOf() != ScoringHSK && t.Section == SectionWriting ||
			p.ScoringOf() == ScoringTOPIK && t.Section != SectionReading {
			return fmt.Errorf("%s: a %s paper has no %s section", pt.Type, p.ScoringOf(), t.Section)
		}
		if sectionOrder[t.Section] < last {
			return fmt.Errorf("%s: the %s section comes before the ones above it", pt.Type, t.Section)
		}
		last = sectionOrder[t.Section]
		if seen[pt.Type] {
			return fmt.Errorf("%s: twice", pt.Type)
		}
		seen[pt.Type] = true
		if pt.Items < 1 || pt.Items > 100 || pt.Short < 0 || pt.Short > pt.Items {
			return fmt.Errorf("%s: %d items and %d in the short exam: want 1 to 100, the short exam no more", pt.Type, pt.Items, pt.Short)
		}
		if pt.Instruction[language] == "" {
			return fmt.Errorf("%s: no instruction in %s", pt.Type, language)
		}
		if err := checkTexts(pt.Instruction, maxInstructionBytes); err != nil {
			return fmt.Errorf("%s: instruction: %w", pt.Type, err)
		}
	}
	return nil
}

// CheckItem checks one item of a pack of the level by the rules of its question type; choices is how many choices
// the paper's questions offer (0: 4).
func CheckItem(it Item, level string, choices int) error {
	if choices == 0 {
		choices = 4
	}
	t, ok := TypeOf(it.Type)
	if !ok {
		return fmt.Errorf("unknown type %q", it.Type)
	}
	if it.Section != t.Section {
		return fmt.Errorf("section %q, a %s item is in %s", it.Section, t.ID, t.Section)
	}
	if !itemID(level, t.ID).MatchString(it.ID) {
		return fmt.Errorf("id %q, want %s-%s-0001 and on", it.ID, level, t.ID)
	}
	if !t.Shape.IsText() && !t.Shape.IsBank() {
		if it.Passage != nil || it.Bank != nil || it.Questions != nil {
			return fmt.Errorf("a %s item is one question: no passage, bank or questions", t.ID)
		}
		return checkQuestion(it.QuestionsOf()[0], t, nil, choices)
	}
	if it.Stem != "" || it.Choices != nil || it.Answer != nil || it.Order != nil || it.Accept != nil ||
		it.Explanation != nil || it.Tests != nil {
		return fmt.Errorf("a %s item holds questions: its question fields go in questions", t.ID)
	}
	if t.Shape.IsBank() {
		return checkBankItem(it, t, choices)
	}
	if it.Bank != nil {
		return fmt.Errorf("a %s item has no bank", t.ID)
	}
	if it.Passage == nil {
		return errors.New("no passage")
	}
	if err := it.Passage.check(t); err != nil {
		return fmt.Errorf("passage: %w", err)
	}
	if len(it.Questions) == 0 || len(it.Questions) > MaxQuestions {
		return fmt.Errorf("%d questions, want 1 to %d", len(it.Questions), MaxQuestions)
	}
	if t.Shape == ShapeBlanks {
		if err := checkBlanks(it); err != nil {
			return err
		}
	}
	for i, q := range it.Questions {
		if q.ID != it.ID+"-"+strconv.Itoa(i+1) {
			return fmt.Errorf("question %d: id %q, want %s-%d", i+1, q.ID, it.ID, i+1)
		}
		if err := checkQuestion(q, t, &it, choices); err != nil {
			return fmt.Errorf("question %s: %w", q.ID, err)
		}
	}
	return nil
}

// checkBlanks: the item's texts number their blanks [1], [2], … in order, one per question.
func checkBlanks(it Item) error {
	var nums []int
	for _, tx := range it.Passage.Texts {
		for _, m := range numberedRe.FindAllStringSubmatch(tx.Text, -1) {
			n, _ := strconv.Atoi(m[1])
			nums = append(nums, n)
		}
	}
	if len(nums) != len(it.Questions) {
		return fmt.Errorf("%d blanks [n] in the text, %d questions: one question per blank", len(nums), len(it.Questions))
	}
	for i, n := range nums {
		if n != i+1 {
			return fmt.Errorf("the blanks are numbered %v, want [1], [2], … in order", nums)
		}
	}
	return nil
}

// checkBankItem checks a bank item: 3 to 7 different options, and 1 to 10 questions (no more than options), each
// choosing a different option; a passage-sentences item also has a text whose blanks the questions fill; a
// paragraph-order item has one question per option, the places in turn, and its bank is not already in order.
func checkBankItem(it Item, t QuestionType, choices int) error {
	if t.Shape == ShapeBankBlanks {
		if it.Passage == nil {
			return errors.New("no passage")
		}
		if err := it.Passage.check(t); err != nil {
			return fmt.Errorf("passage: %w", err)
		}
		if err := checkBlanks(it); err != nil {
			return err
		}
	} else if it.Passage != nil {
		return fmt.Errorf("a %s item has no passage", t.ID)
	}
	if len(it.Bank) < MinBank || len(it.Bank) > MaxBank {
		return fmt.Errorf("%d bank options, want %d to %d", len(it.Bank), MinBank, MaxBank)
	}
	if err := checkOptions(it.Bank, "bank option"); err != nil {
		return err
	}
	if len(it.Questions) == 0 || len(it.Questions) > MaxQuestions || len(it.Questions) > len(it.Bank) {
		return fmt.Errorf("%d questions, want 1 to %d and no more than the bank's options", len(it.Questions), MaxQuestions)
	}
	if t.Shape == ShapeBankOrder && len(it.Questions) != len(it.Bank) {
		return fmt.Errorf("%d questions for %d bank options: one place per option", len(it.Questions), len(it.Bank))
	}
	used := map[int]bool{}
	inOrder := true
	for i, q := range it.Questions {
		if q.ID != it.ID+"-"+strconv.Itoa(i+1) {
			return fmt.Errorf("question %d: id %q, want %s-%d", i+1, q.ID, it.ID, i+1)
		}
		if err := checkQuestion(q, t, &it, choices); err != nil {
			return fmt.Errorf("question %s: %w", q.ID, err)
		}
		if used[*q.Answer] {
			return fmt.Errorf("question %s: bank option %d is the answer of two questions", q.ID, *q.Answer+1)
		}
		used[*q.Answer] = true
		inOrder = inOrder && *q.Answer == i
	}
	if t.Shape == ShapeBankOrder && inOrder {
		return errors.New("the bank is already in the right order")
	}
	return nil
}

func checkOptions(options []string, what string) error {
	seen := map[string]bool{}
	for i, c := range options {
		c = strings.TrimSpace(c)
		if c == "" || len(c) > maxChoiceBytes {
			return fmt.Errorf("%s %d is empty or longer than %d bytes", what, i+1, maxChoiceBytes)
		}
		if seen[c] {
			return fmt.Errorf("%s %q twice", what, c)
		}
		seen[c] = true
	}
	return nil
}

func itemID(level, typ string) *regexp.Regexp {
	return regexp.MustCompile(`^` + regexp.QuoteMeta(level) + `-` + regexp.QuoteMeta(typ) + `-[0-9]{4,6}$`)
}

func checkQuestion(q Question, t QuestionType, parent *Item, choices int) error {
	if len(q.Stem) > maxStemBytes {
		return fmt.Errorf("stem longer than %d bytes", maxStemBytes)
	}
	stem := strings.TrimSpace(q.Stem)
	if stem == "" && t.Shape != ShapeBlanks && t.Shape != ShapeBankBlanks && t.Shape != ShapeBankOrder {
		return errors.New("no stem")
	}
	switch t.Shape {
	case ShapeBankGap:
		if n := len(gapRe.FindAllString(stem, -1)); n != 1 {
			return fmt.Errorf("the stem holds %d gaps （　）, want 1", n)
		}
	case ShapePinyin:
		if n := len(pinyinGap.FindAllString(stem, -1)); n != 1 {
			return fmt.Errorf("the stem holds %d gaps with pinyin （…）, want 1", n)
		}
	case ShapeUnderline:
		if n := len(underline.FindAllString(stem, -1)); n != 1 {
			return fmt.Errorf("the stem underlines %d parts with __…__, want 1", n)
		}
	case ShapeGap:
		if n := len(gapRe.FindAllString(stem, -1)); n != 1 {
			return fmt.Errorf("the stem holds %d gaps （　）, want 1", n)
		}
	case ShapeOrder:
		blanks := blankRe.FindAllString(stem, -1)
		star := -1
		for i, b := range blanks {
			if b == "＿★＿" {
				if star >= 0 {
					return errors.New("two ★ blanks")
				}
				star = i
			}
		}
		if len(blanks) != 4 || star < 0 {
			return fmt.Errorf("the stem holds %d blanks ＿＿＿ / ＿★＿, want 4 with one ★", len(blanks))
		}
		if !isPermutation(q.Order) {
			return fmt.Errorf("order %v is not the four choice numbers 0–3, each once", q.Order)
		}
		if q.Answer != nil && *q.Answer != q.Order[star] {
			return fmt.Errorf("answer %d, but order puts choice %d in the ★ blank", *q.Answer, q.Order[star])
		}
	}
	if t.Shape != ShapeOrder && q.Order != nil {
		return errors.New("order belongs to sentence-order questions only")
	}
	if t.Shape != ShapePinyin && q.Accept != nil {
		return errors.New("accept belongs to write-character questions only")
	}
	switch {
	case t.Shape == ShapePinyin:
		if q.Choices != nil || q.Answer != nil {
			return errors.New("a write-character question has no choices or answer, but accept")
		}
		if len(q.Accept) == 0 || len(q.Accept) > maxAccept {
			return fmt.Errorf("%d accepted answers, want 1 to %d", len(q.Accept), maxAccept)
		}
		for i, a := range q.Accept {
			if strings.TrimSpace(a) != a || a == "" || len(a) > maxFieldBytes {
				return fmt.Errorf("accepted answer %d is empty, has spaces around it or is longer than %d bytes", i+1, maxFieldBytes)
			}
		}
	case t.Shape.IsBank():
		if q.Choices != nil {
			return errors.New("a bank question has no choices: it chooses from the bank")
		}
		if q.Answer == nil || *q.Answer < 0 || *q.Answer >= len(parent.Bank) {
			return fmt.Errorf("answer is not a bank option, 0 to %d", len(parent.Bank)-1)
		}
	default:
		want := choices
		if t.Shape == ShapeOrder {
			want = 4
		}
		if len(q.Choices) != want {
			return fmt.Errorf("%d choices, want %d", len(q.Choices), want)
		}
		if err := checkOptions(q.Choices, "choice"); err != nil {
			return err
		}
		if q.Answer == nil || *q.Answer < 0 || *q.Answer >= len(q.Choices) {
			return fmt.Errorf("answer is not a choice, 0 to %d", len(q.Choices)-1)
		}
	}
	if q.Explanation["en"] == "" {
		return errors.New("no explanation in en")
	}
	if err := checkTexts(q.Explanation, maxExplanationBytes); err != nil {
		return fmt.Errorf("explanation: %w", err)
	}
	if q.Tests != nil {
		switch {
		case q.Tests.Word != nil && q.Tests.Grammar != "":
			return errors.New("tests names a word and a grammar lesson: one at most")
		case q.Tests.Word != nil:
			w := q.Tests.Word
			if strings.TrimSpace(w.Form) == "" || len(w.Form) > maxFieldBytes || len(w.Reading) > maxFieldBytes {
				return fmt.Errorf("tests.word needs a form of at most %d bytes", maxFieldBytes)
			}
		case q.Tests.Grammar != "":
			if !grammarRef.MatchString(q.Tests.Grammar) {
				return fmt.Errorf("tests.grammar %q is not <pack>:<lesson>", q.Tests.Grammar)
			}
		default:
			return errors.New("tests is empty: leave it out")
		}
	}
	return nil
}

func isPermutation(order []int) bool {
	if len(order) != 4 {
		return false
	}
	seen := [4]bool{}
	for _, n := range order {
		if n < 0 || n > 3 || seen[n] {
			return false
		}
		seen[n] = true
	}
	return true
}

func (p *Passage) check(t QuestionType) error {
	if len(p.Texts) < t.MinTexts || len(p.Texts) > MaxTexts {
		return fmt.Errorf("%d texts, a %s passage holds %d to %d", len(p.Texts), t.ID, t.MinTexts, MaxTexts)
	}
	labels := map[string]bool{}
	for i, tx := range p.Texts {
		if strings.TrimSpace(tx.Text) == "" || len(tx.Text) > maxTextBytes {
			return fmt.Errorf("text %d is empty or longer than %d bytes", i+1, maxTextBytes)
		}
		if len(p.Texts) > 1 {
			if strings.TrimSpace(tx.Label) == "" || len(tx.Label) > maxLabelBytes || labels[tx.Label] {
				return fmt.Errorf("text %d: several texts each need their own label", i+1)
			}
			labels[tx.Label] = true
		} else if len(tx.Label) > maxLabelBytes {
			return fmt.Errorf("text %d: label longer than %d bytes", i+1, maxLabelBytes)
		}
	}
	return nil
}

func checkTexts(m map[string]string, maxBytes int) error {
	for k, v := range m {
		if !textLang.MatchString(k) {
			return fmt.Errorf("unknown language %q", k)
		}
		if strings.TrimSpace(v) == "" || len(v) > maxBytes {
			return fmt.Errorf("%s is empty or longer than %d bytes", k, maxBytes)
		}
	}
	return nil
}
