package engine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// piperPack makes a Piper pack directory: its model alone.
func piperPack(t *testing.T) Pack {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "voice.onnx"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return Pack{Dir: dir, Vits: "voice.onnx", ID: filepath.Base(dir)}
}

// A Piper pack phonemizes without a load (a cache hit needs no model), then
// loads its model alone (as a descriptor) for the synthesis.
func TestPiperPhonemizeAndSynth(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	m, _ := newTestManager(t, fake(t, "--log", logPath), Options{})
	pk := piperPack(t)
	ctx := context.Background()
	clauses, err := m.Phonemize(ctx, "de", pk, "de", "Guten Morgen, wie geht es?")
	if err != nil {
		t.Fatal(err)
	}
	want := []Clause{{"guten morgen", ",", false}, {"wie geht es", "?", true}}
	if !slices.Equal(clauses, want) {
		t.Errorf("clauses %+v", clauses)
	}
	s, err := m.SynthVITS(ctx, "de", pk, []int{1, 0, 20, 0, 2}, [3]float64{0.5, 1, 0.333})
	if err != nil || len(s.Values) != 11025 {
		t.Fatalf("%d samples, %v", len(s.Values), err)
	}
	_, reqs := fakeLog(t, logPath)
	if got := requestTypes(reqs); !slices.Equal(got, []string{"phonemize", "load", "synth"}) {
		t.Errorf("requests %v", got)
	}
	if v, _ := reqs[1]["load"].(map[string]any)["vits"].(string); v != "/proc/self/fd/3" {
		t.Errorf("the load names %q, not the first descriptor", v)
	}
	// A Kokoro synth on a Piper pack is refused before anything is sent,
	// and Piper calls on a Kokoro pack too.
	if _, err := m.Synth(ctx, "de", pk, "female", ids, 1); !errors.Is(err, ErrBadRequest) {
		t.Errorf("a Kokoro synth on a Piper pack: %v", err)
	}
	if starts, after := fakeLog(t, logPath); len(starts) != 1 || len(after) != len(reqs) {
		t.Errorf("the refused synth reached a sidecar: %d starts, %d requests", len(starts), len(after))
	}
	if _, err := m.Phonemize(ctx, "zh", testPack(t, false), "de", "x"); !errors.Is(err, ErrBadRequest) {
		t.Errorf("phonemize on a Kokoro pack: %v", err)
	}
	for name, call := range map[string]func() error{
		"a voice with a path": func() error { _, err := m.Phonemize(ctx, "de", pk, "../de", "x"); return err },
		"empty text":          func() error { _, err := m.Phonemize(ctx, "de", pk, "de", ""); return err },
		"too many ids": func() error {
			_, err := m.SynthVITS(ctx, "de", pk, make([]int, MaxVITSIDs+1), [3]float64{0.5, 1, 0.3})
			return err
		},
		"an id above 255": func() error {
			_, err := m.SynthVITS(ctx, "de", pk, []int{1, 300, 2}, [3]float64{0.5, 1, 0.3})
			return err
		},
		"a length scale of 9": func() error {
			_, err := m.SynthVITS(ctx, "de", pk, []int{1, 0, 2}, [3]float64{0.5, 9, 0.3})
			return err
		},
	} {
		if err := call(); !errors.Is(err, ErrBadRequest) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Two voices of one language (two Piper packs) each have their own sidecar:
// a request for one never stops the other, and a phonemize for a running
// voice reuses its loaded process.
func TestPiperVoicesHaveTheirOwnSidecars(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	m, _ := newTestManager(t, fake(t, "--log", logPath), Options{})
	female, male := piperPack(t), piperPack(t)
	ctx := context.Background()
	ids := []int{1, 0, 20, 0, 2}
	scales := [3]float64{0.5, 1, 0.333}
	for _, step := range []func() error{
		func() error { _, err := m.SynthVITS(ctx, "de", female, ids, scales); return err },
		func() error { _, err := m.Phonemize(ctx, "de", male, "de", "Hallo."); return err },
		func() error { _, err := m.SynthVITS(ctx, "de", male, ids, scales); return err },
		func() error { _, err := m.Phonemize(ctx, "de", female, "de", "Hallo."); return err },
		func() error { _, err := m.SynthVITS(ctx, "de", female, ids, scales); return err },
	} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	starts, reqs := fakeLog(t, logPath)
	if len(starts) != 2 {
		t.Errorf("%d sidecars started, want one per voice", len(starts))
	}
	if got := requestTypes(reqs); !slices.Equal(got, []string{"load", "synth", "phonemize", "load", "synth", "phonemize", "synth"}) {
		t.Errorf("requests %v", got)
	}
	if !m.Running("de") {
		t.Error("de is not reported running")
	}
}

// A new version of a Piper pack (another directory, the same id) replaces
// the old version's process in the same slot.
func TestPiperNewVersionReplacesTheOldProcess(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "fake.log")
	m, _ := newTestManager(t, fake(t, "--log", logPath), Options{})
	v1, v2 := piperPack(t), piperPack(t)
	v1.ID, v2.ID = "piper-de-thorsten", "piper-de-thorsten"
	ctx := context.Background()
	ids := []int{1, 0, 20, 0, 2}
	scales := [3]float64{0.5, 1, 0.333}
	if _, err := m.SynthVITS(ctx, "de", v1, ids, scales); err != nil {
		t.Fatal(err)
	}
	if _, err := m.SynthVITS(ctx, "de", v2, ids, scales); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	slots := len(m.slots)
	m.mu.Unlock()
	if slots != 1 {
		t.Errorf("%d slots, want 1", slots)
	}
	if starts, _ := fakeLog(t, logPath); len(starts) != 2 {
		t.Errorf("%d starts, want the old process replaced by one new", len(starts))
	}
}

// Without espeak-ng no Piper request reaches a sidecar.
func TestPiperNeedsEspeak(t *testing.T) {
	m, _ := newTestManager(t, fake(t, "--no-espeak"), Options{})
	if m.Piper() {
		t.Fatal("Piper without espeak-ng")
	}
	if _, err := m.Phonemize(context.Background(), "de", piperPack(t), "de", "x"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("phonemize: %v", err)
	}
}
