// Package aibudget is the monthly budget of requests sent with the server's
// AI key (#342, docs/contracts/ai-server/): the limits an administrator
// sets, how they combine for one person, and what each person spent.
//
// A budget counts provider calls and tokens (input and output together) per
// calendar month in UTC. A limit is nil (not set here: inherit), 0 (no
// limit, set explicitly) or a number. Per key, a person's limit is their
// own override if set; else the most generous value among their active
// groups that set it (0 beats any number); else the server default; else
// no limit, as storage quotas resolve (#317). The server total caps
// everyone's use of the key together. Requests with a person's own key are
// never counted.
//
// A request is refused before it is sent when the person or the server
// total has used up a limit; the request that crosses a limit is not cut
// short, so a month can end a little over it.
package aibudget

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// NearShare is the share of a limit from which a person is told they are
// near it.
const NearShare = 0.9

// KeepMonths is how many months of spending are kept (the current one
// included); the janitor prunes older ones.
const KeepMonths = 13

// The keys of a budget.
const (
	KeyCalls  = "calls"
	KeyTokens = "tokens"
)

// The scopes a refusal names.
const (
	ScopePerson = "person"
	ScopeTotal  = "total"
)

// Limits is one budget source: nil not set here (inherit), 0 no limit (set
// explicitly), otherwise the monthly limit.
type Limits struct {
	Calls  *int64 `json:"calls"`
	Tokens *int64 `json:"tokens"`
}

// Valid reports whether every set limit is 0 or more.
func (l Limits) Valid() bool {
	return (l.Calls == nil || *l.Calls >= 0) && (l.Tokens == nil || *l.Tokens >= 0)
}

// Empty reports whether no limit is set.
func (l Limits) Empty() bool { return l.Calls == nil && l.Tokens == nil }

// Effective is the limits that apply (0: no limit).
type Effective struct {
	Calls  int64 `json:"calls"`
	Tokens int64 `json:"tokens"`
}

// Value answers the effective limit as a 0-or-more number from an optional
// one (nil: no limit).
func value(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

// Resolve answers a person's limits from their override, the budgets of
// their active groups and the server default.
func Resolve(user Limits, groups []Limits, server Limits) Effective {
	pick := func(get func(Limits) *int64) int64 {
		if v := get(user); v != nil {
			return *v
		}
		var best *int64
		for _, g := range groups {
			v := get(g)
			if v == nil {
				continue
			}
			if best == nil || *v == 0 || (*best != 0 && *v > *best) {
				best = v
			}
		}
		if best != nil {
			return *best
		}
		return value(get(server))
	}
	return Effective{
		Calls:  pick(func(l Limits) *int64 { return l.Calls }),
		Tokens: pick(func(l Limits) *int64 { return l.Tokens }),
	}
}

// Spent is what was used of the server's key in a month.
type Spent struct {
	Calls        int64 `json:"calls"`
	InputTokens  int64 `json:"inputTokens"`
	OutputTokens int64 `json:"outputTokens"`
}

// Tokens is input and output together, what a token budget counts.
func (s Spent) Tokens() int64 { return s.InputTokens + s.OutputTokens }

// Month is the budget month of t: "YYYY-MM" in UTC.
func Month(t time.Time) string { return t.UTC().Format("2006-01") }

// NextMonth is when the month of t ends and every budget starts again.
func NextMonth(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month()+1, 1, 0, 0, 0, 0, time.UTC)
}

// ExhaustedError refuses a request because a budget is used up.
type ExhaustedError struct {
	Scope    string    // ScopePerson or ScopeTotal
	Key      string    // KeyCalls or KeyTokens
	Used     int64     // what the scope spent this month
	Limit    int64     // the limit it reached
	ResetsAt time.Time // the start of the next month
	At       time.Time // when it was checked: Retry-After counts from it
}

// Error names the scope and key used up, never the amounts.
func (e *ExhaustedError) Error() string {
	return "aibudget: " + e.Scope + " " + e.Key + " budget used up"
}

// Check answers nil when a request may be sent, else the first limit used
// up: the person's calls, their tokens, then the server total's calls and
// tokens.
func Check(person Effective, personSpent Spent, total Effective, totalSpent Spent, now time.Time) error {
	resets := NextMonth(now)
	for _, c := range []struct {
		scope, key  string
		used, limit int64
	}{
		{ScopePerson, KeyCalls, personSpent.Calls, person.Calls},
		{ScopePerson, KeyTokens, personSpent.Tokens(), person.Tokens},
		{ScopeTotal, KeyCalls, totalSpent.Calls, total.Calls},
		{ScopeTotal, KeyTokens, totalSpent.Tokens(), total.Tokens},
	} {
		if c.limit > 0 && c.used >= c.limit {
			return &ExhaustedError{Scope: c.scope, Key: c.key, Used: c.used, Limit: c.limit, ResetsAt: resets, At: now}
		}
	}
	return nil
}

// ErrNoSuchGroup and ErrNoSuchUser answer a budget for a subject that does
// not exist.
var (
	ErrNoSuchGroup = errors.New("aibudget: no such group")
	ErrNoSuchUser  = errors.New("aibudget: no such user")
)

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

type scanner interface{ Scan(...any) error }

func scanLimits(sc scanner, extra ...any) (Limits, error) {
	var c, t sql.NullInt64
	err := sc.Scan(append(extra, &c, &t)...)
	ptr := func(n sql.NullInt64) *int64 {
		if !n.Valid {
			return nil
		}
		v := n.Int64
		return &v
	}
	return Limits{Calls: ptr(c), Tokens: ptr(t)}, err
}

func args(l Limits) []any {
	out := []any{nil, nil}
	if l.Calls != nil {
		out[0] = *l.Calls
	}
	if l.Tokens != nil {
		out[1] = *l.Tokens
	}
	return out
}

func scoped(ctx context.Context, db *sql.DB, scope string) (Limits, error) {
	l, err := scanLimits(db.QueryRowContext(ctx, `SELECT calls, tokens FROM ai_budgets WHERE scope = ?`, scope))
	if errors.Is(err, sql.ErrNoRows) {
		return Limits{}, nil
	}
	return l, err
}

// ServerDefault reads the server default per person.
func ServerDefault(ctx context.Context, db *sql.DB) (Limits, error) { return scoped(ctx, db, "server") }

// Total reads the server's monthly total over everyone.
func Total(ctx context.Context, db *sql.DB) (Limits, error) { return scoped(ctx, db, "total") }

func setScoped(ctx context.Context, db *sql.DB, scope string, l Limits, now time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM ai_budgets WHERE scope = ?`, scope); err != nil {
		return err
	}
	if !l.Empty() {
		if _, err := tx.ExecContext(ctx, `INSERT INTO ai_budgets (scope, group_id, calls, tokens, updated_at) VALUES (?, NULL, ?, ?, ?)`,
			append(append([]any{scope}, args(l)...), stamp(now))...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SetServerDefault replaces the server default; empty limits remove it.
func SetServerDefault(ctx context.Context, db *sql.DB, l Limits, now time.Time) error {
	return setScoped(ctx, db, "server", l, now)
}

// SetTotal replaces the server total; empty limits remove it.
func SetTotal(ctx context.Context, db *sql.DB, l Limits, now time.Time) error {
	return setScoped(ctx, db, "total", l, now)
}

func setSubject(ctx context.Context, db *sql.DB, exists string, missing error, del, ins string, id int64, l Limits, now time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var one int
	if err := tx.QueryRowContext(ctx, exists, id).Scan(&one); errors.Is(err, sql.ErrNoRows) {
		return missing
	} else if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, del, id); err != nil {
		return err
	}
	if !l.Empty() {
		if _, err := tx.ExecContext(ctx, ins, append(append([]any{id}, args(l)...), stamp(now))...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SetGroup replaces a group's per-member budget; empty limits remove it.
func SetGroup(ctx context.Context, db *sql.DB, groupID int64, l Limits, now time.Time) error {
	return setSubject(ctx, db, `SELECT 1 FROM user_groups WHERE id = ?`, ErrNoSuchGroup,
		`DELETE FROM ai_budgets WHERE scope = 'group' AND group_id = ?`,
		`INSERT INTO ai_budgets (scope, group_id, calls, tokens, updated_at) VALUES ('group', ?, ?, ?, ?)`, groupID, l, now)
}

// SetUser replaces a person's override; empty limits remove it.
func SetUser(ctx context.Context, db *sql.DB, userID int64, l Limits, now time.Time) error {
	return setSubject(ctx, db, `SELECT 1 FROM users WHERE id = ?`, ErrNoSuchUser,
		`DELETE FROM user_ai_budgets WHERE user_id = ?`,
		`INSERT INTO user_ai_budgets (user_id, calls, tokens, updated_at) VALUES (?, ?, ?, ?)`, userID, l, now)
}

// EffectiveFor answers the limits that apply to a person and the server
// total.
func EffectiveFor(ctx context.Context, db *sql.DB, userID int64) (person, total Effective, err error) {
	var user Limits
	user, err = scanLimits(db.QueryRowContext(ctx, `SELECT calls, tokens FROM user_ai_budgets WHERE user_id = ?`, userID))
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	if err != nil {
		return
	}
	rows, err := db.QueryContext(ctx, `SELECT b.calls, b.tokens FROM ai_budgets b
		JOIN group_members m ON m.group_id = b.group_id AND m.user_id = ? AND m.status = 'active'
		WHERE b.scope = 'group'`, userID)
	if err != nil {
		return
	}
	var groups []Limits
	for rows.Next() {
		var l Limits
		if l, err = scanLimits(rows); err != nil {
			rows.Close()
			return
		}
		groups = append(groups, l)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return
	}
	server, err := ServerDefault(ctx, db)
	if err != nil {
		return
	}
	t, err := Total(ctx, db)
	if err != nil {
		return
	}
	return Resolve(user, groups, server), Effective{Calls: value(t.Calls), Tokens: value(t.Tokens)}, nil
}

// SpentBy answers what a person spent of the server's key in a month.
func SpentBy(ctx context.Context, db *sql.DB, userID int64, month string) (Spent, error) {
	var s Spent
	err := db.QueryRowContext(ctx, `SELECT calls, input_tokens, output_tokens FROM ai_server_usage WHERE user_id = ? AND month = ?`,
		userID, month).Scan(&s.Calls, &s.InputTokens, &s.OutputTokens)
	if errors.Is(err, sql.ErrNoRows) {
		return Spent{}, nil
	}
	return s, err
}

// SpentTotal answers what everyone spent of the server's key in a month.
func SpentTotal(ctx context.Context, db *sql.DB, month string) (Spent, error) {
	var s Spent
	err := db.QueryRowContext(ctx, `SELECT calls, input_tokens, output_tokens FROM ai_server_usage_total WHERE month = ?`,
		month).Scan(&s.Calls, &s.InputTokens, &s.OutputTokens)
	if errors.Is(err, sql.ErrNoRows) {
		return Spent{}, nil
	}
	return s, err
}

// Record adds one provider call with the server's key to the person's
// month and to the server's total (which an account deletion leaves).
func Record(ctx context.Context, db *sql.DB, userID int64, month string, input, output int64) error {
	input, output = max(input, 0), max(output, 0)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `INSERT INTO ai_server_usage (user_id, month, calls, input_tokens, output_tokens) VALUES (?, ?, 1, ?, ?)
		ON CONFLICT(user_id, month) DO UPDATE SET calls = calls + 1, input_tokens = input_tokens + excluded.input_tokens,
			output_tokens = output_tokens + excluded.output_tokens`, userID, month, input, output); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO ai_server_usage_total (month, calls, input_tokens, output_tokens) VALUES (?, 1, ?, ?)
		ON CONFLICT(month) DO UPDATE SET calls = calls + 1, input_tokens = input_tokens + excluded.input_tokens,
			output_tokens = output_tokens + excluded.output_tokens`, month, input, output); err != nil {
		return err
	}
	return tx.Commit()
}

// Prune deletes the months before the KeepMonths kept at now.
func Prune(ctx context.Context, db *sql.DB, now time.Time) error {
	u := now.UTC()
	first := time.Date(u.Year(), u.Month()-(KeepMonths-1), 1, 0, 0, 0, 0, time.UTC)
	if _, err := db.ExecContext(ctx, `DELETE FROM ai_server_usage WHERE month < ?`, Month(first)); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `DELETE FROM ai_server_usage_total WHERE month < ?`, Month(first))
	return err
}
