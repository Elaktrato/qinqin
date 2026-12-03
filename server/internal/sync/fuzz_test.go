package sync_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"testing"

	"qinqin/internal/dbtest"
	chinsync "qinqin/internal/sync"
)

// FuzzPush: a POST /api/sync/push body (#324), decoded as the handler
// does, pushed into one database. Nothing panics, and a refusal is one of
// the errors the handler maps to a client answer (never a 500 from bad
// input).
func FuzzPush(f *testing.F) {
	raw, err := os.ReadFile("../../../docs/contracts/sync/push-result.json")
	if err != nil {
		f.Fatal(err)
	}
	var fx struct {
		Cases []struct {
			Body json.RawMessage `json:"body"`
		} `json:"cases"`
	}
	json.Unmarshal(raw, &fx)
	for _, c := range fx.Cases {
		f.Add([]byte(c.Body))
	}
	sqlDB := dbtest.Open(f)
	user := newUser(f, sqlDB, "fuzz")
	ws := strconv.FormatInt(newWorkspace(f, sqlDB, user), 10)
	f.Fuzz(func(t *testing.T, body []byte) {
		body = bytes.ReplaceAll(body, []byte(`"$ws"`), []byte(ws))
		var b chinsync.PushBody
		if json.NewDecoder(bytes.NewReader(body)).Decode(&b) != nil {
			return
		}
		_, err := chinsync.Push(context.Background(), sqlDB, user, b)
		if err != nil && !errors.Is(err, chinsync.ErrInvalid) && !errors.Is(err, chinsync.ErrNotFound) && !errors.Is(err, chinsync.ErrStoredUnreadable) {
			t.Fatalf("Push(%s) = %v: an internal error from client input", body, err)
		}
	})
}
