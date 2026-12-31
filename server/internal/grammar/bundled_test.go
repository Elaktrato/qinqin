package grammar_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/dbtest"
	"qinqin/internal/grammar"
	"qinqin/internal/pack"

	"golang.org/x/text/unicode/norm"
)

// TestBundledGrammarPack checks the committed zh-grammar pack: it passes the
// validator, has the seven levels and the planned size, every example makes a
// cloze, and the pack imports and reads back through the store.
func TestBundledGrammarPack(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "plugins", "data", "zh-grammar")
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pk.Manifest.ID != "zh-grammar" || !strings.HasPrefix(pk.Manifest.License, "CC-BY-SA-4.0") {
		t.Fatalf("manifest: %+v", pk.Manifest)
	}
	data, err := grammar.ReadData(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Levels) != 7 {
		t.Fatalf("levels = %d, want 7", len(data.Levels))
	}
	if len(data.Lessons) < 300 || len(data.Lessons) > 500 {
		t.Fatalf("lessons = %d, want 300..500", len(data.Lessons))
	}
	perLevel := map[string]int{}
	for _, l := range data.Lessons {
		perLevel[l.Level]++
	}
	for _, id := range []string{"hsk-1", "hsk-2", "hsk-3", "hsk-4", "hsk-5", "hsk-6", "hsk-7-9"} {
		if perLevel[id] == 0 {
			t.Errorf("level %s has no lessons", id)
		}
	}
	for _, l := range data.Lessons {
		if n := len(l.Examples); n < 4 || n > 8 {
			t.Errorf("%s: %d examples, want 4..8", l.ID, n)
		}
		for _, e := range l.Examples {
			if e.Reading == "" || e.Translation == "" || e.Focus == "" || len(e.Distractors) < 2 {
				t.Errorf("%s: incomplete example", e.ID)
			}
			if n := strings.Count(e.Text, e.Focus); n != 1 {
				t.Errorf("%s: focus %q occurs %d times, want 1", e.ID, e.Focus, n)
			}
			seen := map[string]bool{}
			for _, d := range e.Distractors {
				if d == e.Focus || seen[d] {
					t.Errorf("%s: bad distractor %q", e.ID, d)
				}
				seen[d] = true
			}
		}
	}
	// The tutor-reviewed examples with a second legal order skip the
	// word-order exercise; every other example keeps it.
	noOrder := map[string]bool{}
	for _, l := range data.Lessons {
		for _, e := range l.Examples {
			noOrder[e.ID] = e.NoOrder
		}
	}
	flagged := []string{
		"hsk1-negation-1", "hsk1-negation-2", "hsk1-negation-5",
		"hsk1-separable-verbs-1", "hsk1-zai-preposition-4", "hsk1-adverbial-2",
		"hsk1-zai-again-2", "hsk1-time-expressions-3", "hsk1-time-expressions-4",
		"hsk1-he-conjunction-1", "hsk1-he-conjunction-2", "hsk1-he-conjunction-3",
		"hsk1-he-conjunction-4", "hsk1-he-dui-1", "hsk1-he-dui-3", "hsk1-he-dui-5",
		"hsk1-phrase-types-1", "hsk1-serial-verbs-5", "hsk1-coordinate-clauses-5",
		"hsk1-dou-3",
	}
	for _, id := range flagged {
		if !noOrder[id] {
			t.Errorf("%s: want NoOrder true", id)
		}
	}
	sample := []string{"hsk1-negation-3", "hsk1-negation-4", "hsk1-he-dui-2", "hsk1-he-dui-4", "hsk1-adverbial-1"}
	for _, id := range sample {
		if noOrder[id] {
			t.Errorf("%s: want NoOrder false", id)
		}
	}
	sqlDB := dbtest.Open(t)
	ctx := t.Context()
	if _, err := grammar.Import(ctx, sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	packs, err := grammar.ListPacks(ctx, sqlDB, "zh")
	if err != nil || len(packs) != 1 || packs[0].PackID != "zh-grammar" {
		t.Fatalf("ListPacks = %+v, %v", packs, err)
	}
	if len(packs[0].Lessons) != len(data.Lessons) {
		t.Fatalf("imported %d lessons, want %d", len(packs[0].Lessons), len(data.Lessons))
	}
	for _, summary := range packs[0].Lessons {
		if _, err := grammar.LessonByID(ctx, sqlDB, "zh-grammar", summary.ID); err != nil {
			t.Errorf("LessonByID(%s): %v", summary.ID, err)
		}
	}
}

// TestBundledGermanGrammarPack checks the committed German packs, de-grammar-hr
// (explained in Croatian) and de-grammar-en (the same lessons explained in
// English): the manifest, the four CEFR levels without a badge, 100–200 lessons
// with every level populated, examples with no reading and a whole-word cloze,
// and the import.
func TestBundledGermanGrammarPack(t *testing.T) {
	for _, id := range []string{"de-grammar-hr", "de-grammar-en"} {
		t.Run(id, func(t *testing.T) { checkBundledGermanGrammarPack(t, id) })
	}
}

func checkBundledGermanGrammarPack(t *testing.T, id string) {
	dir := filepath.Join("..", "..", "..", "plugins", "data", id)
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pk.Manifest.ID != id || pk.Manifest.Language != "de" || pk.Manifest.License != "CC-BY-SA-4.0" {
		t.Fatalf("manifest: %+v", pk.Manifest)
	}
	data, err := grammar.ReadData(dir)
	if err != nil {
		t.Fatal(err)
	}
	var levels []string
	for _, l := range data.Levels {
		levels = append(levels, l.ID)
		if len(l.SchemeLevels) != 0 {
			t.Errorf("level %s: scheme levels %+v, want none (no German levels pack)", l.ID, l.SchemeLevels)
		}
	}
	if strings.Join(levels, ",") != "a1,a2,b1,b2" {
		t.Fatalf("levels = %v, want a1..b2", levels)
	}
	if len(data.Lessons) < 100 || len(data.Lessons) > 200 {
		t.Fatalf("lessons = %d, want 100..200", len(data.Lessons))
	}
	perLevel := map[string]int{}
	wordChar := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	for _, l := range data.Lessons {
		perLevel[l.Level]++
		if n := len(l.Examples); n < 4 || n > 8 {
			t.Errorf("%s: %d examples, want 4..8", l.ID, n)
		}
		for _, e := range l.Examples {
			if e.Reading != "" || e.Translation == "" || e.Focus == "" || len(e.Distractors) < 2 {
				t.Errorf("%s: want no reading, a translation, a focus and 2+ distractors", e.ID)
			}
			at := strings.Index(e.Text, e.Focus)
			if strings.Count(e.Text, e.Focus) != 1 {
				t.Errorf("%s: focus %q occurs %d times, want 1", e.ID, e.Focus, strings.Count(e.Text, e.Focus))
				continue
			}
			before, _ := utf8.DecodeLastRuneInString(e.Text[:at])
			after, _ := utf8.DecodeRuneInString(e.Text[at+len(e.Focus):])
			if wordChar(before) || wordChar(after) {
				t.Errorf("%s: focus %q is part of a word", e.ID, e.Focus)
			}
		}
	}
	for _, id := range levels {
		if perLevel[id] == 0 {
			t.Errorf("level %s has no lessons", id)
		}
	}
	sqlDB := dbtest.Open(t)
	ctx := t.Context()
	if _, err := grammar.Import(ctx, sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	packs, err := grammar.ListPacks(ctx, sqlDB, "de")
	if err != nil || len(packs) != 1 || len(packs[0].Lessons) != len(data.Lessons) {
		t.Fatalf("ListPacks = %+v, %v", packs, err)
	}
}

// TestBundledGermanGrammarTwins (#766): de-grammar-en translates de-grammar-hr: the same levels and lessons in the
// same order, neither naming the other as sameAs, and every example's German (text, gap, wrong choices, word order)
// the same, so a fix to one pack's German goes into the other.
func TestBundledGermanGrammarTwins(t *testing.T) {
	read := func(id string) grammar.Data {
		data, err := grammar.ReadData(filepath.Join("..", "..", "..", "plugins", "data", id))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	hr, en := read("de-grammar-hr"), read("de-grammar-en")
	if len(hr.Levels) != len(en.Levels) || len(hr.Lessons) != len(en.Lessons) {
		t.Fatalf("levels %d/%d, lessons %d/%d", len(hr.Levels), len(en.Levels), len(hr.Lessons), len(en.Lessons))
	}
	for i, l := range en.Lessons {
		h := hr.Lessons[i]
		if l.ID != h.ID || l.Level != h.Level || len(l.Examples) != len(h.Examples) {
			t.Errorf("lesson %d: de-grammar-en %s (%s), de-grammar-hr %s (%s)", i, l.ID, l.Level, h.ID, h.Level)
			continue
		}
		if len(l.SameAs) != 0 || len(h.SameAs) != 0 {
			t.Errorf("%s: sameAs %v / %v, want none", l.ID, l.SameAs, h.SameAs)
		}
		for j, e := range l.Examples {
			g := h.Examples[j]
			if e.ID != g.ID || e.Text != g.Text || e.Focus != g.Focus || !slices.Equal(e.Distractors, g.Distractors) || e.NoOrder != g.NoOrder {
				t.Errorf("%s: the German differs between the packs", e.ID)
			}
		}
	}
}

// TestBundledJapaneseGrammarPack checks the committed ja-grammar pack: the
// manifest, the five levels, 250–500 lessons with every level populated,
// every example's reading and cloze, and the import.
func TestBundledJapaneseGrammarPack(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "plugins", "data", "ja-grammar")
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pk.Manifest.ID != "ja-grammar" || pk.Manifest.Language != "ja" || pk.Manifest.License != "CC-BY-SA-4.0" {
		t.Fatalf("manifest: %+v", pk.Manifest)
	}
	data, err := grammar.ReadData(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Levels) != 5 {
		t.Fatalf("levels = %d, want 5", len(data.Levels))
	}
	if len(data.Lessons) < 250 || len(data.Lessons) > 500 {
		t.Fatalf("lessons = %d, want 250..500", len(data.Lessons))
	}
	perLevel := map[string]int{}
	for _, l := range data.Lessons {
		perLevel[l.Level]++
		if n := len(l.Examples); n < 4 || n > 8 {
			t.Errorf("%s: %d examples, want 4..8", l.ID, n)
		}
		for _, e := range l.Examples {
			if e.Reading == "" || e.Translation == "" || e.Focus == "" || len(e.Distractors) < 2 {
				t.Errorf("%s: incomplete example", e.ID)
			}
			if n := strings.Count(e.Text, e.Focus); n != 1 {
				t.Errorf("%s: focus %q occurs %d times, want 1", e.ID, e.Focus, n)
			}
		}
	}
	for _, id := range []string{"n5", "n4", "n3", "n2", "n1"} {
		if perLevel[id] == 0 {
			t.Errorf("level %s has no lessons", id)
		}
	}
	sqlDB := dbtest.Open(t)
	ctx := t.Context()
	if _, err := grammar.Import(ctx, sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	packs, err := grammar.ListPacks(ctx, sqlDB, "ja")
	if err != nil || len(packs) != 1 || packs[0].PackID != "ja-grammar" {
		t.Fatalf("ListPacks = %+v, %v", packs, err)
	}
	if len(packs[0].Lessons) != len(data.Lessons) {
		t.Fatalf("imported %d lessons, want %d", len(packs[0].Lessons), len(data.Lessons))
	}
}

// TestBundledOpenJLPTGrammarPack checks the committed ja-grammar-openjlpt
// pack (OpenJLPT plan, Task B): the CC BY-SA manifest, OpenJLPT's 526 points
// by level, readings on every example with kanji, no invented exercise
// answers, every sameAs naming a ja-grammar lesson, and both packs imported
// together relating the shared points in both directions.
func TestBundledOpenJLPTGrammarPack(t *testing.T) {
	root := filepath.Join("..", "..", "..", "plugins", "data")
	dir := filepath.Join(root, "ja-grammar-openjlpt")
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := pk.Manifest
	if m.ID != "ja-grammar-openjlpt" || m.Language != "ja" || m.License != "CC-BY-SA-4.0" || m.Version != "openjlpt@0d1d341" {
		t.Fatalf("manifest: %+v", m)
	}
	data, err := grammar.ReadData(dir)
	if err != nil {
		t.Fatal(err)
	}
	ja, err := grammar.ReadData(filepath.Join(root, "ja-grammar"))
	if err != nil {
		t.Fatal(err)
	}
	jaIDs := map[string]bool{}
	for _, l := range ja.Lessons {
		jaIDs[l.ID] = true
	}
	perLevel := map[string]int{}
	linked := 0
	tags := map[string]int{}
	for _, l := range data.Lessons {
		perLevel[l.Level]++
		// Teacher review: a pattern line never breaks a bracket and never repeats.
		seenLine := map[string]bool{}
		for _, line := range l.Pattern {
			open := strings.Count(line, "(") + strings.Count(line, "（")
			if open != strings.Count(line, ")")+strings.Count(line, "）") || seenLine[line] {
				t.Errorf("%s: pattern line %q is broken or repeated", l.ID, line)
			}
			seenLine[line] = true
		}
		for _, e := range l.Examples {
			if e.Translation == "" || len(e.Distractors) != 0 {
				t.Errorf("%s: want a translation and no distractors", e.ID)
			}
			if strings.ContainsFunc(e.Text, func(r rune) bool { return r >= 0x4e00 && r <= 0x9fff }) && e.Reading == "" {
				t.Errorf("%s: kanji without a reading", e.ID)
			}
			if e.Focus != "" && strings.Count(e.Text, e.Focus) != 1 {
				t.Errorf("%s: focus %q occurs %d times, want 1", e.ID, e.Focus, strings.Count(e.Text, e.Focus))
			}
		}
		if len(l.SameAs) > 0 {
			linked++
		}
		// #373: every point carries OpenJLPT's topic tags (1 to 3).
		if n := len(l.Tags); n < 1 || n > 3 {
			t.Errorf("%s: %d tags, want 1 to 3", l.ID, n)
		}
		for _, tag := range l.Tags {
			tags[tag]++
		}
		for _, point := range l.SameAs {
			packID, lessonID, ok := grammar.SplitPoint(point)
			if !ok || packID != "ja-grammar" || !jaIDs[lessonID] {
				t.Errorf("%s: sameAs %q is not a ja-grammar lesson", l.ID, point)
			}
		}
	}
	want := map[string]int{"n5": 81, "n4": 98, "n3": 101, "n2": 123, "n1": 123}
	for id, n := range want {
		if perLevel[id] != n {
			t.Errorf("level %s: %d points, want %d", id, perLevel[id], n)
		}
	}
	if linked != 328 {
		t.Errorf("%d points linked to ja-grammar, want 328", linked)
	}
	// OpenJLPT 0d1d341 uses all 70 tags of its vocabulary; ja-grammar (CC BY-SA 4.0) carries none.
	if len(tags) != 70 {
		t.Errorf("%d distinct tags, want 70", len(tags))
	}
	for _, l := range ja.Lessons {
		if l.Tags != nil {
			t.Errorf("ja-grammar %s carries tags %v: tags stay in the OpenJLPT pack", l.ID, l.Tags)
		}
	}

	sqlDB := dbtest.Open(t)
	ctx := t.Context()
	jaPack, err := pack.LoadPack(filepath.Join(root, "ja-grammar"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []pack.Pack{jaPack, pk} {
		if _, err := grammar.Import(ctx, sqlDB, p); err != nil {
			t.Fatal(err)
		}
	}
	v, err := grammar.LessonByID(ctx, sqlDB, "ja-grammar", "n5-mashou")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range v.Related {
		got = append(got, r.Lesson)
	}
	if strings.Join(got, ",") != "mashou,mashou-ka,masen-ka" {
		t.Errorf("n5-mashou related = %v", got)
	}
	v, err = grammar.LessonByID(ctx, sqlDB, "ja-grammar-openjlpt", "wa")
	if err != nil || len(v.Related) != 1 || v.Related[0].Lesson != "n5-wa-ga" || v.Related[0].PackName != "Japanese grammar (≈ JLPT levels)" {
		t.Errorf("wa related = %+v, %v", v.Related, err)
	}
}

// TestBundledDiagrams checks the grammar diagrams of the bundled packs (#276):
// every lesson of the first level has exactly one example with a diagram
// (the packs' validator already checked each against its sentence), and no
// other level has one yet.
func TestBundledDiagrams(t *testing.T) {
	for _, c := range []struct {
		pack, level string
		lessons     int
	}{{"zh-grammar", "hsk-1", 49}, {"ja-grammar", "n5", 41}} {
		data, err := grammar.ReadData(filepath.Join("..", "..", "..", "plugins", "data", c.pack))
		if err != nil {
			t.Fatal(err)
		}
		annotated := 0
		for _, l := range data.Lessons {
			n := 0
			for _, e := range l.Examples {
				if len(e.Diagram) > 0 {
					n++
				}
			}
			switch {
			case l.Level == c.level && n != 1:
				t.Errorf("%s %s: %d diagrams, want 1", c.pack, l.ID, n)
			case l.Level != c.level && n != 0:
				t.Errorf("%s %s: %d diagrams above the first level", c.pack, l.ID, n)
			}
			annotated += n
		}
		if annotated != c.lessons {
			t.Errorf("%s: %d diagrams, want %d", c.pack, annotated, c.lessons)
		}
	}
}

// TestBundledRussianGrammarPacks checks the committed Russian packs (#714): ru-grammar (explained in English) and
// ru-grammar-de (explained in German) have the same levels without a badge and the same lessons in the same order,
// neither naming the other as sameAs; every example's reading is its text with stress
// marks (U+0301) and its focus, a whole-word gap, has none; both import, and the Grammar list of Russian shows the
// two packs.
func TestBundledRussianGrammarPacks(t *testing.T) {
	read := func(id string) grammar.Data {
		dir := filepath.Join("..", "..", "..", "plugins", "data", id)
		pk, err := pack.LoadPack(dir)
		if err != nil {
			t.Fatal(err)
		}
		if pk.Manifest.ID != id || pk.Manifest.Language != "ru" || pk.Manifest.License != "CC-BY-SA-4.0" {
			t.Fatalf("manifest: %+v", pk.Manifest)
		}
		data, err := grammar.ReadData(dir)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	en, de := read("ru-grammar"), read("ru-grammar-de")
	for _, data := range []grammar.Data{en, de} {
		var levels []string
		for _, l := range data.Levels {
			levels = append(levels, l.ID)
			if len(l.SchemeLevels) != 0 {
				t.Errorf("level %s: scheme levels %+v, want none (no Russian levels pack)", l.ID, l.SchemeLevels)
			}
		}
		if strings.Join(levels, ",") != "a1,a2,b1" {
			t.Fatalf("levels = %v, want a1,a2,b1", levels)
		}
		if len(data.Lessons) < 85 || len(data.Lessons) > 130 {
			t.Fatalf("lessons = %d, want 85..130", len(data.Lessons))
		}
	}
	if len(en.Lessons) != len(de.Lessons) {
		t.Fatalf("ru-grammar has %d lessons, ru-grammar-de %d", len(en.Lessons), len(de.Lessons))
	}
	wordChar := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	for i, l := range de.Lessons {
		if l.ID != en.Lessons[i].ID || l.Level != en.Lessons[i].Level {
			t.Errorf("lesson %d: ru-grammar-de %s (%s), ru-grammar %s (%s)", i, l.ID, l.Level, en.Lessons[i].ID, en.Lessons[i].Level)
		}
		// No sameAs: the Grammar page would show the German lesson only inside its English row.
		if len(l.SameAs) != 0 || len(en.Lessons[i].SameAs) != 0 {
			t.Errorf("%s: sameAs %v / %v, want none", l.ID, l.SameAs, en.Lessons[i].SameAs)
		}
	}
	for _, data := range []grammar.Data{en, de} {
		for _, l := range data.Lessons {
			for _, e := range l.Examples {
				// A sentence of one-vowel words and words with ё (Я пью чай.) has no mark: its reading is its text.
				if e.Reading == "" || strings.ReplaceAll(e.Reading, "\u0301", "") != e.Text {
					t.Errorf("%s: reading %q is not the text %q with stress marks", e.ID, e.Reading, e.Text)
				}
				if strings.Contains(e.Focus, "\u0301") || strings.Count(e.Text, e.Focus) != 1 || !e.NoOrder {
					t.Errorf("%s: want an unmarked focus that occurs once, and noOrder", e.ID)
					continue
				}
				at := strings.Index(e.Text, e.Focus)
				before, _ := utf8.DecodeLastRuneInString(e.Text[:at])
				after, _ := utf8.DecodeRuneInString(e.Text[at+len(e.Focus):])
				if wordChar(before) || wordChar(after) {
					t.Errorf("%s: focus %q is part of a word", e.ID, e.Focus)
				}
			}
		}
	}
	sqlDB := dbtest.Open(t)
	ctx := t.Context()
	for _, id := range []string{"ru-grammar", "ru-grammar-de"} {
		pk, err := pack.LoadPack(filepath.Join("..", "..", "..", "plugins", "data", id))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := grammar.Import(ctx, sqlDB, pk); err != nil {
			t.Fatal(err)
		}
	}
	packs, err := grammar.ListPacks(ctx, sqlDB, "ru")
	if err != nil || len(packs) != 2 || len(packs[0].Lessons) != len(en.Lessons) || len(packs[1].Lessons) != len(de.Lessons) {
		t.Fatalf("ListPacks = %d packs, %v", len(packs), err)
	}
}

// TestBundledPortugueseGrammarPacks checks the committed European Portuguese packs (#740, #738): pt-grammar (explained
// in English) and pt-grammar-de (explained in German), by the rules of checkBundledGrammarPair.
func TestBundledPortugueseGrammarPacks(t *testing.T) {
	checkBundledGrammarPair(t, "pt", "pt-grammar", "pt-grammar-de", "sounds,a1,a2,b1", 10, "chqyç")
}

// TestBundledSpanishGrammarPacks checks the committed Spanish packs (#207): es-grammar (explained in English) and
// es-grammar-de (explained in German), by the rules of checkBundledGrammarPair; the IPA is Madrid's, which writes no
// c, h, q, v, y, z or ñ.
func TestBundledSpanishGrammarPacks(t *testing.T) {
	checkBundledGrammarPair(t, "es", "es-grammar", "es-grammar-de", "sounds,a1,a2,b1", 10, "chqvyzñç")
}

// TestBundledEnglishGrammarPacks checks the committed English packs (E5): en-grammar-de (British English explained in
// German) and its Croatian twin en-grammar-hr, by the rules of checkBundledGrammarPair: five levels, seven sounds
// lessons, the British IPA (no spelling letters c, q, x, y, r, o).
func TestBundledEnglishGrammarPacks(t *testing.T) {
	checkBundledGrammarPair(t, "en", "en-grammar-de", "en-grammar-hr", "sounds,a1,a2,b1,b2", 7, "cqxyro")
}

// checkBundledGrammarPair checks a committed pair of grammar packs of language, srcID and twinID, its twin in another
// explanation language (es-grammar in English and es-grammar-de in German, en-grammar-de and en-grammar-hr): they have
// the same levels (wantLevels) without a badge (the first, sounds, holds at least minSounds sounds-and-spelling
// lessons, tagged pronunciation, every example with its IPA) and the same lessons in the same order, neither naming the other as
// sameAs; a reading, where an example has one, is IPA between slashes without any letter of notIPA; every focus is a
// whole-word gap that occurs once; both import, and the Grammar list of the language shows the two packs.
func checkBundledGrammarPair(t *testing.T, language, srcID, twinID, wantLevels string, minSounds int, notIPA string) {
	t.Helper()
	read := func(id string) grammar.Data {
		dir := filepath.Join("..", "..", "..", "plugins", "data", id)
		pk, err := pack.LoadPack(dir)
		if err != nil {
			t.Fatal(err)
		}
		if pk.Manifest.ID != id || pk.Manifest.Language != language || pk.Manifest.License != "CC-BY-SA-4.0" {
			t.Fatalf("manifest: %+v", pk.Manifest)
		}
		data, err := grammar.ReadData(dir)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	src, twin := read(srcID), read(twinID)
	for _, data := range []grammar.Data{src, twin} {
		var levels []string
		for _, l := range data.Levels {
			levels = append(levels, l.ID)
			if len(l.SchemeLevels) != 0 {
				t.Errorf("level %s: scheme levels %+v, want none (no levels pack)", l.ID, l.SchemeLevels)
			}
		}
		if strings.Join(levels, ",") != wantLevels {
			t.Fatalf("levels = %v, want %s", levels, wantLevels)
		}
		// The sounds-and-spelling lessons (#738): tagged pronunciation, and every example has its IPA.
		sounds := 0
		for _, l := range data.Lessons {
			tagged := slices.Contains(l.Tags, "pronunciation")
			if tagged != (l.Level == "sounds") {
				t.Errorf("%s (level %s): tags %v", l.ID, l.Level, l.Tags)
			}
			if l.Level != "sounds" {
				continue
			}
			sounds++
			for _, e := range l.Examples {
				if e.Reading == "" {
					t.Errorf("%s: a sounds example without IPA", e.ID)
				}
			}
		}
		if sounds < minSounds {
			t.Errorf("%d sounds lessons, want %d or more", sounds, minSounds)
		}
		if len(data.Lessons) < 80 || len(data.Lessons) > 130 {
			t.Fatalf("lessons = %d, want 80..130", len(data.Lessons))
		}
	}
	if len(src.Lessons) != len(twin.Lessons) {
		t.Fatalf("%s has %d lessons, %s %d", srcID, len(src.Lessons), twinID, len(twin.Lessons))
	}
	for i, l := range twin.Lessons {
		if l.ID != src.Lessons[i].ID || l.Level != src.Lessons[i].Level {
			t.Errorf("lesson %d: %s %s (%s), %s %s (%s)", i, twinID, l.ID, l.Level, srcID, src.Lessons[i].ID, src.Lessons[i].Level)
		}
		// No sameAs: the Grammar page would show the German lesson only inside its English row.
		if len(l.SameAs) != 0 || len(src.Lessons[i].SameAs) != 0 {
			t.Errorf("%s: sameAs %v / %v, want none", l.ID, l.SameAs, src.Lessons[i].SameAs)
		}
	}
	wordChar := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	readings := 0
	for _, data := range []grammar.Data{src, twin} {
		for _, l := range data.Lessons {
			for _, e := range l.Examples {
				if e.Reading != "" {
					readings++
					if !strings.HasPrefix(e.Reading, "/") || !strings.HasSuffix(e.Reading, "/") || strings.ContainsAny(e.Reading, notIPA+"ABCDEFGHIJKLMNOPQRSTUVWXYZ,;!?") {
						t.Errorf("%s: reading %q is not IPA between slashes", e.ID, e.Reading)
					}
				}
				if strings.Count(e.Text, e.Focus) != 1 {
					t.Errorf("%s: focus %q occurs %d times", e.ID, e.Focus, strings.Count(e.Text, e.Focus))
					continue
				}
				at := strings.Index(e.Text, e.Focus)
				before, _ := utf8.DecodeLastRuneInString(e.Text[:at])
				after, _ := utf8.DecodeRuneInString(e.Text[at+len(e.Focus):])
				if wordChar(before) || wordChar(after) {
					t.Errorf("%s: focus %q is part of a word", e.ID, e.Focus)
				}
			}
		}
	}
	if readings == 0 {
		t.Error("no example has an IPA reading")
	}
	sqlDB := dbtest.Open(t)
	ctx := t.Context()
	for _, id := range []string{srcID, twinID} {
		pk, err := pack.LoadPack(filepath.Join("..", "..", "..", "plugins", "data", id))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := grammar.Import(ctx, sqlDB, pk); err != nil {
			t.Fatal(err)
		}
	}
	packs, err := grammar.ListPacks(ctx, sqlDB, language)
	if err != nil || len(packs) != 2 || len(packs[0].Lessons) != len(src.Lessons) || len(packs[1].Lessons) != len(twin.Lessons) {
		t.Fatalf("ListPacks = %d packs, %v", len(packs), err)
	}
}

// TestBundledKoreanGrammarPacks checks the committed Korean packs (#209, K14): ko-grammar (explained in English) and
// its twins ko-grammar-de (German), ko-grammar-hr (Croatian), ko-grammar-ja (Japanese), ko-grammar-zh (Chinese), ko-grammar-es (Spanish) and ko-grammar-ru (Russian) have the same four levels without a badge and the same
// lessons in the same order, none naming another as sameAs; a reading, where an example has one, is the sentence's
// pronunciation in Hangul and differs from the text; every focus is a whole-word gap that occurs once; all import, and
// the Grammar list of Korean shows the five packs.
func TestBundledKoreanGrammarPacks(t *testing.T) {
	read := func(id string) grammar.Data {
		dir := filepath.Join("..", "..", "..", "plugins", "data", id)
		pk, err := pack.LoadPack(dir)
		if err != nil {
			t.Fatal(err)
		}
		if pk.Manifest.ID != id || pk.Manifest.Language != "ko" || pk.Manifest.License != "CC-BY-SA-4.0" {
			t.Fatalf("manifest: %+v", pk.Manifest)
		}
		data, err := grammar.ReadData(dir)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	ids := []string{"ko-grammar", "ko-grammar-de", "ko-grammar-hr", "ko-grammar-ja", "ko-grammar-zh", "ko-grammar-es", "ko-grammar-ms", "ko-grammar-lt", "ko-grammar-pt", "ko-grammar-it", "ko-grammar-fr", "ko-grammar-ru"}
	all := make([]grammar.Data, len(ids))
	for i, id := range ids {
		all[i] = read(id)
	}
	en := all[0]
	for _, data := range all {
		var levels []string
		for _, l := range data.Levels {
			levels = append(levels, l.ID)
			if len(l.SchemeLevels) != 0 {
				t.Errorf("level %s: scheme levels %+v, want none (no Korean levels pack)", l.ID, l.SchemeLevels)
			}
		}
		if strings.Join(levels, ",") != "level-1,level-2,level-3,level-4" {
			t.Fatalf("levels = %v, want level-1..level-4", levels)
		}
		if len(data.Lessons) < 90 || len(data.Lessons) > 130 {
			t.Fatalf("lessons = %d, want 90..130", len(data.Lessons))
		}
	}
	for k, twin := range all[1:] {
		id := ids[k+1]
		if len(en.Lessons) != len(twin.Lessons) {
			t.Fatalf("ko-grammar has %d lessons, %s %d", len(en.Lessons), id, len(twin.Lessons))
		}
		for i, l := range twin.Lessons {
			if l.ID != en.Lessons[i].ID || l.Level != en.Lessons[i].Level {
				t.Errorf("lesson %d: %s %s (%s), ko-grammar %s (%s)", i, id, l.ID, l.Level, en.Lessons[i].ID, en.Lessons[i].Level)
			}
			if len(l.SameAs) != 0 || len(en.Lessons[i].SameAs) != 0 {
				t.Errorf("%s: sameAs %v / %v, want none", l.ID, l.SameAs, en.Lessons[i].SameAs)
			}
		}
	}
	wordChar := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	readings := 0
	for _, data := range all {
		for _, l := range data.Lessons {
			for _, e := range l.Examples {
				if e.Reading != "" {
					readings++
					if e.Reading == e.Text || strings.ContainsFunc(e.Reading, func(r rune) bool { return unicode.IsLetter(r) && !unicode.Is(unicode.Hangul, r) }) {
						t.Errorf("%s: reading %q is not a Hangul pronunciation of %q", e.ID, e.Reading, e.Text)
					}
				}
				if strings.Count(e.Text, e.Focus) != 1 {
					t.Errorf("%s: focus %q occurs %d times", e.ID, e.Focus, strings.Count(e.Text, e.Focus))
					continue
				}
				at := strings.Index(e.Text, e.Focus)
				before, _ := utf8.DecodeLastRuneInString(e.Text[:at])
				after, _ := utf8.DecodeRuneInString(e.Text[at+len(e.Focus):])
				if wordChar(before) || wordChar(after) {
					t.Errorf("%s: focus %q is part of a word", e.ID, e.Focus)
				}
			}
		}
	}
	if readings == 0 {
		t.Error("no example has a pronunciation")
	}
	sqlDB := dbtest.Open(t)
	ctx := t.Context()
	for _, id := range ids {
		pk, err := pack.LoadPack(filepath.Join("..", "..", "..", "plugins", "data", id))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := grammar.Import(ctx, sqlDB, pk); err != nil {
			t.Fatal(err)
		}
	}
	packs, err := grammar.ListPacks(ctx, sqlDB, "ko")
	if err != nil || len(packs) != len(ids) {
		t.Fatalf("ListPacks = %d packs, %v", len(packs), err)
	}
	for _, p := range packs {
		if len(p.Lessons) != len(en.Lessons) {
			t.Errorf("ListPacks: %s has %d lessons, want %d", p.PackID, len(p.Lessons), len(en.Lessons))
		}
	}
	checkSameExamples(t, "ko-grammar", "ko-grammar-de")
	checkSameExamples(t, "ko-grammar", "ko-grammar-hr")
	checkSameExamples(t, "ko-grammar", "ko-grammar-ja")
	checkSameExamples(t, "ko-grammar", "ko-grammar-zh")
	checkSameExamples(t, "ko-grammar", "ko-grammar-es")
	checkSameExamples(t, "ko-grammar", "ko-grammar-ms")
	checkSameExamples(t, "ko-grammar", "ko-grammar-lt")
	checkSameExamples(t, "ko-grammar", "ko-grammar-pt")
	checkSameExamples(t, "ko-grammar", "ko-grammar-it")
	checkSameExamples(t, "ko-grammar", "ko-grammar-fr")
	checkSameExamples(t, "ko-grammar", "ko-grammar-ru")
}

// The committed ms-grammar pack (#210): Malay explained in English, the
// sounds-and-spelling level first, every sounds example with its IPA, and it
// imports.
func TestBundledMalayGrammar(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "plugins", "data", "ms-grammar")
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pk.Manifest.ID != "ms-grammar" || pk.Manifest.Language != "ms" || pk.Manifest.License != "CC-BY-SA-4.0" || pk.Manifest.Gloss() != "en" {
		t.Fatalf("manifest: %+v", pk.Manifest)
	}
	data, err := grammar.ReadData(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Levels) != 4 || data.Levels[0].ID != "sounds" || len(data.Lessons) < 70 {
		t.Fatalf("%d levels (first %q), %d lessons", len(data.Levels), data.Levels[0].ID, len(data.Lessons))
	}
	for _, l := range data.Lessons {
		if l.Level != "sounds" {
			continue
		}
		for _, ex := range l.Examples {
			if !strings.HasPrefix(ex.Reading, "/") {
				t.Errorf("%s: %s has no IPA reading", l.ID, ex.ID)
			}
		}
	}
	sqlDB := dbtest.Open(t)
	if _, err := grammar.Import(t.Context(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	packs, err := grammar.ListPacks(t.Context(), sqlDB, "ms")
	if err != nil || len(packs) != 1 || len(packs[0].Lessons) != len(data.Lessons) {
		t.Fatalf("ListPacks = %d packs, %v", len(packs), err)
	}
}

// The committed lt-grammar pack (#206): Lithuanian explained in English, a
// sounds level (letters and stress, opened by the course's start section) and
// three levels, all without a badge, plain spelling (no accent marks) in every example,
// distractor, pattern line and key word,
// and it imports.
func TestBundledLithuanianGrammar(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "plugins", "data", "lt-grammar")
	pk, err := pack.LoadPack(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pk.Manifest.ID != "lt-grammar" || pk.Manifest.Language != "lt" || pk.Manifest.License != "CC-BY-SA-4.0" || pk.Manifest.Gloss() != "en" {
		t.Fatalf("manifest: %+v", pk.Manifest)
	}
	data, err := grammar.ReadData(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Levels) != 4 || data.Levels[0].ID != "sounds" || len(data.Lessons) < 80 {
		t.Fatalf("%d levels (first %q), %d lessons", len(data.Levels), data.Levels[0].ID, len(data.Lessons))
	}
	for _, lv := range data.Levels {
		if len(lv.SchemeLevels) != 0 {
			t.Errorf("level %s has a badge: %+v", lv.ID, lv.SchemeLevels)
		}
	}
	accented := func(s string) bool { return strings.ContainsAny(norm.NFD.String(s), "\u0300\u0301\u0303") }
	for _, l := range data.Lessons {
		plain := append(append([]string{}, l.Pattern...), l.Words...)
		for _, ex := range l.Examples {
			plain = append(append(plain, ex.Text), ex.Distractors...)
		}
		for _, s := range plain {
			if accented(s) {
				t.Errorf("%s: an accent mark in %q", l.ID, s)
			}
		}
	}
	sqlDB := dbtest.Open(t)
	if _, err := grammar.Import(t.Context(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	packs, err := grammar.ListPacks(t.Context(), sqlDB, "lt")
	if err != nil || len(packs) != 1 || len(packs[0].Lessons) != len(data.Lessons) {
		t.Fatalf("ListPacks = %d packs, %v", len(packs), err)
	}
}

// TestBundledItalianGrammarPacks checks the committed Italian packs: it-grammar (explained in English) and
// it-grammar-de (explained in German), by the rules of checkBundledGrammarPair; nine sounds lessons, and the IPA of
// standard Italian, which writes no c, h, q, x or y.
func TestBundledItalianGrammarPacks(t *testing.T) {
	checkBundledGrammarPair(t, "it", "it-grammar", "it-grammar-de", "sounds,a1,a2,b1", 9, "chqxy")
	checkSameExamples(t, "it-grammar", "it-grammar-de")
}

// TestBundledFrenchGrammarPacks checks the committed French packs: fr-grammar (explained in English) and
// fr-grammar-de (explained in German), by the rules of checkBundledGrammarPair; ten sounds lessons, and the IPA of
// the French of France, which writes no c, g, h, q, r or x (ɡ and ʁ instead; y is the vowel of tu).
func TestBundledFrenchGrammarPacks(t *testing.T) {
	checkBundledGrammarPair(t, "fr", "fr-grammar", "fr-grammar-de", "sounds,a1,a2,b1", 10, "cghqrx")
	checkSameExamples(t, "fr-grammar", "fr-grammar-de")
}

// TestBundledChineseGrammarTwins checks the committed translations of zh-grammar: zh-grammar-de (German),
// zh-grammar-hr (Croatian), zh-grammar-ja (Japanese), zh-grammar-ko (Korean), zh-grammar-es (Spanish) and zh-grammar-ru (Russian) have the same levels and lessons in the same order, none naming another as sameAs, the
// same examples.
func TestBundledChineseGrammarTwins(t *testing.T) {
	checkGrammarTwins(t, "zh-grammar", "zh-grammar-de", "zh-grammar-hr", "zh-grammar-ja", "zh-grammar-ko", "zh-grammar-es", "zh-grammar-ru")
}

// TestBundledJapaneseGrammarTwins does the same for the translations of ja-grammar: ja-grammar-de (German) and
// ja-grammar-hr (Croatian), ja-grammar-zh (Chinese), ja-grammar-ko (Korean), ja-grammar-es (Spanish) and ja-grammar-ru (Russian).
func TestBundledJapaneseGrammarTwins(t *testing.T) {
	checkGrammarTwins(t, "ja-grammar", "ja-grammar-de", "ja-grammar-hr", "ja-grammar-zh", "ja-grammar-ko", "ja-grammar-es", "ja-grammar-ru")
}

// checkGrammarTwins fails unless every twin of srcID has srcID's levels and lessons in the same order, none naming
// another as sameAs, and the same examples.
func checkGrammarTwins(t *testing.T, srcID string, twinIDs ...string) {
	t.Helper()
	read := func(id string) grammar.Data {
		data, err := grammar.ReadData(filepath.Join("..", "..", "..", "plugins", "data", id))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	src := read(srcID)
	for _, id := range twinIDs {
		twin := read(id)
		if len(twin.Levels) != len(src.Levels) {
			t.Fatalf("%s: %d levels, %s %d", id, len(twin.Levels), srcID, len(src.Levels))
		}
		for i, l := range twin.Levels {
			if l.ID != src.Levels[i].ID {
				t.Errorf("%s: level %d is %s, %s's %s", id, i, l.ID, srcID, src.Levels[i].ID)
			}
		}
		if len(twin.Lessons) != len(src.Lessons) {
			t.Fatalf("%s: %d lessons, %s %d", id, len(twin.Lessons), srcID, len(src.Lessons))
		}
		for i, l := range twin.Lessons {
			o := src.Lessons[i]
			if l.ID != o.ID || l.Level != o.Level {
				t.Errorf("%s: lesson %d is %s (%s), %s's %s (%s)", id, i, l.ID, l.Level, srcID, o.ID, o.Level)
			}
			if len(l.SameAs) != 0 {
				t.Errorf("%s: %s names sameAs %v", id, l.ID, l.SameAs)
			}
		}
		checkSameExamples(t, srcID, id)
	}
}

// checkSameExamples fails unless the translation twinID changes only the explanations of srcID: the examples and
// their exercises are the same.
func checkSameExamples(t *testing.T, srcID, twinID string) {
	t.Helper()
	read := func(id string) grammar.Data {
		data, err := grammar.ReadData(filepath.Join("..", "..", "..", "plugins", "data", id))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	src, twin := read(srcID), read(twinID)
	for i, l := range twin.Lessons {
		if len(l.Examples) != len(src.Lessons[i].Examples) {
			t.Errorf("%s: %d examples in %s, %d in %s", l.ID, len(l.Examples), twinID, len(src.Lessons[i].Examples), srcID)
			continue
		}
		for j, e := range l.Examples {
			o := src.Lessons[i].Examples[j]
			if e.ID != o.ID || e.Text != o.Text || e.Reading != o.Reading || e.Focus != o.Focus || e.NoOrder != o.NoOrder || !slices.Equal(e.Distractors, o.Distractors) {
				t.Errorf("%s: example %s differs from %s's", l.ID, e.ID, srcID)
			}
		}
	}
}
