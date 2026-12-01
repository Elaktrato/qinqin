package search_test

import (
	"context"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/search"
)

// qinqin doctor (#309): pieces the index lost, a damaged FTS index, and the
// rebuild that repairs both.
func TestCheckFindsLostPiecesAndADamagedIndex(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	alice := dbtest.User(t, f.db, "alice")
	ws := dbtest.Workspace(t, f.db, alice, "zh")
	f.journal(t, alice, ws, "j1", "今天", "我去了北京")
	f.journal(t, alice, ws, "j2", "明天", "我要去上海")
	f.sentence(t, alice, f.entry(t, "zh", "好"), "你好", "hello")
	if err := f.ix.Drain(ctx, 0); err != nil {
		t.Fatal(err)
	}
	h, err := search.Check(ctx, f.db)
	if err != nil {
		t.Fatal(err)
	}
	if h.Missing != 0 || h.Damaged != "" {
		t.Fatalf("a drained index: %+v", h)
	}
	// Lost: an indexed row deleted behind the triggers' back.
	f.exec(t, `DELETE FROM search_docs WHERE ref = 'j1'`)
	if h, _ = search.Check(ctx, f.db); h.Missing != 1 {
		t.Fatalf("one lost piece: %+v", h)
	}
	// Queued pieces are not lost.
	f.journal(t, alice, ws, "j3", "后天", "我要回家")
	if h, _ = search.Check(ctx, f.db); h.Missing != 1 || h.Queued != 1 {
		t.Fatalf("a queued piece: %+v", h)
	}
	// Damaged: the FTS index no longer matches its content table.
	f.exec(t, `UPDATE search_docs SET body = '完全不同的内容' WHERE ref = 'j2'`)
	f.exec(t, `DROP TRIGGER search_docs_au`)
	f.exec(t, `UPDATE search_docs SET body = '再一次不同' WHERE ref = 'j2'`)
	if h, _ = search.Check(ctx, f.db); h.Damaged == "" {
		t.Fatalf("a damaged index passed: %+v", h)
	}
	if err := f.ix.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	if h, _ = search.Check(ctx, f.db); h.Missing != 0 || h.Damaged != "" || h.Queued != 0 {
		t.Fatalf("after the rebuild: %+v", h)
	}
}
