package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// The speech engine's defaults (plan D4): the sidecar the image installs,
// two threads per model, unloaded after ten idle minutes, a 500 MB clip
// cache.
const (
	DefaultSpeechEngine  = "/usr/libexec/qinqin/qinqin-speech"
	DefaultSpeechThreads = 2
	DefaultSpeechIdle    = 10 * time.Minute
	DefaultSpeechCacheMB = 500
)

// Speech is the natural voice's engine settings and the pack fetching
// switch.
type Speech struct {
	// Engine is QINQIN_SPEECH_ENGINE: the sidecar binary.
	Engine string
	// ORTDylib is the third-party ORT_DYLIB_PATH as the operator set it,
	// passed to the sidecar ("" = its default, Alpine's library).
	ORTDylib string
	// Threads is QINQIN_SPEECH_THREADS (1 to 8).
	Threads int
	// Idle is QINQIN_SPEECH_IDLE: how long a loaded model may stay unused
	// (1 minute to 24 hours).
	Idle time.Duration
	// CacheMB is QINQIN_SPEECH_CACHE_MB: the clip cache's cap in MB
	// (decimal, 1 to 1,000,000).
	CacheMB int
	// PackFetch is false when QINQIN_PACK_FETCH is 0, false or off: Server
	// admin → Packs offers no Available to install.
	PackFetch bool
	// Warnings are the log lines for ignored values.
	Warnings []string
}

// SpeechEnginePath is the speech sidecar: QINQIN_SPEECH_ENGINE, or
// DefaultSpeechEngine. cmd/qinqin also reads it at a root start, for the
// helper launcher (#622).
func SpeechEnginePath(getenv func(string) string) string {
	if p := strings.TrimSpace(getenv("QINQIN_SPEECH_ENGINE")); p != "" {
		return p
	}
	return DefaultSpeechEngine
}

// loadSpeech reads the speech variables. A value out of range is ignored
// with a warning (the default applies); nothing here stops a start.
func loadSpeech(getenv func(string) string) Speech {
	s := Speech{
		Engine:    SpeechEnginePath(getenv),
		ORTDylib:  strings.TrimSpace(getenv("ORT_DYLIB_PATH")),
		Threads:   DefaultSpeechThreads,
		Idle:      DefaultSpeechIdle,
		CacheMB:   DefaultSpeechCacheMB,
		PackFetch: !autoSeedOff(getenv("QINQIN_PACK_FETCH")),
	}
	// logf keeps a log line for the wiring step that logs it (named so the
	// log-secret check of internal/atrest reads its arguments).
	logf := func(format string, a ...any) { s.Warnings = append(s.Warnings, fmt.Sprintf(format, a...)) }
	whole := func(name string, lo, hi int, into *int) {
		v := strings.TrimSpace(getenv(name))
		if v == "" {
			return
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < lo || n > hi {
			logf("speech: %s must be a whole number from %d to %d; using %d", name, lo, hi, *into)
			return
		}
		*into = n
	}
	whole("QINQIN_SPEECH_THREADS", 1, 8, &s.Threads)
	whole("QINQIN_SPEECH_CACHE_MB", 1, 1_000_000, &s.CacheMB)
	if v := strings.TrimSpace(getenv("QINQIN_SPEECH_IDLE")); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Minute || d > 24*time.Hour {
			logf("speech: QINQIN_SPEECH_IDLE must be a duration from 1m to 24h, such as 10m; using %s", shortDuration(s.Idle))
		} else {
			s.Idle = d
		}
	}
	return s
}

// shortDuration writes d as the wiki does: 10m, not 10m0s.
func shortDuration(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}
