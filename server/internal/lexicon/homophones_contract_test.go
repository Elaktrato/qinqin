package lexicon_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"qinqin/internal/lexicon"
)

// docs/contracts/cards/listening.json, soundKeys: the key two readings share
// when they sound the same (the homophones of a listening card's answer).
func TestSoundKeyFixture(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/cards/listening.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Version   int    `json:"version"`
		Rule      string `json:"rule"`
		SoundKeys []struct {
			Language string `json:"language"`
			Value    string `json:"value"`
			Key      string `json:"key"`
		} `json:"soundKeys"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if fx.Version != 1 || fx.Rule != "cards/listening" || len(fx.SoundKeys) == 0 {
		t.Fatalf("fixture header %d %q, %d cases", fx.Version, fx.Rule, len(fx.SoundKeys))
	}
	for _, c := range fx.SoundKeys {
		if got := lexicon.SoundKey(c.Language, c.Value); got != c.Key {
			t.Errorf("SoundKey(%s, %q) = %q, want %q", c.Language, c.Value, got, c.Key)
		}
	}
}

// RankHomophones: level lists first (lowest level first), then priority,
// then id; at most MaxHomophones; never nil.
func TestRankHomophones(t *testing.T) {
	if got := lexicon.RankHomophones(nil); got == nil || len(got) != 0 {
		t.Errorf("RankHomophones(nil) = %#v", got)
	}
	found := []lexicon.HomophoneCandidate{
		{ID: 5, Pri: 0, Level: -1}, {ID: 4, Pri: 9, Level: -1}, {ID: 3, Pri: 0, Level: 2},
		{ID: 2, Pri: 0, Level: 0}, {ID: 1, Pri: 1, Level: 2},
	}
	var ids []int64
	for _, c := range lexicon.RankHomophones(found) {
		ids = append(ids, c.ID)
	}
	if fmt.Sprint(ids) != "[2 1 3 4 5]" {
		t.Errorf("order = %v, want [2 1 3 4 5]", ids)
	}
	many := make([]lexicon.HomophoneCandidate, 20)
	for i := range many {
		many[i] = lexicon.HomophoneCandidate{ID: int64(i + 1), Level: -1}
	}
	if n := len(lexicon.RankHomophones(many)); n != lexicon.MaxHomophones {
		t.Errorf("kept %d, want %d", n, lexicon.MaxHomophones)
	}
}
