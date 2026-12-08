package api

import (
	"sync"
	"testing"
)

func TestPerUserSlotsLimitEachUser(t *testing.T) {
	var p perUserSlots
	r1, ok1 := p.acquire(1, 2)
	r2, ok2 := p.acquire(1, 2)
	if !ok1 || !ok2 {
		t.Fatal("the first two slots must be free")
	}
	if _, ok := p.acquire(1, 2); ok {
		t.Fatal("a third slot was given")
	}
	if _, ok := p.acquire(2, 2); !ok {
		t.Fatal("another user is limited by user 1's slots")
	}
	r1()
	r1() // a second release gives nothing back twice
	if n := p.count(1); n != 1 {
		t.Fatalf("count after one release = %d, want 1", n)
	}
	r3, ok := p.acquire(1, 2)
	if !ok {
		t.Fatal("a released slot is not free again")
	}
	if _, ok := p.acquire(1, 2); ok {
		t.Fatal("a double release freed two slots")
	}
	r2()
	r3()
	if n := p.count(1); n != 0 {
		t.Fatalf("count after every release = %d, want 0", n)
	}
	if _, held := p.n[1]; held {
		t.Fatal("a user without slots stays in the map")
	}
}

func TestPerUserSlotsOneSlot(t *testing.T) {
	var p perUserSlots
	release, ok := p.acquire(7, 1)
	if !ok {
		t.Fatal("the slot must be free")
	}
	if _, ok := p.acquire(7, 1); ok {
		t.Fatal("a second run was allowed")
	}
	release()
	if _, ok := p.acquire(7, 1); !ok {
		t.Fatal("the slot is not free after release")
	}
}

func TestPerUserSlotsConcurrent(t *testing.T) {
	var p perUserSlots
	const limit = 3
	var mu sync.Mutex
	held, peak := 0, 0
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			release, ok := p.acquire(1, limit)
			if !ok {
				return
			}
			mu.Lock()
			held++
			peak = max(peak, held)
			mu.Unlock()
			mu.Lock()
			held--
			mu.Unlock()
			release()
		}()
	}
	wg.Wait()
	if peak > limit {
		t.Fatalf("%d slots held at once, limit %d", peak, limit)
	}
	if n := p.count(1); n != 0 {
		t.Fatalf("count after all = %d", n)
	}
}
