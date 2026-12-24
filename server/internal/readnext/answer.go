package readnext

// The candidate kinds.
const (
	KindBook   = "book"
	KindGraded = "graded"
	KindCourse = "course"
)

// Answer is the body of POST /api/library/read-next (docs/contracts/readnext/suggest.json "answer").
type Answer struct {
	// Candidates are the counted candidates (never nil), in candidate order: books, graded readers, course texts.
	Candidates []Candidate `json:"candidates"`
	// Pending is how many candidates are not counted yet.
	Pending int `json:"pending"`
	// RetryAfter is the seconds after which asking again finds more counted; 0 when nothing is pending.
	RetryAfter int `json:"retryAfter"`
}

// Candidate is one counted text with its figures. Exactly one of Book, Graded and Course is set, by Kind.
type Candidate struct {
	Key      string `json:"key"`
	Kind     string `json:"kind"`
	Language string `json:"language"`
	Title    string `json:"title"`
	Figures
	// Sampled: only the start of a long chapter was counted (MaxSampleRunes).
	Sampled bool `json:"sampled"`

	Book   *BookRef   `json:"book,omitempty"`
	Graded *GradedRef `json:"graded,omitempty"`
	Course *CourseRef `json:"course,omitempty"`
}

// BookRef is a library book's next chapter.
type BookRef struct {
	ID           int64  `json:"id"`
	Chapter      int    `json:"chapter"`
	Chapters     int    `json:"chapters"`
	ChapterTitle string `json:"chapterTitle"`
}

// GradedRef is a graded reader; BookID is the workspace's book of it, nil when the library has none.
type GradedRef struct {
	ID        string `json:"id"`
	Level     int    `json:"level"`
	LevelName string `json:"levelName"`
	BookID    *int64 `json:"bookId"`
	// Chapter is the chapter the book is at (its saved position), 0 without a book or a position; a story is
	// counted from it on.
	Chapter int `json:"chapter"`
}

// CourseRef is a course unit's reading text.
type CourseRef struct {
	ID        string            `json:"id"`
	Unit      string            `json:"unit"`
	UnitTitle map[string]string `json:"unitTitle"`
}
