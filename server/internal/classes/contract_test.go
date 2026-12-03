package classes_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"qinqin/internal/classes"
)

type rulesDoc struct {
	Limits struct {
		MaxPerGroup int `json:"maxPerGroup"`
		MaxNote     int `json:"maxNote"`
	} `json:"limits"`
	Kinds   []string `json:"kinds"`
	Targets []struct {
		Kind, Target string
		Valid        bool
	} `json:"targets"`
	DueDates []struct {
		Value string
		Valid bool
	} `json:"dueDates"`
	MineOrder struct {
		Input  []classes.Assignment `json:"input"`
		Expect []int64              `json:"expect"`
	} `json:"mineOrder"`
}

func readRules(t *testing.T) rulesDoc {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/classes/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	var d rulesDoc
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestContractShape(t *testing.T) {
	d := readRules(t)
	if d.Limits.MaxPerGroup != classes.MaxPerGroup || d.Limits.MaxNote != classes.MaxNote || !slices.Equal(d.Kinds, classes.Kinds) {
		t.Errorf("limits or kinds differ: %+v %v", d.Limits, d.Kinds)
	}
	for _, c := range d.Targets {
		if got := classes.CheckTarget(c.Kind, c.Target) == nil; got != c.Valid {
			t.Errorf("%s %q valid = %v, want %v", c.Kind, c.Target, got, c.Valid)
		}
	}
	for _, c := range d.DueDates {
		if got := classes.CheckDueDate(&c.Value) == nil; got != c.Valid {
			t.Errorf("dueDate %q valid = %v, want %v", c.Value, got, c.Valid)
		}
	}
	list := slices.Clone(d.MineOrder.Input)
	classes.SortMine(list)
	var ids []int64
	for _, a := range list {
		ids = append(ids, a.ID)
	}
	if !slices.Equal(ids, d.MineOrder.Expect) {
		t.Errorf("mine order = %v, want %v", ids, d.MineOrder.Expect)
	}
}
