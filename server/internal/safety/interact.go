package safety

import (
	"context"

	"qinqin/internal/groups"
)

// CanInteract is the one decision every social feature makes before one
// person reaches another (a request, a nudge, a comment, a share) or sees
// what the other shared. It is false when either account is missing or
// disabled, when either has blocked the other, or when the contact rule
// (#319 directContact) refuses it: a person whose groups switch off direct
// contact reaches, and is reached by, only the group admins of their own
// active groups (and the members of groups they lead) and server admins.
// Oneself is always allowed.
//
// The API answers a refusal 404, exactly like an unknown person or object,
// so blocking stays silent.
func (s *Store) CanInteract(ctx context.Context, a, b int64) (bool, error) {
	if a == b {
		return true, nil
	}
	okA, adminA, err := accountState(ctx, s.DB, a)
	if err != nil || !okA {
		return false, err
	}
	okB, adminB, err := accountState(ctx, s.DB, b)
	if err != nil || !okB {
		return false, err
	}
	blocked, err := Blocked(ctx, s.DB, a, b)
	if err != nil || blocked {
		return false, err
	}
	if s.Contact == nil || adminA || adminB {
		return true, nil
	}
	for _, id := range []int64{a, b} {
		allowed, err := s.Contact(ctx, s.DB, id)
		if err != nil {
			return false, err
		}
		if allowed {
			continue
		}
		// Restricted: only a group admin relationship between the two.
		ab, err := groups.IsGroupAdminOf(ctx, s.DB, a, b)
		if err != nil {
			return false, err
		}
		ba, err := groups.IsGroupAdminOf(ctx, s.DB, b, a)
		if err != nil {
			return false, err
		}
		return ab || ba, nil
	}
	return true, nil
}
