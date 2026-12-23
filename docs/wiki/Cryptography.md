# Cryptography

Every place qinqin uses cryptography, the algorithm, and whether it holds against a future quantum computer (#422).
The short answer: what qinqin encrypts is quantum-safe today, as far as qinqin decides it; the signatures it relies on
are not (apart from a passkey a device made with ML-DSA), and most of them are chosen by others.

## Why encryption and signatures differ

Encrypted data can be recorded now and decrypted once a large quantum computer exists ("harvest now, decrypt later"),
so encryption and key exchange have to be quantum-safe today. A signature has to be **forged while** such a computer
exists to do harm; signatures recorded today stay valid, so their change can wait until standards and the parties
that choose them (browsers, certificate authorities, sign-in services, Android) move.

Symmetric ciphers and hashes with 256-bit keys or outputs (AES-256, SHA-256, HMAC, Argon2id) are considered
quantum-safe: the known quantum speed-up (Grover's algorithm) at most halves their security margin. Key exchanges and
signatures built on elliptic curves or RSA (X25519, ECDH, ECDSA, Ed25519, RSA) are not: Shor's algorithm breaks them.

## What qinqin encrypts or hashes

| Where | Algorithm | Quantum-safe | Why |
|---|---|---|---|
| Off-site backups ([Off-site backups](Admin-backup-and-recovery#off-site-backups)) | [age](https://age-encryption.org) to a hybrid post-quantum recipient (`age1pq1…`: ML-KEM-768 with X25519); the private key is wrapped with your backup passphrase (age's scrypt, work factor 2^18) | Yes | The key exchange is hybrid: it holds while either ML-KEM-768 or X25519 holds. The file itself is encrypted with a 256-bit symmetric key. The wrapped key is as strong as the passphrase |
| Secrets in the database: AI keys, the server's own AI key, the SMTP password, authenticator secrets, the push key, sign-in service secrets, the off-site credential ([Secrets at rest](Admin-secrets)) | AES-256-GCM under a key derived from `QINQIN_SECRET` with HMAC-SHA256; each value bound to its row | Yes | 256-bit symmetric encryption |
| Passwords | Argon2id, 64 MiB, 3 passes, 4 lanes (RFC 9106), random salt | Yes | A memory-hard hash; guessing stays as hard as it is today, or nearly |
| Sign-in sessions, API access tokens, invites, password resets, sign-in codes | 32 random bytes; only their SHA-256 is stored | Yes | Random values and a hash |
| Unsubscribe links, rate-limit keys, the natural voice's clip cache keys | HMAC-SHA256 | Yes | A keyed hash |
| Authenticator codes (TOTP) | HMAC-SHA1, 6 digits, 30 s (RFC 6238, what every authenticator app uses) | Yes | HMAC does not depend on SHA-1's collision resistance; a code is valid for seconds |
| Off-site uploads to S3-compatible storage | AWS Signature Version 4 (HMAC-SHA256), over TLS | Yes | A keyed hash; the transport is the TLS row below |
| Data packs and data packages | SHA-256 content hashes | Yes | A hash |
| The server's own connections: mail (SMTP), off-site storage (S3, WebDAV), the update provider, AI providers, sign-in services (OIDC), the reader's imports, the release check, delivery to push services | Go's TLS defaults (the Go of `server/go.mod`, 1.27): TLS 1.2 or 1.3, key exchange offering the hybrid **X25519MLKEM768** first (and SecP256r1MLKEM768, SecP384r1MLKEM1024), then X25519 and the NIST curves | When the other side supports it | The hybrid exchange is used when the other host speaks TLS 1.3 and offers it; with an older host the connection falls back to a classical exchange (X25519 or ECDHE). A test keeps every TLS configuration in the server on these defaults |
| Browsers and the Android app to your server | Whatever **your reverse proxy** negotiates: qinqin speaks plain HTTP behind it | Depends on the proxy | Current Chrome, Edge and Firefox offer X25519MLKEM768; a proxy that offers it too makes the connection quantum-safe. Server admin → Health check and `qinqin doctor` check what the proxy negotiates at the public https address and warn when it is classical only or TLS 1.2. See [Post-quantum key exchange at the proxy](Admin-hardening#post-quantum-key-exchange-at-the-proxy) |
| Web Push notification content | ECDH on P-256 and AES-128-GCM (`aes128gcm`, RFC 8291) | **No** | Fixed by the Web Push standard and the browsers' push services. That is why a push carries only a kind, a count and an app route (for example `{"v":1,"kind":"due","count":5,"route":"/study"}`), never card text, names or message content; the device builds the text. A test keeps it that way |

## Signatures, fixed by others

None of these is quantum-safe today, except a passkey a device made with ML-DSA, and qinqin cannot change them on its
own. They are not urgent (see above).

| Where | Algorithm | Chosen by |
|---|---|---|
| Web Push sender identity (VAPID) | ECDSA P-256 (ES256 JWT, RFC 8292); the only signature the server makes itself | The Web Push standard |
| TLS certificates | RSA or ECDSA | Your certificate authority |
| Passkeys | ML-DSA-44, ML-DSA-65 and ML-DSA-87 offered first (post-quantum, FIPS 204), then ES256, EdDSA, RS256 and the other algorithms the WebAuthn library offers; the device picks the first it has, and few devices and password managers offer ML-DSA yet; no attestation is requested | Your device or password manager |
| Sign-in services (OpenID Connect) | The ID token's signature, usually RS256 or ES256, checked against the provider's published keys. The flow's own protection (PKCE S256, state, nonce) is random values and SHA-256 | The identity provider |
| The Android app | Android's APK signature with the release key | Android |
| The container image | Pulled from GitHub's registry over TLS, each layer checked against its SHA-256 digest; the host update agent, when cosign is installed on the host, verifies the signature of the requested tag and then pulls the digest it checked instead of the tag (#582); carries BuildKit's SBOM and provenance attestations. From v0.11.0 the release workflow signs the digest with Sigstore cosign, keyless (#450): ECDSA P-256 under a short-lived certificate for the workflow's GitHub identity, recorded in Sigstore's log; the SBOMs are signed attestations on the same digest. qinqin keeps no signing key of its own. How to check it: [Verifying the image](Admin-hardening#verifying-the-image) | Sigstore, GitHub and the registry |

## The guards

Two tests in the server keep this page true:

- **TLS settings** (`server/internal/netguard/tls_static_test.go`): no TLS configuration in the server's code sets key
  exchange preferences without X25519MLKEM768, caps the version below TLS 1.3, sets a minimum below TLS 1.2 (1.3
  where qinqin is both ends), or skips certificate checks; no `GODEBUG` setting turns the hybrid exchange off; and a
  connection with the server's settings negotiates X25519MLKEM768.
- **Push content** (`server/internal/reminders/push_payload_test.go`): every kind of push the server can send
  carries exactly a version, a kind, a count and a route.
