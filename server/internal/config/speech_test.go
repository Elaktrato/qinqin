package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

// The speech variables reach their fields; wrong values keep the default
// with a warning that never stops the start.
func TestLoadSpeech(t *testing.T) {
	c, err := Load(envOf(map[string]string{
		"QINQIN_SPEECH_ENGINE": " /opt/qinqin-speech ", "ORT_DYLIB_PATH": "/opt/ort.so",
		"QINQIN_SPEECH_THREADS": "4", "QINQIN_SPEECH_IDLE": "90s", "QINQIN_SPEECH_CACHE_MB": "2000",
		"QINQIN_PACK_FETCH": " OFF ",
	}), os.ReadFile)
	if err != nil {
		t.Fatal(err)
	}
	want := Speech{Engine: "/opt/qinqin-speech", ORTDylib: "/opt/ort.so", Threads: 4, Idle: 90 * time.Second, CacheMB: 2000}
	if c.Speech.Engine != want.Engine || c.Speech.ORTDylib != want.ORTDylib || c.Speech.Threads != 4 || c.Speech.Idle != want.Idle ||
		c.Speech.CacheMB != 2000 || c.Speech.PackFetch || c.Speech.Warnings != nil {
		t.Errorf("%+v", c.Speech)
	}

	for _, v := range []string{"0", "false", "off"} {
		if loadSpeech(envOf(map[string]string{"QINQIN_PACK_FETCH": v})).PackFetch {
			t.Errorf("QINQIN_PACK_FETCH=%s left fetching on", v)
		}
	}
	if !loadSpeech(envOf(map[string]string{"QINQIN_PACK_FETCH": "on"})).PackFetch {
		t.Error("QINQIN_PACK_FETCH=on turned fetching off")
	}

	bad := loadSpeech(envOf(map[string]string{
		"QINQIN_SPEECH_THREADS": "9", "QINQIN_SPEECH_IDLE": "5s", "QINQIN_SPEECH_CACHE_MB": "lots",
	}))
	if bad.Threads != DefaultSpeechThreads || bad.Idle != DefaultSpeechIdle || bad.CacheMB != DefaultSpeechCacheMB || len(bad.Warnings) != 3 {
		t.Errorf("%+v", bad)
	}
	for _, w := range bad.Warnings {
		if !strings.HasPrefix(w, "speech: QINQIN_SPEECH_") {
			t.Errorf("warning %q", w)
		}
	}
	if got := loadSpeech(envOf(map[string]string{"QINQIN_SPEECH_IDLE": "25h"})); got.Idle != DefaultSpeechIdle || len(got.Warnings) != 1 {
		t.Errorf("an idle of 25 h: %+v", got)
	}
}

func TestShortDuration(t *testing.T) {
	for d, want := range map[time.Duration]string{10 * time.Minute: "10m", 90 * time.Second: "1m30s", 2 * time.Hour: "2h", 90 * time.Minute: "1h30m"} {
		if got := shortDuration(d); got != want {
			t.Errorf("%v: %q, want %q", d, got, want)
		}
	}
}
