package api

// adminFetchAPI is the area of the packs this server fetches on an
// administrator's request and of the natural voice's settings
// (docs/contracts/speech/fetch.json): Server admin → Packs → Available to
// install (the pinned recipes of internal/fetchpack, one fetch at a time,
// its progress kept in memory) and Server admin → Speech (the switch, the
// engine's state, the clip cache). Every route is an administrator's own
// session: access tokens are refused. It embeds the server for the state
// the areas share and owns its routes.
type adminFetchAPI struct {
	*server
	// fetchOff: QINQIN_PACK_FETCH=off (WithPackFetch); nothing is listed
	// and nothing is fetched.
	fetchOff bool
	// fetcher downloads and verifies a recipe's pack; nil: a
	// fetchpack.Fetcher (public HTTPS hosts only).
	fetcher packFetcher
	// engine is the speech engine's detection and processes
	// (WithSpeechEngine); nil: no engine (missing).
	engine SpeechEngine
	// cache is the clip cache (WithSpeechCache); nil: the speech_clips rows
	// and <data>/speech-cache/.
	cache SpeechCache
	// fetch is the running fetch and the progress of each recipe.
	fetch fetchState
}

// routes is the area's part of the route table (server.routes).
func (s *adminFetchAPI) routes() []route {
	return []route{
		// Available to install (fetch.json, available, start, progress):
		// admin session only, no access tokens.
		{"GET /api/admin/packs/available", s.handleListAvailable, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/packs/available/{id}", s.handleStartFetch, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/packs/available/{id}", s.handleFetchProgress, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/packs/available/{id}", s.handleCancelFetch, accAdmin, nil, noTok, ownAdmin},
		// Server admin → Speech (fetch.json, speech).
		{"GET /api/admin/speech", s.handleGetSpeechAdmin, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/speech", s.handlePutSpeechAdmin, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/speech/cache", s.handleClearSpeechCache, accAdmin, nil, noTok, ownAdmin},
	}
}
