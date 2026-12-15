package library_test

import (
	"context"
	"encoding/json"
	"testing"

	"qinqin/internal/library"
)

// A video text (#470) keeps the video's name and length, in the list and
// alone, and its chapters keep their cues; a book without a video says null.
func TestVideoTextRoundTrip(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	b := book(f.a, f.wa, "v1")
	b.Source = "video"
	b.Video = &library.Video{Name: "第1話.mkv", DurationMs: 1440500}
	chs := []library.Chapter{{Title: "0:00:00", Paragraphs: []library.Paragraph{{{Text: "你好"}}},
		Cues: []library.Cue{{Start: 1000, End: 2500}}}}
	made, err := f.Create(ctx, b, chs)
	if err != nil {
		t.Fatal(err)
	}
	if made.Video == nil || *made.Video != *b.Video {
		t.Fatalf("created video %+v", made.Video)
	}
	got, err := f.Get(ctx, f.a, made.ID)
	if err != nil || got.Video == nil || *got.Video != *b.Video {
		t.Fatalf("get: %v %+v", err, got.Video)
	}
	list, err := f.List(ctx, f.a, f.wa)
	if err != nil || len(list) != 1 || list[0].Video == nil || list[0].Video.Name != "第1話.mkv" {
		t.Fatalf("list: %v %+v", err, list)
	}
	ch, err := f.Chapter(ctx, f.a, made.ID, 0)
	if err != nil || len(ch.Cues) != 1 || ch.Cues[0] != (library.Cue{Start: 1000, End: 2500}) {
		t.Fatalf("chapter cues: %v %+v", err, ch.Cues)
	}
	raw, _ := json.Marshal(got)
	var shape map[string]any
	json.Unmarshal(raw, &shape)
	if v, ok := shape["video"].(map[string]any); !ok || v["name"] != "第1話.mkv" || v["durationMs"] != float64(1440500) {
		t.Fatalf("video JSON %s", raw)
	}

	plain, err := f.Create(ctx, book(f.a, f.wa, "p1"), chapters())
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = json.Marshal(plain)
	shape = nil
	json.Unmarshal(raw, &shape)
	if v, ok := shape["video"]; !ok || v != nil {
		t.Fatalf("a book without a video: %s", raw)
	}
}
