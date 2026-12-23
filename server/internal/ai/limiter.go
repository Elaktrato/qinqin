package ai

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"qinqin/internal/metrics"
)

// HourlyLimit is the number of provider calls a user may make per rolling
// hour, key validation included. Speech calls have their own lane.
const HourlyLimit = 30

// SpeechHourlyLimit is the number of speech calls (#301, kind "speak") a
// user may make per rolling hour (docs/contracts/audio/ai-voice.json
// limits.speechPerHour). Read aloud speaks sentence by sentence, so speech
// does not share the 30 calls of the journal; cache hits are free.
const SpeechHourlyLimit = 200

// KindSpeak is the ai_calls kind of a speech call.
const KindSpeak = "speak"

// HearingHourlyLimit is the number of transcriptions of a recording
// (#430, kind "hear") a user may make per rolling hour
// (docs/contracts/hearing/hearing.json limits.hearPerHour): practice says
// a word again and again, so hearing has its own lane.
const HearingHourlyLimit = 120

// SubtitlesHourlyLimit is the number of pieces of an audio or video file
// a user may send for automatic subtitles per rolling hour (kind
// "subtitles", docs/contracts/hearing/hearing.json
// subtitles.piecesPerHour): a piece averages about 21 s of talk, so about
// two and a half hours of sound an hour (a 2-hour MP3 fits), apart from
// the checks of the hearing lane.
const SubtitlesHourlyLimit = 450

// RateLimitedError is returned when the user used up the hourly calls of a
// lane; Limit is that lane's hourly number (0 reads as HourlyLimit).
type RateLimitedError struct {
	RetryAfter time.Duration
	Limit      int
}

// Error says the hourly limit was reached; RetryAfter says how long to wait.
func (e *RateLimitedError) Error() string { return "ai: hourly call limit reached" }

// ErrInFlight means the user already has a provider call running.
var ErrInFlight = errors.New("ai: a call is already running")

// Call is one provider call to record.
type Call struct {
	UserID      int64
	Kind, Model string
	Provider    string // empty keeps the column default (anthropic)
	OK          bool
	Usage       Usage
}

// lane separates the speech calls from every other call: each lane has its
// own hourly count and its own call in flight.
type lane int

const (
	laneText lane = iota
	laneSpeech
	laneHearing
	laneSubtitles
)

type laneKey struct {
	user int64
	lane lane
}

// Limiter allows PerHour calls per user in a rolling hour (counted from the
// ai_calls table, so the count survives restarts) and one call in flight;
// speech calls (kind "speak") are counted apart, SpeechPerHour of them
// (0: SpeechHourlyLimit), with their own call in flight, and so are
// transcriptions (kind "hear", HearingHourlyLimit) and the pieces sent for
// subtitles (kind "subtitles", SubtitlesHourlyLimit).
type Limiter struct {
	DB            *sql.DB
	PerHour       int
	SpeechPerHour int
	Now           func() time.Time

	mu       sync.Mutex
	inflight map[laneKey]bool
}

func (l *Limiter) now() time.Time {
	if l.Now != nil {
		return l.Now().UTC()
	}
	return time.Now().UTC()
}

// Acquire reserves the user's single slot after checking the hourly count.
// Call release when the provider call is over (it is idempotent) and Record
// the call. The mutex covers count, check and set, so they cannot interleave.
func (l *Limiter) Acquire(ctx context.Context, userID int64) (release func(), err error) {
	return l.acquire(ctx, userID, laneText)
}

// AcquireSpeech is Acquire for a speech call: the speech lane's hourly
// count and its own slot, so read aloud neither waits for nor starves a
// journal review.
func (l *Limiter) AcquireSpeech(ctx context.Context, userID int64) (release func(), err error) {
	return l.acquire(ctx, userID, laneSpeech)
}

// AcquireHearing is Acquire for a transcription (#430): the hearing
// lane's hourly count and its own slot.
func (l *Limiter) AcquireHearing(ctx context.Context, userID int64) (release func(), err error) {
	return l.acquire(ctx, userID, laneHearing)
}

// AcquireSubtitles is Acquire for a piece sent for automatic subtitles:
// the subtitles lane's hourly count and its own slot, so a long podcast
// neither waits for nor uses up the pronunciation checks.
func (l *Limiter) AcquireSubtitles(ctx context.Context, userID int64) (release func(), err error) {
	return l.acquire(ctx, userID, laneSubtitles)
}

func (l *Limiter) acquire(ctx context.Context, userID int64, ln lane) (release func(), err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	key := laneKey{userID, ln}
	if l.inflight[key] {
		return nil, ErrInFlight
	}
	limit, filter := l.PerHour, `kind NOT IN ('speak', 'hear', 'subtitles')`
	switch ln {
	case laneSpeech:
		limit, filter = l.SpeechPerHour, `kind = 'speak'`
		if limit <= 0 {
			limit = SpeechHourlyLimit
		}
	case laneHearing:
		limit, filter = HearingHourlyLimit, `kind = 'hear'`
	case laneSubtitles:
		limit, filter = SubtitlesHourlyLimit, `kind = 'subtitles'`
	}
	now := l.now()
	cutoff := stamp(now.Add(-time.Hour))
	var n int
	var oldest sql.NullString
	if err := l.DB.QueryRowContext(ctx, `SELECT COUNT(*), MIN(at) FROM ai_calls WHERE user_id = ? AND at > ? AND `+filter, userID, cutoff).Scan(&n, &oldest); err != nil {
		return nil, err
	}
	if n >= limit {
		wait := time.Minute
		if t, err := time.Parse(time.RFC3339, oldest.String); err == nil {
			wait = t.Add(time.Hour).Sub(now)
		}
		return nil, &RateLimitedError{RetryAfter: wait, Limit: limit}
	}
	if l.inflight == nil {
		l.inflight = map[laneKey]bool{}
	}
	l.inflight[key] = true
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			delete(l.inflight, key)
			l.mu.Unlock()
		})
	}, nil
}

// Record logs a finished call; it counts toward the limit, failures too.
func (l *Limiter) Record(ctx context.Context, c Call) error {
	ok := 0
	if c.OK {
		ok = 1
	}
	if c.Provider == "" {
		c.Provider = "anthropic"
	}
	metrics.AICall(c.Provider, c.OK)
	_, err := l.DB.ExecContext(ctx, `INSERT INTO ai_calls (user_id, kind, model, provider, ok, input_tokens, output_tokens, at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, c.UserID, c.Kind, c.Model, c.Provider, ok, c.Usage.InputTokens, c.Usage.OutputTokens, stamp(l.now()))
	return err
}

// CallsLastHour counts the user's calls in the rolling hour and their tokens
// (the journal's lane: speech, hearing and subtitle calls are not counted).
func (l *Limiter) CallsLastHour(ctx context.Context, userID int64) (int, Usage, error) {
	var n int
	var u Usage
	err := l.DB.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(input_tokens), 0), COALESCE(SUM(output_tokens), 0)
		FROM ai_calls WHERE user_id = ? AND at > ? AND kind NOT IN ('speak', 'hear', 'subtitles')`, userID, stamp(l.now().Add(-time.Hour))).Scan(&n, &u.InputTokens, &u.OutputTokens)
	return n, u, err
}

// Prune deletes call rows older than the given age.
func (l *Limiter) Prune(ctx context.Context, olderThan time.Duration) error {
	_, err := l.DB.ExecContext(ctx, `DELETE FROM ai_calls WHERE at < ?`, stamp(l.now().Add(-olderThan)))
	return err
}
