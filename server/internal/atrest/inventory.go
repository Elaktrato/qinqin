// Package atrest is the inventory of secrets at rest (#328): every database
// column that holds or looks like it holds a secret, how it is protected,
// and the sealed values QINQIN_SECRET encrypts, with their status and a
// strict, single-transaction rotation.
//
// Secrets outside the database are listed in docs/wiki/Admin-secrets.md:
// QINQIN_SECRET itself, the update provider tokens and the metrics token
// live in the environment (or a file) and are never written to /data.
package atrest

import (
	"strings"

	"qinqin/internal/secretbox"
)

// Class says how a column is protected.
type Class string

const (
	// Sealed: encrypted with a key derived from QINQIN_SECRET (secretbox).
	Sealed Class = "sealed"
	// SealMeta: the nonce or secret fingerprint stored beside a sealed value.
	SealMeta Class = "seal-meta"
	// Hashed: only a one-way hash is stored (SHA-256 of a random token,
	// argon2id of a password).
	Hashed Class = "hashed"
	// Encrypted: encrypted with something other than QINQIN_SECRET.
	Encrypted Class = "encrypted"
	// Plain: a secret the server keeps readable on purpose (Why says why).
	Plain Class = "plain"
	// NotSecret: named like a secret, but it is not one.
	NotSecret Class = "not-secret"
)

// Entry classifies one column. Table "*" matches a column name in every
// table.
type Entry struct {
	Table, Column string
	Class         Class
	Why           string
}

// Inventory is every secret-looking column of the schema, classified.
// TestEverySecretLookingColumnIsClassified keeps it complete.
var Inventory = []Entry{
	// Sealed with QINQIN_SECRET.
	{"ai_keys", "ciphertext", Sealed, "a user's AI provider key; bound to the user and the provider (and a custom endpoint's address)"},
	{"ai_keys", "nonce", SealMeta, "nonce of ciphertext"},
	{"ai_keys", "secret_fp", SealMeta, "fingerprint of the secret that sealed ciphertext"},
	{"ai_server_key", "ciphertext", Sealed, "the server's own AI provider key (#342); bound to the provider (and a custom endpoint's address)"},
	{"ai_server_key", "nonce", SealMeta, "nonce of ciphertext"},
	{"ai_server_key", "secret_fp", SealMeta, "fingerprint of the secret that sealed ciphertext"},
	{"mfa_totp", "secret_ct", Sealed, "a confirmed authenticator (TOTP) secret; bound to the user"},
	{"mfa_totp", "secret_nonce", SealMeta, "nonce of secret_ct"},
	{"mfa_totp", "secret_fp", SealMeta, "fingerprint of the secret that sealed secret_ct"},
	{"mfa_totp", "pending_ct", Sealed, "an authenticator secret being set up (10 minutes); bound to the user"},
	{"mfa_totp", "pending_nonce", SealMeta, "nonce of pending_ct"},
	{"mfa_totp", "pending_fp", SealMeta, "fingerprint of the secret that sealed pending_ct"},
	{"smtp_settings", "password_ct", Sealed, "the SMTP password"},
	{"smtp_settings", "password_nonce", SealMeta, "nonce of password_ct"},
	{"smtp_settings", "secret_fp", SealMeta, "fingerprint of the secret that sealed password_ct"},
	{"offsite_backup_settings", "secret_ct", Sealed, "the S3 secret access key or the WebDAV password (#233); bound to the target kind"},
	{"offsite_backup_settings", "secret_nonce", SealMeta, "nonce of secret_ct"},
	{"offsite_backup_settings", "secret_fp", SealMeta, "fingerprint of the secret that sealed secret_ct"},
	{"push_vapid", "private_ct", Sealed, "the server's web push (VAPID) private key"},
	{"push_vapid", "private_nonce", SealMeta, "nonce of private_ct"},
	{"push_vapid", "secret_fp", SealMeta, "fingerprint of the secret that sealed private_ct"},
	{"oidc_providers", "secret_ct", Sealed, "a sign-in provider's OAuth client secret (#337); bound to the provider row"},
	{"oidc_providers", "secret_nonce", SealMeta, "nonce of secret_ct"},
	{"oidc_providers", "secret_fp", SealMeta, "fingerprint of the secret that sealed secret_ct"},

	// Hashed.
	{"users", "hash", Hashed, "argon2id of the password"},
	{"registration_requests", "hash", Hashed, "argon2id of a waiting sign-up's password (#321), moved to users on approval"},
	{"sessions", "token_hash", Hashed, "SHA-256 of a 256-bit session token"},
	{"sessions", "old_token_hash", Hashed, "SHA-256 of the session token a move to the cookie replaced, until the new cookie is first used (#377)"},
	{"access_tokens", "token_hash", Hashed, "SHA-256 of a 256-bit personal access token"},
	{"invites", "token_hash", Hashed, "SHA-256 of a 256-bit invite token"},
	{"password_resets", "token_hash", Hashed, "SHA-256 of a 256-bit reset link token"},
	{"auth_challenges", "token_hash", Hashed, "SHA-256 of a 256-bit sign-in challenge token"},
	{"auth_challenges", "code_hash", Hashed, "SHA-256 of an emailed one-time code (10 minutes, 5 tries)"},
	{"email_changes", "token_hash", Hashed, "SHA-256 of the 256-bit token of the link mailed to the old address of a pending address change (#378, 24 hours)"},
	{"problem_report_keys", "key_hash", Hashed, "SHA-256 of a 256-bit problem report reader key (qq_prk_)"},
	{"mfa_recovery_codes", "code_hash", Hashed, "SHA-256 (domain-separated) of a single-use recovery code of 80 random bits: too many to try even offline, so no slow hash is needed"},

	// Encrypted with something else.
	{"offsite_backup_settings", "key_wrapped", Encrypted, "the off-site backup key's private half, encrypted with the administrator's passphrase (age scrypt); the server cannot open it"},

	// Secrets kept readable on purpose.
	{"push_subscriptions", "auth", Plain, "a browser's push auth secret (RFC 8291): the server encrypts every push with it; it reads only pushes intercepted at the push service, which also checks the sealed VAPID key"},
	{"push_subscriptions", "p256dh", Plain, "a browser's public push key (public by design)"},
	{"push_subscriptions", "endpoint", Plain, "the push service address of a browser; with the sealed VAPID key it is needed to send a push"},

	// Passkeys (#156): only public material is stored; the private key never
	// leaves the person's authenticator. Ceremonies live in memory, keyed by
	// a hash of their handle.
	{"passkeys", "public_key", NotSecret, "a passkey's public key (public by design; it verifies, it cannot sign)"},
	{"passkeys", "credential_id", NotSecret, "the id the authenticator names a passkey by; the browser sends it in every ceremony"},
	{"passkey_handles", "handle", NotSecret, "the WebAuthn user handle, a random id (no personal data); it signs nothing"},
	{"permission_defaults", "perm_key", NotSecret, "a permission's name such as aiOwnKey (#319), not a key"},
	{"group_permissions", "perm_key", NotSecret, "a permission's name such as aiOwnKey (#319), not a key"},
	{"pitch_accents", "key", NotSecret, "a pitch-accent pack row's lookup key: the reading in hiragana (#182), not a key"},
	{"family_links", "word_key", NotSecret, "a word family link's match key: the word in lower case, not a key"},
	{"family_links", "parent_key", NotSecret, "a word family link's match key: the source word in lower case, not a key"},
	{"collocations", "word_key", NotSecret, "a collocation's match key: the word in lower case, not a key"},
	{"collocations", "partner_key", NotSecret, "a collocation's match key: the partner in lower case, not a key"},
	{"lemma_forms", "key", NotSecret, "a form index row's lookup key: the folded word form (#716), not a key"},
	{"auth_settings", "password_min_length", NotSecret, "the password policy's minimum length (#316), a number"},
	{"inactivity_policy", "exempt_token_holders", NotSecret, "whether holders of an access token are exempt from the inactive account policy (#341), a flag"},
	{"auth_settings", "password_max_age_days", NotSecret, "the password policy's maximum age in days (#316), a number"},

	// Named like secrets, but not secrets.
	{"*", "content_hash", NotSecret, "digest of public pack content"},
	{"ai_calls", "input_tokens", NotSecret, "AI usage count"},
	{"ai_calls", "output_tokens", NotSecret, "AI usage count"},
	{"ai_server_usage", "input_tokens", NotSecret, "AI usage count (#342)"},
	{"ai_server_usage", "output_tokens", NotSecret, "AI usage count (#342)"},
	{"ai_server_usage_total", "input_tokens", NotSecret, "AI usage count (#342)"},
	{"ai_server_usage_total", "output_tokens", NotSecret, "AI usage count (#342)"},
	{"ai_budgets", "tokens", NotSecret, "a monthly AI token budget (#342), a number"},
	{"user_ai_budgets", "tokens", NotSecret, "a monthly AI token budget (#342), a number"},
	{"ai_custom_providers", "max_output_tokens", NotSecret, "AI output limit"},
	{"ai_custom_providers", "key_required", NotSecret, "whether the endpoint needs a key (the key is in ai_keys)"},
	{"ai_custom_providers", "name_key", NotSecret, "folded name for uniqueness"},
	{"ai_speech_clips", "key", NotSecret, "cache key of a voice clip"},
	{"audio_clips", "reading_key", NotSecret, "lookup key of a pronunciation clip"},
	{"sayings", "reading_key", NotSecret, "a saying's reading folded and without spaces, for search"},
	{"speech_clips", "key", NotSecret, "cache key of a natural-voice clip (an HMAC of the model, voice and token ids; the clip's file name)"},
	{"auth_settings", "email_code_login", NotSecret, "a switch"},
	{"entries", "ext_key", NotSecret, "dictionary key of an entry"},
	{"journal_reviews", "text_hash", NotSecret, "digest of the reviewed text, to spot edits"},
	{"keyed_rows", "key", NotSecret, "name of a synced settings row"},
	{"languages", "code", NotSecret, "language code"},
	{"offsite_backup_settings", "s3_endpoint", NotSecret, "storage address"},
	{"offsite_backup_settings", "s3_access_key", NotSecret, "the access key id, an identifier like a user name (the secret key is secret_ct)"},
	{"offsite_backup_settings", "key_id", NotSecret, "id of the backup key"},
	{"offsite_backup_settings", "key_recipient", NotSecret, "the backup key's public half"},
	{"offsite_backup_settings", "key_created_at", NotSecret, "a date"},
	{"push_vapid", "public_key", NotSecret, "the VAPID public key (public by design)"},
	{"server_meta", "key", NotSecret, "name of a server setting"},
	{"translation_exercises", "prompt_key", NotSecret, "id of a prompt"},
	{"update_attempts", "nonce", NotSecret, "correlation id between the server and the update agent"},
	{"user_avatars", "hash", NotSecret, "digest of a profile picture, for caching"},
	{"branding", "logo_hash", NotSecret, "digest of the server's public logo, for caching"},
	{"users", "must_change_password", NotSecret, "a flag"},
	{"users", "password_changed_at", NotSecret, "a date"},
	{"users", "username_key", NotSecret, "folded user name for uniqueness"},
	{"registration_requests", "username_key", NotSecret, "folded user name of a waiting sign-up, for uniqueness (#321)"},
	{"challenge_members", "challenge_id", NotSecret, "the id of a group challenge (#334), not a sign-in challenge"},
}

// secretWords are the parts (split at "_") of a column name that make it
// look like a secret.
var secretWords = map[string]bool{
	"secret": true, "token": true, "tokens": true, "password": true, "passwd": true, "passphrase": true,
	"key": true, "apikey": true, "hash": true, "ct": true, "ciphertext": true, "nonce": true, "credential": true,
	"credentials": true, "auth": true, "private": true, "cookie": true, "salt": true, "fp": true, "code": true,
	"otp": true, "totp": true, "pin": true, "signature": true, "wrapped": true, "p256dh": true, "endpoint": true,
	"handle": true, "challenge": true, "webauthn": true,
}

// SecretLooking reports whether a column's name suggests a secret. Full-text
// search tables (search_fts and its shadow tables) are skipped.
func SecretLooking(table, column string) bool {
	if strings.HasPrefix(table, "search_fts") {
		return false
	}
	for _, part := range strings.Split(strings.ToLower(column), "_") {
		if secretWords[part] {
			return true
		}
	}
	return false
}

// Lookup finds a column's entry, the table's own before a "*" entry.
func Lookup(table, column string) (Entry, bool) {
	var wild *Entry
	for i, e := range Inventory {
		if e.Column != column {
			continue
		}
		if e.Table == table {
			return e, true
		}
		if e.Table == "*" {
			wild = &Inventory[i]
		}
	}
	if wild != nil {
		return *wild, true
	}
	return Entry{}, false
}

// sealedValue is one sealed column with what Status and Rotate need: a name
// for people and the secretbox column (its AAD is set per transaction).
type sealedValue struct {
	Name   string
	Column secretbox.Column
}
