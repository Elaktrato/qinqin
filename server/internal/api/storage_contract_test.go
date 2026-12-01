package api

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"qinqin/internal/storage"
)

// docs/contracts/storage/storage.json: the categories, groups, phases and
// constants are the server's (the answers' shapes: handlers_admin_storage_test.go).
func TestStorageContractConstants(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/storage/storage.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Categories, UserCategories, Groups, Phases []string
		Constants                                  map[string]int
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(c.Categories, storage.Categories) {
		t.Errorf("categories = %v, the server's %v", c.Categories, storage.Categories)
	}
	if !slices.Equal(c.UserCategories, []string{storage.CatBooks, storage.CatJournalPhotos, storage.CatAvatars, storage.CatAIAudio, storage.CatBackups}) {
		t.Errorf("userCategories = %v", c.UserCategories)
	}
	if !slices.Equal(c.Groups, storage.Groups) {
		t.Errorf("groups = %v, the server's %v", c.Groups, storage.Groups)
	}
	if !slices.Equal(c.Phases, []string{storage.PhaseFiles, storage.PhaseDatabase, storage.PhaseDone}) {
		t.Errorf("phases = %v", c.Phases)
	}
	want := map[string]int{"freshSeconds": int(storageFresh.Seconds()), "topUsers": storageTopUsers, "largestItems": storage.LargestItems,
		"largestTables": storage.LargestTables, "usersPageDefault": storageUsersPage, "usersPageMax": storageUsersMax}
	for k, v := range want {
		if c.Constants[k] != v {
			t.Errorf("constants.%s = %d, the server's %d", k, c.Constants[k], v)
		}
	}
	if len(c.Constants) != len(want) {
		t.Errorf("constants = %v", c.Constants)
	}
}
