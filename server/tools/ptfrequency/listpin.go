package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// listPin is pin.json: where the list comes from, its licence and its size
// and SHA-256.
type listPin struct {
	Repository string `json:"repository"`
	Commit     string `json:"commit"`
	Path       string `json:"path"`
	Bytes      int64  `json:"bytes"`
	SHA256     string `json:"sha256"`
	Licence    string `json:"licence"`
}

func checkListPin(path, list string) (listPin, error) {
	var p listPin
	b, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return p, fmt.Errorf("%s: %w", path, err)
	}
	if p.Commit == "" || p.Path == "" || p.Bytes <= 0 || p.SHA256 == "" || p.Licence != "CC BY-SA 4.0" {
		return p, fmt.Errorf("%s: needs the commit, the path, the size, the SHA-256 and the licence CC BY-SA 4.0", path)
	}
	f, err := os.Open(list)
	if err != nil {
		return p, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return p, err
	}
	if got := hex.EncodeToString(h.Sum(nil)); n != p.Bytes || got != p.SHA256 {
		return p, fmt.Errorf("%s: %d bytes, sha256 %s; the pin says %d bytes, sha256 %s: download %s at %s", list, n, got, p.Bytes, p.SHA256, p.Path, p.Commit)
	}
	return p, nil
}
