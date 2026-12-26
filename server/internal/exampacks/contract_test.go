package exampacks_test

import (
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/exampacks"
)

const contracts = "../../../docs/contracts/exam-packs/"

// items.json: the items an exam pack may hold and those its checks refuse, decoded strictly as Parse does.
func TestItemsContract(t *testing.T) {
	b, err := os.ReadFile(contracts + "items.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Cases []struct {
			Name    string
			Valid   bool
			Level   string
			Choices int
			Pinyin  bool
			Item    json.RawMessage
		}
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range f.Cases {
		it, err := exampacks.DecodeItem(c.Item)
		if err == nil {
			err = exampacks.CheckItem(it, c.Level, c.Choices)
		}
		if err == nil {
			err = exampacks.CheckPinyin(it, c.Pinyin)
		}
		if c.Valid && err != nil {
			t.Errorf("%s: refused: %v", c.Name, err)
		}
		if !c.Valid && err == nil {
			t.Errorf("%s: accepted", c.Name)
		}
	}
}
