package grammar_test

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/grammar"
	"qinqin/internal/pack"
)

// #375: the index of the installed points follows the packs: sameAs joins
// two packs' points, a form two unlinked points claim is dropped, and an
// uninstalled pack's points match nothing.
func TestLoadFormIndexFollowsInstalledPacks(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	one := packWith(t, `{"id":"zh-one","name":"One","version":"1","type":"grammar","language":"zh","license":"CC-BY-4.0","attribution":"me","format":"json"}`,
		`{"levels": [{"id": "a1-1", "name": "A1"}], "lessons": [
		  {"id": "zhiyou", "level": "a1-1", "title": "只有……才……: only if", "summary": "s", "body": ["B"], "examples": [{"id": "z-1", "text": "x", "translation": "y"}]},
		  {"id": "yinwei", "level": "a1-1", "title": "因为: because", "summary": "s", "body": ["B"], "examples": [{"id": "y-1", "text": "x", "translation": "y"}]}]}`)
	two := packWith(t, `{"id":"zh-two","name":"Two","version":"1","type":"grammar","language":"zh","license":"CC-BY-4.0","attribution":"me","format":"json"}`,
		`{"levels": [{"id": "a1-1", "name": "A1"}], "lessons": [
		  {"id": "only-if", "level": "a1-1", "title": "只有……才……", "summary": "s", "sameAs": ["zh-one:zhiyou"], "body": ["B"], "examples": [{"id": "o-1", "text": "x", "translation": "y"}]},
		  {"id": "because", "level": "a1-1", "title": "因为……所以……", "summary": "s", "body": ["B"], "examples": [{"id": "b-1", "text": "x", "translation": "y"}]},
		  {"id": "reason", "level": "a1-1", "title": "因为 (reason)", "summary": "s", "body": ["B"], "examples": [{"id": "r-1", "text": "x", "translation": "y"}]}]}`)
	for _, p := range []pack.Pack{one, two} {
		if _, err := grammar.Import(ctx, sqlDB, p); err != nil {
			t.Fatal(err)
		}
	}
	ix, err := grammar.LoadFormIndex(ctx, sqlDB, "zh")
	if err != nil {
		t.Fatal(err)
	}
	if got := ix.Match("只有努力，就能成功", "只有努力，才能成功"); !reflect.DeepEqual(got, []string{"zh-one:zhiyou", "zh-two:only-if"}) {
		t.Errorf("shared point = %v", got)
	}
	// 因为 is claimed by zh-one:yinwei and zh-two:reason: nobody's; 因为……所以…… is zh-two:because's.
	if got := ix.Match("下雨，我不去", "因为下雨，我不去"); got != nil {
		t.Errorf("claimed twice = %v, want none", got)
	}
	if got := ix.Match("下雨，我不去", "因为下雨，所以我不去"); !reflect.DeepEqual(got, []string{"zh-two:because"}) {
		t.Errorf("two parts = %v", got)
	}
	if ja, err := grammar.LoadFormIndex(ctx, sqlDB, "ja"); err != nil || ja.Match("", "只有才") != nil {
		t.Errorf("another language's index matches: %v %v", ja.Match("", "只有才"), err)
	}
	if err := grammar.Uninstall(ctx, sqlDB, "zh-two"); err != nil {
		t.Fatal(err)
	}
	ix, err = grammar.LoadFormIndex(ctx, sqlDB, "zh")
	if err != nil {
		t.Fatal(err)
	}
	if got := ix.Match("下雨，我不去", "因为下雨，我不去"); !reflect.DeepEqual(got, []string{"zh-one:yinwei"}) {
		t.Errorf("after uninstall = %v", got)
	}
}

// The bundled packs: most points have a usable form (Ruling 3 of the #375
// plan records the counts), and the forms the plan names as claimed twice
// are dropped.
func TestBundledPacksHaveForms(t *testing.T) {
	for _, c := range []struct {
		language string
		packs    []string
		min      int
	}{
		{"ja", []string{"ja-grammar", "ja-grammar-openjlpt"}, 600},
		{"zh", []string{"zh-grammar"}, 180},
	} {
		var points []grammar.PointTitle
		for _, id := range c.packs {
			data, err := grammar.ReadData(filepath.Join("..", "..", "..", "plugins", "data", id))
			if err != nil {
				t.Fatal(err)
			}
			for _, l := range data.Lessons {
				points = append(points, grammar.PointTitle{Point: id + ":" + l.ID, Title: l.Title, SameAs: l.SameAs})
			}
		}
		ix := grammar.NewFormIndex(c.language, points)
		matched := 0
		for _, p := range points {
			for _, f := range grammar.Forms(p.Title, c.language) {
				correction := ""
				for _, part := range f {
					correction += part + "。"
				}
				if got := ix.Match("", correction); len(got) > 0 && contains(got, p.Point) {
					matched++
					break
				}
			}
		}
		if matched < c.min {
			t.Errorf("%s: %d of %d points have a usable form, want at least %d", c.language, matched, len(points), c.min)
		}
		t.Logf("%s: %d of %d points have a usable form", c.language, matched, len(points))
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
