package speech

import (
	"context"
	"strconv"
	"sync"
	"time"

	"qinqin/internal/ratelimit"
)

// Limits are the natural voice's resource limits (api.json limits). The
// per-user state lives in memory only (ratelimit's keyed tables hold HMACs
// of the user id, never a row): no user id is ever stored next to a clip.
type Limits struct {
	// Queue is how many requests may wait server-wide; one more is
	// speech_busy at once.
	Queue int
	// QueueWait is the longest a request waits for its turn (its user's
	// slot and the language's engine), then speech_busy.
	QueueWait time.Duration
	// MissesPerHour is the new syntheses (cache misses) a user may ask for
	// in a rolling hour; RequestsPerHour every request (hits too).
	MissesPerHour   int
	RequestsPerHour int
}

// DefaultLimits are api.json's: a queue of 16 that waits at most 15 s, 120
// misses and 1,200 requests per user and hour. Per user one request is in
// flight (a second waits behind it), and one synthesis runs per language
// at a time; the synthesis timeout (30 s) is the engine manager's.
var DefaultLimits = Limits{Queue: 16, QueueWait: 15 * time.Second, MissesPerHour: 120, RequestsPerHour: 1200}

// limiter enforces Limits: the two hourly budgets as token buckets (a full
// bucket of the hour's budget that refills evenly, so a rolling hour never
// allows more), and the queue.
type limiter struct {
	lim      Limits
	keyer    *ratelimit.Keyer
	misses   *ratelimit.Buckets
	requests *ratelimit.Buckets
	now      func() time.Time

	mu      sync.Mutex
	waiting int                   // requests waiting for a slot
	users   map[int64]*sharedSlot // per user: one request in flight
	langs   map[string]*sharedSlot
}

// sharedSlot is a slot of one holder, kept while anyone holds or waits for
// it.
type sharedSlot struct {
	sem  chan struct{}
	refs int
}

// maxLimitKeys bounds the in-memory budget tables (ratelimit's sampled
// eviction keeps them that size).
const maxLimitKeys = 100_000

func newLimiter(l Limits, now func() time.Time) *limiter {
	if l.Queue < 1 {
		l.Queue = DefaultLimits.Queue
	}
	if l.QueueWait <= 0 {
		l.QueueWait = DefaultLimits.QueueWait
	}
	if l.MissesPerHour < 1 {
		l.MissesPerHour = DefaultLimits.MissesPerHour
	}
	if l.RequestsPerHour < 1 {
		l.RequestsPerHour = DefaultLimits.RequestsPerHour
	}
	return &limiter{
		lim:      l,
		keyer:    ratelimit.NewKeyer(),
		misses:   ratelimit.NewBuckets(ratelimit.BucketPolicy{Burst: l.MissesPerHour, Every: time.Hour / time.Duration(l.MissesPerHour), MaxKeys: maxLimitKeys}),
		requests: ratelimit.NewBuckets(ratelimit.BucketPolicy{Burst: l.RequestsPerHour, Every: time.Hour / time.Duration(l.RequestsPerHour), MaxKeys: maxLimitKeys}),
		now:      now,
		users:    map[int64]*sharedSlot{},
		langs:    map[string]*sharedSlot{},
	}
}

func (l *limiter) key(kind string, user int64) ratelimit.Key {
	return l.keyer.Key("speech", kind, strconv.FormatInt(user, 10))
}

// request spends one of the user's hourly requests; when none is left the
// error is rate_limited with the wait.
func (l *limiter) request(user int64) error {
	if ok, wait := l.requests.Take(l.key("request", user), l.now()); !ok {
		return rateLimited(wait)
	}
	return nil
}

// miss spends one of the user's hourly syntheses.
func (l *limiter) miss(user int64) error {
	if ok, wait := l.misses.Take(l.key("miss", user), l.now()); !ok {
		return rateLimited(wait)
	}
	return nil
}

// ticket is one request's place in the queue: it waits (counted against
// Queue) until it holds what it needs or gives up at its deadline.
type ticket struct {
	l        *limiter
	deadline time.Time
	waiting  bool
	releases []func()
}

// enter queues a request, or answers speech_busy when Queue requests wait
// already.
func (l *limiter) enter() (*ticket, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.waiting >= l.lim.Queue {
		return nil, errBusy
	}
	l.waiting++
	return &ticket{l: l, deadline: time.Now().Add(l.lim.QueueWait), waiting: true}, nil
}

// user takes the user's slot: one request of a user in flight.
func (t *ticket) user(ctx context.Context, user int64) error {
	l := t.l
	return t.take(ctx, slotOf(&l.mu, l.users, user), func() { dropOf(&l.mu, l.users, user) })
}

// lang takes the language's slot: one synthesis per language (process) at
// a time.
func (t *ticket) lang(ctx context.Context, lang string) error {
	l := t.l
	return t.take(ctx, slotOf(&l.mu, l.langs, lang), func() { dropOf(&l.mu, l.langs, lang) })
}

// slotOf is m's slot of k, made when nobody holds or waits for it; the
// caller gives it back with dropOf.
func slotOf[K comparable](mu *sync.Mutex, m map[K]*sharedSlot, k K) *sharedSlot {
	mu.Lock()
	defer mu.Unlock()
	s := m[k]
	if s == nil {
		s = &sharedSlot{sem: make(chan struct{}, 1)}
		m[k] = s
	}
	s.refs++
	return s
}

func dropOf[K comparable](mu *sync.Mutex, m map[K]*sharedSlot, k K) {
	mu.Lock()
	defer mu.Unlock()
	if s := m[k]; s != nil {
		if s.refs--; s.refs <= 0 {
			delete(m, k)
		}
	}
}

// take waits for s until the ticket's deadline (speech_busy) or the end of
// ctx (its error).
func (t *ticket) take(ctx context.Context, s *sharedSlot, drop func()) error {
	timer := time.NewTimer(time.Until(t.deadline))
	defer timer.Stop()
	select {
	case s.sem <- struct{}{}:
	case <-timer.C:
		drop()
		return errBusy
	case <-ctx.Done():
		drop()
		return ctx.Err()
	}
	t.releases = append(t.releases, func() {
		<-s.sem
		drop()
	})
	return nil
}

// run stops counting the ticket as waiting: it runs, or another request
// runs for it.
func (t *ticket) run() {
	if !t.waiting {
		return
	}
	t.waiting = false
	t.l.mu.Lock()
	t.l.waiting--
	t.l.mu.Unlock()
}

// done leaves the queue and gives back every slot, last taken first.
func (t *ticket) done() {
	t.run()
	for i := len(t.releases) - 1; i >= 0; i-- {
		t.releases[i]()
	}
	t.releases = nil
}

// retrySeconds rounds a wait up to whole seconds, at least 1.
func retrySeconds(d time.Duration) int {
	return max(int((d+time.Second-1)/time.Second), 1)
}
