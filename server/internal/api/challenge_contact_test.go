package api_test

import (
	"strings"
	"testing"
)

// #330 review authz-2: GET /api/challenges/{id} leaves out the participants
// the contact rule (directContact, safety.CanInteract) keeps from the
// caller, as it leaves out people across a block: not named, not ranked,
// not in the total. Two plain members of a class whose directContact is
// denied do not see each other; the group admin sees both.
func TestChallengeFollowsTheContactRule(t *testing.T) {
	e := newGroupEnv(t)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.catID), e.root, map[string]any{"role": "member"}, 201)
	e.want("PUT", "/api/admin/groups/"+e.group+"/permissions", e.root, map[string]any{"values": map[string]string{"directContact": "deny"}}, 200)

	// Control: the friends candidates (CanInteract) do not offer cat to ben.
	if got := e.want("GET", "/api/friends/candidates", e.ben, nil, 200); strings.Contains(got, `"cat"`) {
		t.Fatalf("control: cat is a candidate for ben despite the contact rule: %s", got)
	}

	start, end := challengeDays(-1, 5)
	id := e.createChallenge(e.ann, map[string]any{"name": "Sprint", "start": start, "end": end}, 201)
	e.joinChallenge(e.ben, id, 5)
	e.joinChallenge(e.cat, id, 5)
	for _, who := range []struct{ token, me, other string }{{e.ben, "ben", "cat"}, {e.cat, "cat", "ben"}} {
		c := e.challenge(who.token, id)
		if len(c.People) != 1 || c.People[0].Username != who.me {
			t.Errorf("%s sees %+v in the challenge, want only themself", who.me, c.People)
		}
	}
	names := map[string]bool{}
	for _, p := range e.challenge(e.ann, id).People {
		names[p.Username] = true
	}
	if !names["ben"] || !names["cat"] {
		t.Errorf("the group admin sees %v, want ben and cat", names)
	}
}
