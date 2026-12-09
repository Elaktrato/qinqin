package engine

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The server stays a static, pure-Go build (plan D1): the speech engine is
// a separate process, never cgo. This builds ./cmd/qinqin with
// CGO_ENABLED=0, as the image's build stage does.
func TestTheServerBuildsWithoutCgo(t *testing.T) {
	out := filepath.Join(t.TempDir(), "qinqin")
	cmd := exec.Command("go", "build", "-trimpath", "-o", out, "./cmd/qinqin")
	cmd.Dir = "../../.." // server/
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("CGO_ENABLED=0 go build ./cmd/qinqin: %v\n%s", err, b)
	}
	if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
		t.Fatalf("no binary: %v", err)
	}
}
