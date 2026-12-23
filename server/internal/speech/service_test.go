package speech

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/overlay"
	"qinqin/internal/pack"
	"qinqin/internal/speech/engine"
)

func zhReq(text, reading string) Request {
	r := Request{Lang: "zh", Text: str(text), Voice: "female"}
	if reading != "" {
		r.Reading = str(reading)
	}
	return r
}

// wantErr checks that err is an *Error of status and code.
func wantErr(t *testing.T, err error, status int, code string) *Error {
	t.Helper()
	var se *Error
	if !errors.As(err, &se) || se.Status != status || se.Code != code {
		t.Fatalf("error %v, want %d %s", err, status, code)
	}
	return se
}

// putZh adds a zh entry to the lexicon and returns its id.
func putZh(t *testing.T, f *fixture, key, reading string, forms ...string) int64 {
	t.Helper()
	st := lexicon.Store{DB: f.db}
	var dict int64
	if err := f.db.QueryRow(`SELECT id FROM dictionaries WHERE pack_id = 'cedict'`).Scan(&dict); err != nil {
		if err := f.db.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at)
			VALUES ('cedict', 'cedict', '1', 'CC-BY-SA', 'test', '2026-01-01T00:00:00Z') RETURNING id`).Scan(&dict); err != nil {
			t.Fatal(err)
		}
	}
	e := &lexicon.Entry{Language: "zh", Kind: "word", Key: key, Readings: []lexicon.Reading{{Type: "pinyin", Value: reading}},
		Senses: []lexicon.Sense{{Glosses: []string{key}}}}
	for _, fm := range forms {
		e.Forms = append(e.Forms, lexicon.Form{Text: fm})
	}
	id, err := st.Put(context.Background(), e, dict)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// expand is api.json's "$repeat:<s>:<n>".
func expand(s string) string {
	if !strings.HasPrefix(s, "$repeat:") {
		return s
	}
	rest := strings.TrimPrefix(s, "$repeat:")
	i := strings.LastIndex(rest, ":")
	n, _ := strconv.Atoi(rest[i+1:])
	return strings.Repeat(rest[:i], n)
}

// requestOf is an api.json body as a Request; false for a body with a
// member the service has no field for (the route's strict decoding answers
// those, task C7).
func requestOf(body map[string]any) (Request, bool) {
	var r Request
	for k, v := range body {
		switch k {
		case "lang":
			r.Lang, _ = v.(string)
		case "voice":
			r.Voice, _ = v.(string)
		case "text":
			s, _ := v.(string)
			r.Text = str(expand(s))
		case "reading":
			s, _ := v.(string)
			r.Reading = str(expand(s))
		case "entryId":
			n, _ := v.(float64)
			r.EntryID = id64(int64(n))
		default:
			return r, false
		}
	}
	return r, true
}

// api.json speak: every valid body gives a clip of the pattern (the same
// one for the text with its reading and for the entry), every invalid one
// its status and code. The seed is the contract's: both packs and the
// entry 学校 (xuéxiào), id 1.
func TestSpeakContract(t *testing.T) {
	var fx struct {
		Speak struct {
			ClipPattern string `json:"clipPattern"`
			Valid       []struct {
				Name   string         `json:"name"`
				Body   map[string]any `json:"body"`
				Answer *struct {
					Clip    string  `json:"clip"`
					Seconds float64 `json:"seconds"`
				} `json:"answer"`
			} `json:"valid"`
			Invalid []struct {
				Name   string         `json:"name"`
				Body   map[string]any `json:"body"`
				Status int            `json:"status"`
				Error  string         `json:"error"`
			} `json:"invalid"`
		} `json:"speak"`
		Limits struct {
			MaxTextRunes          int `json:"maxTextRunes"`
			MaxTokens             int `json:"maxTokens"`
			BusyRetryAfterSeconds int `json:"busyRetryAfterSeconds"`
		} `json:"limits"`
	}
	contract(t, "api.json", &fx)
	if fx.Limits.MaxTextRunes != MaxTextRunes || fx.Limits.BusyRetryAfterSeconds != BusyRetryAfter {
		t.Errorf("limits %+v disagree with the service", fx.Limits)
	}
	f := newFixture(t, Limits{})
	if id := putZh(t, f, "学校", "xuéxiào", "学校"); id != 1 {
		t.Fatalf("the entry is %d, want 1", id)
	}
	ctx := context.Background()
	pattern := regexp.MustCompile(fx.Speak.ClipPattern)
	clips := map[string]string{}
	for _, c := range fx.Speak.Valid {
		req, ok := requestOf(c.Body)
		if !ok {
			t.Fatalf("%s: unexpected member", c.Name)
		}
		res, err := f.svc.Speak(ctx, 1, req)
		if err != nil {
			t.Errorf("%s: %v", c.Name, err)
			continue
		}
		if !pattern.MatchString(res.Clip()) {
			t.Errorf("%s: clip %s", c.Name, res.Clip())
		}
		if c.Answer != nil {
			if res.Seconds != c.Answer.Seconds {
				t.Errorf("%s: seconds %v, want %v", c.Name, res.Seconds, c.Answer.Seconds)
			}
			if prev, ok := clips[c.Answer.Clip]; ok && prev != res.Clip() {
				t.Errorf("%s: clip %s, want the same clip as before (%s)", c.Name, res.Clip(), prev)
			}
			for other, clip := range clips {
				if other != c.Answer.Clip && clip == res.Clip() {
					t.Errorf("%s: the clip of another body", c.Name)
				}
			}
			clips[c.Answer.Clip] = res.Clip()
		}
	}
	for _, c := range fx.Speak.Invalid {
		req, ok := requestOf(c.Body)
		if !ok {
			continue // an unknown member: the route's strict decoding (C7)
		}
		_, err := f.svc.Speak(ctx, 1, req)
		var se *Error
		if !errors.As(err, &se) || se.Status != c.Status || se.Code != c.Error {
			t.Errorf("%s: %v, want %d %s", c.Name, err, c.Status, c.Error)
		}
	}
}

// A hit never calls the engine; the same text and voice from two users is
// one row and one synthesis; another voice is another clip.
func TestSpeakSharesTheClip(t *testing.T) {
	f := newFixture(t, Limits{})
	ctx := context.Background()
	a, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.svc.Speak(ctx, 2, zhReq(" 学校\n", "xué xiào"))
	if err != nil {
		t.Fatal(err)
	}
	if a != b || f.eng.count() != 1 || f.rows(t) != 1 {
		t.Errorf("%v %v: %d syntheses, %d rows; want one clip", a, b, f.eng.count(), f.rows(t))
	}
	if a.Seconds != 0.5 {
		t.Errorf("seconds %v, want 0.5", a.Seconds)
	}
	male := zhReq("学校", "xuéxiào")
	male.Voice = "male"
	c, err := f.svc.Speak(ctx, 1, male)
	if err != nil || c.Key == a.Key || f.eng.count() != 2 {
		t.Errorf("the male voice: %v %v, %d syntheses", c, err, f.eng.count())
	}
	// The ids the engine got are the front end's (ㄒ月2ㄒ要4, wrapped in the pad).
	if ids := f.eng.ids[0]; len(ids) != 8 || ids[0] != 0 || ids[7] != 0 {
		t.Errorf("ids %v", ids)
	}
}

// Concurrent requests for the same clip share one synthesis
// (singleflight), across users.
func TestSpeakConcurrentMissesShareOneSynthesis(t *testing.T) {
	f := newFixture(t, Limits{})
	f.eng.block, f.eng.started = make(chan struct{}), make(chan struct{}, 8)
	ctx := context.Background()
	const n = 5
	var wg sync.WaitGroup
	results := make([]Result, n)
	errs := make([]error, n)
	wg.Add(1)
	go func() {
		defer wg.Done()
		results[0], errs[0] = f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào"))
	}()
	<-f.eng.started
	for i := 1; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = f.svc.Speak(ctx, int64(i+1), zhReq("学校", "xuéxiào"))
		}()
	}
	waitFor(t, func() bool { return f.svc.sharing("", n-1) })
	close(f.eng.block)
	wg.Wait()
	for i := range n {
		if errs[i] != nil || results[i] != results[0] {
			t.Errorf("request %d: %v %v", i, results[i], errs[i])
		}
	}
	if f.eng.count() != 1 || f.rows(t) != 1 {
		t.Errorf("%d syntheses, %d rows; want 1", f.eng.count(), f.rows(t))
	}
}

// waitFor polls cond for up to 5 s.
func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatal("condition not reached")
}

// sharing reports whether waiters requests wait for a flight (any key when
// key is "").
func (s *Service) sharing(key string, waiters int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, f := range s.flights {
		if (key == "" || k == key) && f.waiters == waiters {
			return true
		}
	}
	return false
}

// waiting is how many requests wait in the queue.
func (s *Service) waiting() int {
	s.lim.mu.Lock()
	defer s.lim.mu.Unlock()
	return s.lim.waiting
}

// The guard: NaN once is retried with "." appended and succeeds; NaN twice
// is speech_failed and stores nothing; an engine failure is speech_failed.
func TestSpeakGuard(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, Limits{})
	f.eng.nan = 1
	if _, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào")); err != nil {
		t.Fatal(err)
	}
	if f.eng.count() != 2 || len(f.eng.ids[1]) != len(f.eng.ids[0])+1 || f.rows(t) != 1 {
		t.Errorf("NaN once: %d syntheses (%v), %d rows", f.eng.count(), f.eng.ids, f.rows(t))
	}

	f = newFixture(t, Limits{})
	f.eng.nan = 2
	_, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào"))
	wantErr(t, err, http.StatusBadGateway, "speech_failed")
	if f.eng.count() != 2 || f.rows(t) != 0 {
		t.Errorf("NaN twice: %d syntheses, %d rows", f.eng.count(), f.rows(t))
	}

	f = newFixture(t, Limits{})
	f.eng.err = &engine.EngineError{Code: "synth_failed"}
	_, err = f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào"))
	wantErr(t, err, http.StatusBadGateway, "speech_failed")
	if !strings.Contains(f.logs.String(), "speech_failed") {
		t.Errorf("the failure is not logged: %q", f.logs.String())
	}
}

// One request of a user is in flight: a second waits behind it, and does
// not reach the engine until the first is done.
func TestSpeakOneRequestPerUserInFlight(t *testing.T) {
	f := newFixture(t, Limits{})
	f.eng.block, f.eng.started = make(chan struct{}), make(chan struct{}, 8)
	ctx := context.Background()
	done := make(chan error, 2)
	go func() { _, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào")); done <- err }()
	<-f.eng.started
	go func() { _, err := f.svc.Speak(ctx, 1, zhReq("学", "xué")); done <- err }()
	waitFor(t, func() bool { return f.svc.waiting() == 1 })
	if n := f.eng.count(); n != 1 {
		t.Fatalf("%d syntheses while the first runs, want 1", n)
	}
	// Another user's request for another clip waits for the language's
	// engine, not for user 1.
	go func() { _, err := f.svc.Speak(ctx, 2, zhReq("校", "xiào")); done <- err }()
	waitFor(t, func() bool { return f.svc.waiting() == 2 })
	close(f.eng.block)
	for range 3 {
		if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	}
	if f.eng.count() != 3 {
		t.Errorf("%d syntheses, want 3", f.eng.count())
	}
}

// The queue: one more than Queue waiting is speech_busy at once, and a
// request that waits longer than QueueWait is speech_busy with
// Retry-After 5.
func TestSpeakQueue(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, Limits{Queue: 1, QueueWait: time.Minute})
	f.eng.block, f.eng.started = make(chan struct{}), make(chan struct{}, 8)
	done := make(chan error, 2)
	go func() { _, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào")); done <- err }()
	<-f.eng.started
	go func() { _, err := f.svc.Speak(ctx, 2, zhReq("学", "xué")); done <- err }()
	waitFor(t, func() bool { return f.svc.waiting() == 1 })
	_, err := f.svc.Speak(ctx, 3, zhReq("校", "xiào"))
	if se := wantErr(t, err, http.StatusServiceUnavailable, "speech_busy"); se.RetryAfter != 5 {
		t.Errorf("Retry-After %d, want 5", se.RetryAfter)
	}
	// A hit never queues.
	close(f.eng.block)
	for range 2 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}

	f = newFixture(t, Limits{QueueWait: 50 * time.Millisecond})
	f.eng.block, f.eng.started = make(chan struct{}), make(chan struct{}, 8)
	go func() { _, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào")); done <- err }()
	<-f.eng.started
	start := time.Now()
	_, err = f.svc.Speak(ctx, 1, zhReq("学", "xué"))
	if se := wantErr(t, err, http.StatusServiceUnavailable, "speech_busy"); se.RetryAfter != 5 || time.Since(start) < 50*time.Millisecond {
		t.Errorf("Retry-After %d after %v", se.RetryAfter, time.Since(start))
	}
	if f.svc.waiting() != 0 {
		t.Errorf("%d still waiting", f.svc.waiting())
	}
	close(f.eng.block)
	if err := <-done; err != nil {
		t.Error(err)
	}
	// The slots are given back: the user may ask again.
	if _, err := f.svc.Speak(ctx, 1, zhReq("学", "xué")); err != nil {
		t.Error(err)
	}
	f.svc.lim.mu.Lock()
	users, langs := len(f.svc.lim.users), len(f.svc.lim.langs)
	f.svc.lim.mu.Unlock()
	if users != 0 || langs != 0 {
		t.Errorf("slots left: %d users, %d languages", users, langs)
	}
}

// The hourly budgets: new syntheses and all requests, per user, each 429
// rate_limited with Retry-After; a hit spends no synthesis.
func TestSpeakRateLimits(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, Limits{MissesPerHour: 1, RequestsPerHour: 3})
	if _, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào")); err != nil {
		t.Fatal(err)
	}
	_, err := f.svc.Speak(ctx, 1, zhReq("学", "xué"))
	if se := wantErr(t, err, http.StatusTooManyRequests, "rate_limited"); se.RetryAfter < 3000 || se.RetryAfter > 3600 {
		t.Errorf("misses: Retry-After %d, want about an hour", se.RetryAfter)
	}
	if _, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào")); err != nil {
		t.Errorf("a hit after the misses ran out: %v", err)
	}
	_, err = f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào"))
	if se := wantErr(t, err, http.StatusTooManyRequests, "rate_limited"); se.RetryAfter < 1 || se.RetryAfter > 1200 {
		t.Errorf("requests: Retry-After %d", se.RetryAfter)
	}
	// Another user has budgets of their own.
	if _, err := f.svc.Speak(ctx, 2, zhReq("学", "xué")); err != nil {
		t.Errorf("user 2: %v", err)
	}
}

// Chinese text without a reading is read with the installed dictionaries;
// without one that reads it, it is speech_no_reading.
func TestSpeakZhReadsWithTheDictionaries(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, Limits{})
	_, err := f.svc.Speak(ctx, 1, zhReq("学校", ""))
	wantErr(t, err, http.StatusUnprocessableEntity, "speech_no_reading")
	putZh(t, f, "学校", "xué xiào", "学校")
	a, err := f.svc.Speak(ctx, 1, zhReq("学校", ""))
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào"))
	if err != nil || a != b {
		t.Errorf("the dictionary's reading gives %v, the card's %v (%v)", a, b, err)
	}
}

// An entry id reads the entry's form and first reading, after the
// visibility check: an unknown entry, a local dictionary's headword for a
// caller who may not see it, or another language is refused.
func TestSpeakEntry(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, Limits{})
	id := putZh(t, f, "学校", "xuéxiào", "学校")
	local := putZh(t, f, lexicon.LocalKey("my-dict", "学校", "xuéxiào"), "xuéxiào", "学校")
	byText, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào"))
	if err != nil {
		t.Fatal(err)
	}
	byEntry, err := f.svc.Speak(ctx, 1, Request{Lang: "zh", EntryID: id64(id), Voice: "female"})
	if err != nil || byEntry != byText {
		t.Errorf("entry: %v %v, want %v", byEntry, err, byText)
	}
	_, err = f.svc.Speak(ctx, 1, Request{Lang: "zh", EntryID: id64(999), Voice: "female"})
	wantErr(t, err, http.StatusNotFound, "not_found")
	if _, err := f.svc.Speak(ctx, 1, Request{Lang: "zh", EntryID: id64(local), Voice: "female"}); err != nil {
		t.Errorf("a local headword for a caller who sees it: %v", err)
	}
	_, err = f.svc.Speak(pack.HideLocal(ctx), 1, Request{Lang: "zh", EntryID: id64(local), Voice: "female"})
	wantErr(t, err, http.StatusNotFound, "not_found")
	_, err = f.svc.Speak(ctx, 1, Request{Lang: "ja", EntryID: id64(id), Voice: "female"})
	wantErr(t, err, http.StatusBadRequest, "bad_request")
}

// With an entry id the voice speaks what the learner sees: the caller's own
// patch of the written form and the readings (GET /api/entries/{id}), never
// another user's.
func TestSpeakEntryWithTheCallersPatch(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, Limits{})
	if _, err := f.db.Exec(`INSERT INTO users (id, username, hash, updated_at, created_at) VALUES (1, 'u1', 'x', 't', 't'), (2, 'u2', 'x', 't', 't')`); err != nil {
		t.Fatal(err)
	}
	id := putZh(t, f, "学校", "xuéxiào", "学校")
	shared, err := f.svc.Speak(ctx, 1, Request{Lang: "zh", EntryID: id64(id), Voice: "female"})
	if err != nil {
		t.Fatal(err)
	}
	// User 2 reads it 学院 xuéyuàn.
	written := "学院"
	if err := overlay.Put(ctx, f.db, 2, id, model.EntryPatch{Written: &written, Readings: []model.Reading{{Type: "pinyin", Value: "xuéyuàn"}}}); err != nil {
		t.Fatal(err)
	}
	patched, err := f.svc.Speak(ctx, 2, Request{Lang: "zh", EntryID: id64(id), Voice: "female"})
	if err != nil {
		t.Fatal(err)
	}
	byText, err := f.svc.Speak(ctx, 2, zhReq("学院", "xuéyuàn"))
	if err != nil || patched != byText || patched == shared {
		t.Errorf("user 2's entry: %v, the patched text %v (%v), the shared %v", patched, byText, err, shared)
	}
	if again, err := f.svc.Speak(ctx, 1, Request{Lang: "zh", EntryID: id64(id), Voice: "female"}); err != nil || again != shared {
		t.Errorf("user 1 hears user 2's patch: %v %v, want %v", again, err, shared)
	}
	// A patch of the readings only keeps the shared form.
	if err := overlay.Put(ctx, f.db, 1, id, model.EntryPatch{Readings: []model.Reading{{Type: "pinyin", Value: "xuéyuàn"}}}); err != nil {
		t.Fatal(err)
	}
	readingOnly, err := f.svc.Speak(ctx, 1, Request{Lang: "zh", EntryID: id64(id), Voice: "female"})
	want, werr := f.svc.Speak(ctx, 1, zhReq("学校", "xuéyuàn"))
	if err != nil || werr != nil || readingOnly != want {
		t.Errorf("a reading patch: %v %v, want %v %v", readingOnly, err, want, werr)
	}
}

// Japanese: the text's NJD, or the reading's when they differ.
func TestSpeakJa(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, Limits{})
	res, err := f.svc.Speak(ctx, 1, Request{Lang: "ja", Text: str("学校"), Reading: str("がっこう"), Voice: "male"})
	if err != nil || res.Seconds != 0.5 {
		t.Fatalf("%v %v", res, err)
	}
	if len(f.eng.njds) != 1 || f.eng.njds[0] != "学校" {
		t.Errorf("njd texts %q", f.eng.njds)
	}
}

// The NJD of a Japanese request waits for the sidecar at most the queue's
// wait, hit or miss, then speech_busy.
func TestSpeakJaNJDWaitsAtMostTheQueueWait(t *testing.T) {
	f := newFixture(t, Limits{QueueWait: 50 * time.Millisecond})
	f.eng.njdBlock = make(chan struct{})
	defer close(f.eng.njdBlock)
	_, err := f.svc.Speak(context.Background(), 1, Request{Lang: "ja", Text: str("学校"), Voice: "female"})
	if se := wantErr(t, err, http.StatusServiceUnavailable, "speech_busy"); se.RetryAfter != 5 {
		t.Errorf("Retry-After %d", se.RetryAfter)
	}
}

// Nothing is offered without the engine, without QINQIN_SECRET, with the
// switch off, or without a pack of the language.
func TestSpeakUnavailable(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, Limits{})
	f.eng.off = true
	_, err := f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào"))
	wantErr(t, err, http.StatusNotFound, "speech_unavailable")

	f = newFixture(t, Limits{})
	f.svc.sealer = nil
	_, err = f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào"))
	wantErr(t, err, http.StatusNotFound, "speech_unavailable")

	f = newFixture(t, Limits{})
	if _, err := SetEnabled(ctx, f.db, false, 0); err != nil {
		t.Fatal(err)
	}
	_, err = f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào"))
	wantErr(t, err, http.StatusNotFound, "speech_unavailable")

	f = newFixture(t, Limits{})
	if _, err := f.db.Exec(`UPDATE speech_packs SET state = 'files-missing' WHERE language = 'zh'`); err != nil {
		t.Fatal(err)
	}
	_, err = f.svc.Speak(ctx, 1, zhReq("学校", "xuéxiào"))
	wantErr(t, err, http.StatusNotFound, "speech_unavailable")
	if f.eng.count() != 0 {
		t.Errorf("%d syntheses", f.eng.count())
	}
}
