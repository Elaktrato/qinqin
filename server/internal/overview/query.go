package overview

import (
	"cmp"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The paging and filter bounds (docs/contracts/user-overview/).
const (
	DefaultLimit    = 50
	MaxLimit        = 200
	MaxInactiveDays = 3650
	MaxText         = 200
)

// The sort keys. Every view sorts by the activity keys; the server
// admin's view also by the account, storage and sign-in keys, the group
// view by the join date.
var (
	activitySorts = []string{"username", "daysSinceActive", "reviews7", "reviews30"}
	adminSorts    = append(slices.Clone(activitySorts), "createdAt", "storage", "lastSignInAt", "lastSeenAt")
	groupSorts    = append(slices.Clone(activitySorts), "joinedAt")
)

// AdminSorts and GroupSorts are the sort keys of each view.
func AdminSorts() []string { return slices.Clone(adminSorts) }

// GroupSorts returns a copy of the group overview's sort keys.
func GroupSorts() []string { return slices.Clone(groupSorts) }

// QueryError is a bad query parameter; the message names it.
type QueryError struct{ Msg string }

// Error is the message, which names the parameter.
func (e *QueryError) Error() string { return e.Msg }

// Query is a parsed page request.
type Query struct {
	Offset, Limit int
	Sort          string
	Desc          bool
	Group         int64 // admin view: members of this group only; 0 none
	InactiveDays  int   // no study event for at least this many days (never active included); 0 none
	NoTwoStep     bool  // admin view: no second factor
	Text          string
}

func bad(msg string) error { return &QueryError{Msg: msg} }

// ParseQuery reads offset, limit, sort, order, inactiveDays and, for the
// server admin's view (admin), group, noTwoStep and q.
func ParseQuery(v url.Values, admin bool) (Query, error) {
	q := Query{Limit: DefaultLimit, Sort: "username"}
	num := func(name string, lo, hi int) (int, bool, error) {
		s := v.Get(name)
		if s == "" {
			return 0, false, nil
		}
		n, err := strconv.Atoi(s)
		if err != nil || n < lo || n > hi {
			return 0, false, bad(name + " is out of range.")
		}
		return n, true, nil
	}
	var err error
	if q.Offset, _, err = num("offset", 0, math.MaxInt32); err != nil {
		return Query{}, err
	}
	if n, ok, err := num("limit", 1, MaxLimit); err != nil {
		return Query{}, err
	} else if ok {
		q.Limit = n
	}
	if q.InactiveDays, _, err = num("inactiveDays", 1, MaxInactiveDays); err != nil {
		return Query{}, err
	}
	sorts := groupSorts
	if admin {
		sorts = adminSorts
	}
	if s := v.Get("sort"); s != "" {
		if !slices.Contains(sorts, s) {
			return Query{}, bad("sort is not one of " + strings.Join(sorts, ", ") + ".")
		}
		q.Sort = s
	}
	switch v.Get("order") {
	case "", "asc":
	case "desc":
		q.Desc = true
	default:
		return Query{}, bad("order is asc or desc.")
	}
	adminOnly := []string{"group", "noTwoStep", "q"}
	if !admin {
		for _, name := range adminOnly {
			if v.Has(name) {
				return Query{}, bad(name + " is not a filter of this view.")
			}
		}
		return q, nil
	}
	if s := v.Get("group"); s != "" {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || n < 1 {
			return Query{}, bad("group is out of range.")
		}
		q.Group = n
	}
	switch v.Get("noTwoStep") {
	case "", "0":
	case "1":
		q.NoTwoStep = true
	default:
		return Query{}, bad("noTwoStep is 1 or 0.")
	}
	q.Text = strings.TrimSpace(v.Get("q"))
	if utf8.RuneCountInString(q.Text) > MaxText {
		return Query{}, bad("q is too long.")
	}
	return q, nil
}

// inactive reports no study event for at least days days.
func inactive(a Activity, days int) bool {
	return a.DaysSinceActive == nil || *a.DaysSinceActive >= days
}

// sinceKey orders days since active with never active as the longest.
func sinceKey(a Activity) int {
	if a.DaysSinceActive == nil {
		return math.MaxInt
	}
	return *a.DaysSinceActive
}

func optKey(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func activityCmp(sort string, a, b Activity) int {
	switch sort {
	case "daysSinceActive":
		return cmp.Compare(sinceKey(a), sinceKey(b))
	case "reviews7":
		return cmp.Compare(a.Reviews7, b.Reviews7)
	case "reviews30":
		return cmp.Compare(a.Reviews30, b.Reviews30)
	}
	return 0
}

// nameCmp is the username order (case-folded, then as stored).
func nameCmp(a, b string) int {
	if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

// page sorts by the key (ties by username, then id, always ascending) and
// cuts out the page.
func page[T any](list []T, q Query, key func(a, b T) int, name func(T) string, id func(T) int64) ([]T, int) {
	slices.SortStableFunc(list, func(a, b T) int {
		c := key(a, b)
		if q.Desc {
			c = -c
		}
		if c != 0 {
			return c
		}
		if c := nameCmp(name(a), name(b)); c != 0 {
			return c
		}
		return cmp.Compare(id(a), id(b))
	})
	total := len(list)
	lo := min(q.Offset, total)
	hi := min(lo+q.Limit, total)
	return list[lo:hi], total
}

// FilterUsers applies the query to the server admin's rows: the page and
// the number of rows that match.
func FilterUsers(users []User, q Query) ([]User, int) {
	text := strings.ToLower(q.Text)
	list := make([]User, 0, len(users))
	for _, u := range users {
		if q.Group != 0 && !slices.ContainsFunc(u.Groups, func(g GroupRef) bool { return g.ID == q.Group }) {
			continue
		}
		if q.InactiveDays > 0 && !inactive(u.Activity, q.InactiveDays) {
			continue
		}
		if q.NoTwoStep && u.Security.TwoStep {
			continue
		}
		if text != "" && !strings.Contains(strings.ToLower(u.Username), text) &&
			(u.Email == nil || !strings.Contains(strings.ToLower(*u.Email), text)) {
			continue
		}
		list = append(list, u)
	}
	key := func(a, b User) int {
		switch q.Sort {
		case "username":
			return nameCmp(a.Username, b.Username)
		case "createdAt":
			return strings.Compare(a.CreatedAt, b.CreatedAt)
		case "storage":
			return cmp.Compare(storageKey(a), storageKey(b))
		case "lastSignInAt":
			return strings.Compare(optKey(a.Security.LastSignInAt), optKey(b.Security.LastSignInAt))
		case "lastSeenAt":
			return strings.Compare(optKey(a.Security.LastSeenAt), optKey(b.Security.LastSeenAt))
		}
		return activityCmp(q.Sort, a.Activity, b.Activity)
	}
	out, total := page(list, q, key, func(u User) string { return u.Username }, func(u User) int64 { return u.ID })
	return out, total
}

// storageKey orders a user not measured below every measured one.
func storageKey(u User) int64 {
	if u.StorageBytes == nil {
		return -1
	}
	return *u.StorageBytes
}

// FilterMembers applies the query to a group's rows.
func FilterMembers(members []Member, q Query) ([]Member, int) {
	list := make([]Member, 0, len(members))
	for _, m := range members {
		if q.InactiveDays > 0 && !inactive(m.Activity, q.InactiveDays) {
			continue
		}
		list = append(list, m)
	}
	key := func(a, b Member) int {
		switch q.Sort {
		case "username":
			return nameCmp(a.Username, b.Username)
		case "joinedAt":
			return strings.Compare(a.JoinedAt, b.JoinedAt)
		}
		return activityCmp(q.Sort, a.Activity, b.Activity)
	}
	return page(list, q, key, func(m Member) string { return m.Username }, func(m Member) int64 { return m.ID })
}
