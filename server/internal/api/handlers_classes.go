package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"qinqin/internal/classes"
)

// Classes (#187, docs/contracts/classes/): a class is a group (#313) and
// its teachers are its group admins. Group admins assign and see who is
// done; every active member sees the assignments with their own done state
// and marks them; "Assigned to me" gathers the caller's. These are group
// routes like #320's announcements, not social ones: membership is the
// consent, and nothing here shows a student's study data beyond done or not.

func (s *server) classStore() *classes.Store { return &classes.Store{DB: s.db, Now: s.test.clock} }

func classFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, classes.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such assignment.")
	case errors.Is(err, classes.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	case errors.Is(err, classes.ErrExists):
		writeError(w, http.StatusConflict, "assignment_exists", "This is already assigned to the group.")
	case errors.Is(err, classes.ErrTooMany):
		writeError(w, http.StatusUnprocessableEntity, "too_many_assignments", "A group holds at most 200 assignments; delete old ones first.")
	case errors.Is(err, classes.ErrTarget):
		writeError(w, http.StatusUnprocessableEntity, "assignment_target_unknown", "This is not available to the group: an unknown deck, a book not shared with the group, or a lesson or unit that is not installed.")
	default:
		writeInternal(w, r, err)
	}
}

// handleGroupAssignments serves GET /api/groups/{id}/assignments: every
// active member; group admins also get the done counts.
func (s *socialAPI) handleGroupAssignments(w http.ResponseWriter, r *http.Request) {
	u, gid, st, ok := s.requireGroup(w, r, false)
	if !ok {
		return
	}
	list, err := s.classStore().List(r.Context(), gid, u.ID, st.GroupAdmin())
	if err != nil {
		classFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"assignments": list})
}

// handleCreateAssignment serves POST /api/groups/{id}/assignments {kind, target, note, dueDate?}: a
// group admin gives the group's members an assignment (a deck, a text, a grammar lesson or a course
// unit); 201 with the assignment.
func (s *socialAPI) handleCreateAssignment(w http.ResponseWriter, r *http.Request) {
	u, gid := userOf(r), groupOf(r)
	var in classes.Input
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	a, err := s.classStore().Create(r.Context(), gid, u.ID, in)
	if err != nil {
		classFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"assignment": a})
}

// handlePatchAssignment serves PATCH /api/groups/{id}/assignments/{assignmentId} {note?, dueDate?}:
// a group admin changes an assignment's note or due date (dueDate null clears it, YYYY-MM-DD sets
// it, else 422 invalid_request); answers {assignment}.
func (s *socialAPI) handlePatchAssignment(w http.ResponseWriter, r *http.Request) {
	gid := groupOf(r)
	id, ok := groupPathID(w, r, "assignmentId", "assignment")
	if !ok {
		return
	}
	var body struct {
		Note    *string         `json:"note"`
		DueDate json.RawMessage `json:"dueDate"`
	}
	if !decodeBody(w, r, &body, maxAuthBody, true) {
		return
	}
	p := classes.Patch{Note: body.Note}
	if body.DueDate != nil {
		var d *string
		if err := json.Unmarshal(body.DueDate, &d); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "invalid_request", "dueDate must be YYYY-MM-DD or null")
			return
		}
		p.DueDate = &d
	}
	a, err := s.classStore().Update(r.Context(), gid, id, p)
	if err != nil {
		classFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"assignment": a})
}

// handleDeleteAssignment serves DELETE /api/groups/{id}/assignments/{assignmentId}: a group admin
// removes an assignment; 204, 404 for an unknown one.
func (s *socialAPI) handleDeleteAssignment(w http.ResponseWriter, r *http.Request) {
	gid := groupOf(r)
	id, ok := groupPathID(w, r, "assignmentId", "assignment")
	if !ok {
		return
	}
	if err := s.classStore().Delete(r.Context(), gid, id); err != nil {
		classFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleMarkAssignment serves PUT /api/groups/{id}/assignments/{assignmentId}/done:
// {done} sets or clears the caller's own mark.
func (s *socialAPI) handleMarkAssignment(w http.ResponseWriter, r *http.Request) {
	u, gid, _, ok := s.requireGroup(w, r, false)
	if !ok {
		return
	}
	id, ok := groupPathID(w, r, "assignmentId", "assignment")
	if !ok {
		return
	}
	var body struct {
		Done *bool `json:"done"`
	}
	if !decodeBody(w, r, &body, maxAuthBody, true) {
		return
	}
	if body.Done == nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "done must be true or false")
		return
	}
	a, err := s.classStore().Mark(r.Context(), gid, id, u.ID, *body.Done)
	if err != nil {
		classFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"assignment": a})
}

// handleAssignmentProgress serves GET /api/groups/{id}/assignments/progress:
// per student the ids of the assignments done, for the group admins.
func (s *socialAPI) handleAssignmentProgress(w http.ResponseWriter, r *http.Request) {
	gid := groupOf(r)
	studs, err := s.classStore().Progress(r.Context(), gid)
	if err != nil {
		classFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"students": studs})
}

// handleMyAssignments serves GET /api/assignments: the caller's assignments
// in every group they are a student of.
func (s *socialAPI) handleMyAssignments(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	list, err := s.classStore().Mine(r.Context(), u.ID)
	if err != nil {
		classFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"assignments": list})
}
