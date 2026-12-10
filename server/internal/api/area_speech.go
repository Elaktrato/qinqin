package api

import "qinqin/internal/speech"

// speechAPI is the area of the natural voice (docs/contracts/speech/api.json):
// whether the server offers it, a clip made or found for a text or an entry,
// and the cached clip itself. Clips are shared by everyone on the server and
// carry no user and no text (speech/cache.json); the text travels only in
// the POST body. It embeds the server for the state the areas share and owns
// its routes.
type speechAPI struct {
	*server
	// svc makes and finds the clips; built by newServer after the options
	// (the engine of WithSpeechEngine, QINQIN_SECRET's sealer and the clip
	// cache of WithSpeechCache, the one Server admin → Speech empties).
	svc *speech.Service
}

// routes is the area's part of the route table (server.routes).
func (s *speechAPI) routes() []route {
	return []route{
		// The status: signed in, read tokens allowed; no per-workspace data.
		{"GET /api/speech", s.handleSpeechStatus, accUser, nil, tokReadGlobal, ownServer},
		// A clip for a text or an entry: a full session, never an access
		// token (it may run a synthesis and writes the cache); maintenance
		// class write.
		{"POST /api/speech", s.handleSpeak, accUser, nil, noTok, ownServer},
		// The cached WAV: signed in, read tokens allowed; {file} is
		// <64 lowercase hex>.wav and the path is built from the parsed key only.
		{"GET /api/speech/clips/{file}", s.handleSpeechClip, accUser, nil, tokReadGlobal, ownServer},
	}
}
