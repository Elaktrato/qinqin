package aibudget

import (
	"context"
	"database/sql"
)

// Named is one group's or person's budget as the administrator lists it.
type Named struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Limits Limits `json:"limits"`
}

// PersonSpent is one person's spending of the server's key in a month,
// with the limits that apply to them.
type PersonSpent struct {
	ID     int64     `json:"id"`
	Name   string    `json:"name"`
	Spent  Spent     `json:"spent"`
	Limits Effective `json:"limits"`
}

// GroupSpent is what a group's active members spent together in a month
// (a person in two groups counts in both).
type GroupSpent struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Spent Spent  `json:"spent"`
}

// Budgets reads every budget the administrator set: the server default and
// total, each group's (by group name) and each override (by user name).
func Budgets(ctx context.Context, db *sql.DB) (server, total Limits, groups, users []Named, err error) {
	if server, err = ServerDefault(ctx, db); err != nil {
		return
	}
	if total, err = Total(ctx, db); err != nil {
		return
	}
	named := func(q string) ([]Named, error) {
		rows, err := db.QueryContext(ctx, q)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []Named{}
		for rows.Next() {
			var n Named
			if n.Limits, err = scanLimits(rows, &n.ID, &n.Name); err != nil {
				return nil, err
			}
			out = append(out, n)
		}
		return out, rows.Err()
	}
	if groups, err = named(`SELECT b.group_id, g.name, b.calls, b.tokens FROM ai_budgets b
		JOIN user_groups g ON g.id = b.group_id WHERE b.scope = 'group' ORDER BY g.name_norm, g.id`); err != nil {
		return
	}
	users, err = named(`SELECT b.user_id, u.username, b.calls, b.tokens FROM user_ai_budgets b
		JOIN users u ON u.id = b.user_id ORDER BY u.username, u.id`)
	return
}

// SpentByPerson lists everyone who used the server's key in a month, most
// tokens first, with the limits that apply to them.
func SpentByPerson(ctx context.Context, db *sql.DB, month string) ([]PersonSpent, error) {
	rows, err := db.QueryContext(ctx, `SELECT s.user_id, u.username, s.calls, s.input_tokens, s.output_tokens
		FROM ai_server_usage s JOIN users u ON u.id = s.user_id WHERE s.month = ?
		ORDER BY s.input_tokens + s.output_tokens DESC, s.calls DESC, u.username`, month)
	if err != nil {
		return nil, err
	}
	out := []PersonSpent{}
	for rows.Next() {
		var p PersonSpent
		if err := rows.Scan(&p.ID, &p.Name, &p.Spent.Calls, &p.Spent.InputTokens, &p.Spent.OutputTokens); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return out, nil
	}
	// The limits of everyone at once: the overrides, the group budgets of
	// each active member, and the server default.
	overrides := map[int64]Limits{}
	if err := eachLimits(ctx, db, `SELECT user_id, calls, tokens FROM user_ai_budgets`, func(id int64, l Limits) { overrides[id] = l }); err != nil {
		return nil, err
	}
	groups := map[int64][]Limits{}
	if err := eachLimits(ctx, db, `SELECT m.user_id, b.calls, b.tokens FROM ai_budgets b
		JOIN group_members m ON m.group_id = b.group_id AND m.status = 'active' WHERE b.scope = 'group'`,
		func(id int64, l Limits) { groups[id] = append(groups[id], l) }); err != nil {
		return nil, err
	}
	server, err := ServerDefault(ctx, db)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Limits = Resolve(overrides[out[i].ID], groups[out[i].ID], server)
	}
	return out, nil
}

func eachLimits(ctx context.Context, db *sql.DB, q string, f func(int64, Limits)) error {
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		l, err := scanLimits(rows, &id)
		if err != nil {
			return err
		}
		f(id, l)
	}
	return rows.Err()
}

// SpentByGroup lists every group whose active members used the server's key
// in a month, by group name.
func SpentByGroup(ctx context.Context, db *sql.DB, month string) ([]GroupSpent, error) {
	rows, err := db.QueryContext(ctx, `SELECT g.id, g.name, SUM(s.calls), SUM(s.input_tokens), SUM(s.output_tokens)
		FROM ai_server_usage s
		JOIN group_members m ON m.user_id = s.user_id AND m.status = 'active'
		JOIN user_groups g ON g.id = m.group_id
		WHERE s.month = ? GROUP BY g.id ORDER BY g.name_norm, g.id`, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []GroupSpent{}
	for rows.Next() {
		var g GroupSpent
		if err := rows.Scan(&g.ID, &g.Name, &g.Spent.Calls, &g.Spent.InputTokens, &g.Spent.OutputTokens); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}
