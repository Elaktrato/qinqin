package api_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"github.com/fxamacker/cbor/v2"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
)

// softKey is a software authenticator for the passkey tests (#156): it
// makes "none" attestations and signs assertions with a P-256 key, so the
// server's whole verification path (challenge, origin, RP ID hash, flags,
// signature, counter) runs against real WebAuthn data.
type softKey struct {
	priv   *ecdsa.PrivateKey
	pq     *mldsa.PrivateKey // set: an ML-DSA key (COSE AKP, pqAlg) instead of priv
	pqAlg  webauthncose.COSEAlgorithmIdentifier
	credID []byte
	handle []byte // the user handle the server gave at registration
	rpID   string
	origin string
	count  uint32
	// noUV leaves the user-verification flag off; be/bs are the backup flags.
	noUV   bool
	be, bs bool
	// browser makes create answer as a browser's toJSON() does at its
	// largest: packed self-attestation (an ML-DSA key signs it) and the
	// authenticatorData, publicKey and publicKeyAlgorithm fields beside the
	// attestation object.
	browser bool
}

func newSoftKey(t *testing.T, rpID, origin string) *softKey {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, 32)
	rand.Read(id)
	return &softKey{priv: priv, credID: id, rpID: rpID, origin: origin, be: true, bs: true}
}

// newPostQuantumKey is a software authenticator with an ML-DSA key of the
// given parameter set and its COSE algorithm (#423).
func newPostQuantumKey(t *testing.T, rpID, origin string, params mldsa.Parameters, alg webauthncose.COSEAlgorithmIdentifier) *softKey {
	t.Helper()
	k := newSoftKey(t, rpID, origin)
	pq, err := mldsa.GenerateKey(params)
	if err != nil {
		t.Fatal(err)
	}
	k.priv, k.pq, k.pqAlg = nil, pq, alg
	return k
}

var b64 = base64.RawURLEncoding

func (k *softKey) flags(attested bool) byte {
	f := byte(0x01) // UP
	if !k.noUV {
		f |= 0x04
	}
	if k.be {
		f |= 0x08
	}
	if k.bs {
		f |= 0x10
	}
	if attested {
		f |= 0x40
	}
	return f
}

func (k *softKey) authData(rpID string, attested bool) []byte {
	h := sha256.Sum256([]byte(rpID))
	out := append([]byte{}, h[:]...)
	out = append(out, k.flags(attested))
	out = binary.BigEndian.AppendUint32(out, k.count)
	if attested {
		out = append(out, make([]byte, 16)...) // AAGUID: none
		out = binary.BigEndian.AppendUint16(out, uint16(len(k.credID)))
		out = append(out, k.credID...)
		var cose []byte
		if k.pq != nil {
			cose, _ = cbor.Marshal(map[int]any{1: int(webauthncose.AKP), 3: int(k.pqAlg), -1: k.pq.PublicKey().Bytes()})
		} else {
			// The uncompressed point: 0x04, then X and Y of 32 bytes each.
			point, _ := k.priv.PublicKey.Bytes()
			x, y := point[1:33], point[33:65]
			cose, _ = cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: x, -3: y})
		}
		out = append(out, cose...)
	}
	return out
}

func clientData(typ, challenge, origin string) []byte {
	b, _ := json.Marshal(map[string]any{"type": typ, "challenge": challenge, "origin": origin, "crossOrigin": false})
	return b
}

// creationOptions is the part of the server's options the key reads.
type creationOptions struct {
	Challenge string `json:"challenge"`
	User      struct {
		ID string `json:"id"`
	} `json:"user"`
	RP struct {
		ID string `json:"id"`
	} `json:"rp"`
}

type requestOptions struct {
	Challenge        string `json:"challenge"`
	RPID             string `json:"rpId"`
	UserVerification string `json:"userVerification"`
	AllowCredentials []struct {
		ID string `json:"id"`
	} `json:"allowCredentials"`
}

// create answers navigator.credentials.create.
func (k *softKey) create(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	var o creationOptions
	if err := json.Unmarshal(raw, &o); err != nil {
		t.Fatal(err)
	}
	h, err := b64.DecodeString(o.User.ID)
	if err != nil {
		t.Fatalf("user id: %v", err)
	}
	k.handle = h
	ad := k.authData(k.rpID, true)
	cd := clientData("webauthn.create", o.Challenge, k.origin)
	att, _ := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": ad})
	id := b64.EncodeToString(k.credID)
	resp := map[string]any{"clientDataJSON": b64.EncodeToString(cd), "attestationObject": b64.EncodeToString(att),
		"transports": []string{"internal", "hybrid"}}
	if k.browser && k.pq != nil {
		sum := sha256.Sum256(cd)
		sig, err := k.pq.Sign(nil, append(append([]byte{}, ad...), sum[:]...), nil)
		if err != nil {
			t.Fatal(err)
		}
		att, _ = cbor.Marshal(map[string]any{"fmt": "packed", "attStmt": map[string]any{"alg": int64(k.pqAlg), "sig": sig}, "authData": ad})
		// The SPKI is the raw key plus a 22-byte header; its exact bytes do
		// not matter here, only that a browser sends one.
		spki := append(make([]byte, 22), k.pq.PublicKey().Bytes()...)
		resp["attestationObject"] = b64.EncodeToString(att)
		resp["authenticatorData"] = b64.EncodeToString(ad)
		resp["publicKey"] = b64.EncodeToString(spki)
		resp["publicKeyAlgorithm"] = int64(k.pqAlg)
	}
	return map[string]any{"id": id, "rawId": id, "type": "public-key", "clientExtensionResults": map[string]any{}, "response": resp}
}

// get answers navigator.credentials.get; handle overrides the user handle.
func (k *softKey) get(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	var o requestOptions
	if err := json.Unmarshal(raw, &o); err != nil {
		t.Fatal(err)
	}
	return k.sign(o.Challenge, k.handle)
}

func (k *softKey) sign(challenge string, handle []byte) map[string]any {
	k.count++
	ad := k.authData(k.rpID, false)
	cd := clientData("webauthn.get", challenge, k.origin)
	sum := sha256.Sum256(cd)
	signed := append(append([]byte{}, ad...), sum[:]...)
	var sig []byte
	if k.pq != nil {
		sig, _ = k.pq.Sign(nil, signed, nil) // ML-DSA signs the message itself, no pre-hash
	} else {
		digest := sha256.Sum256(signed)
		sig, _ = ecdsa.SignASN1(rand.Reader, k.priv, digest[:])
	}
	id := b64.EncodeToString(k.credID)
	return map[string]any{"id": id, "rawId": id, "type": "public-key", "clientExtensionResults": map[string]any{},
		"response": map[string]any{"clientDataJSON": b64.EncodeToString(cd), "authenticatorData": b64.EncodeToString(ad),
			"signature": b64.EncodeToString(sig), "userHandle": b64.EncodeToString(handle)}}
}
