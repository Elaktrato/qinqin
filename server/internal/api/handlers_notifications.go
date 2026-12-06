package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"qinqin/internal/model"
	"qinqin/internal/notify"
	"qinqin/internal/permissions"
	"qinqin/internal/reminders"
)

// The notification inbox (#365, docs/contracts/notifications/): the items of
// the caller, their unread count (the bell), and marking them read. The
// handlers where each event happens add the items (inboxAdd); listing sweeps
// in the announcements and the challenge phases first. A push tells about a
// new item through today's channel (the reminders row's push switch, the
// kind's people switch, the quiet hours holding it); the inbox gets every
// item. No route takes an access token; the service worker caches none.

func (s *server) notifyStore() *notify.Store { return &notify.Store{DB: s.db, Now: s.now} }

// inboxAdd stores an event for userID (never the actor themself) and tells
// them by push as their settings allow. It never fails the request that
// caused it: an error is logged.
func (s *server) inboxAdd(ctx context.Context, userID int64, e notify.Event) {
	if userID == 0 || userID == e.Actor {
		return
	}
	first, err := s.notifyStore().Add(ctx, userID, e)
	if err != nil {
		log.Printf("notify: add %s: %v", e.Kind, err)
		return
	}
	set, err := reminders.LoadSettings(ctx, s.db, userID)
	if err != nil {
		return
	}
	local, err := notify.LocalClock(ctx, s.db, userID, s.now())
	if err != nil {
		return
	}
	switch notify.Decide(set, e.Kind, first, local) {
	case notify.Hold:
		if err := s.notifyStore().SetHeld(ctx, userID); err != nil {
			log.Printf("notify: %v", err)
		}
	case notify.Send:
		sender, err := s.pushProvider().SenderFor(ctx)
		if err != nil || sender == nil {
			return
		}
		s.goBackground(func() {
			bctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			st := s.notifyStore()
			unread, err := st.Unread(bctx, userID)
			if err != nil {
				log.Printf("notify: unread: %v", err)
				return
			}
			if unread == 0 {
				return
			}
			if _, _, err := reminders.SendCount(bctx, s.db, sender, userID, notify.KindInbox, unread, notify.InboxRoute, s.now()); err != nil {
				log.Printf("notify: push: %v", err)
			}
			if err := st.Sent(bctx, userID); err != nil {
				log.Printf("notify: %v", err)
			}
		})
	}
}

// sweepInbox brings the announcements and (with social) the challenge
// phases into the caller's inbox; a failure is logged, the list still answers.
func (s *server) sweepInbox(ctx context.Context, u *model.User) {
	d, err := permissions.AllowedUser(ctx, s.db, u.ID, permissions.Social)
	if err != nil {
		log.Printf("notify: permission: %v", err)
		return
	}
	if err := s.notifyStore().Sweep(ctx, u.ID, s.now(), d.Allowed); err != nil {
		log.Printf("notify: %v", err)
	}
}

// handleNotifications serves GET /api/notifications: {items, unread}, the
// caller's newest items (people out of reach left out), each friend request
// with its open request (null once answered or expired).
func (s *server) handleNotifications(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	ctx := r.Context()
	s.sweepInbox(ctx, u)
	blocked, err := s.blockedPeers(r, u)
	if err != nil {
		writeInternal(w, r)
		return
	}
	memo := map[int64]bool{}
	leave := func(actor int64) bool {
		if blocked[actor] {
			return true
		}
		if v, ok := memo[actor]; ok {
			return v
		}
		ok, err := s.safetyStore().CanInteract(ctx, u.ID, actor)
		memo[actor] = err != nil || !ok
		return memo[actor]
	}
	st := s.notifyStore()
	items, err := st.List(ctx, u.ID, leave)
	if err != nil {
		writeInternal(w, r)
		return
	}
	for i := range items {
		if items[i].Kind != notify.FriendRequest || items[i].ActorID() == 0 {
			continue
		}
		if id, err := s.friendsStore().OpenRequest(ctx, items[i].ActorID(), u.ID); err == nil && id != 0 {
			items[i].Request = &notify.RequestRef{ID: id}
		}
	}
	unread, err := st.Unread(ctx, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "unread": unread})
}

// handleNotificationsUnread serves GET /api/notifications/unread: {unread},
// the bell's count (after the same sweep).
func (s *server) handleNotificationsUnread(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	s.sweepInbox(r.Context(), u)
	n, err := s.notifyStore().Unread(r.Context(), u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unread": n})
}

// handleReadNotifications serves POST /api/notifications/read {ids} or
// {all: true}: 204; another person's ids change nothing.
func (s *server) handleReadNotifications(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var in struct {
		IDs []int64 `json:"ids"`
		All *bool   `json:"all"`
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	all := in.All != nil && *in.All
	if all == (in.IDs != nil) || (!all && (len(in.IDs) == 0 || len(in.IDs) > notify.KeepItems)) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "Give ids (1 to 200) or all: true.")
		return
	}
	ids := in.IDs
	if all {
		ids = nil
	}
	if err := s.notifyStore().MarkRead(r.Context(), u.ID, ids); err != nil {
		writeInternal(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
