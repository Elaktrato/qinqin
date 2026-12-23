package offsite

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"

	"qinqin/internal/netguard"
)

// Error codes of a run (docs/contracts/offsite-backup/). A code never carries
// a URL, a host, a header or a credential; neither does an Error's text.
const (
	CodeNotConfigured     = "not_configured"
	CodeSecretUnavailable = "secret_unavailable"
	CodeNoKey             = "no_key"
	CodeLocalDir          = "local_dir_unavailable"
	CodeInsufficient      = "insufficient_storage"
	CodeTooLarge          = "too_large"
	CodeBlocked           = "target_blocked"
	CodeUnreachable       = "target_unreachable"
	CodeTLS               = "target_tls"
	CodeDenied            = "target_denied"
	CodeNotFound          = "target_not_found"
	CodeTarget            = "target_error"
	CodeBackup            = "backup_failed"
	CodeInterrupted       = "interrupted"
	CodeWrongPassphrase   = "wrong_passphrase"
	CodeNoBackup          = "no_backup"
	CodeKeyMissing        = "key_missing"
	CodeCorrupt           = "corrupt"
)

// Error is a failure with its code. Err is kept for the log and never sent
// to a client; every place that wraps one makes sure it holds no secret.
type Error struct {
	Code string
	Err  error
}

// Error is the code, followed by the wrapped error for the log.
func (e *Error) Error() string {
	if e.Err == nil {
		return e.Code
	}
	return e.Code + ": " + e.Err.Error()
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error { return e.Err }

func fail(code string, err error) error { return &Error{Code: code, Err: err} }

// CodeOf is the code of err: an *Error's, a network failure classified, and
// backup_failed for anything else.
func CodeOf(err error) string {
	if err == nil {
		return ""
	}
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return classifyNet(err)
}

// classifyNet maps a transport error to a code.
func classifyNet(err error) string {
	var ua x509.UnknownAuthorityError
	var hn x509.HostnameError
	var ci x509.CertificateInvalidError
	var rec tls.RecordHeaderError
	var ne net.Error
	switch {
	case errors.Is(err, netguard.ErrBlocked):
		return CodeBlocked
	case errors.As(err, &ua), errors.As(err, &hn), errors.As(err, &ci), errors.As(err, &rec):
		return CodeTLS
	case errors.Is(err, context.Canceled):
		return CodeInterrupted
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne):
		return CodeUnreachable
	}
	var op *net.OpError
	var dns *net.DNSError
	if errors.As(err, &op) || errors.As(err, &dns) {
		return CodeUnreachable
	}
	return CodeBackup
}
