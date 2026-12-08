package sharednotes_test

import (
	"fmt"
	"testing"
	"time"

	"qinqin/internal/sharednotes"
)

// card gives user a live card of entry in a new workspace (once per user) and
// answers the workspace.
func (w *world) card(t *testing.T, user, entryID int64, written string) int64 {
	t.Helper()
	var ws int64
	if err := w.db.QueryRow(`SELECT id FROM workspaces WHERE user_id = ? AND language = 'zh'`, user).Scan(&ws); err != nil {
		res, err := w.db.Exec(`INSERT INTO workspaces (user_id, language, name, updated_at) VALUES (?, 'zh', '', 't')`, user)
		must(t, err)
		ws, _ = res.LastInsertId()
	}
	_, err := w.db.Exec(`INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, written, created_at, version, updated_at, modified_at)
		VALUES (?, ?, ?, 'vocab', ?, ?, 't', 1, 't', 't')`, user, ws, written+"-card", entryID, written)
	must(t, err)
	return ws
}

func (w *world) publishOn(t *testing.T, user, entryID int64, text string, group *int64, anon bool) sharednotes.Note {
	t.Helper()
	w.clock = w.clock.Add(time.Minute)
	n, err := w.s.Publish(ctx, user, entryID, sharednotes.Input{Text: text, Language: "en", GroupID: group, Anonymous: anon})
	must(t, err)
	return n
}

func TestForWordsListsOthersNotesOnTheViewersCards(t *testing.T) {
	w := newWorld(t)
	ws := w.card(t, w.ann, entry, "故乡")
	w.card(t, w.cat, 43, "明")
	w.publishOn(t, w.ben, entry, "class note", &w.class, false)
	w.publishOn(t, w.cat, entry, "server note", nil, false)
	anon := w.publishOn(t, w.cat, entry, "anonymous note", nil, true)
	w.publishOn(t, w.ann, entry, "my own note", nil, false)
	w.publishOn(t, w.ben, 43, "not my word", nil, false)
	hidden := w.publishOn(t, w.ben, entry, "hidden note", nil, false)
	_, err := w.db.Exec(`INSERT INTO hidden_content (content_kind, content_id, created_at) VALUES ('note', ?, 't')`, hidden.ID)
	must(t, err)
	if _, _, err := w.s.Vote(ctx, w.ben, anon.ID, true); err != nil {
		t.Fatal(err)
	}

	got, err := w.s.ForWords(ctx, w.ann, ws, all)
	must(t, err)
	var texts []string
	for _, n := range got {
		texts = append(texts, n.Text)
		if n.Headword != "故乡" || n.EntryID != entry {
			t.Errorf("%q: headword %q entry %d", n.Text, n.Headword, n.EntryID)
		}
		if n.Mine {
			t.Errorf("own note %q listed", n.Text)
		}
	}
	want := "anonymous note,server note,class note"
	if g := join(texts); g != want {
		t.Fatalf("notes = %q, want %q (most votes first, then newest)", g, want)
	}
	if got[0].Author != nil {
		t.Errorf("anonymous note names its author: %+v", got[0].Author)
	}

	keepNoCat := func(a int64) bool { return a != w.cat }
	got, err = w.s.ForWords(ctx, w.ann, ws, keepNoCat)
	must(t, err)
	if g := join(textsOf(got)); g != "class note" {
		t.Errorf("keep: notes = %q, want class note only", g)
	}

	// cat is no member of the class: ben's class note is not hers to see.
	wsCat := w.card(t, w.cat, entry, "故乡")
	got, err = w.s.ForWords(ctx, w.cat, wsCat, all)
	must(t, err)
	if g := join(textsOf(got)); g != "not my word,my own note" {
		t.Errorf("cat sees %q, want ben's and ann's server notes only (the class note is the class's; her own are not listed)", g)
	}
}

func TestForWordsLeavesOutDeletedCardsAndOtherWorkspaces(t *testing.T) {
	w := newWorld(t)
	ws := w.card(t, w.ann, entry, "故乡")
	w.publishOn(t, w.ben, entry, "server note", nil, false)
	other, err := w.db.Exec(`INSERT INTO workspaces (user_id, language, name, updated_at) VALUES (?, 'ja', '', 't')`, w.ann)
	must(t, err)
	otherWS, _ := other.LastInsertId()
	got, err := w.s.ForWords(ctx, w.ann, otherWS, all)
	must(t, err)
	if len(got) != 0 {
		t.Errorf("another workspace lists %d notes", len(got))
	}
	_, err = w.db.Exec(`UPDATE study_cards SET deleted_at = 't' WHERE user_id = ?`, w.ann)
	must(t, err)
	got, err = w.s.ForWords(ctx, w.ann, ws, all)
	must(t, err)
	if len(got) != 0 {
		t.Errorf("a deleted card still lists %d notes", len(got))
	}
}

func TestForWordsIsCapped(t *testing.T) {
	w := newWorld(t)
	var ws int64
	for i := range sharednotes.MaxForWords + 3 {
		e := int64(100 + i)
		ws = w.card(t, w.ann, e, fmt.Sprintf("w%d", i))
		w.publishOn(t, w.ben, e, "n", nil, false)
	}
	got, err := w.s.ForWords(ctx, w.ann, ws, all)
	must(t, err)
	if len(got) != sharednotes.MaxForWords {
		t.Errorf("listed %d, want %d", len(got), sharednotes.MaxForWords)
	}
}

func textsOf(l []sharednotes.WordNote) []string {
	out := []string{}
	for _, n := range l {
		out = append(out, n.Text)
	}
	return out
}

func join(s []string) string {
	out := ""
	for i, x := range s {
		if i > 0 {
			out += ","
		}
		out += x
	}
	return out
}
