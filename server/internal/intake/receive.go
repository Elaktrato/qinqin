package intake

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"slices"
	"time"
)

// Framing limits of a multipart upload.
const (
	// Overhead is the room a multipart body gets over the file's cap: the
	// boundaries, the part headers and the small fields.
	Overhead = 1 << 20
	// MaxFieldBytes caps one small form field (a workspace id, a URL, a title).
	MaxFieldBytes = 8 << 10
	// MaxParts caps the parts of one multipart body.
	MaxParts = 16
)

// Refusal is the answer a rule gives for one kind of refusal: the HTTP
// status, the error code (the route's existing one) and the message.
type Refusal struct {
	Status  int
	Code    string
	Message string
}

// Rule is how one upload route receives its file
// (docs/contracts/uploads/intake.json "rules").
type Rule struct {
	Name     string
	Field    string // the multipart file field; "" when the body itself is the file
	Optional bool   // the file field may be absent (the text import's URL kind)
	MaxBytes int64
	Types    []Type
	Fields   []string // small form fields kept (at most MaxFieldBytes each)
	Memory   bool     // keep the file in memory; otherwise it is written to dst
	Total    time.Duration
	Idle     time.Duration
	TooLarge Refusal
	BadType  Refusal
	// Quota is the storage category (#317, docs/contracts/storage/quotas.json)
	// a stored upload adds to, checked against the user's quota after the
	// file is read and before anything is stored; "" for uploads that are
	// not a user's files (server content, a restore, a theme's rows).
	Quota string
}

// Shared refusals (the contract's "shared" codes).
var (
	Timeout   = Refusal{http.StatusRequestTimeout, "upload_timeout", "The upload took too long. Try again on a faster connection."}
	Malformed = Refusal{http.StatusBadRequest, "bad_request", "Malformed request body."}
	// QuotaExceeded answers an upload over the user's storage quota (#317);
	// the answer adds category, usedBytes and limitBytes.
	QuotaExceeded = Refusal{http.StatusRequestEntityTooLarge, "quota_exceeded", "This upload does not fit your storage quota."}
)

// Error is a refused upload: Refusal says what to answer. A failure that
// is not the upload's (the disk) is a plain error instead, and a client
// that went away is ErrClientGone.
type Error struct {
	Refusal
	Err error
}

// Error names the refusal code, and the cause when there is one.
func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("upload refused: %s: %v", e.Code, e.Err)
	}
	return "upload refused: " + e.Code
}

// Unwrap returns the cause, if any.
func (e *Error) Unwrap() error { return e.Err }

// ErrClientGone reports a client that closed the request mid-upload.
var ErrClientGone = errors.New("intake: the client went away")

// Upload is a received file.
type Upload struct {
	Present bool   // false: an Optional file field was not sent
	Data    []byte // the file, for a Memory rule
	Path    string // the file on disk, otherwise
	Size    int64
	Type    Type
	Name    string // the client's file name as display metadata (DisplayName)
	Fields  map[string]string
}

// Remove deletes the file on disk, if any.
func (u *Upload) Remove() {
	if u != nil && u.Path != "" {
		os.Remove(u.Path)
	}
}

// Receive reads the upload of r by rule: a multipart body with the file
// in rule.Field, or (Field "") the body itself. dst is the file a non-Memory
// rule writes (created new, mode 0600); it is removed on any failure. The
// cap is enforced while reading, the type is sniffed from the first bytes
// before more is read, and the connection's read deadline follows
// rule.Idle and rule.Total.
func Receive(w http.ResponseWriter, r *http.Request, rule Rule, dst string) (*Upload, error) {
	dl := startDeadline(w, rule, time.Now)
	// net/http decides after the handler what to do with an unread body by
	// the request's own body type: it is given back when Receive returns.
	orig := r.Body
	defer func() { r.Body = orig }()
	overhead := int64(Overhead)
	if rule.Field == "" {
		overhead = 0
	}
	body := http.MaxBytesReader(w, r.Body, rule.MaxBytes+overhead)
	r.Body = body
	src := &progressReader{r: body, dl: dl}
	var (
		up  *Upload
		err error
	)
	if rule.Field == "" {
		up = &Upload{Fields: map[string]string{}}
		err = receiveFile(src, rule, dst, up)
	} else {
		up, err = receiveMultipart(r, src, rule, dst)
	}
	if err != nil {
		// What is left of the body is not waited for: net/http reads at
		// most 256 KiB of it before answering, within this grace, and
		// closes a connection with more unread (after letting the client
		// read the answer).
		dl.grace(refusalGrace)
		if dst != "" && !rule.Memory {
			os.Remove(dst)
		}
		return nil, classify(r.Context(), err, rule)
	}
	dl.stop()
	return up, nil
}

// refusedType is the sniffed type a rule does not accept.
type refusedType struct{ t Type }

func (e refusedType) Error() string { return "content type " + string(e.t) + " not accepted" }

// tooLarge is a file over its rule's cap.
type tooLarge struct{}

func (tooLarge) Error() string { return "file over its cap" }

// malformed is a body that is not the form the rule reads.
type malformed struct{ why string }

func (e malformed) Error() string { return e.why }

// diskError marks a failing write: the server's fault, not the upload's.
type diskError struct{ err error }

func (e diskError) Error() string { return "write the upload: " + e.err.Error() }
func (e diskError) Unwrap() error { return e.err }

func classify(ctx context.Context, err error, rule Rule) error {
	var (
		big  *http.MaxBytesError
		rt   refusedType
		mf   malformed
		disk diskError
	)
	switch {
	case errors.As(err, &disk):
		return err
	case errors.As(err, &rt):
		return &Error{rule.BadType, err}
	case errors.As(err, &big), errors.Is(err, tooLarge{}):
		return &Error{rule.TooLarge, err}
	case errors.Is(err, os.ErrDeadlineExceeded):
		return &Error{Timeout, err}
	case ctx.Err() != nil:
		return ErrClientGone
	case errors.As(err, &mf):
		return &Error{Refusal{http.StatusBadRequest, "bad_request", mf.why}, err}
	}
	return &Error{Refusal{http.StatusBadRequest, "bad_request", "The upload did not arrive completely."}, err}
}

func receiveMultipart(r *http.Request, src io.Reader, rule Rule, dst string) (*Upload, error) {
	ct, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || ct != "multipart/form-data" || params["boundary"] == "" {
		return nil, malformed{fmt.Sprintf("A multipart/form-data body with the field %q required.", rule.Field)}
	}
	r.Body = io.NopCloser(src) // the deadline and the cap stay on the reads
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, malformed{fmt.Sprintf("A multipart/form-data body with the field %q required.", rule.Field)}
	}
	up := &Upload{Fields: map[string]string{}}
	for parts := 0; ; parts++ {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if parts >= MaxParts {
			return nil, malformed{"Too many form fields."}
		}
		name := part.FormName()
		switch {
		case name == rule.Field:
			if up.Present {
				return nil, malformed{"Send one file."}
			}
			up.Name = DisplayName(part.FileName())
			// No Close on a failure: Close would read the rest of the part.
			if err := receiveFile(part, rule, dst, up); err != nil {
				return nil, err
			}
		case slices.Contains(rule.Fields, name):
			v, err := io.ReadAll(io.LimitReader(part, MaxFieldBytes+1))
			if err != nil {
				return nil, err
			}
			if len(v) > MaxFieldBytes {
				return nil, malformed{fmt.Sprintf("Form field %q is too long.", name)}
			}
			if _, dup := up.Fields[name]; !dup {
				up.Fields[name] = string(v)
			}
		default:
			// Unknown parts are read past, bounded by the body cap.
			if _, err := io.Copy(io.Discard, part); err != nil {
				return nil, err
			}
		}
		part.Close()
	}
	if !up.Present && !rule.Optional {
		return nil, malformed{fmt.Sprintf("Multipart field %q with the file required.", rule.Field)}
	}
	return up, nil
}

// receiveFile reads one file: the first SniffLen bytes decide the type,
// then the rest is copied, refused at rule.MaxBytes + 1.
func receiveFile(src io.Reader, rule Rule, dst string, up *Upload) error {
	head := make([]byte, SniffLen)
	n, err := io.ReadFull(src, head)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return err
	}
	head = head[:n]
	up.Type = Sniff(head)
	if !slices.Contains(rule.Types, up.Type) {
		return refusedType{up.Type}
	}
	if int64(n) > rule.MaxBytes {
		return tooLarge{}
	}
	rest := io.LimitReader(src, rule.MaxBytes+1-int64(n))
	if rule.Memory {
		data, err := io.ReadAll(rest)
		if err != nil {
			return err
		}
		up.Data = append(head, data...)
		up.Size = int64(len(up.Data))
	} else {
		f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return diskError{err}
		}
		fw := &failWriter{w: f}
		written, err := io.Copy(fw, io.MultiReader(bytes.NewReader(head), rest))
		cerr := f.Close()
		switch {
		case fw.err != nil:
			return diskError{fw.err}
		case err != nil:
			return err
		case cerr != nil:
			return diskError{cerr}
		}
		up.Path, up.Size = dst, written
	}
	if up.Size > rule.MaxBytes {
		return tooLarge{}
	}
	up.Present = true
	return nil
}

// failWriter remembers a failing write, so a full disk is never blamed on
// the upload.
type failWriter struct {
	w   io.Writer
	err error
}

func (f *failWriter) Write(p []byte) (int, error) {
	n, err := f.w.Write(p)
	if err != nil {
		f.err = err
	}
	return n, err
}

// readDeadliner is http.ResponseController's read deadline setter.
type readDeadliner interface {
	SetReadDeadline(time.Time) error
}

// deadline moves the connection's read deadline: Idle after the last
// progress, never past Total after the start. A writer without deadline
// support (a test recorder) is read as is.
type deadline struct {
	rc         readDeadliner
	start      time.Time
	last       time.Time
	total      time.Duration
	idle       time.Duration
	now        func() time.Time
	active     bool
	refreshGap time.Duration
}

func startDeadline(w http.ResponseWriter, rule Rule, now func() time.Time) *deadline {
	d := &deadline{rc: http.NewResponseController(w), total: rule.Total, idle: rule.Idle, now: now, active: true}
	if d.total <= 0 || d.idle <= 0 {
		d.active = false
		return d
	}
	d.refreshGap = d.idle / 6
	d.start = now()
	d.refresh(d.start)
	return d
}

func (d *deadline) refresh(t time.Time) {
	until := t.Add(d.idle)
	if end := d.start.Add(d.total); until.After(end) {
		until = end
	}
	if err := d.rc.SetReadDeadline(until); err != nil {
		d.active = false // not supported: nothing to move
		return
	}
	d.last = t
}

func (d *deadline) progress() {
	if !d.active {
		return
	}
	if t := d.now(); t.Sub(d.last) >= d.refreshGap {
		d.refresh(t)
	}
}

// stop clears the deadline: the handler's own work is not cut by it.
func (d *deadline) stop() {
	if d.active {
		_ = d.rc.SetReadDeadline(time.Time{}) // a connection without deadlines had none to clear
	}
}

// refusalGrace bounds the reads after a refusal.
const refusalGrace = time.Second

// grace ends reading soon: an abandoned body is not waited for.
func (d *deadline) grace(g time.Duration) {
	_ = d.rc.SetReadDeadline(time.Now().Add(g)) // without deadline support the body is read as it comes
}

// progressReader moves the deadline as bytes arrive.
type progressReader struct {
	r  io.Reader
	dl *deadline
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if n > 0 {
		p.dl.progress()
	}
	return n, err
}
