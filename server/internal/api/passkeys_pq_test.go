package api_test

import (
	"crypto/mldsa"
	"crypto/rand"
	"encoding/json"
	"testing"

	"github.com/go-webauthn/webauthn/protocol/webauthncose"
)

// Registration offers the post-quantum ML-DSA-44, -65 and -87 first and the
// classical algorithms after them as before (#423), and an ML-DSA passkey of
// any set registers and signs in; a signature from another key does not.
func TestPasskeyOffersAndAcceptsMLDSA(t *testing.T) {
	url, owner := newPasskeyEnv(t)
	alice := registerUser(t, url, "alice", owner)

	b := begin(t, url, "/api/account/passkeys/register/begin", alice, map[string]any{"name": "Laptop", "password": "Secret-pass-1-alice"})
	var opts struct {
		Params []struct {
			Alg int `json:"alg"`
		} `json:"pubKeyCredParams"`
	}
	if err := json.Unmarshal(b.PublicKey, &opts); err != nil {
		t.Fatal(err)
	}
	var algs []int
	for _, p := range opts.Params {
		algs = append(algs, p.Alg)
	}
	// ML-DSA-44, -65, -87, then the library's default list as before.
	want := []int{-48, -49, -50, -7, -35, -36, -257, -258, -259, -37, -38, -39, -8}
	if len(algs) != len(want) {
		t.Fatalf("pubKeyCredParams algorithms = %v, want %v", algs, want)
	}
	for i := range want {
		if algs[i] != want[i] {
			t.Fatalf("pubKeyCredParams algorithms = %v, want %v", algs, want)
		}
	}

	for i, set := range []struct {
		user   string
		name   string
		params mldsa.Parameters
		alg    webauthncose.COSEAlgorithmIdentifier
	}{
		{"alice", "ML-DSA-44", mldsa.MLDSA44(), webauthncose.AlgMLDSA44},
		{"bob", "ML-DSA-65", mldsa.MLDSA65(), webauthncose.AlgMLDSA65},
		{"carol", "ML-DSA-87", mldsa.MLDSA87(), webauthncose.AlgMLDSA87},
	} {
		k := newPostQuantumKey(t, pkRPID, pkOrigin, set.params, set.alg)
		if set.alg == webauthncose.AlgMLDSA87 {
			// The largest registration a browser sends: the longest
			// credential id qinqin stores, packed self-attestation and
			// toJSON()'s extra fields. It is over 16 KiB.
			k.browser = true
			k.credID = make([]byte, 1023)
			rand.Read(k.credID)
		}
		token := alice
		if i > 0 { // one passkey per account: a second would need the first as its second step
			token = registerUser(t, url, set.user, owner)
			b = begin(t, url, "/api/account/passkeys/register/begin", token, map[string]any{"name": set.name, "password": "Secret-pass-1-" + set.user})
		}
		cred := k.create(t, b.PublicKey)
		if k.browser {
			if raw, _ := json.Marshal(cred); len(raw) <= 16<<10 {
				t.Fatalf("%s browser-shaped registration is %d bytes, want over 16 KiB", set.name, len(raw))
			}
		}
		r := doJSON(t, "POST", url, "/api/account/passkeys/register/finish", token, map[string]any{"ceremony": b.Ceremony, "credential": cred})
		if r.StatusCode != 201 {
			t.Fatalf("%s registration = %d %s", set.name, r.StatusCode, readBody(t, r.Body))
		}
		r.Body.Close()
		if r, out := passkeyLogin(t, url, k); r.StatusCode != 200 || out["status"] != "ok" {
			t.Fatalf("%s sign-in = %d %v", set.name, r.StatusCode, out)
		}
		// Another key's signature, with the right credential, handle and
		// counter, so only the signature check can refuse it.
		other := newPostQuantumKey(t, pkRPID, pkOrigin, set.params, set.alg)
		other.credID, other.handle, other.count = k.credID, k.handle, k.count
		if r, _ := passkeyLogin(t, url, other); r.StatusCode == 200 {
			t.Fatalf("%s: a wrong signature signed in", set.name)
		}
		// The right key still signs in after the refusal.
		if r, _ := passkeyLogin(t, url, k); r.StatusCode != 200 {
			t.Fatalf("%s: the right key no longer signs in: %d", set.name, r.StatusCode)
		}
	}
}
