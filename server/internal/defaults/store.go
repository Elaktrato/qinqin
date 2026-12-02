package defaults

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/groups"
)

// Epoch is the edit time (modified_at) of every keyed row a default
// writes: older than any edit a device made, so under the push's last
// write wins a user's own row always beats a default, even one edited
// offline before the default was written.
const Epoch = "1970-01-01T00:00:00Z"

type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// Store reads and writes the default profiles and applies them.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) now() time.Time {
	if s.Now == nil {
		return time.Now().UTC()
	}
	return s.Now().UTC()
}

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// ErrGroupNotFound: the group does not exist.
var ErrGroupNotFound = groups.ErrNotFound

func readProfile(ctx context.Context, q queryer, query string, args ...any) (Profile, error) {
	var data string
	err := q.QueryRowContext(ctx, query, args...).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return Profile{Version: Version}, nil
	}
	if err != nil {
		return Profile{}, fmt.Errorf("read default profile: %w", err)
	}
	p, err := Parse([]byte(data))
	if err != nil {
		// A profile stored by a newer version: nothing this one understands.
		return Profile{Version: Version}, nil
	}
	return p, nil
}

// Server returns the server profile (empty when none is stored).
func Server(ctx context.Context, q queryer) (Profile, error) {
	return readProfile(ctx, q, `SELECT data FROM server_default_profile WHERE id = 1`)
}

// Group returns a group's profile (empty when none is stored). It does not
// check that the group exists.
func Group(ctx context.Context, q queryer, groupID int64) (Profile, error) {
	return readProfile(ctx, q, `SELECT data FROM group_default_profiles WHERE group_id = ?`, groupID)
}

func groupExists(ctx context.Context, q queryer, id int64) error {
	var one int
	err := q.QueryRowContext(ctx, `SELECT 1 FROM user_groups WHERE id = ?`, id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrGroupNotFound
	}
	return err
}

// SetServer stores the server profile (server admin); audited.
func (s *Store) SetServer(ctx context.Context, actorID int64, p Profile) error {
	return s.set(ctx, actorID, nil, p)
}

// SetGroup stores a group's profile (server admin or the group's group
// admin); audited. ErrGroupNotFound for an unknown group.
func (s *Store) SetGroup(ctx context.Context, actorID, groupID int64, p Profile) error {
	return s.set(ctx, actorID, &groupID, p)
}

func (s *Store) set(ctx context.Context, actorID int64, groupID *int64, p Profile) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin set defaults: %w", err)
	}
	defer tx.Rollback()
	at := stamp(s.now())
	detail := map[string]any{}
	switch {
	case groupID == nil && p.Empty():
		_, err = tx.ExecContext(ctx, `DELETE FROM server_default_profile WHERE id = 1`)
	case groupID == nil:
		_, err = tx.ExecContext(ctx, `INSERT INTO server_default_profile (id, data, updated_at) VALUES (1, ?1, ?2)
			ON CONFLICT (id) DO UPDATE SET data = ?1, updated_at = ?2`, string(data), at)
	default:
		if err := groupExists(ctx, tx, *groupID); err != nil {
			return err
		}
		detail["groupId"] = *groupID
		if p.Empty() {
			_, err = tx.ExecContext(ctx, `DELETE FROM group_default_profiles WHERE group_id = ?`, *groupID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO group_default_profiles (group_id, data, updated_at) VALUES (?1, ?2, ?3)
				ON CONFLICT (group_id) DO UPDATE SET data = ?2, updated_at = ?3`, *groupID, string(data), at)
		}
	}
	if err != nil {
		return fmt.Errorf("write default profile: %w", err)
	}
	if err := auth.Audit(ctx, tx, auth.AuditEvent{Action: "defaults_changed", ActorID: actorID, Detail: detail}); err != nil {
		return err
	}
	return tx.Commit()
}

// Effective is a user's effective default: their active groups' profiles
// in the order joined, then the server's.
func Effective(ctx context.Context, q queryer, userID int64) (Profile, error) {
	ms, err := groups.ActiveMemberships(ctx, q, userID)
	if err != nil {
		return Profile{}, err
	}
	var ps []Profile
	for _, m := range ms {
		p, err := Group(ctx, q, m.GroupID)
		if err != nil {
			return Profile{}, err
		}
		ps = append(ps, p)
	}
	server, err := Server(ctx, q)
	if err != nil {
		return Profile{}, err
	}
	return Merge(append(ps, server)...), nil
}
