package groupboard_test

import (
	"context"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/groupboard"
)

func TestSetAndMembers(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	for _, name := range []string{"ann", "ben"} {
		if _, err := auth.CreateUserWith(ctx, db, auth.NewUser{Username: name, Hash: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	s := &groupboard.Store{DB: db}
	if ms, err := s.Members(ctx, 1); err != nil || len(ms) != 0 {
		t.Fatalf("members before joining: %v %v", ms, err)
	}
	for _, id := range []int64{2, 1, 1} { // joining twice keeps one row
		if err := s.Set(ctx, 1, id, true); err != nil {
			t.Fatal(err)
		}
	}
	ms, err := s.Members(ctx, 1)
	if err != nil || len(ms) != 2 {
		t.Fatalf("members %v %v", ms, err)
	}
	if err := s.Set(ctx, 1, 2, false); err != nil {
		t.Fatal(err)
	}
	if ms, _ := s.Members(ctx, 1); len(ms) != 1 || ms[0].Username != "ann" {
		t.Errorf("members after leaving %v", ms)
	}
}
