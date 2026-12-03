package classes

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"qinqin/internal/courses"
)

// Store reads and writes the assignments of one database.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) now() string {
	n := time.Now
	if s.Now != nil {
		n = s.Now
	}
	return n().UTC().Format(time.RFC3339)
}

// Assignment is one assignment as a viewer sees it.
type Assignment struct {
	ID        int64  `json:"id"`
	GroupID   int64  `json:"groupId"`
	GroupName string `json:"groupName,omitempty"` // Assigned to me only
	Kind      string `json:"kind"`
	Target    string `json:"target"`
	// Title is the target's name now (a course unit: its English title);
	// "" when the target is gone.
	Title string `json:"title"`
	// Titles is a course unit's title per interface language; nil for the
	// other kinds.
	Titles    map[string]string `json:"titles"`
	Available bool              `json:"available"`
	Note      string            `json:"note"`
	DueDate   *string           `json:"dueDate"`
	CreatedAt string            `json:"createdAt"`
	// Done is the viewer's own: DoneMarked, DoneAuto or nil.
	Done *string `json:"done"`
	// DoneCount of StudentCount: the group admins' view only.
	DoneCount    *int `json:"doneCount,omitempty"`
	StudentCount *int `json:"studentCount,omitempty"`
}

// Student is one student's completion: the ids of the assignments done.
type Student struct {
	ID        int64   `json:"id"`
	Username  string  `json:"username"`
	Done      []int64 `json:"done"`
	DoneCount int     `json:"doneCount"`
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

const columns = `a.id, a.group_id, a.kind, a.target, a.note, a.due_date, a.created_at`

// byDue orders by due date (none last), then by id.
const byDue = ` ORDER BY a.due_date IS NULL, a.due_date, a.id`

func scanAll(rows *sql.Rows, withGroup bool) ([]Assignment, error) {
	defer rows.Close()
	out := []Assignment{}
	for rows.Next() {
		var a Assignment
		var due sql.NullString
		dst := []any{&a.ID, &a.GroupID, &a.Kind, &a.Target, &a.Note, &due, &a.CreatedAt}
		if withGroup {
			dst = append(dst, &a.GroupName)
		}
		if err := rows.Scan(dst...); err != nil {
			return nil, fmt.Errorf("classes: scan: %w", err)
		}
		if due.Valid {
			a.DueDate = &due.String
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("classes: read: %w", err)
	}
	return out, nil
}

// resolver finds targets' titles, parsing each course once.
type resolver struct {
	q       queryer
	courses map[string]*courses.Course
}

// resolve answers the target's title (and a course unit's titles); ok false
// when the target is not there for the group.
func (r *resolver) resolve(ctx context.Context, groupID int64, kind, target string) (string, map[string]string, bool, error) {
	var title string
	var err error
	switch kind {
	case KindDeck:
		err = r.q.QueryRowContext(ctx, `SELECT d.name FROM shared_decks d WHERE d.id = ? AND d.status = 'published'
			AND NOT EXISTS (SELECT 1 FROM hidden_content hc WHERE hc.content_kind = 'deck' AND hc.content_id = d.id)
			AND (d.group_id IS NULL OR d.group_id = ?)`, target, groupID).Scan(&title)
	case KindText:
		err = r.q.QueryRowContext(ctx, `SELECT b.title FROM library_shares s JOIN library_books b ON b.id = s.book_id
			WHERE s.book_id = ? AND s.group_id = ?`, target, groupID).Scan(&title)
	case KindGrammarLesson:
		p, l := splitTarget(kind, target)
		err = r.q.QueryRowContext(ctx, `SELECT l.title FROM grammar_lessons l JOIN grammar_packs p ON p.id = l.pack_id
			WHERE p.pack_id = ? AND l.lesson_id = ? AND l.deleted_at IS NULL AND p.deleted_at IS NULL`, p, l).Scan(&title)
	case KindCourseUnit:
		p, u := splitTarget(kind, target)
		c, ok := r.courses[p]
		if !ok {
			var raw string
			err = r.q.QueryRowContext(ctx, `SELECT course_json FROM course_packs WHERE pack_id = ? AND deleted_at IS NULL`, p).Scan(&raw)
			if err == nil {
				c, _ = courses.Parse([]byte(raw)) // a course a newer binary wrote: its units are unknown here
			}
			if err == nil || errors.Is(err, sql.ErrNoRows) {
				r.courses[p] = c
				err = nil
			}
		}
		if err != nil {
			return "", nil, false, fmt.Errorf("classes: course %s: %w", p, err)
		}
		if c != nil {
			for _, s := range c.Sections {
				for _, unit := range s.Units {
					if unit.ID == u {
						titles := map[string]string{}
						for k, v := range unit.Title {
							titles[k] = v
						}
						return unit.Title["en"], titles, true, nil
					}
				}
			}
		}
		return "", nil, false, nil
	default:
		return "", nil, false, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, false, nil
	}
	if err != nil {
		return "", nil, false, fmt.Errorf("classes: resolve %s %s: %w", kind, target, err)
	}
	return title, nil, true, nil
}

func (s *Store) fill(ctx context.Context, list []Assignment) error {
	r := &resolver{q: s.DB, courses: map[string]*courses.Course{}}
	for i := range list {
		a := &list[i]
		t, ts, ok, err := r.resolve(ctx, a.GroupID, a.Kind, a.Target)
		if err != nil {
			return err
		}
		a.Title, a.Titles, a.Available = t, ts, ok
	}
	return nil
}

func placeholders(n int) string { return strings.TrimSuffix(strings.Repeat("?,", n), ",") }

func int64Args(ids []int64) []any {
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = id
	}
	return out
}

// done answers, per assignment and user, how it is done (DoneMarked wins
// over DoneAuto): the users' marks, their finished lesson runs of a grammar
// lesson and their passed unit tests of a course unit. Events are read as
// done or not, never their time or score.
func (s *Store) done(ctx context.Context, list []Assignment, users []int64) (map[int64]map[int64]string, error) {
	out := map[int64]map[int64]string{}
	if len(list) == 0 || len(users) == 0 {
		return out, nil
	}
	set := func(a, u int64, how string) {
		if out[a] == nil {
			out[a] = map[int64]string{}
		}
		if out[a][u] != DoneMarked {
			out[a][u] = how
		}
	}
	collect := func(rows *sql.Rows, err error, each func(id int64)) error {
		if err != nil {
			return fmt.Errorf("classes: done: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return fmt.Errorf("classes: done: %w", err)
			}
			each(id)
		}
		return rows.Err()
	}
	ids := make([]int64, len(list))
	for i, a := range list {
		ids[i] = a.ID
	}
	userIn := placeholders(len(users))
	rows, err := s.DB.QueryContext(ctx, `SELECT assignment_id, user_id FROM class_assignment_marks
		WHERE assignment_id IN (`+placeholders(len(ids))+`) AND user_id IN (`+userIn+`)`, append(int64Args(ids), int64Args(users)...)...)
	if err != nil {
		return nil, fmt.Errorf("classes: marks: %w", err)
	}
	for rows.Next() {
		var a, u int64
		if err := rows.Scan(&a, &u); err != nil {
			rows.Close()
			return nil, fmt.Errorf("classes: marks: %w", err)
		}
		set(a, u, DoneMarked)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("classes: marks: %w", err)
	}
	for _, a := range list {
		var q string
		var args []any
		switch a.Kind {
		case KindGrammarLesson:
			q = `SELECT DISTINCT user_id FROM study_events WHERE user_id IN (` + userIn + `) AND type = 'grammar' AND payload LIKE ?
				AND CASE WHEN json_valid(payload) THEN json_extract(payload, '$.point') = ? AND json_extract(payload, '$.mode') = 'lesson' ELSE 0 END`
			args = append(int64Args(users), "%"+a.Target+"%", a.Target)
		case KindCourseUnit:
			c, u := splitTarget(a.Kind, a.Target)
			q = `SELECT DISTINCT user_id FROM study_events WHERE user_id IN (` + userIn + `) AND type = 'course' AND payload LIKE '%unit-test%'
				AND CASE WHEN json_valid(payload) THEN json_extract(payload, '$.kind') = 'unit-test' AND json_extract(payload, '$.course') = ?
					AND json_extract(payload, '$.unit') = ? AND json_extract(payload, '$.passed') = 1 ELSE 0 END`
			args = append(int64Args(users), c, u)
		default:
			continue
		}
		rows, err := s.DB.QueryContext(ctx, q, args...)
		if err := collect(rows, err, func(u int64) { set(a.ID, u, DoneAuto) }); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// students are the group's active members who are not group admins and
// whose accounts are not disabled, by username.
func (s *Store) students(ctx context.Context, groupID int64) ([]Student, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT u.id, u.username FROM group_members m JOIN users u ON u.id = m.user_id
		WHERE m.group_id = ? AND m.status = 'active' AND m.role <> 'group_admin' AND u.disabled_at IS NULL
		ORDER BY u.username COLLATE NOCASE, u.id`, groupID)
	if err != nil {
		return nil, fmt.Errorf("classes: students: %w", err)
	}
	defer rows.Close()
	out := []Student{}
	for rows.Next() {
		st := Student{Done: []int64{}}
		if err := rows.Scan(&st.ID, &st.Username); err != nil {
			return nil, fmt.Errorf("classes: students: %w", err)
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *Store) groupList(ctx context.Context, groupID int64) ([]Assignment, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+columns+` FROM class_assignments a WHERE a.group_id = ?`+byDue, groupID)
	if err != nil {
		return nil, fmt.Errorf("classes: list: %w", err)
	}
	return scanAll(rows, false)
}

// List answers the group's assignments, by due date, with the viewer's own
// done; teacher adds each one's done count of the group's students.
func (s *Store) List(ctx context.Context, groupID, viewerID int64, teacher bool) ([]Assignment, error) {
	list, err := s.groupList(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if err := s.fill(ctx, list); err != nil {
		return nil, err
	}
	users := []int64{viewerID}
	var studs []Student
	if teacher {
		if studs, err = s.students(ctx, groupID); err != nil {
			return nil, err
		}
		for _, st := range studs {
			if st.ID != viewerID {
				users = append(users, st.ID)
			}
		}
	}
	done, err := s.done(ctx, list, users)
	if err != nil {
		return nil, err
	}
	for i := range list {
		a := &list[i]
		if how, ok := done[a.ID][viewerID]; ok {
			a.Done = &how
		}
		if teacher {
			n, total := 0, len(studs)
			for _, st := range studs {
				if _, ok := done[a.ID][st.ID]; ok {
					n++
				}
			}
			a.DoneCount, a.StudentCount = &n, &total
		}
	}
	return list, nil
}

// Mine answers the caller's assignments in every group where they are an
// active member and no group admin: not done first, then by due date (none
// last), then oldest first.
func (s *Store) Mine(ctx context.Context, userID int64) ([]Assignment, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+columns+`, g.name FROM class_assignments a
		JOIN group_members m ON m.group_id = a.group_id AND m.user_id = ? AND m.status = 'active' AND m.role <> 'group_admin'
		JOIN user_groups g ON g.id = a.group_id`+byDue, userID)
	if err != nil {
		return nil, fmt.Errorf("classes: mine: %w", err)
	}
	list, err := scanAll(rows, true)
	if err != nil {
		return nil, err
	}
	if err := s.fill(ctx, list); err != nil {
		return nil, err
	}
	done, err := s.done(ctx, list, []int64{userID})
	if err != nil {
		return nil, err
	}
	for i := range list {
		if how, ok := done[list[i].ID][userID]; ok {
			list[i].Done = &how
		}
	}
	SortMine(list)
	return list, nil
}

// SortMine orders Assigned to me (rules.json mineOrder): not done first,
// then by due date (none last), then by id.
func SortMine(list []Assignment) {
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if (a.Done == nil) != (b.Done == nil) {
			return a.Done == nil
		}
		if (a.DueDate == nil) != (b.DueDate == nil) {
			return a.DueDate != nil
		}
		if a.DueDate != nil && *a.DueDate != *b.DueDate {
			return *a.DueDate < *b.DueDate
		}
		return a.ID < b.ID
	})
}

// Progress answers each student's done assignments (ids in the group's
// order) and their count. Nothing else of theirs.
func (s *Store) Progress(ctx context.Context, groupID int64) ([]Student, error) {
	list, err := s.groupList(ctx, groupID)
	if err != nil {
		return nil, err
	}
	studs, err := s.students(ctx, groupID)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(studs))
	for i, st := range studs {
		ids[i] = st.ID
	}
	done, err := s.done(ctx, list, ids)
	if err != nil {
		return nil, err
	}
	for i := range studs {
		for _, a := range list {
			if _, ok := done[a.ID][studs[i].ID]; ok {
				studs[i].Done = append(studs[i].Done, a.ID)
			}
		}
		studs[i].DoneCount = len(studs[i].Done)
	}
	return studs, nil
}

// one reads the group's assignment id with the viewer's done.
func (s *Store) one(ctx context.Context, groupID, id, viewerID int64) (Assignment, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+columns+` FROM class_assignments a WHERE a.group_id = ? AND a.id = ?`, groupID, id)
	if err != nil {
		return Assignment{}, fmt.Errorf("classes: read: %w", err)
	}
	list, err := scanAll(rows, false)
	if err != nil {
		return Assignment{}, err
	}
	if len(list) == 0 {
		return Assignment{}, ErrNotFound
	}
	if err := s.fill(ctx, list); err != nil {
		return Assignment{}, err
	}
	done, err := s.done(ctx, list, []int64{viewerID})
	if err != nil {
		return Assignment{}, err
	}
	if how, ok := done[id][viewerID]; ok {
		list[0].Done = &how
	}
	return list[0], nil
}

// Create assigns a target to the group: a valid shape, a target there for
// the group, not yet assigned, below MaxPerGroup.
func (s *Store) Create(ctx context.Context, groupID, userID int64, in Input) (Assignment, error) {
	in, err := in.Check()
	if err != nil {
		return Assignment{}, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Assignment{}, fmt.Errorf("classes: begin: %w", err)
	}
	defer tx.Rollback()
	var count, dup int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(kind = ? AND target = ?), 0) FROM class_assignments WHERE group_id = ?`,
		in.Kind, in.Target, groupID).Scan(&count, &dup); err != nil {
		return Assignment{}, fmt.Errorf("classes: count: %w", err)
	}
	if dup > 0 {
		return Assignment{}, ErrExists
	}
	if count >= MaxPerGroup {
		return Assignment{}, ErrTooMany
	}
	r := &resolver{q: tx, courses: map[string]*courses.Course{}}
	if _, _, ok, err := r.resolve(ctx, groupID, in.Kind, in.Target); err != nil {
		return Assignment{}, err
	} else if !ok {
		return Assignment{}, ErrTarget
	}
	now := s.now()
	res, err := tx.ExecContext(ctx, `INSERT INTO class_assignments (group_id, user_id, kind, target, note, due_date, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, groupID, userID, in.Kind, in.Target, in.Note, in.DueDate, now, now)
	if err != nil {
		return Assignment{}, fmt.Errorf("classes: insert: %w", err)
	}
	id, _ := res.LastInsertId()
	if err := tx.Commit(); err != nil {
		return Assignment{}, fmt.Errorf("classes: commit: %w", err)
	}
	return s.one(ctx, groupID, id, userID)
}

// Update changes the note or the due date of the group's assignment id.
func (s *Store) Update(ctx context.Context, groupID, id int64, p Patch) (Assignment, error) {
	cur, err := s.one(ctx, groupID, id, 0)
	if err != nil {
		return Assignment{}, err
	}
	note, due := cur.Note, cur.DueDate
	if p.Note != nil {
		if note, err = CleanNote(*p.Note); err != nil {
			return Assignment{}, err
		}
	}
	if p.DueDate != nil {
		due = *p.DueDate
		if due != nil && *due == "" {
			due = nil
		}
		if err := CheckDueDate(due); err != nil {
			return Assignment{}, err
		}
	}
	if _, err := s.DB.ExecContext(ctx, `UPDATE class_assignments SET note = ?, due_date = ?, updated_at = ? WHERE id = ? AND group_id = ?`,
		note, due, s.now(), id, groupID); err != nil {
		return Assignment{}, fmt.Errorf("classes: update: %w", err)
	}
	return s.one(ctx, groupID, id, 0)
}

// Delete removes the group's assignment id with its marks.
func (s *Store) Delete(ctx context.Context, groupID, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("classes: begin: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM class_assignments WHERE id = ? AND group_id = ?`, id, groupID)
	if err != nil {
		return fmt.Errorf("classes: delete: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM class_assignment_marks WHERE assignment_id = ?`, id); err != nil {
		return fmt.Errorf("classes: delete marks: %w", err)
	}
	return tx.Commit()
}

// Mark sets or clears the user's own done mark of the group's assignment id
// (an automatic done stays).
func (s *Store) Mark(ctx context.Context, groupID, id, userID int64, done bool) (Assignment, error) {
	if _, err := s.one(ctx, groupID, id, userID); err != nil {
		return Assignment{}, err
	}
	var err error
	if done {
		_, err = s.DB.ExecContext(ctx, `INSERT INTO class_assignment_marks (assignment_id, user_id, marked_at) VALUES (?, ?, ?)
			ON CONFLICT (assignment_id, user_id) DO NOTHING`, id, userID, s.now())
	} else {
		_, err = s.DB.ExecContext(ctx, `DELETE FROM class_assignment_marks WHERE assignment_id = ? AND user_id = ?`, id, userID)
	}
	if err != nil {
		return Assignment{}, fmt.Errorf("classes: mark: %w", err)
	}
	return s.one(ctx, groupID, id, userID)
}

// ForgetMemberSQL removes a member's marks of a group's assignments (?1
// group, ?2 user): run when they leave or are removed.
const ForgetMemberSQL = `DELETE FROM class_assignment_marks WHERE user_id = ?2 AND assignment_id IN (SELECT id FROM class_assignments WHERE group_id = ?1)`

// ForgetGroupSQL removes a group's assignments with their marks (?1 group).
var ForgetGroupSQL = []string{
	`DELETE FROM class_assignment_marks WHERE assignment_id IN (SELECT id FROM class_assignments WHERE group_id = ?1)`,
	`DELETE FROM class_assignments WHERE group_id = ?1`,
}
