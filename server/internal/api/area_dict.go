package api

import (
	"sync"

	"qinqin/internal/freq"
)

// dictAPI is the dictionary and reference area: dictionaries and packs of every type, data
// packages, the lexicon's entries, examples and sentences, search, lookup and segmentation,
// characters, strokes, fonts, themes, grammar, level lists and starter sets (#417). It embeds the
// server for the state the areas share and owns its routes.
type dictAPI struct {
	*server
	// packMu serializes pack imports and uninstalls of every type, the
	// legacy per-type routes included.
	packMu        sync.Mutex
	stageOnce     sync.Once
	stageStore    *stageStore
	chars         charactersCache      // GET /api/characters payloads
	comps         componentsPayloads   // GET /api/components payloads
	shapes        strokeShapesPayloads // GET /api/stroke-shapes payloads
	grammarList   grammarListPayloads  // GET /api/grammar payloads
	freqTop       freq.TopCache        // GET /api/frequency-packs/{id}/top: resolved starter decks per pack content
	freqTopBodies starterBodies        // and its answers per pack, size and lexicon version
	downloads     perUserSlots         // running package downloads per user
}

// routes is the area's part of the route table (server.routes).
func (s *dictAPI) routes() []route {
	return []route{
		// Group dictionaries (#318): the group's group admins.
		{"GET /api/groups/{id}/dictionaries", s.handleGroupDictionaries, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/dictionaries", s.handleImportGroupDictionary, accGroupAdmin, nil, noTok, ownGroup},
		{"DELETE /api/groups/{id}/dictionaries/{dictId}", s.handleDeleteGroupDictionary, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/dictionaries/check", s.handleCheckGroupDictionary, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/entries/{id}", s.handleGetEntry, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/entries/{id}/chars", s.handleCharsUnderRadical, accUser, nil, tokReadGlobal, ownServer},
		// The word map's compounds (#276): signed in, like the entry's picture; no tokens.
		{"GET /api/entries/{id}/compounds", s.handleEntryCompounds, accUser, nil, noTok, ownServer},
		// The listening card's homophones (#135): signed in, like the compounds; no tokens.
		{"GET /api/entries/{id}/homophones", s.handleEntryHomophones, accUser, nil, noTok, ownServer},
		// The character origin (#230): signed in, like the word map's compounds; no tokens.
		{"GET /api/entries/{id}/origin", s.handleEntryOrigin, accUser, nil, noTok, ownServer},
		// The character's historical forms (#312): signed in, like the origin; no tokens.
		{"GET /api/entries/{id}/glyph-forms", s.handleEntryGlyphForms, accUser, nil, noTok, ownServer},
		// The word families: signed in, like the word map's compounds; no tokens.
		{"GET /api/entries/{id}/families", s.handleEntryFamilies, accUser, nil, noTok, ownServer},
		// The sayings that use the entry's word: signed in, like the word families; no tokens.
		{"GET /api/entries/{id}/sayings", s.handleEntrySayings, accUser, nil, noTok, ownServer},
		// The sayings and idioms page: a language's sayings; signed in, no tokens.
		{"GET /api/sayings", s.handleListSayings, accUser, nil, noTok, ownServer},
		// The words that go together: signed in, like the word families; no tokens.
		{"GET /api/entries/{id}/collocations", s.handleEntryCollocations, accUser, nil, noTok, ownServer},
		// The pitch accent of an entry's readings (#182): signed in, like the origin. A read token
		// too (#504), so the browser add-on's lookup popup draws the pitch-accent lines; dictionary
		// data like the entry itself, the same for every user.
		{"GET /api/entries/{id}/pitch", s.handleEntryPitch, accUser, nil, tokReadGlobal, ownServer},
		{"POST /api/entries/bases", s.handleEntryBases, accUser, nil, tokReadGlobal, ownServer},
		// The conjugation trainer (#178): its words and their forms; no tokens.
		{"POST /api/drills/conjugation/words", s.handleConjugationWords, accUser, nil, noTok, ownServer},
		// The measure-word and counter drills (#179): their nouns, and the counters' readings; no tokens.
		{"POST /api/drills/measure-words/words", s.handleMeasureWordsWords, accUser, nil, noTok, ownServer},
		{"GET /api/drills/counters", s.handleCounterReadings, accUser, nil, noTok, ownServer},
		// The collocation drill: its words, their phrases and choices; no tokens.
		{"POST /api/drills/collocations/words", s.handleCollocationDrillWords, accUser, nil, noTok, ownServer},
		{"POST /api/entries/frequency-ranks", s.handleFrequencyRanks, accUser, nil, noTok, ownServer},
		{"PUT /api/entries/{id}", s.handlePutEntry, accUser, nil, tokWriteAny, ownSelf},
		{"POST /api/entries/{id}/sentences", s.handleAddSentence, accUser, nil, tokWriteAny, ownSelf},
		// AI example sentences (#186): the caller's own AI key; no access tokens.
		{"GET /api/entries/{id}/examples", s.handleGetExamples, accUser, nil, noTok, ownSelf},
		{"POST /api/entries/{id}/examples", s.handleGenerateExamples, accUser, nil, noTok, ownSelf},
		{"POST /api/entries/{id}/mnemonic", s.handleEntryMnemonic, accUser, nil, noTok, ownSelf},
		{"POST /api/entries/{id}/examples/{draftId}/keep", s.handleKeepExample, accUser, nil, noTok, ownObject},
		{"DELETE /api/entries/{id}/examples/{draftId}", s.handleDiscardExample, accUser, nil, noTok, ownObject},
		{"DELETE /api/entries/{id}/sentences/{sentenceId}", s.handleDeleteOwnSentence, accUser, nil, noTok, ownObject},
		{"PUT /api/entries/{id}/sentences/{sentenceId}/translation", s.handlePutSentenceTranslation, accUser, nil, noTok, ownObject},
		{"POST /api/entries/{id}/sentences/{sentenceId}/translation/ai", s.handleAITranslateSentence, accUser, nil, noTok, ownObject},
		{"GET /api/search", s.handleSearch, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/search/own", s.handleSearchOwn, accUser, nil, noTok, ownWorkspace},
		{"GET /api/segment/at", s.handleSegmentAt, accUser, nil, tokReadGlobal, ownServer},
		{"POST /api/segment", s.handleSegment, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/lookup", s.handleLookup, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/languages", s.handleListLanguages, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/characters", s.handleListCharacters, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/components", s.handleListComponents, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/dictionaries", s.handleListDictionaries, accPublic, nil, tokReadGlobal, ownServer},
		{"POST /api/admin/dictionaries", s.handleInstallDictionary, accAdmin, nil, noTok, ownAdmin},
		// The administrator's default dictionary order per study language: a person's own order wins.
		{"PUT /api/admin/dictionaries/default-order", s.handlePutDictionaryDefaultOrder, accAdmin, nil, noTok, ownAdmin},
		// A picture of a dictionary's structured content (#299): signed in, no tokens.
		{"GET /api/dictionaries/{id}/media", s.handleDictionaryMedia, accUser, nil, noTok, ownServer},
		{"DELETE /api/admin/dictionaries/{id}", s.handleUninstallDictionary, accAdmin, nil, noTok, ownAdmin},
		// Group and personal dictionaries (#318): the owner's; an admin sees metadata only.
		{"GET /api/admin/dictionaries/scoped", s.handleAdminScopedDictionaries, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/account/dictionaries", s.handleMyDictionaries, accUser, nil, noTok, ownSelf},
		{"POST /api/account/dictionaries", s.handleImportMyDictionary, accUser, nil, noTok, ownSelf},
		{"DELETE /api/account/dictionaries/{id}", s.handleDeleteMyDictionary, accUser, nil, noTok, ownObject},
		{"POST /api/account/dictionaries/check", s.handleCheckMyDictionary, accUser, nil, noTok, ownSelf},
		{"GET /api/frequency-packs", s.handleListFrequencyPacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/component-packs", s.handleListComponentPacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/lemma-packs", s.handleListLemmaPacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/lemma-forms/others", s.handleLemmaFormOthers, accUser, nil, noTok, ownServer},
		{"GET /api/origin-packs", s.handleListOriginPacks, accPublic, nil, noTok, ownServer},
		{"GET /api/glyph-form-packs", s.handleListGlyphFormPacks, accPublic, nil, noTok, ownServer},
		{"GET /api/pitch-packs", s.handleListPitchPacks, accPublic, nil, noTok, ownServer},
		// The word family packs' credits (the Sources page): public, like the pitch packs'.
		{"GET /api/family-packs", s.handleListFamilyPacks, accPublic, nil, noTok, ownServer},
		{"GET /api/saying-packs", s.handleListSayingPacks, accPublic, nil, noTok, ownServer},
		{"GET /api/collocation-packs", s.handleListCollocationPacks, accPublic, nil, noTok, ownServer},
		{"GET /api/frequency-packs/{id}/top", s.handleFrequencyTop, accUser, nil, noTok, ownServer},
		// Deck packs (#726): the ready-made theme decks; the list is public (credits), the words signed in.
		{"GET /api/deck-packs", s.handleListDeckPacks, accPublic, nil, noTok, ownServer},
		{"GET /api/deck-packs/{id}", s.handleDeckPack, accUser, nil, noTok, ownServer},
		// Exam packs (#659): the practice exams' questions; the list is public (credits), the items signed in.
		{"GET /api/exam-packs", s.handleListExamPacks, accPublic, nil, noTok, ownServer},
		{"GET /api/exam-packs/{id}", s.handleExamPack, accUser, nil, noTok, ownServer},
		{"POST /api/exam-packs/words", s.handleExamWords, accUser, nil, noTok, ownServer},
		// Phrasebooks: phrases by situation; the list is public (credits), the phrases signed in.
		{"GET /api/phrasebooks", s.handleListPhrasebooks, accPublic, nil, noTok, ownServer},
		{"GET /api/phrasebooks/{id}", s.handlePhrasebook, accUser, nil, noTok, ownServer},
		{"GET /api/grammar", s.handleListGrammar, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/grammar/{pack}/{lesson}", s.handleGrammarLesson, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/audio/entries/{id}", s.handleAudioEntry, accUser, nil, tokReadAny, ownServer},
		{"POST /api/audio/resolve", s.handleAudioResolve, accUser, nil, noTok, ownServer},
		{"GET /api/audio/clips/{file}", s.handleAudioClip, accUser, nil, tokReadAny, ownServer},
		{"GET /api/audio-packs", s.handleListAudioPacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/audio-packs/{id}/credits", s.handleAudioCredits, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/images/entries/{id}", s.handleEntryPicture, accUser, nil, noTok, ownServer},
		{"GET /api/images/reports", s.handleReportedPictures, accUser, nil, noTok, ownSelf},
		{"POST /api/images/reports", s.handleReportPicture, accUser, nil, noTok, ownSelf},
		{"GET /api/image-packs", s.handleListImagePacks, accPublic, nil, noTok, ownServer},
		{"GET /api/starter-sets", s.handleListStarterSets, accUser, nil, noTok, ownServer},
		{"GET /api/starter-sets/{id}", s.handleStarterSet, accUser, nil, noTok, ownServer},
		{"GET /api/schemes", s.handleListSchemes, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/schemes/{id}/entries", s.handleSchemeEntries, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/schemes/{id}/characters", s.handleSchemeCharacters, accUser, nil, tokReadGlobal, ownServer},
		{"DELETE /api/admin/schemes/{id}", s.handleUninstallScheme, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/sentences/{pack}", s.handleUninstallSentences, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/packs", s.handleListPacks, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/packs", s.handleStagePack, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/packs/staged/{token}", s.handleInstallStaged, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/packs/staged/{token}", s.handleStagedStatus, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/packs/staged/{token}", s.handleDiscardStaged, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/packs/{type}/{packId}", s.handleUninstallPack, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/sentence-packs", s.handleListSentencePacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/stroke-packs", s.handleListStrokePacks, accPublic, nil, tokReadGlobal, ownServer},
		{"GET /api/stroke-shapes", s.handleStrokeShapes, accUser, nil, noTok, ownServer},
		{"GET /api/themes", s.handleListThemes, accPublic, nil, tokReadGlobal, ownServer},
		// Stroke files keep the URL of v0.3's static files (rootHandler
		// forwards /hanzi/ here): public, and fetched without credentials by
		// the service worker, so no token either.
		{"GET /hanzi/{file}", s.handleStrokeFile, accPublic, nil, noTok, ownServer},
		// Font packs (#97, docs/contracts/fonts/README.md): the faces list
		// needs a session but reads no per-workspace data; the slices are
		// public and token-free like the stroke files (rootHandler forwards
		// /fonts/ here): browsers fetch @font-face URLs without credentials.
		{"GET /api/fonts", s.handleListFonts, accUser, nil, tokReadGlobal, ownServer},
		{"GET /fonts/{file}", s.handleFontFile, accPublic, nil, noTok, ownServer},
		{"GET /api/packages", s.handlePackageCatalogue, accUser, nil, tokReadGlobal, ownServer},
		{"GET /api/packages/{id}/{revision}", s.handlePackageDownload, accUser, nil, tokReadGlobal, ownServer},
		// Offline dictionaries (#455): a full session only; a group or personal dictionary for the people who may
		// see it (another user's is 404 like an unknown id).
		{"GET /api/offline/dictionaries", s.handleOfflineCatalogue, accUser, nil, noTok, ownSelf},
		{"GET /api/offline/dictionaries/{id}/{revision}/{chunk}", s.handleOfflineDictionaryChunk, accUser, nil, noTok, ownObject},
		{"GET /api/offline/strokes/{lang}/{revision}/{chunk}", s.handleOfflineStrokesChunk, accUser, nil, noTok, ownServer},
		{"GET /api/offline/corrections", s.handleOfflineCorrections, accUser, nil, noTok, ownSelf},
	}
}
