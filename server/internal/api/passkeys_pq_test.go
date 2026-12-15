package api_test

import (
	"encoding/json"
	"testing"
)

// Registration offers the post-quantum ML-DSA parameter sets first and the
// classical algorithms after them as before (#423), and an ML-DSA passkey registers
// and signs in.
func TestPasskeyOffersAndAcceptsMLDSA(t *testing.T) {
	url, owner := newPasskeyEnv(t)
	alice := registerUser(t, url, "alice", owner)

	b := begin(t, url, "/api/account/passkeys/register/begin", alice, map[string]any{"name": "Laptop", "password": "Secret-pass-1-alice"})
	var opts struct {
		Params []struct {
			Type string `json:"type"`
			Alg  int    `json:"alg"`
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

	k := newPostQuantumKey(t, pkRPID, pkOrigin)
	r := doJSON(t, "POST", url, "/api/account/passkeys/register/finish", alice, map[string]any{"ceremony": b.Ceremony, "credential": k.create(t, b.PublicKey)})
	if r.StatusCode != 201 {
		t.Fatalf("ML-DSA registration = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	r.Body.Close()
	r, out := passkeyLogin(t, url, k)
	if r.StatusCode != 200 || out["status"] != "ok" {
		t.Fatalf("ML-DSA sign-in = %d %v", r.StatusCode, out)
	}
	// A signature from another ML-DSA key is refused.
	other := newPostQuantumKey(t, pkRPID, pkOrigin)
	other.credID, other.handle = k.credID, k.handle
	if r, _ := passkeyLogin(t, url, other); r.StatusCode == 200 {
		t.Fatal("a wrong ML-DSA signature signed in")
	}
}
