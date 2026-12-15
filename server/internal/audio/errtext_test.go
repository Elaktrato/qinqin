package audio_test

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/audio"
	"qinqin/internal/dbtest"
)

// A failing lookup names the kind of clip, never the word asked for.
func TestResolveErrorLeavesOutTheWord(t *testing.T) {
	sqlDB := dbtest.Open(t)
	sqlDB.Close()
	const typed = "typed-word-marker"
	_, err := audio.Resolve(context.Background(), sqlDB, "zh", typed, []string{"ni3"})
	if err == nil {
		t.Fatal("no error on a closed database")
	}
	if strings.Contains(err.Error(), typed) {
		t.Errorf("error %q carries the word", err)
	}
}
