package datapkg

import (
	"context"
	"sync"
	"time"

	"qinqin/internal/periodic"
)

// Builder owns the one goroutine that builds packages. Kicks queue package
// ids; a burst of kicks of one id before its build starts coalesces into
// one build (a kick during the build queues one more, since the build's
// snapshot may predate the change). Builds never overlap, so at most one
// long read transaction is open on the server database at a time.
type Builder struct {
	reg  Registry
	logf func(string, ...any)

	mu        sync.Mutex
	queue     []string
	queued    map[string]bool
	reconcile bool
	running   bool
	// kicks counts the Kick and KickReconcile calls (Kicks).
	kicks uint64
	// panicked counts the reconciles and builds that panicked (Panicked).
	panicked int
	wake     chan struct{}
	idle     []chan struct{}

	// paused holds the builds while it answers true (maintenance, #340);
	// recheck is how often a paused builder looks again. nil: never.
	paused  func(context.Context) bool
	recheck time.Duration

	// extra builds more than packages on the same goroutine (the offline
	// dictionary files, #455); nil: packages only.
	extra Extra
}

// Extra is other work the builder runs between package builds, one item at
// a time, so its long read transactions never overlap a package build: the
// offline dictionary files (internal/offlinedict). Keys it accepts are
// queued like package ids; its Reconcile runs after the registry's.
type Extra interface {
	// Accepts reports whether key is one of its build keys.
	Accepts(key string) bool
	// Build builds one key.
	Build(ctx context.Context, key string) error
	// Reconcile brings its files in line with the database.
	Reconcile(ctx context.Context) error
	// PackChanged returns the keys a changed pack (type, registry id,
	// language) touches.
	PackChanged(ctx context.Context, typ, packID, language string) []string
}

// SetExtra adds e's work to the builder. Call it before Run.
func (b *Builder) SetExtra(e Extra) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.extra = e
}

// SetPause makes the builder hold its queue while paused answers true,
// looking again every recheck (and on Wake). Call it before Run.
func (b *Builder) SetPause(paused func(context.Context) bool, recheck time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.paused, b.recheck = paused, recheck
}

// Wake makes a waiting or paused builder look at its queue again (the end
// of maintenance).
func (b *Builder) Wake() { b.signal() }

// holdWhilePaused waits while the pause holds and there is work; false when
// ctx ended.
func (b *Builder) holdWhilePaused(ctx context.Context) bool {
	b.mu.Lock()
	paused, recheck := b.paused, b.recheck
	b.mu.Unlock()
	if paused == nil {
		return true
	}
	if recheck <= 0 {
		recheck = 30 * time.Second
	}
	for paused(ctx) {
		t := time.NewTimer(recheck)
		select {
		case <-ctx.Done():
			t.Stop()
			return false
		case <-b.wake:
		case <-t.C:
		}
		t.Stop()
	}
	return ctx.Err() == nil
}

// NewBuilder returns a builder of r's packages; logf hears failed builds.
// Nothing is built until Run.
func NewBuilder(r Registry, logf func(string, ...any)) *Builder {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	return &Builder{reg: r, logf: logf, queued: map[string]bool{}, wake: make(chan struct{}, 1)}
}

// Registry returns the builder's registry with Busy wired to the builder,
// so its catalogue says building while work is queued or running.
func (b *Builder) Registry() Registry {
	r := b.reg
	r.Busy = b.Busy
	return r
}

// Kick queues package ids (and keys of the Extra) for a build; other
// strings are ignored.
func (b *Builder) Kick(ids ...string) {
	b.mu.Lock()
	b.kicks++
	for _, id := range ids {
		if b.queued[id] {
			continue
		}
		if _, _, err := ParseID(id); err != nil && (b.extra == nil || !b.extra.Accepts(id)) {
			continue
		}
		b.queued[id] = true
		b.queue = append(b.queue, id)
	}
	b.mu.Unlock()
	b.signal()
}

// KickReconcile queues a Registry.Reconcile (run before queued ids).
func (b *Builder) KickReconcile() {
	b.mu.Lock()
	b.reconcile = true
	b.kicks++
	b.mu.Unlock()
	b.signal()
}

// PackChanged kicks the packages of a changed pack (AffectedIDs); it is the
// hook for packs.WithOnChange.
func (b *Builder) PackChanged(typ, packID, language string) {
	ctx := context.Background()
	ids := AffectedIDs(ctx, b.reg.DB, typ, packID, language)
	b.mu.Lock()
	extra := b.extra
	b.mu.Unlock()
	if extra != nil {
		ids = append(ids, extra.PackChanged(ctx, typ, packID, language)...)
	}
	b.Kick(ids...)
}

func (b *Builder) signal() {
	select {
	case b.wake <- struct{}{}:
	default:
	}
}

// Kicks counts the calls of Kick and KickReconcile (a pack changed, a
// rebuild was asked for): what was read of the packages before a change of
// it may be out of date.
func (b *Builder) Kicks() uint64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.kicks
}

// Busy reports whether work is queued or running.
func (b *Builder) Busy() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.busyLocked()
}

func (b *Builder) busyLocked() bool { return b.running || b.reconcile || len(b.queue) > 0 }

// Run builds queued work until ctx ends. Call it once.
func (b *Builder) Run(ctx context.Context) {
	for {
		b.mu.Lock()
		work := b.reconcile || len(b.queue) > 0
		b.mu.Unlock()
		if work && !b.holdWhilePaused(ctx) {
			b.mu.Lock()
			b.running = false
			b.mu.Unlock()
			return
		}
		b.mu.Lock()
		reconcile, id := b.reconcile, ""
		switch {
		case reconcile:
			b.reconcile = false
		case len(b.queue) > 0:
			id = b.queue[0]
			b.queue = b.queue[1:]
			delete(b.queued, id)
		}
		b.running = reconcile || id != ""
		if !b.running {
			for _, ch := range b.idle {
				close(ch)
			}
			b.idle = nil
		}
		b.mu.Unlock()

		// A reconcile or build that panics is logged and the builder goes on
		// with its queue; the next start's reconcile repairs what it left
		// (#596).
		switch {
		case reconcile:
			b.notePanic(periodic.Recover("packages: reconcile", b.logf, func() {
				if err := b.reg.Reconcile(ctx); err != nil {
					b.logf("packages: reconcile: %v", err)
				}
				if extra := b.extraOf(); extra != nil && ctx.Err() == nil {
					if err := extra.Reconcile(ctx); err != nil {
						b.logf("offline: reconcile: %v", err)
					}
				}
			}))
		case id != "":
			b.notePanic(periodic.Recover("packages: build "+id, b.logf, func() {
				if err := b.build(ctx, id); err != nil {
					b.logf("packages: %v", err)
				}
			}))
		default:
			select {
			case <-ctx.Done():
				b.mu.Lock()
				b.running = false
				b.mu.Unlock()
				return
			case <-b.wake:
			}
		}
		if ctx.Err() != nil {
			b.mu.Lock()
			b.running = false
			b.mu.Unlock()
			return
		}
	}
}

func (b *Builder) build(ctx context.Context, id string) error {
	if extra := b.extraOf(); extra != nil && extra.Accepts(id) {
		return extra.Build(ctx, id)
	}
	return b.reg.build(ctx, id)
}

// notePanic counts a reconcile or build that did not return normally.
func (b *Builder) notePanic(ok bool) {
	if ok {
		return
	}
	b.mu.Lock()
	b.panicked++
	b.mu.Unlock()
}

// Panicked is how many reconciles and builds panicked since the builder
// started: serve logs them and runs on, seed fails on any.
func (b *Builder) Panicked() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.panicked
}

func (b *Builder) extraOf() Extra {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.extra
}

// Wait returns once the builder is idle with nothing queued, or when ctx
// ends. It needs Run to be running (or to start) to return early.
func (b *Builder) Wait(ctx context.Context) error {
	b.mu.Lock()
	if !b.busyLocked() {
		b.mu.Unlock()
		return nil
	}
	ch := make(chan struct{})
	b.idle = append(b.idle, ch)
	b.mu.Unlock()
	select {
	case <-ch:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
