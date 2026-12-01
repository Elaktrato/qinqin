package pack

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// FuzzManifest: a manifest.json is decoded, normalised and validated the
// way loadDir does it; nothing panics, and a manifest that validates
// validates again after another round trip (#324).
func FuzzManifest(f *testing.F) {
	f.Add([]byte(`{"id":"x","name":"X","version":"1.0","type":"dictionary","language":"zh","license":"CC0-1.0","attribution":"a","format":"json"}`))
	f.Add([]byte(`{"id":"t","name":"T","version":"1","type":"theme","license":"MIT","attribution":"a","format":"json","languages":["zh","ja"]}`))
	f.Add([]byte(`{"id":"../x","type":"font"}`))
	f.Add([]byte(`[]`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		var m Manifest
		if json.Unmarshal(raw, &m) != nil {
			return
		}
		m.Normalize()
		if m.Validate() != nil {
			return
		}
		again, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		var m2 Manifest
		if err := json.Unmarshal(again, &m2); err != nil {
			t.Fatal(err)
		}
		m2.Normalize()
		if err := m2.Validate(); err != nil {
			t.Fatalf("valid manifest %s is invalid after a round trip: %v", raw, err)
		}
	})
}

// FuzzLoadExtracted: whatever a zip unpacks to, loading the pack never
// panics (the manifest read through the real file path).
func FuzzLoadExtracted(f *testing.F) {
	f.Add([]byte(`{"id":"x","name":"X","version":"1.0","type":"levels","language":"zh","license":"CC0-1.0","attribution":"a","format":"json"}`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, manifestFile), raw, 0o644); err != nil {
			t.Fatal(err)
		}
		LoadExtracted(dir)
	})
}
