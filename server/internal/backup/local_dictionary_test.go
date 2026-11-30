package backup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"qinqin/internal/study"
	"qinqin/internal/study/rows"
)

// A user's backup carries references to a local (Yomitan) dictionary's
// entries, never its glosses or rich content (#299, plan Ruling 13).
func TestBackupHoldsNoGlossOfALocalDictionary(t *testing.T) {
	w := newWorld(t)
	res, err := w.DB.Exec(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, local) VALUES ('yomitan-x', 'Mine', '1', 'x', 'x', 't', 1)`)
	if err != nil {
		t.Fatal(err)
	}
	dictID, _ := res.LastInsertId()
	e := mkEntry(t, w.DB, "ja", "word", "y:yomitan-x:猫又|ねこまた", "猫又")
	exec(t, w.DB, `INSERT INTO senses (entry_id, dictionary_id, ord, glosses, rich, updated_at) VALUES (?, ?, 0, '["SECRET-LOCAL-GLOSS"]', '{"glosses":[["SECRET-LOCAL-RICH"]]}', 't')`, e, dictID)
	r, err := rows.FromLegacy(fmt.Sprintf("card:c-vocab-%d", e), json.RawMessage(fmt.Sprintf(`{"id":"c-vocab-%d","kind":"vocab","entryId":%d,"deckIds":["general"],"createdAt":"2026-11-10T08:00:00Z"}`, e, e)))
	if err != nil {
		t.Fatal(err)
	}
	r.M().WorkspaceID = w.Alice.WS1
	if err := study.InsertStored(context.Background(), w.DB, w.AliceUID, r, 2, "2026-11-10T08:00:00Z", "2026-11-10T08:00:00Z", nil); err != nil {
		t.Fatal(err)
	}
	data, _ := exportBytes(t, w, w.AliceUID)
	files, _ := unzipAll(t, data)
	found := false
	for name, b := range files {
		if bytes.Contains(b, []byte("SECRET-LOCAL")) {
			t.Errorf("%s holds the local dictionary's content", name)
		}
		if strings.Contains(string(b), "y:yomitan-x:") {
			found = true
		}
	}
	if !found {
		t.Error("the card's entry reference is in the backup")
	}
}
