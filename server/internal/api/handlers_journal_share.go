package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"
	"time"

	"qinqin/internal/journal"
	"qinqin/internal/journalshare"
	"qinqin/internal/mail"
	"qinqin/internal/model"
	"qinqin/internal/notify"
	"qinqin/internal/permissions"
	"qinqin/internal/reminders"
	"qinqin/internal/safety"
)

// Journal sharing (#59, docs/contracts/journal-sharing/): a learner shares
// an entry with friends and groups; those who see it comment and propose
// peer corrections. Every route is gated by shareJournal (#319,
// gatedRoutes) and declared social (#329, socialRoutes) or exempted with
// its reason (notSocial). No route takes an access token; the service
// worker caches none.

const maxShareBody = 32 << 10

// sharedJournalRoute is where a notice's push and email lead.
const sharedJournalRoute = "/shared-journal"

func (s *server) shareStore() *journalshare.Store {
	return &journalshare.Store{DB: s.db, Now: s.now}
}

// shareFail maps the store's errors to responses.
func shareFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, journalshare.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
	case errors.Is(err, journalshare.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	case errors.Is(err, journalshare.ErrChanged):
		writeError(w, http.StatusConflict, "entry_changed", "The entry changed. Reload it and mark the text again.")
	default:
		writeInternal(w, r)
	}
}

func readShareBody(w http.ResponseWriter, r *http.Request, v any) bool {
	body, ok := readBody(w, r, maxShareBody)
	if !ok {
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
		return false
	}
	return true
}

// journalReach is who may reach whom in journal sharing: #329's
// interaction decision and the other person's shareJournal permission
// (switched off, they are out of reach).
func (s *server) journalReach(ctx context.Context, me, other int64) (bool, error) {
	ok, err := s.safetyStore().CanInteract(ctx, me, other)
	if err != nil || !ok || me == other {
		return ok, err
	}
	d, err := permissions.AllowedUser(ctx, s.db, other, permissions.ShareJournal)
	return d.Allowed, err
}

// reachFilter is a memo of journalReach for a list: leave(id) is true for
// people out of reach (an error leaves them out too and is logged).
func (s *server) reachFilter(ctx context.Context, me int64) func(int64) bool {
	memo := map[int64]bool{}
	return func(other int64) bool {
		if v, ok := memo[other]; ok {
			return v
		}
		ok, err := s.journalReach(ctx, me, other)
		if err != nil {
			log.Printf("journalshare: reach: %v", err)
		}
		memo[other] = !ok
		return !ok
	}
}

// openShare is the share {id} as the caller sees it, after the
// interaction check with its owner: false means 404 (or 500) was written.
func (s *server) openShare(w http.ResponseWriter, r *http.Request, u *model.User) (journalshare.Share, bool) {
	id, ok := groupPathID(w, r, "id", "shared entry")
	if !ok {
		return journalshare.Share{}, false
	}
	sh, _, err := s.shareStore().Access(r.Context(), u.ID, id)
	if err != nil {
		shareFail(w, r, err)
		return journalshare.Share{}, false
	}
	if sh.OwnerID == u.ID {
		if _, err := s.blockedPeers(r, u); err != nil {
			writeInternal(w, r)
			return journalshare.Share{}, false
		}
		return sh, true
	}
	ok, err = s.journalReach(r.Context(), u.ID, sh.OwnerID)
	if err != nil {
		writeInternal(w, r)
		return journalshare.Share{}, false
	}
	markSocialChecked(r)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "Not found.")
		return journalshare.Share{}, false
	}
	return sh, true
}

// notify stores a notice for each recipient in reach of the actor and
// tells those for whom it is the first unseen one through the reminder
// channels (push and email, when their reminders are on with the channel).
func (s *server) notify(ctx context.Context, actor int64, recipients []int64, shareID int64, what string) {
	leave := s.reachFilter(ctx, actor)
	var to []int64
	for _, u := range recipients {
		if u != actor && !leave(u) {
			to = append(to, u)
		}
	}
	first, err := s.shareStore().Notify(ctx, to, actor, shareID, what)
	if err != nil {
		log.Printf("journalshare: notify: %v", err)
		return
	}
	// The inbox (#365): corrections and comments on a shared entry; the
	// journal's own push above tells about them, the inbox never pushes them.
	kind := ""
	switch what {
	case journalshare.NoticeCorrection:
		kind = notify.JournalCorrection
	case journalshare.NoticeComment, journalshare.NoticeReply:
		kind = notify.JournalComment
	}
	if kind != "" {
		for _, u := range to {
			s.inboxAdd(ctx, u, notify.Event{Kind: kind, Actor: actor, Ref: shareID, Key: kind + ":" + strconv.FormatInt(shareID, 10)})
		}
	}
	for _, u := range first {
		s.tellThroughReminderChannels(ctx, u)
	}
}

// tellThroughReminderChannels sends the journal notice by push and email
// as the person's reminder settings allow; the sends run in the
// background and never fail the request.
func (s *server) tellThroughReminderChannels(ctx context.Context, userID int64) {
	set, err := reminders.LoadSettings(ctx, s.db, userID)
	if err != nil || !set.Enabled || !set.People.Journal {
		return // #365: Settings → Notifications → Journal corrections ready
	}
	if set.Channels.Push {
		if sender, err := s.pushProvider().SenderFor(ctx); err == nil && sender != nil {
			s.goBackground(func() {
				bctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				_, _, _ = reminders.SendNotice(bctx, s.db, sender, userID, reminders.KindJournal, sharedJournalRoute, s.now())
			})
		}
	}
	if set.Channels.Email && s.mail != nil && s.mail.Configured(ctx) {
		if email, err := s.shareStore().VerifiedEmail(ctx, userID); err == nil && email != "" {
			s.mail.Enqueue(mail.Job{Kind: mail.KindJournalActivity, UserID: userID, To: email,
				Data: mail.TemplateData{Link: s.mail.PublicURL(ctx) + sharedJournalRoute}})
		}
	}
}

// handleGetEntryShare serves GET /api/journal/entries/{id}/share?workspace=:
// {share: … | null}, the caller's own entry's audience.
func (s *server) handleGetEntryShare(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	ws, ok := s.requiredWorkspace(w, r, u.ID)
	if !ok {
		return
	}
	if _, err := journal.GetEntry(r.Context(), s.db, u.ID, ws, r.PathValue("id")); err != nil {
		answerJournalStoreError(w, r, err)
		return
	}
	sh, err := s.shareStore().ShareOf(r.Context(), u.ID, ws, r.PathValue("id"))
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"share": sh})
}

// handlePutEntryShare serves PUT /api/journal/entries/{id}/share?workspace=
// {people, groups}: shares the entry with exactly these friends and groups
// (empty lists stop sharing: {share: null}). A person who is not the
// caller's friend in reach, or a group the caller is not an active member
// of, is 404.
func (s *server) handlePutEntryShare(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	ws, ok := s.requiredWorkspace(w, r, u.ID)
	if !ok {
		return
	}
	var in struct {
		People *[]int64 `json:"people"`
		Groups *[]int64 `json:"groups"`
	}
	if !readShareBody(w, r, &in) {
		return
	}
	if in.People == nil || in.Groups == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "people and groups are required.")
		return
	}
	ctx := r.Context()
	st := s.shareStore()
	entryID := r.PathValue("id")
	before, err := st.ShareOf(ctx, u.ID, ws, entryID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	known := map[int64]bool{}
	if before != nil {
		for _, p := range before.People {
			known[p.UserID] = true
		}
	}
	newPeople := false
	for _, p := range *in.People {
		if p == u.ID {
			continue // the store refuses it
		}
		friend, err := s.friendsStore().AreFriends(ctx, u.ID, p)
		if err != nil {
			writeInternal(w, r)
			return
		}
		reach := false
		if friend {
			if reach, err = s.journalReach(ctx, u.ID, p); err != nil {
				writeInternal(w, r)
				return
			}
		}
		if !reach {
			markSocialChecked(r)
			writeError(w, http.StatusNotFound, "not_found", "Not found.")
			return
		}
		if !known[p] {
			newPeople = true
		}
	}
	markSocialChecked(r)
	newGroups := false
	for _, g := range *in.Groups {
		if before == nil || !slices.ContainsFunc(before.Groups, func(x journalshare.Group) bool { return x.ID == g }) {
			newGroups = true
		}
	}
	if (newPeople || newGroups) && !s.socialBudget(w, u.ID, "share") {
		return
	}
	sh, added, err := st.SetShare(ctx, u.ID, ws, entryID, *in.People, *in.Groups)
	if err != nil {
		shareFail(w, r, err)
		return
	}
	if sh != nil && len(added) > 0 {
		s.notify(ctx, u.ID, added, sh.ID, journalshare.NoticeShared)
	}
	writeJSON(w, http.StatusOK, map[string]any{"share": sh})
}

// handleDeleteEntryShare serves DELETE /api/journal/entries/{id}/share?workspace=:
// ends the share with its comments and corrections (204; 404 when the
// entry is not shared).
func (s *server) handleDeleteEntryShare(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	ws, ok := s.requiredWorkspace(w, r, u.ID)
	if !ok {
		return
	}
	if err := s.shareStore().Unshare(r.Context(), u.ID, ws, r.PathValue("id")); err != nil {
		shareFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleSharedJournal serves GET /api/journal/shared: {withMe, mine}, the
// entries others shared with the caller (owners out of reach left out) and
// the caller's own shares.
func (s *server) handleSharedJournal(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	ctx, st := r.Context(), s.shareStore()
	if err := st.Prune(ctx); err != nil {
		writeInternal(w, r)
		return
	}
	all, err := st.SharedWith(ctx, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	leave := s.reachFilter(ctx, u.ID)
	withMe := []journalshare.Listed{}
	for _, l := range all {
		if !leave(l.Owner.UserID) {
			withMe = append(withMe, l)
		}
	}
	mine, err := st.Mine(ctx, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	markSocialChecked(r)
	writeJSON(w, http.StatusOK, map[string]any{"withMe": withMe, "mine": mine})
}

// handleSharedEntry serves GET /api/journal/shared/{id}: the entry as it is
// now, its peer corrections (with replies) and its comments (with replies);
// people out of the caller's reach are left out.
func (s *server) handleSharedEntry(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	sh, ok := s.openShare(w, r, u)
	if !ok {
		return
	}
	s.writeSharedEntry(w, r, u, sh)
}

func (s *server) writeSharedEntry(w http.ResponseWriter, r *http.Request, u *model.User, sh journalshare.Share) {
	ctx, st := r.Context(), s.shareStore()
	e, err := st.Entry(ctx, sh)
	if err != nil {
		shareFail(w, r, err)
		return
	}
	owner, err := s.friendsStore().Username(ctx, sh.OwnerID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	list, err := st.CommentsWithout(ctx, sh.ID, u.ID, s.reachFilter(ctx, u.ID))
	if err != nil {
		writeInternal(w, r)
		return
	}
	corrections, comments := []journalshare.Comment{}, []journalshare.Comment{}
	for _, c := range list {
		if c.Kind == "correction" {
			corrections = append(corrections, c)
		} else {
			comments = append(comments, c)
		}
	}
	out := map[string]any{
		"id": sh.ID, "owner": journalshare.Person{UserID: sh.OwnerID, Username: owner}, "mine": sh.OwnerID == u.ID,
		"title": e.Title, "date": e.Date, "text": e.Text, "textHash": journal.TextHash(e.Text), "updatedAt": e.UpdatedAt,
		"corrections": corrections, "comments": comments,
	}
	writeJSON(w, http.StatusOK, out)
}

// handleShareComment serves POST /api/journal/shared/{id}/comments
// {text, replyTo?}: 201 with the comment.
func (s *server) handleShareComment(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var in struct {
		Text    string `json:"text"`
		ReplyTo int64  `json:"replyTo"`
	}
	if !readShareBody(w, r, &in) {
		return
	}
	sh, ok := s.openShare(w, r, u)
	if !ok {
		return
	}
	ctx, st := r.Context(), s.shareStore()
	var parent *journalshare.Comment
	if in.ReplyTo != 0 {
		p, err := st.Comment(ctx, sh.ID, in.ReplyTo)
		if err == nil {
			if hidden, herr := safety.IsHidden(ctx, s.db, journalshare.KindComment, p.ID); herr != nil || (hidden && p.Author.UserID != u.ID) {
				err = journalshare.ErrNotFound
			} else if s.reachFilter(ctx, u.ID)(p.Author.UserID) {
				err = journalshare.ErrNotFound
			}
		}
		if errors.Is(err, journalshare.ErrNotFound) {
			writeError(w, http.StatusUnprocessableEntity, "invalid_request", "replyTo must name a top-level comment or correction of this entry.")
			return
		}
		if err != nil {
			writeInternal(w, r)
			return
		}
		parent = &p
	}
	if !s.socialBudget(w, u.ID, "comment") {
		return
	}
	c, err := st.AddComment(ctx, sh, u.ID, in.Text, in.ReplyTo)
	if err != nil {
		shareFail(w, r, err)
		return
	}
	if parent != nil {
		s.notify(ctx, u.ID, []int64{parent.Author.UserID, sh.OwnerID}, sh.ID, journalshare.NoticeReply)
	} else {
		s.notify(ctx, u.ID, []int64{sh.OwnerID}, sh.ID, journalshare.NoticeComment)
	}
	writeJSON(w, http.StatusCreated, c)
}

// handleShareCorrection serves POST /api/journal/shared/{id}/corrections
// {start, end, textHash, correction, explanation, kind}: 201 with the
// correction; 409 entry_changed for a stale textHash.
func (s *server) handleShareCorrection(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var in journalshare.CorrectionInput
	if !readShareBody(w, r, &in) {
		return
	}
	sh, ok := s.openShare(w, r, u)
	if !ok {
		return
	}
	if sh.OwnerID == u.ID {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "You cannot correct your own entry.")
		return
	}
	if !s.socialBudget(w, u.ID, "comment") {
		return
	}
	c, err := s.shareStore().AddCorrection(r.Context(), sh, u.ID, in)
	if err != nil {
		shareFail(w, r, err)
		return
	}
	s.notify(r.Context(), u.ID, []int64{sh.OwnerID}, sh.ID, journalshare.NoticeCorrection)
	writeJSON(w, http.StatusCreated, c)
}

// handleDecideCorrection serves PUT /api/journal/shared/{id}/corrections/{commentId}
// {status}: the entry's author accepts, dismisses or reopens a peer
// correction (anyone else: 404).
func (s *server) handleDecideCorrection(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if !readShareBody(w, r, &in) {
		return
	}
	sh, ok := s.ownShare(w, r, u)
	if !ok {
		return
	}
	cid, ok := groupPathID(w, r, "commentId", "correction")
	if !ok {
		return
	}
	c, err := s.shareStore().Decide(r.Context(), sh, u.ID, cid, in.Status)
	if err != nil {
		shareFail(w, r, err)
		return
	}
	switch in.Status {
	case journalshare.StatusAccepted:
		s.notify(r.Context(), u.ID, []int64{c.Author.UserID}, sh.ID, journalshare.NoticeAccepted)
	case journalshare.StatusDismissed:
		s.notify(r.Context(), u.ID, []int64{c.Author.UserID}, sh.ID, journalshare.NoticeDismissed)
	}
	writeJSON(w, http.StatusOK, c)
}

// ownShare is the share {id} when the caller owns it (else 404).
func (s *server) ownShare(w http.ResponseWriter, r *http.Request, u *model.User) (journalshare.Share, bool) {
	id, ok := groupPathID(w, r, "id", "shared entry")
	if !ok {
		return journalshare.Share{}, false
	}
	sh, _, err := s.shareStore().Access(r.Context(), u.ID, id)
	if err == nil && sh.OwnerID != u.ID {
		err = journalshare.ErrNotFound
	}
	if err != nil {
		shareFail(w, r, err)
		return journalshare.Share{}, false
	}
	return sh, true
}

// handleDeleteShareComment serves DELETE /api/journal/shared/{id}/comments/{commentId}:
// the caller's own comment, reply or correction, or any on their own share
// (with its replies); 204.
func (s *server) handleDeleteShareComment(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "shared entry")
	if !ok {
		return
	}
	cid, ok := groupPathID(w, r, "commentId", "comment")
	if !ok {
		return
	}
	sh, _, err := s.shareStore().Access(r.Context(), u.ID, id)
	if err == nil {
		err = s.shareStore().DeleteComment(r.Context(), sh, u.ID, cid)
	}
	if err != nil {
		shareFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleShareNotices serves GET /api/journal/shared/notices: the caller's
// unseen notices from people in reach.
func (s *server) handleShareNotices(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	list, err := s.shareStore().Notices(r.Context(), u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	leave := s.reachFilter(r.Context(), u.ID)
	out := []journalshare.Notice{}
	for _, n := range list {
		if !leave(n.ActorID) {
			out = append(out, n)
		}
	}
	markSocialChecked(r)
	writeJSON(w, http.StatusOK, map[string]any{"notices": out})
}

// handleSeeShareNotices serves POST /api/journal/shared/notices/seen
// {ids?}: marks the listed notices (or all) seen; 204.
func (s *server) handleSeeShareNotices(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if !readShareBody(w, r, &in) {
		return
	}
	if len(in.IDs) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "At most 200 ids.")
		return
	}
	if err := s.shareStore().SeeNotices(r.Context(), u.ID, in.IDs); err != nil {
		writeInternal(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
