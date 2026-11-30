package sync_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
)

// A card of a kind this server does not know (a newer client's, contract 60)
// is pushed, stored and pulled back verbatim, and so are a vocab card's and a
// deck's foreign kind tokens (docs/contracts/cards/README.md, "Unknown card
// kinds"): an older server never refuses a newer client's push for it. A
// value that is not a kind token is still a 400.
func TestForeignKindsRoundTripOverHTTP(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ts := httptest.NewServer(api.New(sqlDB, t.TempDir(), nil))
	t.Cleanup(ts.Close)
	token := registerAndLogin(t, sqlDB, ts.URL)
	call := func(method, path, body string) (int, map[string]json.RawMessage) {
		req, _ := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]json.RawMessage
		json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	var owner int64
	sqlDB.QueryRow(`SELECT id FROM users WHERE username = 'owner'`).Scan(&owner)
	ws := newWorkspace(t, sqlDB, owner)
	at := time.Now().UTC().Format(time.RFC3339)
	card := func(id, kind, skip string) string {
		return fmt.Sprintf(`{"id":%q,"kind":%q,"entryId":1201,"written":null,"entryKind":null,"sentenceId":null,"skipKinds":%s,"deckIds":["general"],"createdAt":"t","extra":{},"workspaceId":%d,"updatedAt":%q}`,
			id, kind, skip, ws, at)
	}
	push := fmt.Sprintf(`{"cards":[%s,%s],"deckSettings":[{"deckId":"general","cardTypes":["flash","reverse"],"newOrder":null,"extra":{},"workspaceId":%d,"updatedAt":%q}]}`,
		card("c-flash-1201", "flash", `[]`), card("c-vocab-1201", "vocab", `["flash","tone"]`), ws, at)
	status, body := call(http.MethodPost, "/api/sync/push", push)
	if status != http.StatusOK || string(body["dataAccepted"]) != "3" {
		t.Fatalf("push: %d %v", status, body)
	}
	// A paged pull ships rows stamped before its own second.
	for _, table := range []string{"study_cards", "study_deck_settings"} {
		if _, err := sqlDB.Exec(`UPDATE ` + table + ` SET updated_at = '2026-01-01T00:00:00Z'`); err != nil {
			t.Fatal(err)
		}
	}
	status, body = call(http.MethodGet, "/api/sync/pull?v=2&collections=cards,deckSettings", "")
	if status != http.StatusOK {
		t.Fatalf("pull: %d %v", status, body)
	}
	var got struct {
		Cards []struct {
			ID        string   `json:"id"`
			Kind      string   `json:"kind"`
			SkipKinds []string `json:"skipKinds"`
		} `json:"cards"`
		DeckSettings []struct {
			CardTypes []string `json:"cardTypes"`
		} `json:"deckSettings"`
	}
	if err := json.Unmarshal(body["collections"], &got); err != nil {
		t.Fatal(err)
	}
	kinds := map[string]string{}
	skips := map[string][]string{}
	for _, c := range got.Cards {
		kinds[c.ID] = c.Kind
		skips[c.ID] = c.SkipKinds
	}
	if kinds["c-flash-1201"] != "flash" {
		t.Errorf("the foreign-kind card was not pulled back: %v", kinds)
	}
	// Known kinds first in kind order, then the foreign tokens as given.
	if fmt.Sprint(skips["c-vocab-1201"]) != "[tone flash]" {
		t.Errorf("skipKinds = %v, want [tone flash]", skips["c-vocab-1201"])
	}
	if len(got.DeckSettings) != 1 || fmt.Sprint(got.DeckSettings[0].CardTypes) != "[reverse flash]" {
		t.Errorf("deck settings = %+v, want cardTypes [reverse flash]", got.DeckSettings)
	}
	bad := fmt.Sprintf(`{"cards":[%s]}`, card("c-x-1201", "Flash!", `[]`))
	if status, body := call(http.MethodPost, "/api/sync/push", bad); status != http.StatusBadRequest {
		t.Errorf("a kind that is not a kind token: %d %v, want 400", status, body)
	}
}
