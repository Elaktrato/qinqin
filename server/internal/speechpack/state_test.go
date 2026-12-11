package speechpack

import (
	"context"
	"reflect"
	"testing"

	"qinqin/internal/dbtest"
)

// State and ReadyLanguages read the live rows only: a soft-deleted pack is
// not installed, and one whose files are missing is no ready language.
func TestStateAndReadyLanguages(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	for _, r := range []struct{ id, lang, state, deleted string }{
		{"kokoro-ja", "ja", StateReady, ""},
		{"kokoro-zh", "zh", StateFilesMissing, ""},
		{"old-ja", "ja", StateReady, "t"},
		{"old-es", "es", StateReady, "t"},
	} {
		var deleted any
		if r.deleted != "" {
			deleted = r.deleted
		}
		if _, err := sqlDB.Exec(`INSERT INTO speech_packs (pack_id, language, name, version, license, attribution, state, created_at, updated_at, deleted_at)
			VALUES (?, ?, 'n', '1', 'Apache-2.0', 'a', ?, 't', 't', ?)`, r.id, r.lang, r.state, deleted); err != nil {
			t.Fatal(err)
		}
	}
	for id, want := range map[string]string{"kokoro-ja": StateReady, "kokoro-zh": StateFilesMissing, "old-ja": "", "none": ""} {
		if got, err := State(ctx, sqlDB, id); err != nil || got != want {
			t.Errorf("State(%s) = %q %v, want %q", id, got, err, want)
		}
	}
	got, err := ReadyLanguages(ctx, sqlDB)
	if err != nil || !reflect.DeepEqual(got, map[string]bool{"ja": true}) {
		t.Errorf("ReadyLanguages = %v %v, want ja only", got, err)
	}
}
