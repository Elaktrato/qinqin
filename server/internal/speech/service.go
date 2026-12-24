package speech

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/overlay"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/secretbox"
	"qinqin/internal/speech/engine"
	"qinqin/internal/speech/frontend"
	"qinqin/internal/speech/kokoro"
	"qinqin/internal/speech/piper"
	"qinqin/internal/speechpack"
)

// The request limits of api.json (limits).
const (
	// MaxTextRunes is the most code points a text may have after
	// normalising (limits.maxTextRunes).
	MaxTextRunes = 200
	// Speed is the speed every clip is made at (kokoro.json: speed 1).
	Speed = 1.0
	// BusyRetryAfter is speech_busy's Retry-After in seconds
	// (limits.busyRetryAfterSeconds).
	BusyRetryAfter = 5
	// maxReadingBytes bounds a reading: the sidecar's njd takes at most
	// 1,024 bytes (engine.json), and no reading of a 200-character text
	// that fits in 400 tokens is longer.
	maxReadingBytes = 1024
	// maxTokenizerBytes bounds the tokenizer.json read (Kokoro's is a few
	// KB).
	maxTokenizerBytes = 4 << 20
)

// ClipPrefix starts the path of every clip (api.json clipPattern).
const ClipPrefix = "/api/speech/clips/"

// Error is a request's failure with its status and the code of
// auth/errors.json. Message is a fixed sentence: never the text, the
// reading or anything derived from them. RetryAfter is in seconds (0:
// none).
type Error struct {
	Status     int
	Code       string
	Message    string
	RetryAfter int
}

// Error names the code only; Message is what the API answers.
func (e *Error) Error() string { return "speech: " + e.Code }

func badRequest(msg string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: "bad_request", Message: msg}
}

func rateLimited(wait time.Duration) *Error {
	return &Error{Status: http.StatusTooManyRequests, Code: "rate_limited",
		Message: "Too many natural-voice requests this hour. Try again later.", RetryAfter: retrySeconds(wait)}
}

// The errors of POST /api/speech that carry no detail.
var (
	errUnavailable = &Error{Status: http.StatusNotFound, Code: "speech_unavailable", Message: "The server offers no natural voice for this language."}
	errNotFound    = &Error{Status: http.StatusNotFound, Code: "not_found", Message: "Entry not found."}
	errTooLong     = &Error{Status: http.StatusRequestEntityTooLarge, Code: "speech_too_long", Message: "The text is too long for the natural voice."}
	errNoReading   = &Error{Status: http.StatusUnprocessableEntity, Code: "speech_no_reading", Message: "The natural voice cannot read this text."}
	errBusy        = &Error{Status: http.StatusServiceUnavailable, Code: "speech_busy", Message: "The natural voice is busy. Try again in a moment.", RetryAfter: BusyRetryAfter}
	errFailed      = &Error{Status: http.StatusBadGateway, Code: "speech_failed", Message: "The natural voice could not make this clip."}
)

// Request is the body of POST /api/speech (api.json speak): Lang, Voice
// (female or male) and exactly one of Text and EntryID; Reading (the card's
// pinyin or kana) goes with Text.
type Request struct {
	Lang    string
	Text    *string
	EntryID *int64
	Reading *string
	Voice   string
}

// Result is a clip made or found: its cache key and its length in seconds
// (rounded to milliseconds).
type Result struct {
	Key     string
	Seconds float64
}

// Clip is the clip's path (api.json clipPattern).
func (r Result) Clip() string { return ClipPrefix + r.Key + ".wav" }

// Engine is what the service needs of the speech engine; *engine.Manager
// is one.
type Engine interface {
	Available() bool
	Synth(ctx context.Context, lang string, pk engine.Pack, voice string, ids []int, speed float64) (engine.Samples, error)
	NJD(ctx context.Context, lang string, pk engine.Pack, text string) ([]string, error)
	// Piper reports whether Piper voices can be served (espeak-ng loaded).
	Piper() bool
	Phonemize(ctx context.Context, lang string, pk engine.Pack, voice, text string) ([]engine.Clause, error)
	SynthVITS(ctx context.Context, lang string, pk engine.Pack, ids []int, scales [3]float64) (engine.Samples, error)
}

// Options build a Service.
type Options struct {
	DB      *sql.DB
	DataDir string
	// Engine is the speech engine (nil: none, the voice is unavailable).
	Engine Engine
	// Sealer is QINQIN_SECRET's (nil: no usable secret; the clip key is
	// derived from it, so the voice is unavailable).
	Sealer *secretbox.Sealer
	// Cache is the clip cache (nil: NewCache(DB, DataDir, 0)).
	Cache *Cache
	// Limits are the resource limits (zero fields: DefaultLimits').
	Limits Limits
	// Logf logs codes and counts only (nil: nothing is logged).
	Logf func(format string, a ...any)
	// Now is the clock of the hourly budgets (nil: time.Now).
	Now func() time.Time
	// Entry is the entry as its caller sees it (nil: DefaultEntry). The API
	// passes the view of GET /api/entries/{id}.
	Entry EntryFunc
}

// EntryView is an entry as its caller sees it, as far as the natural voice
// reads it: its language, its written form and its readings, with the
// caller's own patch of the entry applied (GET /api/entries/{id}).
type EntryView struct {
	Language string
	Written  string
	Readings []model.Reading
}

// EntryFunc answers the entry id as user sees it, with ctx's dictionary
// viewer; ErrNoEntry when it does not exist or the caller may not see it.
type EntryFunc func(ctx context.Context, user, id int64) (EntryView, error)

// ErrNoEntry: no entry of that id that the caller may see (404 not_found).
var ErrNoEntry = errors.New("speech: no such entry")

// DefaultEntry is the entry as GET /api/entries/{id} shows it to user,
// without the server's and the groups' corrections (the API adds those):
// the lexicon loads only the entries ctx's viewer may see, a caller who
// may not see local dictionaries finds none of their headwords, and user's
// own patch of the written form and the readings is applied.
func DefaultEntry(sqlDB *sql.DB) EntryFunc {
	return func(ctx context.Context, user, id int64) (EntryView, error) {
		e, err := lexicon.Store{DB: sqlDB}.Get(ctx, id)
		if errors.Is(err, lexicon.ErrNotFound) {
			return EntryView{}, ErrNoEntry
		}
		if err != nil {
			return EntryView{}, fmt.Errorf("speech: entry %d: %w", id, err)
		}
		if pack.LocalHidden(ctx) && strings.HasPrefix(e.Key, lexicon.LocalKeyPrefix) {
			return EntryView{}, ErrNoEntry
		}
		base := model.EntryBase{ID: e.ID, Written: e.Headword()}
		for _, r := range e.Readings {
			base.Readings = append(base.Readings, model.Reading{Type: r.Type, Value: r.Value, Plain: r.Plain, Ord: r.Ord})
		}
		if err := overlay.Apply(ctx, sqlDB, user, &base); err != nil {
			return EntryView{}, fmt.Errorf("speech: entry %d: %w", id, err)
		}
		return EntryView{Language: e.Language, Written: base.Written, Readings: base.Readings}, nil
	}
}

// Service speaks: it turns a request into a cached clip (plan D3). Its
// methods are safe for concurrent use.
type Service struct {
	db     *sql.DB
	store  string // <data>/packs/speech
	engine Engine
	sealer *secretbox.Sealer
	cache  *Cache
	lim    *limiter
	logf   func(string, ...any)
	entry  EntryFunc
	recent *recentKeys // recent Japanese and Piper inputs → clip keys

	mu      sync.Mutex
	packs   map[string]*langPack // by pack id
	flights map[string]*flight   // by clip key
}

// NewService makes the service.
func NewService(o Options) *Service {
	if o.Cache == nil {
		o.Cache = NewCache(o.DB, o.DataDir, 0)
	}
	if o.Logf == nil {
		o.Logf = func(string, ...any) {}
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Entry == nil {
		o.Entry = DefaultEntry(o.DB)
	}
	return &Service{db: o.DB, store: packs.SpeechStore(o.DataDir), engine: o.Engine, sealer: o.Sealer, cache: o.Cache,
		lim: newLimiter(o.Limits, o.Now), logf: o.Logf, entry: o.Entry, recent: newRecentKeys(recentCap),
		packs: map[string]*langPack{}, flights: map[string]*flight{}}
}

// Cache is the service's clip cache (Server admin → Speech, the clip
// route).
func (s *Service) Cache() *Cache { return s.cache }

// Status is what GET /api/speech answers (api.json status): whether the
// natural voice is offered, and the languages it speaks with their packs.
type Status struct {
	Enabled   bool
	Languages []Language // sorted by language; empty unless Enabled
}

// Language is one language the natural voice speaks: the voices its packs
// give (female first) and the first of its packs, for the credit.
type Language struct {
	Lang   string
	Voices []string
	Pack   speechpack.Ready
	// Packs is each voice's pack, for the credit of the voice that speaks.
	Packs map[string]speechpack.Ready
}

// Status is the natural voice as a learner's client sees it: offered when
// the engine was found at start, QINQIN_SECRET is usable, the
// administrator's switch is on and at least one speech pack is installed
// with its files; then one language per such pack.
func (s *Service) Status(ctx context.Context) (Status, error) {
	if s.sealer == nil || s.engine == nil || !s.engine.Available() {
		return Status{}, nil
	}
	on, err := Enabled(ctx, s.db)
	if err != nil {
		return Status{}, fmt.Errorf("speech: the switch: %w", err)
	}
	if !on {
		return Status{}, nil
	}
	ready, err := speechpack.ReadyPacks(ctx, s.db)
	if err != nil {
		return Status{}, err
	}
	langs := languages(ready, s.engine.Piper())
	return Status{Enabled: len(langs) > 0, Languages: langs}, nil
}

// langCode is a language as it may appear in a log line: anything else is
// logged as "?".
var langCode = regexp.MustCompile(`^[a-z]{2,3}$`)

// outcome is what a request's log line may say: never the text.
type outcome struct {
	ids  int  // the token ids without the pads (a count)
	made bool // a synthesis ran for this request
}

// Speak answers a request of user: the clip's key and length, or an
// *Error (any other error is internal). It validates and normalises the
// request, resolves an entry with the caller's visibility (ctx), reads the
// text with the language's front end, and finds the clip in the cache or
// makes it within the limits. The text appears in no log line, row or
// error.
func (s *Service) Speak(ctx context.Context, user int64, req Request) (Result, error) {
	start := time.Now()
	var out outcome
	res, err := s.speak(ctx, user, req, &out)
	lang := "?"
	if langCode.MatchString(req.Lang) {
		lang = req.Lang
	}
	var se *Error
	switch {
	case err == nil && out.made:
		s.logf("speech: %s clip made, %d tokens, %d ms", lang, out.ids, time.Since(start).Milliseconds())
	case errors.As(err, &se):
		if se.Status >= 500 || se.Status == http.StatusTooManyRequests {
			s.logf("speech: %s %s, %d tokens, %d ms", lang, se.Code, out.ids, time.Since(start).Milliseconds())
		}
	case err != nil && ctx.Err() == nil:
		s.logf("speech: %s internal error, %d tokens, %d ms", lang, out.ids, time.Since(start).Milliseconds())
	}
	return res, err
}

func (s *Service) speak(ctx context.Context, user int64, req Request, out *outcome) (Result, error) {
	if req.Voice != pack.VoiceFemale && req.Voice != pack.VoiceMale {
		return Result{}, badRequest("voice is female or male.")
	}
	if req.Lang == "" {
		return Result{}, badRequest("lang is required.")
	}
	if (req.Text == nil) == (req.EntryID == nil) {
		return Result{}, badRequest("Give exactly one of text and entryId.")
	}
	if req.EntryID != nil && *req.EntryID <= 0 {
		return Result{}, badRequest("entryId is a positive integer.")
	}
	if err := s.lim.request(user); err != nil {
		return Result{}, err
	}
	lp, err := s.available(ctx, req.Lang, req.Voice)
	if err != nil {
		return Result{}, err
	}

	var text, reading string
	if req.EntryID != nil {
		if text, reading, err = s.entryText(ctx, user, *req.EntryID, req.Lang); err != nil {
			return Result{}, err
		}
	} else {
		text = *req.Text
		if req.Reading != nil {
			reading = *req.Reading
		}
	}
	text, reading = Normalize(text), Normalize(reading)
	if text == "" {
		return Result{}, badRequest("text is empty.")
	}
	if utf8.RuneCountInString(text) > MaxTextRunes || len(reading) > maxReadingBytes {
		return Result{}, errTooLong
	}
	if lp.piper != nil {
		return s.speakPiper(ctx, user, req.Lang, lp, text, out)
	}
	voiceSHA := lp.femaleSHA
	if req.Voice == pack.VoiceMale {
		voiceSHA = lp.maleSHA
	}

	// A Japanese text asked for recently: its clip key without the
	// sidecar's njd (plan, After F4), when the clip is still cached.
	var in string
	gen := s.cache.generation()
	if lp.lang == "ja" {
		in = inputKey(s.sealer, lp.modelSHA, voiceSHA, Speed, lp.lang, text, reading)
		if key, ok := s.recent.get(gen, in); ok {
			seconds, hit, err := s.cache.Lookup(ctx, key)
			if err != nil {
				return Result{}, err
			}
			if hit {
				return Result{Key: key, Seconds: seconds}, nil
			}
			s.recent.forget(in)
		}
	}
	remember := func(key string) {
		if in != "" {
			s.recent.put(gen, s.cache.generation(), in, key)
		}
	}

	phonemes, err := s.phonemes(ctx, lp, text, reading)
	if err != nil {
		return Result{}, err
	}
	ids, dropped := kokoro.Tokens(phonemes, lp.vocab)
	out.ids = len(ids) - 2
	if len(dropped) > 0 {
		s.logf("speech: %s %d phoneme characters not in the vocab", req.Lang, len(dropped))
	}
	if err := kokoro.CheckLength(ids); err != nil {
		return Result{}, errTooLong
	}
	if len(ids) <= 2 {
		return Result{}, errNoReading
	}
	key := ClipKey(s.sealer, lp.modelSHA, voiceSHA, Speed, ids)
	if seconds, ok, err := s.cache.Lookup(ctx, key); err != nil {
		return Result{}, err
	} else if ok {
		remember(key)
		return Result{Key: key, Seconds: seconds}, nil
	}

	// A miss: the user's hourly syntheses, then the queue.
	if err := s.lim.miss(user); err != nil {
		return Result{}, err
	}
	t, err := s.lim.enter()
	if err != nil {
		return Result{}, err
	}
	defer t.done()
	if err := t.user(ctx, user); err != nil {
		return Result{}, err
	}
	voice := req.Voice
	job := synthJob{lang: req.Lang, lp: lp, voiceSHA: voiceSHA, key: key, rate: kokoro.SampleRate,
		synth: func(work context.Context, retry bool) ([]float32, error) {
			ids := ids
			if retry {
				ids, _ = kokoro.Tokens(phonemes+".", lp.vocab)
			}
			got, err := s.engine.Synth(work, req.Lang, lp.pk, voice, ids, Speed)
			return got.Values, err
		}}
	res, err := s.share(ctx, t, job, out)
	if err == nil {
		remember(res.Key)
	}
	return res, err
}

// Normalize is the text as the service reads it (and counts it): NFC,
// trimmed, every run of white space one space.
func Normalize(text string) string {
	return strings.Join(strings.Fields(norm.NFC.String(text)), " ")
}

// available is the language's pack when the natural voice is offered for
// it: the engine is there, QINQIN_SECRET is usable, the administrator's
// switch is on and a pack of the language is installed with its files.
func (s *Service) available(ctx context.Context, lang, voice string) (*langPack, error) {
	if s.sealer == nil || s.engine == nil || !s.engine.Available() || !langCode.MatchString(lang) {
		return nil, errUnavailable
	}
	on, err := Enabled(ctx, s.db)
	if err != nil {
		return nil, fmt.Errorf("speech: the switch: %w", err)
	}
	if !on {
		return nil, errUnavailable
	}
	lp, err := s.packFor(ctx, lang, voice)
	if err != nil {
		return nil, err
	}
	if lp == nil || (lp.piper != nil && !s.engine.Piper()) {
		return nil, errUnavailable
	}
	return lp, nil
}

// entryText is the written form and the first reading of the language of
// the entry id as user sees it (Options.Entry: the view of GET
// /api/entries/{id}, with the caller's own patch of the written form and
// the readings), after its visibility check (404 not_found).
func (s *Service) entryText(ctx context.Context, user, id int64, lang string) (text, reading string, err error) {
	e, err := s.entry(ctx, user, id)
	if errors.Is(err, ErrNoEntry) {
		return "", "", errNotFound
	}
	if err != nil {
		return "", "", err
	}
	if e.Language != lang {
		return "", "", badRequest("The entry is not in that language.")
	}
	readingType := map[string]string{"zh": "pinyin", "ja": "kana"}[lang]
	for _, r := range e.Readings {
		if r.Type == readingType && strings.TrimSpace(r.Value) != "" {
			reading = r.Value
			break
		}
	}
	if strings.TrimSpace(e.Written) != "" {
		return e.Written, reading, nil
	}
	if reading == "" {
		return "", "", errNoReading
	}
	return reading, reading, nil
}

// phonemes reads the text with the language's front end.
func (s *Service) phonemes(ctx context.Context, lp *langPack, text, reading string) (string, error) {
	var p string
	var err error
	switch lp.lang {
	case "ja":
		// The NJD runs on the language's sidecar, hit or miss (the key is
		// made of the ids), and may wait behind a synthesis: at most the
		// queue's wait, then speech_busy.
		njdCtx, cancel := context.WithTimeout(ctx, s.lim.lim.QueueWait)
		defer cancel()
		p, err = frontend.JaPhonemes(text, reading, func(t string) ([]string, error) {
			return s.engine.NJD(njdCtx, lp.lang, lp.pk, t)
		})
		if err != nil && ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
			return "", errBusy
		}
	case "zh":
		if reading == "" {
			reading, err = frontend.ZhReading(text, func(forms []string) (map[string]string, error) {
				return lexicon.Store{DB: s.db, NoLocal: pack.LocalHidden(ctx)}.PinyinReadings(ctx, forms)
			})
		}
		if err == nil {
			p, err = frontend.ZhPhonemes(text, reading)
		}
	default:
		return "", errUnavailable
	}
	return p, mapErr(ctx, err)
}

// mapErr turns the front ends', the engine's and the guard's errors into
// the request's.
func mapErr(ctx context.Context, err error) error {
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(err, frontend.ErrNoReading):
		return errNoReading
	case errors.Is(err, kokoro.ErrTooLong):
		return errTooLong
	case errors.Is(err, engine.ErrUnavailable):
		return errUnavailable
	case errors.Is(err, engine.ErrFailed), errors.Is(err, engine.ErrBadRequest), errors.Is(err, engine.ErrClosed),
		errors.Is(err, kokoro.ErrFailed):
		return errFailed
	}
	var se *Error
	if errors.As(err, &se) {
		return se
	}
	return err
}

// synthJob is one synthesis: the clip's key and hashes, its sample rate,
// and synth, which runs the engine (retry: the guard's second try).
type synthJob struct {
	lang, voiceSHA, key string
	lp                  *langPack
	rate                int
	synth               func(work context.Context, retry bool) ([]float32, error)
}

// flight is a synthesis in progress that requests for the same clip share.
type flight struct {
	done    chan struct{}
	res     Result
	err     error
	waiters int // the requests that wait for it (guarded by Service.mu)
}

// share makes the clip once for every request that asks for it at the
// same time (singleflight by key). A request that finds a flight waits for
// it and no longer counts as waiting in the queue; when the flight's own
// request gave up before the synthesis started, it tries once itself.
func (s *Service) share(ctx context.Context, t *ticket, job synthJob, out *outcome) (Result, error) {
	for attempt := 0; ; attempt++ {
		s.mu.Lock()
		f := s.flights[job.key]
		if f == nil {
			f = &flight{done: make(chan struct{})}
			s.flights[job.key] = f
			s.mu.Unlock()
			f.res, f.err = s.make(ctx, t, job, out)
			s.mu.Lock()
			delete(s.flights, job.key)
			s.mu.Unlock()
			close(f.done)
			return f.res, f.err
		}
		f.waiters++
		s.mu.Unlock()
		t.run()
		select {
		case <-f.done:
		case <-ctx.Done():
			return Result{}, ctx.Err()
		}
		if attempt == 0 && (errors.Is(f.err, context.Canceled) || errors.Is(f.err, context.DeadlineExceeded)) {
			continue
		}
		return f.res, f.err
	}
}

// make synthesizes the clip on the language's engine and stores it: the
// cache is asked once more (a flight may just have stored it), the
// language's slot is taken within the queue's wait, the guard retries once
// (Kokoro with "." appended), and the result is trimmed, encoded and
// cached. Once
// the synthesis starts it runs to its end even when the request is gone,
// so the clip is there for the next one; the engine's timeout bounds it.
func (s *Service) make(ctx context.Context, t *ticket, job synthJob, out *outcome) (Result, error) {
	if seconds, ok, err := s.cache.Lookup(ctx, job.key); err != nil {
		return Result{}, err
	} else if ok {
		return Result{Key: job.key, Seconds: seconds}, nil
	}
	if err := t.lang(ctx, job.lang); err != nil {
		return Result{}, err
	}
	t.run()
	out.made = true
	work := context.WithoutCancel(ctx)
	samples, _, err := kokoro.GuardWithRetry(func(retry bool) ([]float32, error) {
		return job.synth(work, retry)
	})
	if err != nil {
		return Result{}, mapErr(work, err)
	}
	trimmed := kokoro.TrimSilence(samples)
	seconds := math.Round(float64(len(trimmed))*1000/float64(job.rate)) / 1000
	clip := Clip{Key: job.key, Seconds: seconds, ModelSHA: job.lp.modelSHA, VoiceSHA: job.voiceSHA}
	if err := s.cache.Put(work, clip, kokoro.WAV(trimmed, job.rate)); err != nil {
		return Result{}, err
	}
	return Result{Key: job.key, Seconds: seconds}, nil
}

// langPack is an installed speech pack as the service uses it: what the
// sidecar loads, the vocab (Kokoro) or the config (Piper), and the hashes
// the clip key is made of (a Piper pack's config stands for its voice).
type langPack struct {
	lang, id, version, stamp string
	pk                       engine.Pack
	vocab                    kokoro.Vocab
	piper                    *piper.Config
	modelSHA                 string
	femaleSHA, maleSHA       string
}

// packFor is the ready speech pack of lang for voice, or nil when none is
// installed: a Kokoro pack (both voices), or the Piper voice of that voice,
// else the language's first Piper voice. It is read again whenever its row
// changed (a new version, a reinstall).
func (s *Service) packFor(ctx context.Context, lang, voice string) (*langPack, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT pack_id, version, files, updated_at FROM speech_packs
		WHERE language = ? AND state = ? AND deleted_at IS NULL ORDER BY pack_id`, lang, speechpack.StateReady)
	if err != nil {
		return nil, fmt.Errorf("speech: the %s pack: %w", lang, err)
	}
	type row struct{ id, version, files, stamp string }
	var all []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.version, &r.files, &r.stamp); err != nil {
			rows.Close()
			return nil, fmt.Errorf("speech: the %s pack: %w", lang, err)
		}
		all = append(all, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("speech: the %s pack: %w", lang, err)
	}
	if len(all) == 0 {
		return nil, nil
	}
	pick := all[0]
	for _, r := range all {
		if packVoice(r.files) == voice {
			pick = r
			break
		}
	}
	s.mu.Lock()
	lp := s.packs[pick.id]
	s.mu.Unlock()
	if lp != nil && lp.version == pick.version && lp.stamp == pick.stamp {
		return lp, nil
	}
	lp, err = s.loadPack(lang, pick.id, pick.version, pick.files, pick.stamp)
	if err != nil {
		// A pack whose files cannot be read is an engine failure for the
		// learner (the start-up reconcile marks missing files).
		s.logf("speech: %s pack unusable: %v", lang, err)
		return nil, errFailed
	}
	s.mu.Lock()
	s.packs[pick.id] = lp
	s.mu.Unlock()
	// A pack read again (a new version, a reinstall) may read a text into
	// other ids: the recent keys go with the old pack.
	if lang == "ja" || lp.piper != nil {
		s.recent.reset()
	}
	return lp, nil
}

func (s *Service) loadPack(lang, id, version, filesJSON, stamp string) (*langPack, error) {
	dir, err := speechpack.Dir(s.store, id, version)
	if err != nil {
		return nil, err
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return nil, err
	}
	var files []pack.File
	if err := json.Unmarshal([]byte(filesJSON), &files); err != nil {
		return nil, fmt.Errorf("the file list: %w", err)
	}
	m := pack.Manifest{ID: id, Files: files, Format: pack.FormatKokoroONNX}
	if _, ok := m.SpeechFile(pack.RoleConfig, ""); ok {
		m.Format = pack.FormatPiperONNX
	}
	pk, err := engine.PackFromManifest(filepath.ToSlash(dir), m)
	if err != nil {
		return nil, err
	}
	lp := &langPack{lang: lang, id: id, version: version, stamp: stamp, pk: pk}
	if m.Format == pack.FormatPiperONNX {
		return lp, loadPiper(lp, dir, m)
	}
	model, _ := m.SpeechFile(pack.RoleModel, "")
	female, _ := m.SpeechFile(pack.RoleVoice, pack.VoiceFemale)
	male, _ := m.SpeechFile(pack.RoleVoice, pack.VoiceMale)
	lp.modelSHA, lp.femaleSHA, lp.maleSHA = model.SHA256, female.SHA256, male.SHA256
	tok, ok := m.SpeechFile(pack.RoleTokenizer, "")
	if !ok {
		return nil, errors.New("no tokenizer")
	}
	f, err := os.Open(filepath.Join(dir, filepath.FromSlash(tok.Name)))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxTokenizerBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxTokenizerBytes {
		return nil, errors.New("the tokenizer is too large")
	}
	if lp.vocab, err = kokoro.ParseVocab(raw); err != nil {
		return nil, err
	}
	return lp, nil
}
