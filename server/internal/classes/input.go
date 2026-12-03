// Package classes is teacher and class mode (#187, docs/contracts/classes/):
// a class is a group (#313), its teachers are its group admins. A group
// admin assigns decks, texts, grammar lessons and course units to the
// group, with an optional note and due date; each student sees their own
// done state, the teacher only whether each student is done. Never a score,
// a time of completion, an answer, a review or a text.
package classes

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// The kinds of an assignment.
const (
	KindDeck          = "deck"
	KindText          = "text"
	KindGrammarLesson = "grammarLesson"
	KindCourseUnit    = "courseUnit"
)

// Kinds in the order the contract lists them.
var Kinds = []string{KindDeck, KindText, KindGrammarLesson, KindCourseUnit}

// How an assignment is done for a student.
const (
	DoneMarked = "marked" // the student marked it done
	DoneAuto   = "auto"   // the student's own events show it (grammar lessons, course units)
)

// Limits (docs/contracts/classes/rules.json).
const (
	MaxPerGroup = 200
	MaxNote     = 500
)

var (
	// ErrNotFound: no such assignment in the group.
	ErrNotFound = errors.New("classes: not found")
	// ErrInput: a value out of its shape; the message names it.
	ErrInput = errors.New("classes: invalid input")
	// ErrExists: the group already has this kind and target.
	ErrExists = errors.New("classes: already assigned")
	// ErrTooMany: the group has MaxPerGroup assignments.
	ErrTooMany = errors.New("classes: too many assignments")
	// ErrTarget: the target is not there for this group (an unknown deck,
	// a book not shared with it, an uninstalled lesson or unit).
	ErrTarget = errors.New("classes: unknown target")
)

var (
	numericPattern = regexp.MustCompile(`^[1-9][0-9]{0,17}$`)
	packPattern    = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
	idPattern      = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	datePattern    = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
)

// Input is a new assignment.
type Input struct {
	Kind    string  `json:"kind"`
	Target  string  `json:"target"`
	Note    string  `json:"note"`
	DueDate *string `json:"dueDate"`
}

// Patch changes an assignment's note or due date; DueDate set to a nil
// pointer clears the date.
type Patch struct {
	Note    *string
	DueDate **string
}

func inputErr(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInput, fmt.Sprintf(format, args...))
}

// splitTarget splits a grammar or course target at its separator.
func splitTarget(kind, target string) (string, string) {
	sep := ":"
	if kind == KindCourseUnit {
		sep = "/"
	}
	a, b, _ := strings.Cut(target, sep)
	return a, b
}

// CheckTarget checks a target's shape for its kind (not whether it exists).
func CheckTarget(kind, target string) error {
	switch kind {
	case KindDeck, KindText:
		if !numericPattern.MatchString(target) {
			return inputErr("target must be a positive id")
		}
	case KindGrammarLesson, KindCourseUnit:
		sep := ":"
		if kind == KindCourseUnit {
			sep = "/"
		}
		if strings.Count(target, sep) != 1 {
			return inputErr("target must be <pack>%s<id>", sep)
		}
		p, id := splitTarget(kind, target)
		if !packPattern.MatchString(p) || len(id) > 128 || !idPattern.MatchString(id) {
			return inputErr("target must be <pack>%s<id>", sep)
		}
	default:
		return inputErr("kind must be one of %s", strings.Join(Kinds, ", "))
	}
	return nil
}

// CleanNote trims the note and checks its length.
func CleanNote(note string) (string, error) {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > MaxNote || !utf8.ValidString(note) {
		return "", inputErr("note must be at most %d characters", MaxNote)
	}
	return note, nil
}

// CheckDueDate checks a due date (a calendar day YYYY-MM-DD); nil is none.
func CheckDueDate(d *string) error {
	if d == nil {
		return nil
	}
	if !datePattern.MatchString(*d) {
		return inputErr("dueDate must be YYYY-MM-DD")
	}
	if _, err := time.Parse(time.DateOnly, *d); err != nil {
		return inputErr("dueDate must be a real day")
	}
	return nil
}

// Check checks an input's shape and returns it cleaned.
func (in Input) Check() (Input, error) {
	if err := CheckTarget(in.Kind, in.Target); err != nil {
		return in, err
	}
	note, err := CleanNote(in.Note)
	if err != nil {
		return in, err
	}
	in.Note = note
	if in.DueDate != nil && *in.DueDate == "" {
		in.DueDate = nil
	}
	return in, CheckDueDate(in.DueDate)
}
