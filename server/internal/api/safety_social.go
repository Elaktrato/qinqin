package api

import (
	"context"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"qinqin/internal/dbx"
	"qinqin/internal/model"
	"qinqin/internal/permissions"
	"qinqin/internal/ratelimit"
	"qinqin/internal/safety"
)

// The social guard (#329, docs/contracts/safety/README.md "For later
// social features"). Every route by which one person reaches another, or
// sees what another shared, is declared in socialRoutes and must make the
// interaction decision (safety.CanInteract) on every successful answer:
//
//   - requireInteract(w, r, me, other) for a route about one other person
//     (refused: 404 not_found, like an unknown id: blocking is silent);
//   - blockedPeers(r, me) for a list route (a feed, shared decks), which
//     then leaves those people out.
//
// handler() wraps each declared route in guardSocial: a declared route that
// answers below 400 without either check trips the guard (a log line in
// production; a panic, so a 500 and a failed test, in every api test
// server). TestEverySocialRouteIsDeclared fails on an undeclared route
// whose path names a social thing; TestEverySocialRouteHasABlockProbe fails
// on a declared route without a probe that crosses a block.

// socialRoutes maps each social route pattern to how it finds the other
// person (documentation for the reader and the probe).
var socialRoutes = map[string]string{
	// Friends (#236): every one also checks the other person's social permission (canReach).
	"GET /api/friends":                      "list: each friend and each requester (canReach)",
	"GET /api/friends/candidates":           "list: each person the caller's groups show (canReach)",
	"POST /api/friend-requests":             "the userId or the account of the exact name or email (canReach, silent: 202 either way)",
	"POST /api/friend-requests/{id}/accept": "the request's sender",
	"POST /api/friends/{userId}/nudges":     "the friend in the path",
	"GET /api/friends/nudges":               "list: each nudge's sender (canReach)",
	"PUT /api/friends/{userId}/goal":        "the friend in the path",
	// Profiles (#364): the person in the path (canReach), then their audiences.
	"GET /api/people/{id}": "the person in the path (canReach); only someone linked to them",
	// The notification inbox (#365): each item's actor (CanInteract).
	"GET /api/notifications": "list: each item's actor (blockedPeers, CanInteract)",
	// Group challenges (#334): the participants a viewer sees.
	"GET /api/challenges/{id}": "list: each participant (reachOf, their social permission, active in the group)",
	// The weekly group board: the people on it a viewer sees.
	"GET /api/groups/{id}/board": "list: each person on the board (reachOf, their social permission, active in the group)",
	// Journal sharing (#59): every one also checks the other person's shareJournal permission (journalReach).
	"PUT /api/journal/entries/{id}/share":       "each person in people (a friend in reach); a group's members get notices only in reach",
	"GET /api/journal/shared":                   "list: each share's owner (journalReach)",
	"GET /api/journal/shared/{id}":              "the share's owner; the owner: each commenter (journalReach)",
	"POST /api/journal/shared/{id}/comments":    "the share's owner and the author replied to",
	"POST /api/journal/shared/{id}/corrections": "the share's owner",
	"GET /api/journal/shared/notices":           "list: each notice's actor (journalReach)",
	// The shared library (#322): every one also checks the other person's shareTexts permission (libraryReach).
	"PUT /api/library/books/{id}/share":             "the groups' members: none is reached here; the list and the reader check each one",
	"GET /api/library/shared":                       "list: each shared book's owner (libraryReach)",
	"POST /api/library/shared/{id}/open":            "the shared book's owner",
	"GET /api/library/books/{id}/shared-highlights": "list: each highlight's author (libraryReach)",
	// Shared notes (#332): every one also checks the other person's shareNotes permission (noteReach).
	"GET /api/entries/{id}/shared-notes":  "list: each note's author, also of an anonymous note (noteReach)",
	"GET /api/shared-notes":               "list: each note's author on the caller's words, also of an anonymous note (noteReach)",
	"POST /api/entries/{id}/shared-notes": "the audience: none is reached here; each reader's list checks the author",
	"PUT /api/shared-notes/{id}/vote":     "the note's author (noteReach)",
	// Dictionary corrections (#333): a suggestion reaches only the scope's reviewers.
	"POST /api/entries/{id}/corrections":                        "the scope's reviewers: none is reached here; each queue checks the author",
	"GET /api/admin/corrections":                                "list: each suggestion's author (blockedPeers)",
	"POST /api/admin/corrections/{id}/decision":                 "the suggestion's author (approve, reject); reverting ends contact, also across a block",
	"GET /api/groups/{id}/corrections":                          "list: each suggestion's author (blockedPeers)",
	"POST /api/groups/{id}/corrections/{correctionId}/decision": "the suggestion's author (approve, reject); reverting ends contact, also across a block",
}

// socialSegments are the path segments that make a route social: one whose
// pattern holds any of them must be declared in socialRoutes or exempted
// in notSocial.
var socialSegments = []string{
	"friends", "friend-requests", "nudges", "nudge", "shared", "share", "shares", "comments", "ratings", "feed",
	"challenges", "corrections", "messages", "peers", "follow", "followers", "reactions",
	// #330 review authz-2: segments are compared whole, so these were not seen.
	"shared-decks", "activity", "avatars",
}

// notSocial exempts routes whose path holds a social segment but which
// connect nobody to anybody, each with its reason.
var notSocial = map[string]string{
	// #330 review authz-2: found once the guard saw "avatars". The address
	// names the picture by a 128-bit hash of its content and is only given
	// out in answers that already made the person's reach check.
	"GET /api/avatars/{user}/{hash}":     "a picture by the content hash an answer that passed the reach check named",
	"GET /api/stats/activity":            "the caller's own study activity; reaches nobody",
	"PUT /api/friends/sharing":           "the caller's own switches; reaches nobody",
	"DELETE /api/friend-requests/{id}":   "declining or cancelling a request ends contact, also across a block",
	"DELETE /api/friends/{userId}":       "ending a friendship ends contact, also across a block",
	"PUT /api/friends/{userId}/mute":     "the caller's own setting about a friend; reaches nobody",
	"POST /api/friends/nudges/{id}/seen": "the caller's own notice; reaches nobody",
	"DELETE /api/friends/{userId}/goal":  "ending the shared goal ends contact, also across a block",
	// Group challenges (#334).
	"GET /api/challenges":              "the caller's groups' challenges with counts and the caller's own target; no other person is named",
	"POST /api/groups/{id}/challenges": "creating a challenge reaches nobody; members join it themselves",
	"DELETE /api/challenges/{id}":      "removing content ends contact, also across a block",
	"PUT /api/challenges/{id}/me":      "the caller's own target; reaches nobody",
	"DELETE /api/challenges/{id}/me":   "leaving a challenge ends contact, also across a block",
	"POST /api/challenges/{id}/seen":   "the caller's own notice; reaches nobody",
	// The weekly group board.
	"PUT /api/groups/{id}/board/me": "the caller's own place on the board; reaches nobody",
	// Journal sharing (#59).
	"GET /api/journal/entries/{id}/share":                  "the caller's own entry's audience; reaches nobody",
	"DELETE /api/journal/entries/{id}/share":               "ending a share ends contact, also across a block",
	"PUT /api/journal/shared/{id}/corrections/{commentId}": "the owner's decision on their own entry (a notice goes only to people in reach)",
	"DELETE /api/journal/shared/{id}/comments/{commentId}": "removing content ends contact, also across a block",
	"POST /api/journal/shared/notices/seen":                "the caller's own notices; reaches nobody",
	// The shared library (#322).
	"GET /api/library/books/{id}/share":    "the caller's own book's groups; reaches nobody",
	"DELETE /api/library/books/{id}/share": "ending a share ends contact, also across a block",
	// Dictionary corrections (#333).
	"GET /api/corrections/mine":               "the caller's own suggestions; the reviewer is never named",
	"DELETE /api/corrections/{id}":            "withdrawing one's own suggestion reaches nobody",
	"GET /api/admin/corrections/export":       "the approved corrections without any person named",
	"GET /api/groups/{id}/corrections/export": "the group's approved corrections without any person named",
	// Offline dictionaries (#455).
	"GET /api/offline/corrections": "the approved corrections the caller sees, without any person named",
}

// undeclaredSocialRoutes is the rule of TestEverySocialRouteIsDeclared:
// the patterns with a social segment that are neither declared nor exempt.
func undeclaredSocialRoutes(patterns []string, declared, exempt map[string]string) []string {
	var out []string
	for _, p := range patterns {
		if _, ok := declared[p]; ok {
			continue
		}
		if _, ok := exempt[p]; ok {
			continue
		}
		path := p
		if i := strings.IndexByte(p, ' '); i >= 0 {
			path = p[i+1:]
		}
		for _, seg := range strings.Split(path, "/") {
			if slices.Contains(socialSegments, strings.ToLower(seg)) {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

type socialCheckKey struct{}

// socialCheck is the marker guardSocial puts on a social request.
type socialCheck struct{ done atomic.Bool }

func markSocialChecked(r *http.Request) {
	if c, ok := r.Context().Value(socialCheckKey{}).(*socialCheck); ok {
		c.done.Store(true)
	}
}

// statusRecorder keeps the status a handler answered.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// socialGuardTest is set by the test build (export_test.go): the guard
// then holds the answer back and, on a trip, answers 500 instead, so the
// test sees the failure.
var socialGuardTest func(pattern string)

// heldResponse buffers an answer (test builds only).
type heldResponse struct {
	header http.Header
	status int
	body   []byte
}

func (h *heldResponse) Header() http.Header { return h.header }
func (h *heldResponse) WriteHeader(code int) {
	if h.status == 0 {
		h.status = code
	}
}
func (h *heldResponse) Write(b []byte) (int, error) {
	if h.status == 0 {
		h.status = http.StatusOK
	}
	h.body = append(h.body, b...)
	return len(b), nil
}

// replayHeld sends a held answer on (its status is the handler's own).
func (h *heldResponse) replayHeld(w http.ResponseWriter) {
	if h.status != 0 {
		w.WriteHeader(h.status)
	}
	_, _ = w.Write(h.body)
}

// guardSocial wraps a declared social route (see above).
func (s *server) guardSocial(pattern string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c := &socialCheck{}
		r = r.WithContext(context.WithValue(r.Context(), socialCheckKey{}, c))
		if socialGuardTest != nil {
			h := &heldResponse{header: w.Header()}
			next(h, r)
			if h.status != 0 && h.status < 400 && !c.done.Load() {
				socialGuardTest(pattern)
				writeError(w, http.StatusInternalServerError, "internal", "social route without an interaction check: "+pattern)
				return
			}
			h.replayHeld(w)
			return
		}
		rec := &statusRecorder{ResponseWriter: w}
		next(rec, r)
		if rec.status != 0 && rec.status < 400 && !c.done.Load() {
			log.Printf("safety: social route %s answered %d without an interaction check (safety.CanInteract)", pattern, rec.status)
		}
	}
}

// safetyStore is the safety store of this server: the account disable
// for suspensions, and the contact rule once #236 ships directContact.
func (s *server) safetyStore() *safety.Store {
	st := &safety.Store{DB: s.db, Now: s.test.clock, Suspend: func(ctx context.Context, actorID, userID int64) error {
		return s.users.SetDisabled(ctx, actorID, userID, true)
	}}
	if permissions.Known(string(permissions.DirectContact)) {
		st.Contact = func(ctx context.Context, q dbx.Querier, userID int64) (bool, error) {
			d, err := permissions.AllowedUser(ctx, q, userID, permissions.DirectContact)
			return d.Allowed, err
		}
	}
	return st
}

// requireInteract is the interaction check of a route about one other
// person: false means a response was written (404 not_found, exactly like
// an unknown person or object, or 500).
func (s *server) requireInteract(w http.ResponseWriter, r *http.Request, me *model.User, other int64) bool {
	ok, err := s.safetyStore().CanInteract(r.Context(), me.ID, other)
	if err != nil {
		writeInternal(w, r, err)
		return false
	}
	markSocialChecked(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return false
	}
	return true
}

// reachOf is the interaction check of a list route that names other
// people (#330 review authz-2): ok(id) is safety.CanInteract (blocks and the
// contact rule), asked once per person for the request. A failed check
// leaves the person out and is kept in err; the handler answers 500 when err
// is set after building the list.
func (s *server) reachOf(r *http.Request, me *model.User) *reach {
	markSocialChecked(r)
	return &reach{s: s, r: r, me: me.ID, seen: map[int64]bool{}}
}

type reach struct {
	s    *server
	r    *http.Request
	me   int64
	seen map[int64]bool
	err  error
}

func (x *reach) ok(id int64) bool {
	if id == x.me {
		return true
	}
	if v, done := x.seen[id]; done {
		return v
	}
	v, err := x.s.safetyStore().CanInteract(x.r.Context(), x.me, id)
	if err != nil && x.err == nil {
		x.err = err
	}
	x.seen[id] = v && err == nil
	return x.seen[id]
}

// blockedPeers is the interaction check of a list route: the people the
// caller has blocked or is blocked by, whom the list leaves out (a store
// that pages in SQL uses safety.NotBlockedSQL and still calls this, or
// markSocialChecked through it, once).
func (s *server) blockedPeers(r *http.Request, me *model.User) (map[int64]bool, error) {
	peers, err := safety.BlockedPeers(r.Context(), s.db, me.ID)
	if err == nil {
		markSocialChecked(r)
	}
	return peers, err
}

// The social actions with a daily budget per user (#329). Each is one
// named throttle "social-<action>" (internal/metrics' throttleNames lists
// them; a test keeps both in step).
var socialActions = map[string]int{
	"friend-request": 20,
	"nudge":          20,
	"comment":        100,
	"share":          50,
	"publish":        10,
	"report":         20,
	"suggest":        30,  // dictionary corrections (#333)
	"rate":           100, // ratings of shared decks (#336)
	"challenge":      20,  // group challenges created (#334)
}

func socialThrottle(action string) string { return "social-" + action }

// socialPolicies are the buckets of socialActions: the day's allowance at
// once, refilling evenly over a day.
func socialPolicies() map[string]ratelimit.BucketPolicy {
	out := map[string]ratelimit.BucketPolicy{}
	for a, perDay := range socialActions {
		out[socialThrottle(a)] = ratelimit.BucketPolicy{Burst: perDay, Every: 24 * time.Hour / time.Duration(perDay), MaxKeys: authTableCap}
	}
	return out
}

// socialBudget spends one of userID's daily allowance of a social action;
// false means 429 rate_limited was written.
func (s *server) socialBudget(w http.ResponseWriter, userID int64, action string) bool {
	if _, ok := socialActions[action]; !ok {
		panic("api: unknown social action " + action)
	}
	name := socialThrottle(action)
	if ok, retry := s.authLimiter(name).Allow(int64Key(userID)); !ok {
		s.logThrottled(name)
		writeRateLimitedAs(w, retry, "requests of this kind today")
		return false
	}
	return true
}
