package shareddecks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"qinqin/internal/dbx"
	"qinqin/internal/safety"
)

// Ratings and comments on shared decks (#336, docs/contracts/shared-decks/
// ratings.json). Only people who imported a deck through the server rate
// or comment on it (one rating each); its author replies to comments. Who
// may see the deck and whether a block stands between the two people is
// the caller's check (VisibleTo, safety.CanInteract) before each call.

// CommentKind is a comment's content kind for reports and hiding (#329).
const CommentKind = "deckComment"

// MaxCommentRunes is the longest comment or reply.
const MaxCommentRunes = 1000

var (
	// ErrNotImported: rating or commenting without an import record.
	ErrNotImported = errors.New("shareddecks: not imported")
	// ErrInput: a value outside the rules; the message names it.
	ErrInput = errors.New("shareddecks: invalid input")
)

func inputErr(msg string) error { return fmt.Errorf("%w: %s", ErrInput, msg) }

// roundAverage rounds an average to one decimal.
func roundAverage(v float64) float64 { return math.Round(v*10) / 10 }

// deckFeedbackSQL deletes the imports, ratings and comments (with the
// comments' reports and hidden marks) of the decks the subquery sel
// selects; its parameters are ?1 and on.
func deckFeedbackSQL(sel string) []string {
	comments := `SELECT id FROM shared_deck_comments WHERE deck_id IN (` + sel + `)`
	return []string{
		`DELETE FROM reports WHERE content_kind = 'deckComment' AND content_id IN (` + comments + `)`,
		`DELETE FROM hidden_content WHERE content_kind = 'deckComment' AND content_id IN (` + comments + `)`,
		`DELETE FROM shared_deck_comments WHERE deck_id IN (` + sel + `)`,
		`DELETE FROM shared_deck_ratings WHERE deck_id IN (` + sel + `)`,
		`DELETE FROM shared_deck_imports WHERE deck_id IN (` + sel + `)`,
	}
}

// RecordImport notes that user imported deck (once per person).
func (s *Store) RecordImport(ctx context.Context, deckID, userID int64) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO shared_deck_imports (deck_id, user_id, created_at) VALUES (?, ?, ?)
		ON CONFLICT (deck_id, user_id) DO NOTHING`, deckID, userID, s.now())
	return err
}

func imported(ctx context.Context, q dbx.Querier, deckID, userID int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM shared_deck_imports WHERE deck_id = ? AND user_id = ?`, deckID, userID).Scan(&n)
	return n > 0, err
}

// Standing is user's stars for a deck (0: none) and whether they imported it.
func (s *Store) Standing(ctx context.Context, deckID, userID int64) (int, bool, error) {
	var stars int
	err := s.DB.QueryRowContext(ctx, `SELECT stars FROM shared_deck_ratings WHERE deck_id = ? AND user_id = ?`, deckID, userID).Scan(&stars)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, false, err
	}
	in, err := imported(ctx, s.DB, deckID, userID)
	return stars, in, err
}

// Rating is a deck's rating summary.
type Rating struct {
	Average float64 `json:"average"`
	Count   int     `json:"count"`
}

// RatingOf is a deck's rating summary.
func (s *Store) RatingOf(ctx context.Context, deckID int64) (Rating, error) {
	var r Rating
	err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(AVG(stars), 0), COUNT(*) FROM shared_deck_ratings WHERE deck_id = ?`, deckID).Scan(&r.Average, &r.Count)
	r.Average = roundAverage(r.Average)
	return r, err
}

// Rate sets user's stars (1-5) for deck d, replacing an earlier rating.
// ErrNotImported without an import record; ErrInput for other stars or the
// deck's own author.
func (s *Store) Rate(ctx context.Context, d Deck, userID int64, stars int) (Rating, error) {
	switch {
	case stars < 1 || stars > 5:
		return Rating{}, inputErr("stars must be 1 to 5")
	case userID == d.UserID:
		return Rating{}, inputErr("you cannot rate your own deck")
	}
	if in, err := imported(ctx, s.DB, d.ID, userID); err != nil {
		return Rating{}, err
	} else if !in {
		return Rating{}, ErrNotImported
	}
	now := s.now()
	if _, err := s.DB.ExecContext(ctx, `INSERT INTO shared_deck_ratings (deck_id, user_id, stars, created_at, updated_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (deck_id, user_id) DO UPDATE SET stars = excluded.stars, updated_at = excluded.updated_at`,
		d.ID, userID, stars, now, now); err != nil {
		return Rating{}, fmt.Errorf("rate shared deck: %w", err)
	}
	return s.RatingOf(ctx, d.ID)
}

// Unrate removes user's rating of a deck (none: nothing changes).
func (s *Store) Unrate(ctx context.Context, deckID, userID int64) (Rating, error) {
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM shared_deck_ratings WHERE deck_id = ? AND user_id = ?`, deckID, userID); err != nil {
		return Rating{}, err
	}
	return s.RatingOf(ctx, deckID)
}

// Comment is a comment on a shared deck, or (ReplyTo set) its author's
// reply to one.
type Comment struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"userId"`
	Username  string    `json:"username"`
	ReplyTo   *int64    `json:"replyTo"`
	Text      string    `json:"text"`
	CreatedAt string    `json:"createdAt"`
	UpdatedAt string    `json:"updatedAt"`
	Hidden    bool      `json:"hidden"`
	Replies   []Comment `json:"replies,omitempty"`
	deckID    int64
}

const commentSelect = `SELECT c.id, c.deck_id, c.user_id, COALESCE(u.username, ''), c.reply_to, c.text, c.created_at, c.updated_at,
	EXISTS (SELECT 1 FROM hidden_content hc WHERE hc.content_kind = 'deckComment' AND hc.content_id = c.id)
	FROM shared_deck_comments c LEFT JOIN users u ON u.id = c.user_id`

func scanComment(sc interface{ Scan(...any) error }) (Comment, error) {
	var c Comment
	var reply sql.NullInt64
	var hidden int
	if err := sc.Scan(&c.ID, &c.deckID, &c.UserID, &c.Username, &reply, &c.Text, &c.CreatedAt, &c.UpdatedAt, &hidden); err != nil {
		return Comment{}, err
	}
	if reply.Valid {
		r := reply.Int64
		c.ReplyTo = &r
	}
	c.Hidden = hidden != 0
	return c, nil
}

func comment(ctx context.Context, q dbx.Querier, id int64) (Comment, error) {
	c, err := scanComment(q.QueryRowContext(ctx, commentSelect+` WHERE c.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Comment{}, ErrNotFound
	}
	return c, err
}

func cleanComment(text string) (string, error) {
	t, ok := CleanText(text, MaxCommentRunes, true, true)
	if !ok {
		return "", inputErr(fmt.Sprintf("a comment needs 1 to %d characters and no control characters", MaxCommentRunes))
	}
	return t, nil
}

// AddComment adds user's comment on deck d, or with replyTo the deck
// author's reply to a comment on it. A comment needs an import record
// (ErrNotImported) and is never the author's own (ErrInput); a reply is the
// author's only and answers a comment, never a reply (ErrInput); a replyTo
// that is no visible comment of this deck is ErrNotFound.
func (s *Store) AddComment(ctx context.Context, d Deck, userID int64, text string, replyTo *int64) (Comment, error) {
	t, err := cleanComment(text)
	if err != nil {
		return Comment{}, err
	}
	if replyTo != nil {
		parent, err := comment(ctx, s.DB, *replyTo)
		if err != nil {
			return Comment{}, err
		}
		if parent.deckID != d.ID || parent.Hidden {
			return Comment{}, ErrNotFound
		}
		if userID != d.UserID || parent.ReplyTo != nil {
			return Comment{}, inputErr("only the deck's author replies, and only to a comment")
		}
	} else {
		if userID == d.UserID {
			return Comment{}, inputErr("the deck's author replies to comments")
		}
		if in, err := imported(ctx, s.DB, d.ID, userID); err != nil {
			return Comment{}, err
		} else if !in {
			return Comment{}, ErrNotImported
		}
	}
	now := s.now()
	var id int64
	if err := s.DB.QueryRowContext(ctx, `INSERT INTO shared_deck_comments (deck_id, user_id, reply_to, text, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?) RETURNING id`, d.ID, userID, replyTo, t, now, now).Scan(&id); err != nil {
		return Comment{}, fmt.Errorf("add deck comment: %w", err)
	}
	return comment(ctx, s.DB, id)
}

// own is user's comment id on deck, or ErrNotFound.
func own(ctx context.Context, q dbx.Querier, deckID, userID, id int64) (Comment, error) {
	c, err := comment(ctx, q, id)
	if err == nil && (c.deckID != deckID || c.UserID != userID) {
		err = ErrNotFound
	}
	return c, err
}

// EditComment changes the text of user's own comment (anyone else's or
// none: ErrNotFound).
func (s *Store) EditComment(ctx context.Context, deckID, userID, id int64, text string) (Comment, error) {
	t, err := cleanComment(text)
	if err != nil {
		return Comment{}, err
	}
	if _, err := own(ctx, s.DB, deckID, userID, id); err != nil {
		return Comment{}, err
	}
	if _, err := s.DB.ExecContext(ctx, `UPDATE shared_deck_comments SET text = ?, updated_at = ? WHERE id = ?`, t, s.now(), id); err != nil {
		return Comment{}, err
	}
	return comment(ctx, s.DB, id)
}

// DeleteComment removes user's own comment with its replies and their
// reports and hidden marks (anyone else's or none: ErrNotFound).
func (s *Store) DeleteComment(ctx context.Context, deckID, userID, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := own(ctx, tx, deckID, userID, id); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id FROM shared_deck_comments WHERE id = ?1 OR reply_to = ?1`, id)
	if err != nil {
		return err
	}
	var gone []int64
	for rows.Next() {
		var c int64
		if err := rows.Scan(&c); err != nil {
			rows.Close()
			return err
		}
		gone = append(gone, c)
	}
	rows.Close()
	for _, c := range gone {
		if err := safety.ForgetContent(ctx, tx, CommentKind, c); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM shared_deck_comments WHERE reply_to = ?1 OR id = ?1`, id); err != nil {
		return fmt.Errorf("delete deck comment: %w", err)
	}
	return tx.Commit()
}

// Comments are the comments on a deck as viewer sees them: newest first,
// each with its replies oldest first. A hidden one only for its writer;
// leave (may be nil) leaves out the people it names (blocks), with the
// replies under their comments.
func (s *Store) Comments(ctx context.Context, deckID, viewer int64, leave func(int64) bool) ([]Comment, error) {
	rows, err := s.DB.QueryContext(ctx, commentSelect+` WHERE c.deck_id = ?1 AND (c.user_id = ?2 OR `+safety.NotHiddenSQL(CommentKind, "c.id")+`)
		ORDER BY c.reply_to IS NOT NULL, CASE WHEN c.reply_to IS NULL THEN c.created_at END DESC, c.created_at,
		CASE WHEN c.reply_to IS NULL THEN -c.id ELSE c.id END`, deckID, viewer)
	if err != nil {
		return nil, fmt.Errorf("deck comments: %w", err)
	}
	defer rows.Close()
	out := []Comment{}
	at := map[int64]int{}
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		if leave != nil && leave(c.UserID) {
			continue
		}
		if c.ReplyTo == nil {
			at[c.ID] = len(out)
			out = append(out, c)
		} else if i, ok := at[*c.ReplyTo]; ok {
			out[i].Replies = append(out[i].Replies, c)
		}
	}
	return out, rows.Err()
}

// LookupComment is the content kind's description of comment id for viewer
// (#329): its writer is the subject, the deck's group admins moderate it,
// and it is visible while the deck is and it is not hidden (but to its
// writer).
func LookupComment(ctx context.Context, q dbx.Querier, viewer, id int64) (safety.Content, error) {
	c, err := comment(ctx, q, id)
	if errors.Is(err, ErrNotFound) {
		return safety.Content{}, safety.ErrNotFound
	}
	if err != nil {
		return safety.Content{}, err
	}
	d, err := get(ctx, q, c.deckID)
	if errors.Is(err, ErrNotFound) {
		return safety.Content{}, safety.ErrNotFound
	}
	if err != nil {
		return safety.Content{}, err
	}
	visible, err := VisibleTo(ctx, q, viewer, d)
	return safety.Content{Owner: c.UserID, GroupID: d.GroupID, Visible: visible && (!c.Hidden || c.UserID == viewer)}, err
}

func init() {
	safety.RegisterKind(safety.ContentKind{Name: CommentKind, Lookup: LookupComment})
}
