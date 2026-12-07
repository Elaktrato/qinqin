package datapkg_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/datapkg"
	"qinqin/internal/dbtest"
	"qinqin/internal/lemma"
	"qinqin/internal/packs"
)

// The lemma-rules package fixture (#455): docs/contracts/lemma/package.qqpkg is a
// lemma-rules package this builder wrote, and package.json lists its catalogue
// values and its one lemma_rules row. The web keeps such a package for the Reader
// popup's offline match and reads it with its own zip and package database reader
// (apps/web/src/lib/packages/lemmaRules.contract.test.ts).
// UPDATE_LEMMA_PACKAGE_FIXTURE=1 rewrites both files.

var lemmaFixtureDir = filepath.Join("..", "..", "..", "docs", "contracts", "lemma")

// lemmaFixtureRules is a small valid table with a chain, a match mode and a stem predicate.
const lemmaFixtureRules = `{"format": 2, "language": "ja", "version": "fixture", "maxDepth": 2,
 "classes": {"v1": {"tags": ["v1"]}, "masu": {}},
 "hints": {"readingScript": "kana", "readingType": "kana"},
 "rules": [
  {"from": "た", "to": "る", "reason": "past", "out": "v1", "stem": {"minRunes": 1}},
  {"from": "ます", "to": "", "reason": "polite", "out": "masu"},
  {"from": "べ", "to": "べる", "reason": "stem", "in": ["masu"], "out": "v1", "match": "suffix-or-whole"}
 ]}`

type lemmaPackageFixture struct {
	Version     int    `json:"version"`
	Rule        string `json:"rule"`
	Note        string `json:"note"`
	File        string `json:"file"`
	ID          string `json:"id"`
	Revision    int    `json:"revision"`
	ContentHash string `json:"contentHash"`
	InstanceID  string `json:"instanceId"`
	Language    string `json:"language"`
	RulesJSON   string `json:"rulesJson"`
}

func TestLemmaPackageFixture(t *testing.T) {
	ctx := context.Background()
	t.Cleanup(func() { lemma.SetInstalled(nil) })
	sqlDB := dbtest.Open(t)
	p := writePack(t, map[string]any{"id": "ja-fixture", "name": "Fixture rules", "type": "lemma-rules", "language": "ja", "license": "CC0-1.0", "format": "rules-json"},
		map[string][]byte{"rules.json": []byte(lemmaFixtureRules), "LICENSE": []byte("CC0\n")})
	if _, err := packs.Import(ctx, sqlDB, p); err != nil {
		t.Fatal(err)
	}
	specs, err := datapkg.Plan(ctx, sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	b, err := datapkg.Build(ctx, sqlDB, specByID(t, specs, "lemma-rules.ja-fixture"), datapkg.BuildMeta{InstanceID: instanceID, Revision: 3, Now: builtAt}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pkg := openPackage(t, b.Path)
	fx := lemmaPackageFixture{Version: 1, Rule: "lemma/package", File: "package.qqpkg", ID: "lemma-rules.ja-fixture", Revision: 3, ContentHash: b.ContentHash, InstanceID: instanceID,
		Note: "A lemma-rules package (docs/contracts/packages/README.md, type lemma-rules; README.md, Rule-table packs) written by the server's builder: package.qqpkg, its catalogue values (id, revision, contentHash, instanceId; sha256 and bytes are those of the file) and its one lemma_rules row (language, rulesJson byte for byte as imported). Go: server/internal/datapkg/lemma_package_fixture_test.go; web: apps/web/src/lib/packages/lemmaRules.contract.test.ts."}
	if err := pkg.db.QueryRow(`SELECT language, rules_json FROM lemma_rules`).Scan(&fx.Language, &fx.RulesJSON); err != nil {
		t.Fatal(err)
	}
	if fx.RulesJSON != lemmaFixtureRules {
		t.Fatalf("rules_json is not the imported table byte for byte")
	}

	jsonPath, filePath := filepath.Join(lemmaFixtureDir, "package.json"), filepath.Join(lemmaFixtureDir, "package.qqpkg")
	if os.Getenv("UPDATE_LEMMA_PACKAGE_FIXTURE") == "1" {
		raw, _ := json.MarshalIndent(fx, "", " ")
		if err := os.WriteFile(jsonPath, append(raw, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(b.Path)
		if err := os.WriteFile(filePath, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	var want lemmaPackageFixture
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	if want != fx {
		t.Errorf("package.json differs from what the builder writes (UPDATE_LEMMA_PACKAGE_FIXTURE=1 rewrites it)")
	}
	committed := openPackage(t, filePath)
	var m datapkg.Manifest
	if err := json.Unmarshal(committed.members["manifest.json"], &m); err != nil {
		t.Fatal(err)
	}
	if m.ID != want.ID || m.Revision != want.Revision || m.ContentHash != want.ContentHash || m.InstanceID != want.InstanceID {
		t.Errorf("committed manifest %+v", m)
	}
	var rules string
	if err := committed.db.QueryRow(`SELECT rules_json FROM lemma_rules WHERE language = 'ja'`).Scan(&rules); err != nil || rules != want.RulesJSON {
		t.Errorf("committed lemma_rules: %v", err)
	}
	if _, err := lemma.Parse([]byte(want.RulesJSON)); err != nil {
		t.Error(err)
	}
}
