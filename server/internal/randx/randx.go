// Package randx makes the server's random tokens and ids (#411): session
// and API tokens, download tickets, staging names, nonces. Each caller keeps
// its own length and encoding, so stored hashes and tokens already handed
// out stay valid.
package randx

import (
	"crypto/rand"
	"encoding/hex"
)

// Bytes returns n random bytes from crypto/rand. crypto/rand.Read never
// fails (it crashes the program irrecoverably instead), so neither does
// Bytes.
func Bytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b) // never fails: see the crypto/rand.Read documentation
	return b
}

// Hex returns n random bytes as 2n lowercase hex characters.
func Hex(n int) string { return hex.EncodeToString(Bytes(n)) }
