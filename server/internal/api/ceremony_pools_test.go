package api

import (
	"fmt"
	"net/netip"
	"testing"
	"time"
)

// #330 review accounts-2: anonymous ceremonies (a username-less passkey
// sign-in, a provider sign-in) have their own bounded pool, capped per client
// with the oldest replaced, so a flood of them never refuses or displaces a
// ceremony bound to an account.
func TestPasskeyCeremonyPools(t *testing.T) {
	var c ceremonyStore
	at := time.Unix(1_800_000_000, 0)
	mine, err := c.put(at, passkeyCeremony{kind: ceremonyLogin, client: "victim"})
	if err != nil {
		t.Fatal(err)
	}
	// One client: its own oldest goes, nobody else's.
	for i := 0; i < 3*maxAnonPerClient; i++ {
		if _, err := c.put(at.Add(time.Duration(i)*time.Millisecond), passkeyCeremony{kind: ceremonyLogin, client: "flood"}); err != nil {
			t.Fatalf("anonymous put %d refused: %v", i, err)
		}
	}
	n := 0
	for _, v := range c.m {
		if v.client == "flood" {
			n++
		}
	}
	if n != maxAnonPerClient {
		t.Errorf("one client holds %d anonymous ceremonies, want %d", n, maxAnonPerClient)
	}
	if _, ok := c.take(at, mine, ceremonyLogin); !ok {
		t.Error("another client's flood displaced the victim's ceremony")
	}
	// Many clients: never refused, the pool stays bounded.
	for i := 0; i < 2*maxCeremonies; i++ {
		if _, err := c.put(at.Add(time.Second), passkeyCeremony{kind: ceremonyLogin, client: fmt.Sprint("c", i)}); err != nil {
			t.Fatalf("anonymous put %d refused: %v", i, err)
		}
	}
	if len(c.m) > maxAnonCeremonies {
		t.Errorf("store holds %d entries after an anonymous flood, want <= %d", len(c.m), maxAnonCeremonies)
	}
	// An account's ceremony is still admitted.
	tok, err := c.put(at.Add(time.Second), passkeyCeremony{kind: ceremonyRegister, userID: 7, sessionID: 1})
	if err != nil {
		t.Fatalf("account ceremony after the flood: %v", err)
	}
	// One account: at most maxCeremoniesPerUser, oldest replaced.
	for i := 0; i < 2*maxCeremoniesPerUser; i++ {
		if _, err := c.put(at.Add(2*time.Second+time.Duration(i)*time.Millisecond), passkeyCeremony{kind: ceremonyConfirm, userID: 8, sessionID: 2}); err != nil {
			t.Fatal(err)
		}
	}
	n = 0
	for _, v := range c.m {
		if v.userID == 8 {
			n++
		}
	}
	if n != maxCeremoniesPerUser {
		t.Errorf("one account holds %d ceremonies, want %d", n, maxCeremoniesPerUser)
	}
	if _, ok := c.take(at.Add(time.Second), tok, ceremonyRegister); !ok {
		t.Error("another account's ceremonies displaced user 7's")
	}
}

func TestOIDCStorePools(t *testing.T) {
	var st oidcStore
	at := time.Unix(1_800_000_000, 0)
	if err := st.put(at, "victim", oidcEntry{kind: oidcKindFlow, client: "victim"}, oidcFlowTTL); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2*maxOIDCEntries; i++ {
		if err := st.put(at.Add(time.Duration(i)*time.Microsecond), fmt.Sprint("s", i), oidcEntry{kind: oidcKindFlow, client: fmt.Sprint("c", i%5000)}, oidcFlowTTL); err != nil {
			t.Fatalf("anonymous flow %d refused: %v", i, err)
		}
	}
	if len(st.m) > maxOIDCAnon {
		t.Errorf("store holds %d entries after an anonymous flood, want <= %d", len(st.m), maxOIDCAnon)
	}
	if err := st.put(at, "link", oidcEntry{kind: oidcKindFlow, purpose: oidcLink, userID: 3, sessionID: 1}, oidcFlowTTL); err != nil {
		t.Fatalf("a link flow after the flood: %v", err)
	}
	if _, ok := st.take(at, oidcKindFlow, "link"); !ok {
		t.Error("link flow lost")
	}
	for i := 0; i < 3*maxOIDCAnonPerClient; i++ {
		st.put(at.Add(time.Hour/100), fmt.Sprint("one", i), oidcEntry{kind: oidcKindFlow, client: "one"}, oidcFlowTTL)
	}
	n := 0
	for _, v := range st.m {
		if v.client == "one" {
			n++
		}
	}
	if n != maxOIDCAnonPerClient {
		t.Errorf("one client holds %d flows, want %d", n, maxOIDCAnonPerClient)
	}
}

func TestAnonCeremonyClientKeyIsIPv6Slash56(t *testing.T) {
	a := anonCeremonyClientKey(netip.MustParseAddr("2001:db8:0:1::1"))
	b := anonCeremonyClientKey(netip.MustParseAddr("2001:db8:0:ff::2"))
	c := anonCeremonyClientKey(netip.MustParseAddr("2001:db8:0:100::1"))
	if a != b || a == c {
		t.Errorf("keys %q %q %q: want one /56 shared, the next /56 apart", a, b, c)
	}
	if k := anonCeremonyClientKey(netip.MustParseAddr("192.0.2.7")); k != "192.0.2.7" {
		t.Errorf("IPv4 key = %q", k)
	}
}
