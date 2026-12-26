// Package fetchpack fetches the packs this server may download on an
// administrator's request (docs/contracts/speech/fetch.json): the Kokoro
// and Piper speech packs. recipes.json, embedded in the binary, pins every file by its
// HTTPS URL at a commit or a release tag, its exact size and its SHA-256;
// for an archive, every member it extracts. The licence texts each pack
// carries are committed under licences/ and embedded too.
//
// A fetch goes through a netguard client (public addresses only on every
// hop, HTTPS only, at most MaxRedirects redirects, no proxy), streams each
// file through a reader capped at its pinned size plus one byte and a
// SHA-256 hasher, and writes it as <name>.tmp before renaming it. An archive
// is checked as a whole first, then only its pinned members are extracted,
// each capped and hashed again; links, absolute names, ".." and unknown
// members are refused. The stage gets the pack's manifest.json and licence
// files and is installed with packs.Import. Any mismatch, error or
// cancellation removes the stage: nothing is left behind. One fetch runs at
// a time (ErrBusy). Nothing here runs on its own: a caller (an
// administrator's route or CLI command) starts every fetch.
package fetchpack
