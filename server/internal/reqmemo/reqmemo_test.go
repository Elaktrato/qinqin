package reqmemo

import (
	"context"
	"errors"
	"testing"
)

type key struct{ n int }

func TestGetLoadsOncePerMemo(t *testing.T) {
	ctx := With(context.Background())
	loads := 0
	load := func() (int, error) { loads++; return 7, nil }
	for range 3 {
		if v, err := Get(ctx, key{1}, load); err != nil || v != 7 {
			t.Fatalf("Get = %d, %v", v, err)
		}
	}
	if loads != 1 {
		t.Fatalf("loads = %d, want 1", loads)
	}
	if _, _ = Get(ctx, key{2}, load); loads != 2 {
		t.Fatalf("another key shared the entry: loads = %d", loads)
	}
	if _, _ = Get(With(context.Background()), key{1}, load); loads != 3 {
		t.Fatalf("another request shared the memo: loads = %d", loads)
	}
}

func TestGetWithoutMemoAlwaysLoads(t *testing.T) {
	loads := 0
	for range 2 {
		_, _ = Get(context.Background(), key{1}, func() (int, error) { loads++; return 1, nil })
	}
	if loads != 2 {
		t.Fatalf("loads = %d, want 2", loads)
	}
}

func TestErrorsAreNotRemembered(t *testing.T) {
	ctx := With(context.Background())
	boom := errors.New("boom")
	if _, err := Get(ctx, key{1}, func() (int, error) { return 0, boom }); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if v, err := Get(ctx, key{1}, func() (int, error) { return 5, nil }); err != nil || v != 5 {
		t.Fatalf("after an error: %d, %v", v, err)
	}
}

func TestForget(t *testing.T) {
	ctx := With(context.Background())
	_, _ = Get(ctx, key{1}, func() (int, error) { return 1, nil })
	Forget(ctx, key{1})
	if v, _ := Get(ctx, key{1}, func() (int, error) { return 2, nil }); v != 2 {
		t.Fatalf("after Forget: %d, want a fresh load", v)
	}
	Forget(context.Background(), key{1}) // no memo: nothing to do
}
