package intake

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"
)

type fxRefusal struct {
	Status int    `json:"status"`
	Code   string `json:"code"`
}

type fxRule struct {
	Name         string    `json:"name"`
	Route        string    `json:"route"`
	Field        string    `json:"field"`
	Optional     bool      `json:"optional"`
	MaxBytes     int64     `json:"maxBytes"`
	Types        []Type    `json:"types"`
	Fields       []string  `json:"fields"`
	Storage      string    `json:"storage"`
	TotalSeconds int       `json:"totalSeconds"`
	TooLarge     fxRefusal `json:"tooLarge"`
	BadType      fxRefusal `json:"badType"`
	Quota        string    `json:"quota"`
}

type fxLimits struct {
	MaxEntries int   `json:"maxEntries"`
	MaxEntry   int64 `json:"maxEntry"`
	MaxTotal   int64 `json:"maxTotal"`
	MaxRatio   int64 `json:"maxRatio"`
}

type fixture struct {
	Version int    `json:"version"`
	Rule    string `json:"rule"`
	Doc     string `json:"_doc"`
	Shared  struct {
		SniffBytes          int       `json:"sniffBytes"`
		OverheadBytes       int64     `json:"overheadBytes"`
		MaxFieldBytes       int64     `json:"maxFieldBytes"`
		MaxParts            int       `json:"maxParts"`
		IdleSeconds         int       `json:"idleSeconds"`
		RefusalGraceSeconds int       `json:"refusalGraceSeconds"`
		DisplayNameMaxBytes int       `json:"displayNameMaxBytes"`
		Timeout             fxRefusal `json:"timeout"`
		Malformed           fxRefusal `json:"malformed"`
		QuotaExceeded       fxRefusal `json:"quotaExceeded"`
	} `json:"shared"`
	Rules    []fxRule `json:"rules"`
	Archives struct {
		RatioFloor         uint64              `json:"ratioFloor"`
		MaxMemberNameBytes int                 `json:"maxMemberNameBytes"`
		MaxMemberDepth     int                 `json:"maxMemberDepth"`
		Kinds              map[string]fxLimits `json:"kinds"`
	} `json:"archives"`
	ArchiveReasons []Reason `json:"archiveReasons"`
	Sniff          []struct {
		Head string `json:"head"`
		Type Type   `json:"type"`
	} `json:"sniff"`
	MemberNames []struct {
		Name string `json:"name"`
		OK   bool   `json:"ok"`
	} `json:"memberNames"`
	DisplayNames []struct {
		In  string `json:"in"`
		Out string `json:"out"`
	} `json:"displayNames"`
}

func loadFixture(t *testing.T) fixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/uploads/intake.json")
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var fx fixture
	if err := dec.Decode(&fx); err != nil {
		t.Fatal(err)
	}
	if fx.Version != 1 || fx.Rule != "uploads/intake" {
		t.Fatalf("fixture %d %q", fx.Version, fx.Rule)
	}
	return fx
}

func TestContractShared(t *testing.T) {
	fx := loadFixture(t)
	s := fx.Shared
	if s.SniffBytes != SniffLen || s.OverheadBytes != Overhead || s.MaxFieldBytes != MaxFieldBytes || s.MaxParts != MaxParts ||
		time.Duration(s.IdleSeconds)*time.Second != IdleWindow || time.Duration(s.RefusalGraceSeconds)*time.Second != refusalGrace ||
		s.DisplayNameMaxBytes != MaxDisplayName {
		t.Errorf("shared limits %+v", s)
	}
	if s.Timeout != (fxRefusal{Timeout.Status, Timeout.Code}) || s.Malformed != (fxRefusal{Malformed.Status, Malformed.Code}) ||
		s.QuotaExceeded != (fxRefusal{QuotaExceeded.Status, QuotaExceeded.Code}) {
		t.Errorf("shared refusals %+v %+v", s.Timeout, s.Malformed)
	}
}

func TestContractRules(t *testing.T) {
	fx := loadFixture(t)
	rules := Rules()
	if len(fx.Rules) != len(rules) {
		t.Fatalf("%d rules in the fixture, %d in Go", len(fx.Rules), len(rules))
	}
	for i, want := range fx.Rules {
		r := rules[i]
		storage := "disk"
		if r.Memory {
			storage = "memory"
		}
		fields := r.Fields
		if fields == nil {
			fields = []string{}
		}
		if r.Name != want.Name || r.Field != want.Field || r.Optional != want.Optional || r.MaxBytes != want.MaxBytes ||
			!slices.Equal(r.Types, want.Types) || !slices.Equal(fields, want.Fields) || storage != want.Storage ||
			r.Total != time.Duration(want.TotalSeconds)*time.Second || r.Idle != IdleWindow ||
			(fxRefusal{r.TooLarge.Status, r.TooLarge.Code}) != want.TooLarge || (fxRefusal{r.BadType.Status, r.BadType.Code}) != want.BadType || r.Quota != want.Quota {
			t.Errorf("rule %s: Go %+v, fixture %+v", want.Name, r, want)
		}
		if r.TooLarge.Message == "" || r.BadType.Message == "" {
			t.Errorf("rule %s has an empty message", r.Name)
		}
	}
}

func TestContractArchives(t *testing.T) {
	fx := loadFixture(t)
	a := fx.Archives
	if a.RatioFloor != RatioFloor || a.MaxMemberNameBytes != MaxMemberName || a.MaxMemberDepth != MaxMemberDepth {
		t.Errorf("archive constants %+v", a)
	}
	kinds := map[string]ZipLimits{"pack": PackZip, "yomitan": YomitanZip, "epub": EpubZip, "backup": BackupZip, "anki": AnkiZip}
	if len(a.Kinds) != len(kinds) {
		t.Errorf("kinds %v", a.Kinds)
	}
	for name, want := range a.Kinds {
		got, ok := kinds[name]
		if !ok || got != (ZipLimits{want.MaxEntries, want.MaxEntry, want.MaxTotal, want.MaxRatio}) {
			t.Errorf("kind %s: Go %+v, fixture %+v", name, got, want)
		}
	}
	all := []Reason{ReasonDamaged, ReasonEntries, ReasonSize, ReasonRatio, ReasonOverlap, ReasonName, ReasonDuplicate,
		ReasonLink, ReasonSpecial, ReasonEncrypted, ReasonMethod}
	if !slices.Equal(fx.ArchiveReasons, all) {
		t.Errorf("reasons %v, Go %v", fx.ArchiveReasons, all)
	}
}

func TestContractVectors(t *testing.T) {
	fx := loadFixture(t)
	for _, c := range fx.Sniff {
		head, err := hex.DecodeString(c.Head)
		if err != nil {
			t.Fatal(err)
		}
		if got := Sniff(head); got != c.Type {
			t.Errorf("Sniff(%s) = %s, want %s", c.Head, got, c.Type)
		}
	}
	for _, c := range fx.MemberNames {
		if _, ok := cleanMember(c.Name); ok != c.OK {
			t.Errorf("member %q: ok %v, want %v", c.Name, ok, c.OK)
		}
	}
	for _, c := range fx.DisplayNames {
		if got := DisplayName(c.In); got != c.Out {
			t.Errorf("DisplayName(%q) = %q, want %q", c.In, got, c.Out)
		}
	}
}
