// Package problemreports is what people tell this server's administrators about a problem in the app
// (docs/contracts/problem-reports/): a short summary, what happened in their own words and, when they agree, the
// diagnostics of the app (diagnostics.go). Reports wait in the administrators' inbox (Settings → Server admin →
// Problem reports) with a status: new, seen, filed (as an issue, whose address the report keeps) or closed. A program
// the administrator chose, such as an AI that turns reports into GitHub issues, reads and marks them with a reader key
// (keys.go) instead of an admin session; what it reads never names the reporter.
package problemreports

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/auth"
	"qinqin/internal/dbx"
)

// The kinds of report.
const (
	KindBug     = "bug"     // something does not work
	KindContent = "content" // wrong or missing content (a dictionary entry, a lesson)
	KindIdea    = "idea"    // a wish
	KindOther   = "other"
)

// The statuses of a report.
const (
	StatusNew    = "new"
	StatusSeen   = "seen"
	StatusFiled  = "filed"
	StatusClosed = "closed"
)

// The list filters besides one status: open (new and seen), done (filed and closed), all.
const (
	FilterOpen = "open"
	FilterDone = "done"
	FilterAll  = "all"
)

var (
	kinds    = []string{KindBug, KindContent, KindIdea, KindOther}
	statuses = []string{StatusNew, StatusSeen, StatusFiled, StatusClosed}
)

// Kinds returns the kinds in display order.
func Kinds() []string { return slices.Clone(kinds) }

// Statuses returns the statuses in their order.
func Statuses() []string { return slices.Clone(statuses) }

// Limits (characters, counts).
const (
	MaxSummaryRunes = 120
	MaxDetailsRunes = 4000
	MaxNoteRunes    = 1000
	MaxIssueURL     = 300
	// MaxNewPerUser is how many reports of one person may wait as new.
	MaxNewPerUser = 20
	// MaxStored is how many reports the server keeps; closed ones make room when deleted.
	MaxStored = 5000
	// MaxMine is the most of their own reports a person's list shows.
	MaxMine = 50
	// DefaultPage and MaxPage are a list's page sizes.
	DefaultPage = 100
	MaxPage     = 500
	// PerHour is how many reports one account may send in an hour (the API's limiter).
	PerHour = 5
)

var (
	// ErrNotFound: no such report (or key).
	ErrNotFound = errors.New("problem report not found")
	// ErrInput: a value out of its form; the message names it.
	ErrInput = errors.New("invalid problem report input")
	// ErrLimit: too many new reports of this person, or the server keeps as many as it may.
	ErrLimit = errors.New("too many problem reports")
)

func bad(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInput, fmt.Sprintf(format, args...))
}

// Input is a report as its author sends it (POST /api/problem-reports).
type Input struct {
	Kind    string `json:"kind"`
	Summary string `json:"summary"`
	Details string `json:"details"`
	// Diagnostics is null when the person did not agree to attach them.
	Diagnostics *Diagnostics `json:"diagnostics"`
}

// OwnReport is one of a person's own reports as they see it: what they sent and what became of it.
type OwnReport struct {
	ID        int64   `json:"id"`
	Kind      string  `json:"kind"`
	Summary   string  `json:"summary"`
	Status    string  `json:"status"`
	IssueURL  *string `json:"issueUrl"`
	CreatedAt string  `json:"createdAt"`
}

// Report is one report as the inbox and a reader key see it. It never names the reporter: Inbox adds them for the
// administrators.
type Report struct {
	ID          int64        `json:"id"`
	Kind        string       `json:"kind"`
	Summary     string       `json:"summary"`
	Details     string       `json:"details"`
	Diagnostics *Diagnostics `json:"diagnostics"`
	Status      string       `json:"status"`
	IssueURL    *string      `json:"issueUrl"`
	Note        string       `json:"note"`
	CreatedAt   string       `json:"createdAt"`
	UpdatedAt   string       `json:"updatedAt"`
}

// NameRef is an id with a name.
type NameRef = auth.NameRef

// InboxReport is a report in the administrators' inbox: the report and who sent it (null once their account is
// gone).
type InboxReport struct {
	Report   Report   `json:"report"`
	Reporter *NameRef `json:"reporter"`
}

// Patch changes a report's status, issue address or note; a member left out is not changed. An empty issue address
// clears it.
type Patch struct {
	Status   *string `json:"status"`
	IssueURL *string `json:"issueUrl"`
	Note     *string `json:"note"`
}

// Actor is who changes a report: an administrator (UserID) or a reader key (KeyID).
type Actor struct {
	UserID int64
	KeyID  int64
}

// Store reads and writes the reports.
type Store struct {
	DB *sql.DB
	// Now is the clock; nil: time.Now.
	Now func() time.Time
}

func (s *Store) stamp() string {
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	return now().UTC().Format(time.RFC3339)
}

// cleanText checks a text: valid UTF-8, at most max characters, no control characters but line breaks and tabs
// (when multiline); trimmed.
func cleanText(field, s string, max int, multiline bool) (string, error) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if !utf8.ValidString(s) {
		return "", bad("%s is not valid text", field)
	}
	if utf8.RuneCountInString(s) > max {
		return "", bad("%s is longer than %d characters", field, max)
	}
	for _, r := range s {
		if (!multiline || (r != '\n' && r != '\t')) && (unicode.IsControl(r) || r == '\u2028' || r == '\u2029') {
			return "", bad("%s holds a control character", field)
		}
	}
	return strings.TrimSpace(s), nil
}

// issueURLForbidden are characters an issue address never needs that would let it break out of Markdown or HTML
// wherever it is shown (export, links).
const issueURLForbidden = "<>\"'`[]()\\{}|^"

// cleanIssueURL checks an issue's address: https, a host, no user part, none of issueURLForbidden, at most
// MaxIssueURL bytes. "" clears it.
func cleanIssueURL(raw string) (*string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	if len(raw) > MaxIssueURL || strings.ContainsFunc(raw, func(r rune) bool { return r <= ' ' || r == 0x7f }) ||
		strings.ContainsAny(raw, issueURLForbidden) {
		return nil, bad("the issue address is not an address")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Opaque != "" {
		return nil, bad("the issue address must be an https address")
	}
	return &raw, nil
}

// Clean checks every field of a report and puts it in its stored form (trimmed texts, scrubbed error messages);
// cleaning a clean report changes nothing.
func (in *Input) Clean() error {
	if !slices.Contains(kinds, in.Kind) {
		return bad("the kind must be one of %s", strings.Join(kinds, ", "))
	}
	summary, err := cleanText("the summary", in.Summary, MaxSummaryRunes, false)
	if err != nil {
		return err
	}
	if summary == "" {
		return bad("the summary is empty")
	}
	details, err := cleanText("the details", in.Details, MaxDetailsRunes, true)
	if err != nil {
		return err
	}
	if in.Diagnostics != nil {
		if err := in.Diagnostics.check(); err != nil {
			return err
		}
		if _, err := encodeDiagnostics(in.Diagnostics); err != nil {
			return err
		}
	}
	in.Summary, in.Details = summary, details
	return nil
}

// Submit stores a report by userID with status new and returns it as its author sees it.
func (s *Store) Submit(ctx context.Context, userID int64, in Input) (OwnReport, error) {
	if err := in.Clean(); err != nil {
		return OwnReport{}, err
	}
	summary, details := in.Summary, in.Details
	diag, err := encodeDiagnostics(in.Diagnostics)
	if err != nil {
		return OwnReport{}, err
	}
	now := s.stamp()
	var own OwnReport
	err = inTx(ctx, s.DB, func(tx *sql.Tx) error {
		var mine, all int
		if err := tx.QueryRowContext(ctx, `
			SELECT (SELECT COUNT(*) FROM problem_reports WHERE created_by = ? AND status = 'new'),
			       (SELECT COUNT(*) FROM problem_reports)`, userID).Scan(&mine, &all); err != nil {
			return fmt.Errorf("count problem reports: %w", err)
		}
		if mine >= MaxNewPerUser || all >= MaxStored {
			return ErrLimit
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO problem_reports (created_by, kind, summary, details, diagnostics, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 'new', ?, ?)`, userID, in.Kind, summary, details, diag, now, now)
		if err != nil {
			return fmt.Errorf("store problem report: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("problem report id: %w", err)
		}
		own = OwnReport{ID: id, Kind: in.Kind, Summary: summary, Status: StatusNew, CreatedAt: now}
		return nil
	})
	return own, err
}

// Mine is a person's own reports, newest first, at most MaxMine.
func (s *Store) Mine(ctx context.Context, userID int64) ([]OwnReport, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT id, kind, summary, status, issue_url, created_at FROM problem_reports
		WHERE created_by = ? ORDER BY id DESC LIMIT ?`, userID, MaxMine)
	if err != nil {
		return nil, fmt.Errorf("read own problem reports: %w", err)
	}
	defer rows.Close()
	list := []OwnReport{}
	for rows.Next() {
		var o OwnReport
		if err := rows.Scan(&o.ID, &o.Kind, &o.Summary, &o.Status, &o.IssueURL, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("read own problem report: %w", err)
		}
		list = append(list, o)
	}
	return list, rows.Err()
}

// statusClause is the WHERE part of a list filter; false for an unknown filter.
func statusClause(filter string) (string, []any, bool) {
	switch filter {
	case "", FilterOpen:
		return `status IN ('new', 'seen')`, nil, true
	case FilterDone:
		return `status IN ('filed', 'closed')`, nil, true
	case FilterAll:
		return `1`, nil, true
	}
	if slices.Contains(statuses, filter) {
		return `status = ?`, []any{filter}, true
	}
	return "", nil, false
}

// ValidFilter reports whether filter names a list (open, done, all or one status; "" is open).
func ValidFilter(filter string) bool {
	_, _, ok := statusClause(filter)
	return ok
}

// Query is a page of a list: the filter, the reports before id Before (0: from the newest), at most Limit (0:
// DefaultPage; capped at MaxPage).
type Query struct {
	Filter string
	Before int64
	Limit  int
}

const reportColumns = `r.id, r.kind, r.summary, r.details, r.diagnostics, r.status, r.issue_url, r.admin_note,
	r.created_at, r.updated_at, r.created_by, u.username`

func scanReport(sc interface{ Scan(...any) error }) (InboxReport, error) {
	var ir InboxReport
	r := &ir.Report
	var diag *string
	var by sql.NullInt64
	var name sql.NullString
	if err := sc.Scan(&r.ID, &r.Kind, &r.Summary, &r.Details, &diag, &r.Status, &r.IssueURL, &r.Note,
		&r.CreatedAt, &r.UpdatedAt, &by, &name); err != nil {
		return ir, err
	}
	r.Diagnostics = decodeDiagnostics(diag)
	if by.Valid && name.Valid {
		ir.Reporter = &NameRef{ID: by.Int64, Name: name.String}
	}
	return ir, nil
}

// Inbox is a page of the reports with their reporters, newest first.
func (s *Store) Inbox(ctx context.Context, q Query) ([]InboxReport, error) {
	where, args, ok := statusClause(q.Filter)
	if !ok {
		return nil, bad("unknown status filter")
	}
	limit := q.Limit
	if limit <= 0 {
		limit = DefaultPage
	}
	limit = min(limit, MaxPage)
	if q.Before > 0 {
		where += ` AND r.id < ?`
		args = append(args, q.Before)
	}
	args = append(args, limit)
	rows, err := s.DB.QueryContext(ctx, `SELECT `+reportColumns+`
		FROM problem_reports r LEFT JOIN users u ON u.id = r.created_by
		WHERE `+where+` ORDER BY r.id DESC LIMIT ?`, args...)
	if err != nil {
		return nil, fmt.Errorf("read problem reports: %w", err)
	}
	defer rows.Close()
	list := []InboxReport{}
	for rows.Next() {
		ir, err := scanReport(rows)
		if err != nil {
			return nil, fmt.Errorf("read problem report: %w", err)
		}
		list = append(list, ir)
	}
	return list, rows.Err()
}

// List is a page of the reports as a reader key sees them: without the reporter, email addresses in the person's
// text replaced (Redact).
func (s *Store) List(ctx context.Context, q Query) ([]Report, error) {
	inbox, err := s.Inbox(ctx, q)
	if err != nil {
		return nil, err
	}
	list := make([]Report, len(inbox))
	for i, ir := range inbox {
		list[i] = Redact(ir.Report)
	}
	return list, nil
}

func (s *Store) get(ctx context.Context, q dbx.Querier, id int64) (InboxReport, error) {
	ir, err := scanReport(q.QueryRowContext(ctx, `SELECT `+reportColumns+`
		FROM problem_reports r LEFT JOIN users u ON u.id = r.created_by WHERE r.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ir, ErrNotFound
	}
	if err != nil {
		return ir, fmt.Errorf("read problem report: %w", err)
	}
	return ir, nil
}

// Get is one report with its reporter.
func (s *Store) Get(ctx context.Context, id int64) (InboxReport, error) {
	return s.get(ctx, s.DB, id)
}

func audit(ctx context.Context, ex dbx.Execer, action string, by Actor, detail map[string]any) error {
	e := auth.AuditEvent{Action: action, ActorID: by.UserID, Detail: detail}
	if by.UserID == 0 && by.KeyID != 0 {
		e.ActorName = "reader-key"
		if _, named := detail["keyId"]; !named {
			detail["keyId"] = by.KeyID
		}
	}
	return auth.Audit(ctx, ex, e)
}

// Update applies p to report id and records it in the audit log (problem_report_updated).
func (s *Store) Update(ctx context.Context, by Actor, id int64, p Patch) (InboxReport, error) {
	if p.Status != nil && !slices.Contains(statuses, *p.Status) {
		return InboxReport{}, bad("the status must be one of %s", strings.Join(statuses, ", "))
	}
	var issue *string
	if p.IssueURL != nil {
		var err error
		if issue, err = cleanIssueURL(*p.IssueURL); err != nil {
			return InboxReport{}, err
		}
	}
	var note string
	if p.Note != nil {
		var err error
		if note, err = cleanText("the note", *p.Note, MaxNoteRunes, true); err != nil {
			return InboxReport{}, err
		}
	}
	var out InboxReport
	err := inTx(ctx, s.DB, func(tx *sql.Tx) error {
		cur, err := s.get(ctx, tx, id)
		if err != nil {
			return err
		}
		r := cur.Report
		if p.Status != nil {
			r.Status = *p.Status
		}
		if p.IssueURL != nil {
			r.IssueURL = issue
		}
		if p.Note != nil {
			r.Note = note
		}
		var updatedBy any
		if by.UserID != 0 {
			updatedBy = by.UserID
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE problem_reports SET status = ?, issue_url = ?, admin_note = ?, updated_at = ?, updated_by = ?
			WHERE id = ?`, r.Status, r.IssueURL, r.Note, s.stamp(), updatedBy, id); err != nil {
			return fmt.Errorf("update problem report: %w", err)
		}
		if err := audit(ctx, tx, "problem_report_updated", by, map[string]any{"problemReportId": id, "to": r.Status}); err != nil {
			return err
		}
		out, err = s.get(ctx, tx, id)
		return err
	})
	return out, err
}

// Delete removes report id and records it in the audit log (problem_report_deleted).
func (s *Store) Delete(ctx context.Context, by Actor, id int64) error {
	return inTx(ctx, s.DB, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM problem_reports WHERE id = ?`, id)
		if err != nil {
			return fmt.Errorf("delete problem report: %w", err)
		}
		if n, err := res.RowsAffected(); err != nil {
			return fmt.Errorf("delete problem report: %w", err)
		} else if n == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, "problem_report_deleted", by, map[string]any{"problemReportId": id})
	})
}

// inTx runs fn in a write transaction (dbx.BeginWrite) and commits it when fn returns nil.
func inTx(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) error {
	tx, err := dbx.BeginWrite(ctx, db)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx.Tx); err != nil {
		return err
	}
	return tx.Commit()
}

var emailAddress = regexp.MustCompile(`[^\s@<>()"']+@[^\s@<>()"']+\.[^\s@<>()"']+`)

// Redact is the report as it may leave the server for a reader key or an export: every email address in the
// summary, the details and the note is <email>. The diagnostics are scrubbed already.
func Redact(r Report) Report {
	r.Summary = emailAddress.ReplaceAllString(r.Summary, "<email>")
	r.Details = emailAddress.ReplaceAllString(r.Details, "<email>")
	r.Note = emailAddress.ReplaceAllString(r.Note, "<email>")
	return r
}
