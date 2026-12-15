package randx

import (
	"encoding/hex"
	"regexp"
	"testing"
)

func TestBytesLengthAndVariety(t *testing.T) {
	for _, n := range []int{0, 1, 6, 16, 32} {
		if got := len(Bytes(n)); got != n {
			t.Errorf("len(Bytes(%d)) = %d", n, got)
		}
	}
	seen := map[string]bool{}
	for range 100 {
		s := string(Bytes(16))
		if seen[s] {
			t.Fatal("Bytes(16) repeated a value")
		}
		seen[s] = true
	}
}

var lowerHex = regexp.MustCompile(`^[0-9a-f]*$`)

func TestHexIsLowercaseHexOfNBytes(t *testing.T) {
	for _, n := range []int{0, 6, 8, 16, 32} {
		s := Hex(n)
		if len(s) != 2*n || !lowerHex.MatchString(s) {
			t.Errorf("Hex(%d) = %q, want %d lowercase hex characters", n, s, 2*n)
		}
		if b, err := hex.DecodeString(s); err != nil || len(b) != n {
			t.Errorf("Hex(%d) = %q does not decode to %d bytes: %v", n, s, n, err)
		}
	}
	if first, second := Hex(16), Hex(16); first == second {
		t.Fatal("Hex(16) repeated a value")
	}
}
