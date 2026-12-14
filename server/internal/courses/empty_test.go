package courses_test

import (
	"path/filepath"
	"testing"

	"qinqin/internal/courses"
	"qinqin/internal/pack"
)

// emptyCourse has parts with nothing to practise (#488): a start unit whose only lesson is its listening focus (a
// start section gets no words), a start section with nothing else, and a level whose level pack has no words, so its
// focus units are empty too.
const emptyCourse = `{"version": 1, "language": "zh", "title": {"en": "Chinese"}, "levels": {"scheme": "hsk-test"},
 "checkpoints": {"lesson": {"questions": 5}, "unit": {"questions": 20}, "section": {"questions": 40}},
 "sections": [
  {"id": "start", "level": null, "title": {"en": "Start"}, "units": [
   {"id": "sounds", "title": {"en": "Sounds"}, "focus": "listening", "test": false},
   {"id": "first-hanzi", "title": {"en": "First characters"}, "characters": ["一"], "test": false}]},
  {"id": "warm-up", "level": null, "title": {"en": "Warm up"}, "units": [
   {"id": "say-it", "title": {"en": "Say it"}, "focus": "speaking", "test": false}]},
  {"id": "one", "level": 1, "title": {"en": "One"}, "units": [
   {"id": "hello", "title": {"en": "Hello"}, "focus": "listening", "test": false}]},
  {"id": "two", "level": 2, "title": {"en": "Two"}, "units": [
   {"id": "quiet", "title": {"en": "Quiet"}, "focus": "listening", "test": false},
   {"id": "tested", "title": {"en": "Tested"}, "focus": "listening"}]}]}`

func emptyInput() courses.Input {
	lv := &courses.LevelInput{Pack: "hsk-test"}
	lv.Levels = append(lv.Levels, struct {
		Name  string             `json:"name"`
		Words []courses.ListWord `json:"words"`
	}{Name: "HSK 1", Words: []courses.ListWord{{Key: "你好", Form: "你好", Reading: "nǐ hǎo", EntryID: 1}, {Key: "人", Form: "人", Reading: "rén", EntryID: 2}}})
	lv.Levels = append(lv.Levels, struct {
		Name  string             `json:"name"`
		Words []courses.ListWord `json:"words"`
	}{Name: "HSK 2"})
	return courses.Input{Levels: lv, Grammar: map[string]bool{}}
}

func lessonIDs(u courses.FilledUnit) []string {
	out := []string{}
	for _, l := range u.Lessons {
		out = append(out, l.ID)
	}
	return out
}

// TestFillServesNoEmptyPart (#488): a focus lesson (listening, speaking) is served only in a unit with words; a unit
// left with no lesson and no test is not served, nor a section left with no unit. A unit with a test keeps its test.
func TestFillServesNoEmptyPart(t *testing.T) {
	c, err := courses.Parse([]byte(emptyCourse))
	if err != nil {
		t.Fatal(err)
	}
	f := courses.Fill(c, emptyInput())
	got := map[string][]string{}
	var order []string
	for _, s := range f.Sections {
		for _, u := range s.Units {
			order = append(order, s.ID+"/"+u.ID)
			got[u.ID] = lessonIDs(u)
		}
	}
	want := []string{"start/first-hanzi", "one/hello", "two/tested"}
	if len(order) != len(want) {
		t.Fatalf("served units %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("served units %v, want %v", order, want)
		}
	}
	if l := got["hello"]; len(l) != 3 || l[0] != "words-1" || l[1] != "practice" || l[2] != "listening" {
		t.Errorf("hello: lessons %v, want [words-1 practice listening] (a unit with words keeps its focus)", l)
	}
	if l := got["tested"]; len(l) != 0 {
		t.Errorf("tested: lessons %v, want none (no words: no listening; the unit test stays)", l)
	}
	if l := got["first-hanzi"]; len(l) != 1 || l[0] != "script" {
		t.Errorf("first-hanzi: lessons %v, want [script]", l)
	}
}

// An empty part counts nowhere (#488): the path starts at the first unit with something to do, and a unit is done
// when its served lessons are.
func TestDeriveCountsNoEmptyPart(t *testing.T) {
	c, err := courses.Parse([]byte(emptyCourse))
	if err != nil {
		t.Fatal(err)
	}
	f := courses.Fill(c, emptyInput())
	st := courses.Derive(&f, "c", nil, nil)
	if st.Current == nil || st.Current.Unit != "first-hanzi" || st.Current.Next != "script" {
		t.Fatalf("current %+v, want first-hanzi/script", st.Current)
	}
	ev := func(id, ts, unit, lesson string) courses.StoredEvent {
		return courses.StoredEvent{ID: id, TS: ts, Type: courses.EventType,
			Payload: []byte(`{"kind":"lesson-finished","course":"c","unit":"` + unit + `","lesson":"` + lesson + `","score":1,"total":1,"words":[]}`)}
	}
	st = courses.Derive(&f, "c", []courses.StoredEvent{
		ev("01", "2026-12-08T10:00:00Z", "first-hanzi", "script"),
		ev("02", "2026-12-08T10:01:00Z", "hello", "words-1"),
		ev("03", "2026-12-08T10:02:00Z", "hello", "practice"),
		ev("04", "2026-12-08T10:03:00Z", "hello", "listening"),
	}, nil)
	if st.Current == nil || st.Current.Unit != "tested" || st.Current.Next != courses.NextTest {
		t.Fatalf("current %+v, want tested/test", st.Current)
	}
	for _, s := range st.Sections {
		if s.ID == "start" && s.Status != courses.StatusDone {
			t.Errorf("start: %s, want done (its empty unit is not served)", s.Status)
		}
	}
}

// TestBundledCoursesServeNoEmptyPart (#488): the shipped courses, filled with and without words, serve no focus
// lesson in a unit without words and no unit with nothing to do. The Japanese start section's sound unit ("The sounds
// of Japanese") has a listening focus and, as a start unit, no words: it is not served. (The Chinese one has notes
// since the start section was reworked, so it is served.)
func TestBundledCoursesServeNoEmptyPart(t *testing.T) {
	for _, b := range bundledCourseList {
		t.Run(b.id, func(t *testing.T) {
			p, err := pack.LoadPack(filepath.Join(bundled, b.id))
			if err != nil {
				t.Fatal(err)
			}
			_, c, err := courses.CheckPack(p)
			if err != nil {
				t.Fatal(err)
			}
			f := courses.Fill(c, courses.Input{Grammar: map[string]bool{}})
			for _, s := range f.Sections {
				if len(s.Units) == 0 {
					t.Errorf("section %s is served with no unit", s.ID)
				}
				for _, u := range s.Units {
					if len(u.Lessons) == 0 && !u.Test {
						t.Errorf("unit %s is served with nothing to do", u.ID)
					}
					for _, l := range u.Lessons {
						if (l.Kind == courses.KindListening || l.Kind == courses.KindSpeaking) && len(u.Words) == 0 {
							t.Errorf("unit %s: a %s lesson without words", u.ID, l.Kind)
						}
					}
					if b.language == "ja" && u.ID == "ja-start-sounds" {
						t.Errorf("unit %s is served", u.ID)
					}
				}
			}
		})
	}
}
