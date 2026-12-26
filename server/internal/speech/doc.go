// Package speech is the natural voice on the server (docs/contracts/speech/,
// plan D3): the administrator's switch "Offer the natural voice" (Enabled),
// the Service that turns a POST /api/speech request into a WAV clip, the
// shared clip Cache, and the per-user limits. The front ends are
// speech/frontend (Kokoro) and speech/piper (Piper's phoneme ids), the
// model side (tokens, guard, WAV) speech/kokoro, and the sidecar process
// speech/engine.
//
// A request goes: validate and normalise (NFC, trimmed, white space
// collapsed, at most 200 code points); resolve an entry id with the
// caller's visibility; the language's front end gives phonemes, the vocab
// token ids (at most 400); the ids give the clip key (an HMAC under a key
// derived from QINQIN_SECRET, cache.json). A hit refreshes the clip's last
// use. A miss spends one of the user's hourly syntheses, waits in the
// queue (one request per user in flight, 16 waiting server-wide, at most
// 15 s), shares one synthesis with every concurrent request for the same
// clip, runs the guard with one retry, trims, encodes and stores the WAV,
// and evicts the least recently used clips above the cap. A Japanese
// request asked for recently skips the front end: an in-memory map from an
// HMAC of its input to its clip key (recent.go) finds the clip while it is
// cached, so a hit after the idle unload starts no sidecar.
//
// Privacy (review focus 4). The text and the reading travel only in the
// request: no log line, row, metric or error carries them. The service logs
// the language, the token count, the duration and error codes; a row holds
// the key, the size, the length and the pack's file hashes, never a text or
// a user; the per-user limits live in memory under HMACs of the user id;
// the HMAC key is never written anywhere. A test sends a marker text
// through the service and the fake sidecar (whose stderr echoes it) and
// finds it in no log output, row, file name or error.
//
// Accepted timing caveat (docs/contracts/speech/README.md, The clip
// cache): a cached clip answers faster than a new one, so a caller could
// learn that the same speech was asked for before on this server. There is
// no hit header; the content is mostly dictionary words, and nothing ties a
// clip to a person.
package speech
