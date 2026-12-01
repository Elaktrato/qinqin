// Package offsite runs the scheduled off-site backups (#233,
// docs/contracts/offsite-backup/): the whole-server archive of
// internal/backup, encrypted with age to a key whose private half only the
// admin's passphrase opens, uploaded to S3-compatible storage, a WebDAV
// folder or a local directory, with the newest N kept.
package offsite

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"filippo.io/age"
)

// Passphrase limits (characters).
const (
	MinPassphrase = 12
	MaxPassphrase = 1024
)

// ErrWrongPassphrase means the passphrase does not open the key.
var ErrWrongPassphrase = errors.New("offsite: the passphrase does not open the backup key")

// ErrPassphraseRule means a new passphrase breaks the length rule.
var ErrPassphraseRule = errors.New("offsite: the passphrase must be 12 to 1024 characters")

// ValidPassphrase checks the length rule of a new passphrase (surrounding
// space does not count, so a padded short one is refused).
func ValidPassphrase(p string) error {
	n := utf8.RuneCountInString(strings.TrimSpace(p))
	if n < MinPassphrase || utf8.RuneCountInString(p) > MaxPassphrase || !utf8.ValidString(p) {
		return ErrPassphraseRule
	}
	return nil
}

// Key is a backup key as the server keeps it: the public recipient and the
// private identity wrapped with the passphrase (an age scrypt file). The
// passphrase itself is never kept.
type Key struct {
	ID        string // KeyID(Recipient)
	Recipient string // age1pq1…
	Wrapped   []byte // the identity, encrypted with the passphrase
}

// KeyID is the first 16 hex digits of the SHA-256 of a recipient.
func KeyID(recipient string) string {
	h := sha256.Sum256([]byte(recipient))
	return hex.EncodeToString(h[:])[:16]
}

// keyWorkFactor is the scrypt work factor of a wrapped key: age's default
// (2^18), about a second per unwrap. Tests lower it.
var keyWorkFactor = 18

// SetWorkFactorForTest lowers the scrypt work factor of new keys (tests of
// other packages) and returns a func that restores it.
func SetWorkFactorForTest(logN int) (restore func()) {
	old := keyWorkFactor
	keyWorkFactor = logN
	return func() { keyWorkFactor = old }
}

// NewKey makes a new hybrid post-quantum age identity (ML-KEM-768 with
// X25519) and wraps it with the passphrase.
func NewKey(passphrase string) (Key, error) {
	id, err := age.GenerateHybridIdentity()
	if err != nil {
		return Key{}, fmt.Errorf("offsite: new key: %w", err)
	}
	sr, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return Key{}, fmt.Errorf("offsite: new key: %w", err)
	}
	sr.SetWorkFactor(keyWorkFactor)
	var buf bytes.Buffer
	w, err := age.Encrypt(&buf, sr)
	if err != nil {
		return Key{}, fmt.Errorf("offsite: wrap key: %w", err)
	}
	// The same text the stock age tool writes and reads as an identity file.
	if _, err := io.WriteString(w, "# qinqin off-site backup key\n"+id.String()+"\n"); err != nil {
		return Key{}, err
	}
	if err := w.Close(); err != nil {
		return Key{}, err
	}
	rec := id.Recipient().String()
	return Key{ID: KeyID(rec), Recipient: rec, Wrapped: buf.Bytes()}, nil
}

// maxKeyFile bounds a wrapped key read from a target.
const maxKeyFile = 64 << 10

// OpenKey unwraps a wrapped key with the passphrase.
func OpenKey(wrapped []byte, passphrase string) (age.Identity, error) {
	si, err := age.NewScryptIdentity(passphrase)
	if err != nil {
		return nil, ErrWrongPassphrase
	}
	si.SetMaxWorkFactor(22)
	r, err := age.Decrypt(bytes.NewReader(wrapped), si)
	if err != nil {
		var nm *age.NoIdentityMatchError
		if errors.As(err, &nm) || strings.Contains(err.Error(), "incorrect passphrase") {
			return nil, ErrWrongPassphrase
		}
		return nil, fmt.Errorf("offsite: open key: %w", err)
	}
	plain, err := io.ReadAll(io.LimitReader(r, maxKeyFile))
	if err != nil {
		return nil, fmt.Errorf("offsite: open key: %w", err)
	}
	for _, line := range strings.Split(string(plain), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "AGE-SECRET-KEY-PQ-1") {
			id, err := age.ParseHybridIdentity(line)
			if err != nil {
				return nil, fmt.Errorf("offsite: open key: %w", err)
			}
			return id, nil
		}
	}
	return nil, errors.New("offsite: open key: no identity in the key file")
}

// Encrypt returns a writer that encrypts to the recipient; Close finishes
// the age stream (it does not close dst).
func Encrypt(dst io.Writer, recipient string) (io.WriteCloser, error) {
	r, err := age.ParseHybridRecipient(recipient)
	if err != nil {
		return nil, fmt.Errorf("offsite: recipient: %w", err)
	}
	return age.Encrypt(dst, r)
}

// Decrypt returns the plain stream of an encrypted backup. The age stream
// is authenticated chunk by chunk: a changed byte fails the read.
func Decrypt(src io.Reader, id age.Identity) (io.Reader, error) {
	r, err := age.Decrypt(src, id)
	if err != nil {
		return nil, fmt.Errorf("offsite: decrypt: %w", err)
	}
	return r, nil
}

// DecryptBackup writes the plain tar.gz of an encrypted backup to out: the
// key file (as stored beside the backups on the target) is opened with the
// passphrase. The age stream is authenticated, so a changed or cut backup
// fails here rather than unpacking wrong data; out may hold a partial
// archive then and must be discarded.
func DecryptBackup(keyFile io.Reader, passphrase string, in io.Reader, out io.Writer) error {
	wrapped, err := io.ReadAll(io.LimitReader(keyFile, maxKeyFile))
	if err != nil {
		return err
	}
	id, err := OpenKey(wrapped, passphrase)
	if err != nil {
		return err
	}
	plain, err := Decrypt(in, id)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, plain); err != nil {
		return fmt.Errorf("offsite: decrypt: %w", err)
	}
	return nil
}
