package grammar_test

import (
	"context"
	"reflect"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/grammar"
	"qinqin/internal/pack"
)

// taggedPack is a second zh pack with tags: "copula" teaches zh-grammar-mini's
// shi (sameAs) and is tagged copula and politeness; "alone" is tagged time.
func taggedPack(t *testing.T) pack.Pack {
	t.Helper()
	manifest := `{"id":"zh-extra","name":"Extra points","version":"1","type":"grammar","language":"zh","license":"CC-BY-SA-4.0","attribution":"me","format":"json"}`
	lessons := `{"levels": [{"id": "a1-1", "name": "A1"}], "lessons": [
	  {"id": "copula", "level": "a1-1", "title": "〜是", "summary": "is", "sameAs": ["zh-grammar-mini:shi"], "tags": ["copula", "politeness"], "body": ["B"],
	   "examples": [{"id": "copula-1", "text": "他是老师。", "translation": "He is a teacher."}]},
	  {"id": "alone", "level": "a1-1", "title": "A", "summary": "a", "tags": ["time"], "body": ["B"],
	   "examples": [{"id": "alone-1", "text": "x", "translation": "y"}]}]}`
	return packWith(t, manifest, lessons)
}

// #373: a summary's tags are its own, then those of the installed lessons
// teaching the same point (sameAs, either direction); the lesson view
// carries the same; PointTags serves them per point for #375.
func TestTagsFollowTheSamePoint(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	if _, err := grammar.Import(ctx, sqlDB, loadMini(t)); err != nil {
		t.Fatal(err)
	}
	if _, err := grammar.Import(ctx, sqlDB, taggedPack(t)); err != nil {
		t.Fatal(err)
	}
	packs, err := grammar.ListPacks(ctx, sqlDB, "zh")
	if err != nil {
		t.Fatal(err)
	}
	tags := map[string][]string{}
	for _, p := range packs {
		for _, l := range p.Lessons {
			tags[p.PackID+":"+l.ID] = l.Tags
		}
	}
	want := map[string][]string{
		"zh-extra:copula":     {"copula", "politeness"},
		"zh-extra:alone":      {"time"},
		"zh-grammar-mini:shi": {"copula", "politeness"}, // the point it shares; the mini pack has no tags of its own
	}
	for point, w := range want {
		if !reflect.DeepEqual(tags[point], w) {
			t.Errorf("%s tags = %v, want %v", point, tags[point], w)
		}
	}
	for point, got := range tags {
		if _, ok := want[point]; !ok && got != nil {
			t.Errorf("%s tags = %v, want none", point, got)
		}
	}
	v, err := grammar.LessonByID(ctx, sqlDB, "zh-grammar-mini", "shi")
	if err != nil || !reflect.DeepEqual(v.Tags, []string{"copula", "politeness"}) || v.Lesson.Tags != nil {
		t.Errorf("shi view tags = %v (lesson's own %v), %v", v.Tags, v.Lesson.Tags, err)
	}
	v, err = grammar.LessonByID(ctx, sqlDB, "zh-extra", "alone")
	if err != nil || !reflect.DeepEqual(v.Tags, []string{"time"}) || !reflect.DeepEqual(v.Lesson.Tags, []string{"time"}) {
		t.Errorf("alone view tags = %v / %v, %v", v.Tags, v.Lesson.Tags, err)
	}
	pt, err := grammar.PointTags(ctx, sqlDB, "zh")
	if err != nil {
		t.Fatal(err)
	}
	for point, w := range want {
		if !reflect.DeepEqual(pt[point], w) {
			t.Errorf("PointTags[%s] = %v, want %v", point, pt[point], w)
		}
	}
	if _, ok := pt["zh-grammar-mini:bu"]; ok {
		t.Errorf("an untagged point is in PointTags: %v", pt)
	}
	// Uninstalling the tagged pack takes its tags off the shared point.
	if err := grammar.Uninstall(ctx, sqlDB, "zh-extra"); err != nil {
		t.Fatal(err)
	}
	if pt, _ = grammar.PointTags(ctx, sqlDB, "zh"); len(pt) != 0 {
		t.Errorf("PointTags after uninstall = %v", pt)
	}
}
