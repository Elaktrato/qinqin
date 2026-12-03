# Classes (`/api/groups/{id}/assignments*`, `/api/assignments`)

Issue #187 (plan and rulings: `docs/superpowers/plans/2026-12-03-187-classes.md`). **A class is a group (#313); its
teachers are its group admins.** A group admin assigns decks, texts, grammar lessons and course units to the group,
with an optional note and due date. Students see what is assigned to them; the teacher sees **whether each student is
done, nothing else**: never a score, a time of completion, an answer, a review, a text or a journal entry (#315's
privacy rule; the activity numbers stay in the group's Activity).

Owner code: Go `server/internal/classes/`, `server/internal/api/handlers_classes.go`; web `apps/web/src/lib/classes/`,
`apps/web/src/lib/api/classes.ts`, `apps/web/src/routes/assignments/`.

| File | Rule | Decoded by |
| --- | --- | --- |
| `rules.json` | `limits`, `kinds`, `targets`, `dueDates` (the shape of an assignment) | Go: `server/internal/classes/contract_test.go`; web: `apps/web/src/lib/classes/assignments.test.ts` |
| `rules.json` | `hrefs` (where a student opens each kind), `mineOrder` (Assigned to me) | web: `assignments.test.ts`; Go: `contract_test.go` (`mineOrder`) |
| `rules.json` | `answers` (the keys of every answer) | Go: `server/internal/api/contract_classes_test.go` |

## Kinds and targets

| Kind | Target | There for the group when | A student opens |
| --- | --- | --- | --- |
| `deck` | a shared deck id (#142) | published, not hidden, for everyone or this group | `/flashcards/shared/{id}` |
| `text` | an original book id shared with the group (#322) | the book is shared with this group | `/reader` (the library lists it under "Shared with you") |
| `grammarLesson` | `<packId>:<lessonId>` | the lesson is installed | `/grammar/{packId}/{lessonId}` |
| `courseUnit` | `<courseId>/<unitId>` | the course is installed and has the unit | `/courses/{courseId}` |

The same kind and target once per group (409 `assignment_exists`); at most 200 per group (422
`too_many_assignments`); a target not there for the group is 422 `assignment_target_unknown`; any other bad shape
422 `invalid_request`. `note`: 0–500 characters, trimmed. `dueDate`: a calendar day `YYYY-MM-DD` or null.

Titles are resolved when read: `title` is the deck's name, the book's title, the lesson's title or the unit's English
title; `titles` is a course unit's title per interface language (null for other kinds). A target that is gone answers
`available: false` and `title: ""`; the assignment stays until a group admin deletes it.

## Done

`done` is the viewer's own: `"marked"` (they marked it), `"auto"` (their own events show it), or null. Automatic: a
grammar lesson with a finished lesson run of its point (`grammar` event, `mode: "lesson"`, any time); a course unit
with a passed unit test (`course` event, `kind: "unit-test"`, `passed: true`). A mark wins over auto; clearing a mark
leaves an automatic done. Decks and texts are done only by a mark.

## Routes

| Route | Who | Answer |
| --- | --- | --- |
| `GET /api/groups/{id}/assignments` | an active member | `{assignments}` by due date (none last), then id; group admins also get `doneCount` of `studentCount` |
| `POST /api/groups/{id}/assignments` `{kind, target, note?, dueDate?}` | a group admin | 201 `{assignment}` |
| `PATCH /api/groups/{id}/assignments/{assignmentId}` `{note?, dueDate?}` | a group admin | `{assignment}`; `dueDate: null` clears it |
| `DELETE /api/groups/{id}/assignments/{assignmentId}` | a group admin | 204, with every student's mark |
| `PUT /api/groups/{id}/assignments/{assignmentId}/done` `{done}` | an active member | `{assignment}` with their own `done` |
| `GET /api/groups/{id}/assignments/progress` | a group admin | `{students: [{id, username, done: [assignment ids], doneCount}]}` |
| `GET /api/assignments` | any user | `{assignments}` of every group where they are an active member and no group admin, each with `groupName`, in `mineOrder` |

Students are the active members who are not group admins, accounts not disabled, by username. Not in the group: 404
(like an unknown group); a member on a group admin's route: 403. No route takes an access token.

## Stored data

`class_assignments` (migration 100) and `class_assignment_marks`. Deleting the group deletes both; leaving or being
removed deletes the member's marks of that group; deleting an account deletes its marks (preview `assignmentMarks`)
and keeps the assignments it made with the author cleared. Never in a personal export; a restore keeps them.
