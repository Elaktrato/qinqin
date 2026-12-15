package shareddecks_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"qinqin/internal/shareddecks"
)

type failingResolver struct{}

func (failingResolver) BestWordReadingID(context.Context, string, string, string) (int64, error) {
	return 0, errors.New("disk read failed")
}

func (failingResolver) BestCharacterID(context.Context, string, string) (int64, error) {
	return 0, errors.New("disk read failed")
}

// A failing lookup names the word's position in the deck, never the word.
func TestResolveErrorLeavesOutTheWord(t *testing.T) {
	const typed = "typed-word-marker"
	_, err := shareddecks.Resolve(context.Background(), failingResolver{}, "zh",
		[]shareddecks.Word{{Written: typed, Reading: typed}})
	if err == nil {
		t.Fatal("no error from a failing resolver")
	}
	if strings.Contains(err.Error(), typed) {
		t.Errorf("error %q carries the word", err)
	}
}
