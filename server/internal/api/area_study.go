package api

import (
	"qinqin/internal/courses"
	"qinqin/internal/library/feeds"
	"qinqin/internal/netguard"
	"qinqin/internal/readnext"
)

// studyAPI is the study area: the reading library, the journal, translation exercises, AI help and
// voice, decks and cards (courses, defaults, imports and exports), the user's synced data,
// workspaces, statistics, features, reminders and notifications, and the user's own settings and
// themes (#417). It embeds the server for the state the areas share and owns its routes.
type studyAPI struct {
	*server
	ocrUse    hourlyUse    // offline reads per user and hour
	uploadUse hourlyUse    // photo uploads per user and hour
	imports   perUserSlots // users with an import in flight (one each)
	// importPolicy is the network guard of the text import's URL fetch
	// (#69): private targets only with QINQIN_IMPORT_ALLOW_PRIVATE.
	importPolicy netguard.GuardPolicy
	cardExports  perUserSlots     // running card exports, one per user (#141)
	ankiImports  perUserSlots     // running Anki imports, one per user (#60)
	readNext     readnext.Memory  // POST /api/library/read-next: shared texts' tallies, one count at a time
	courses      courses.Cache    // GET /api/courses/{id}: the filled courses per input fingerprint
	testGate     reminderTestGate // one reminder test a minute per account
	feeds        *feeds.Cache     // POST /api/library/feeds/*: fetched feeds per user, kept a short time
}

// routes is the area's part of the route table (server.routes).
func (s *studyAPI) routes() []route {
	return []route{
		// The notification inbox (#365, docs/contracts/notifications/): the
		// caller's own items; the list is declared social (its actors).
		{"GET /api/notifications", s.handleNotifications, accUser, nil, noTok, ownSelf},
		{"GET /api/notifications/unread", s.handleNotificationsUnread, accUser, nil, noTok, ownSelf},
		{"POST /api/notifications/read", s.handleReadNotifications, accUser, nil, noTok, ownSelf},
		// Defaults for new users and groups (#314, docs/contracts/defaults/): the
		// server profile and a group's (server admin), a group admin's own
		// group, applying to existing members, and the caller's deck grants.
		{"GET /api/admin/defaults", s.handleAdminGetDefaults, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/defaults", s.handleAdminPutDefaults, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/defaults/apply", s.handleAdminApplyDefaults, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/groups/{id}/defaults", s.handleAdminGetGroupDefaults, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/groups/{id}/defaults", s.handleAdminPutGroupDefaults, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/groups/{id}/defaults/apply", s.handleAdminApplyGroupDefaults, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/groups/{id}/defaults", s.handleGroupDefaults, accGroupAdmin, nil, noTok, ownGroup},
		{"PUT /api/groups/{id}/defaults", s.handlePutGroupDefaults, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/defaults/apply", s.handleApplyGroupDefaults, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/account/default-decks", s.handleMyDefaultDecks, accUser, nil, noTok, ownSelf},
		{"POST /api/account/default-decks/done", s.handleDefaultDeckDone, accUser, nil, noTok, ownWorkspace}, // the body names a workspace
		{"PUT /api/reminders/facts", s.handlePutFacts, accUser, nil, noTok, ownWorkspace},
		{"GET /api/reminders/plan", s.handleGetPlan, accUser, nil, noTok, ownSelf},
		{"POST /api/reminders/test", s.handleReminderTest, accUser, nil, noTok, ownSelf},
		{"GET /api/reminders/unsubscribe", s.handleUnsubscribe, accPublic, nil, noTok, ownTicket},
		{"POST /api/reminders/unsubscribe", s.handleUnsubscribe, accPublic, nil, noTok, ownTicket},
		{"GET /api/push/vapid-key", s.handleGetVAPIDKey, accUser, nil, noTok, ownServer},
		{"GET /api/push/subscriptions", s.handleListSubscriptions, accUser, nil, noTok, ownSelf},
		{"POST /api/push/subscriptions", s.handleAddSubscription, accUser, nil, noTok, ownSelf},
		{"DELETE /api/push/subscriptions/{id}", s.handleDeleteSubscription, accUser, nil, noTok, ownObject},
		{"GET /api/me/time-zone", s.handleGetTimeZone, accUser, nil, tokReadAny, ownSelf},
		{"PUT /api/me/time-zone", s.handlePutTimeZone, accUser, nil, noTok, ownSelf},
		{"PUT /api/me/interface-language", s.handlePutInterfaceLanguage, accUser, nil, noTok, ownSelf},
		{"POST /api/export/cards", s.handleCardExportStart, accUser, nil, noTok, ownWorkspace},
		{"GET /api/export/cards/{ticket}", s.handleCardExportDownload, accPublic, nil, noTok, ownTicket},
		// The Anki import (#60, docs/contracts/anki-import/): an Anki package
		// or a text export into the caller's workspace (another user's
		// answers 404); a session only, no access tokens. The preview stores
		// nothing.
		{"POST /api/import/anki/preview", s.handleAnkiImportPreview, accUser, nil, noTok, ownWorkspace},
		{"POST /api/import/anki", s.handleAnkiImport, accUser, nil, noTok, ownWorkspace},
		// The companion kinds an entry can make, decided before a session is planned (#288).
		{"POST /api/study/eligibility", s.handleStudyEligibility, accUser, nil, noTok, ownSelf},
		{"GET /api/sync/pull", s.handleSyncPull, accUser, nil, tokReadAny, ownSelf},
		{"POST /api/sync/push", s.handleSyncPush, accUser, nil, tokWriteAny, ownWorkspace},
		{"POST /api/workspaces", s.handleCreateWorkspace, accUser, nil, noTok, ownSelf},
		{"GET /api/workspaces", s.handleListWorkspaces, accUser, nil, tokReadAny, ownSelf},
		{"PUT /api/workspaces/{id}", s.handleUpdateWorkspace, accUser, nil, noTok, ownObject},
		{"DELETE /api/workspaces/{id}", s.handleDeleteWorkspace, accUser, nil, noTok, ownObject},
		{"POST /api/events/batch", s.handleEventBatch, accUser, nil, tokWriteAny, ownWorkspace},
		{"GET /api/events", s.handleListEvents, accUser, nil, tokReadWS, ownWorkspace},
		{"DELETE /api/events/lookups", s.handleDeleteLookupEvents, accUser, nil, noTok, ownWorkspace},
		{"GET /api/stats/activity", s.handleActivity, accUser, nil, tokReadWS, ownWorkspace},
		{"GET /api/courses", s.handleListCourses, accUser, nil, noTok, ownSelf},
		{"GET /api/courses/{id}", s.handleCourse, accUser, nil, noTok, ownSelf},
		// Your themes (#311): signed in, the caller's own rows only, no tokens.
		{"GET /api/themes/own", s.handleListOwnThemes, accUser, nil, noTok, ownSelf},
		{"PUT /api/themes/own/{id}", s.handlePutOwnTheme, accUser, nil, noTok, ownSelf},
		{"DELETE /api/themes/own/{id}", s.handleDeleteOwnTheme, accUser, nil, noTok, ownObject},
		{"POST /api/themes/own/import", s.handleImportOwnThemes, accUser, nil, noTok, ownSelf},
		{"GET /api/themes/own/{id}/export", s.handleExportOwnTheme, accUser, nil, noTok, ownObject},
		{"GET /api/ai/status", s.handleAIStatus, accUser, nil, noTok, ownSelf},
		{"GET /api/ai/providers", s.handleAIProviders, accUser, nil, noTok, ownServer},
		{"PUT /api/ai/keys/{provider}", s.handlePutAIKey, accUser, nil, noTok, ownSelf},
		{"POST /api/ai/keys/{provider}/test", s.handleTestAIKey, accUser, nil, noTok, ownSelf},
		{"DELETE /api/ai/keys/{provider}", s.handleDeleteAIKey, accUser, nil, noTok, ownSelf},
		{"PUT /api/ai/active", s.handleSetActiveAI, accUser, nil, noTok, ownSelf},
		{"POST /api/ai/speech", s.handleAISpeak, accUser, nil, noTok, ownSelf},
		{"GET /api/ai/speech", s.handleAISpeechUsage, accUser, nil, noTok, ownSelf},
		{"DELETE /api/ai/speech", s.handleAISpeechClear, accUser, nil, noTok, ownSelf},
		{"POST /api/ai/custom-providers", s.handleCreateCustomProvider, accAdminSignedIn, nil, noTok, ownAdmin},
		{"PATCH /api/ai/custom-providers/{id}", s.handlePatchCustomProvider, accAdminSignedIn, nil, noTok, ownAdmin},
		{"DELETE /api/ai/custom-providers/{id}", s.handleDeleteCustomProvider, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/journal/entries", s.handleListJournalEntries, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/entries/{id}", s.handleGetJournalEntry, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/entries/{id}", s.handlePutJournalEntry, accUser, nil, noTok, ownObject},
		{"DELETE /api/journal/entries/{id}", s.handleDeleteJournalEntry, accUser, nil, noTok, ownObject},
		{"GET /api/journal/entries/{id}/review", s.handleGetJournalReview, accUser, nil, noTok, ownObject},
		{"GET /api/journal/suggestions", s.handleGetJournalSuggestions, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/settings", s.handleGetJournalSettings, accUser, nil, noTok, ownWorkspace},
		{"PUT /api/journal/settings", s.handlePutJournalSettings, accUser, nil, noTok, ownWorkspace},
		{"POST /api/journal/review", s.handleJournalReview, accUser, nil, noTok, ownWorkspace},
		{"POST /api/journal/suggestions", s.handleJournalSuggestions, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/capabilities", s.handleJournalCapabilities, accUser, nil, noTok, ownWorkspace},
		{"POST /api/journal/transcribe", s.handleJournalTranscribe, accUser, nil, noTok, ownWorkspace},
		// Reading a photo for a lookup (#467, docs/contracts/recognize/): the photo is read and dropped.
		{"GET /api/recognize", s.handleRecognizeCapabilities, accUser, nil, noTok, ownWorkspace},
		{"POST /api/recognize", s.handleRecognize, accUser, nil, noTok, ownWorkspace},
		// Was a recording understood (#430, docs/contracts/hearing/): transcribed and compared, nothing kept.
		{"GET /api/hearing", s.handleHearingCapabilities, accUser, nil, noTok, ownWorkspace},
		{"POST /api/hearing", s.handleHearing, accUser, nil, noTok, ownWorkspace},
		{"POST /api/hearing/transcribe", s.handleTranscribe, accUser, nil, noTok, ownWorkspace},
		// A piece of an audio or video file written down for its automatic subtitles; nothing kept.
		{"POST /api/hearing/subtitles", s.handleSubtitlePiece, accUser, nil, noTok, ownWorkspace},
		{"POST /api/journal/photos", s.handleUploadPhoto, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/photos/{id}", s.handleGetPhoto, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/photos/{id}/keepalive", s.handlePhotoKeepalive, accUser, nil, noTok, ownObject},
		{"DELETE /api/journal/photos/{id}", s.handleDeletePhoto, accUser, nil, noTok, ownObject},
		{"GET /api/journal/conversations", s.handleListConversations, accUser, nil, noTok, ownWorkspace},
		{"POST /api/journal/conversations", s.handleStartConversation, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/conversations/{id}", s.handleGetConversation, accUser, nil, noTok, ownObject},
		{"DELETE /api/journal/conversations/{id}", s.handleDeleteConversation, accUser, nil, noTok, ownObject},
		{"POST /api/journal/conversations/{id}/turn", s.handleConversationTurn, accUser, nil, noTok, ownObject},
		{"POST /api/journal/conversations/{id}/save", s.handleSaveConversation, accUser, nil, noTok, ownObject},
		// #375: the caller's journal corrections that match a grammar point.
		{"GET /api/journal/watch-out/{pack}/{lesson}", s.handleJournalWatchOut, accUser, nil, noTok, ownWorkspace},
		{"GET /api/journal/entries/{id}/followups", s.handleGetFollowups, accUser, nil, noTok, ownObject},
		{"POST /api/journal/entries/{id}/followups/ask", s.handleAskFollowup, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/entries/{id}/followups/marks", s.handleMarkFollowup, accUser, nil, noTok, ownObject},
		{"GET /api/journal/conversations/{id}/followups", s.handleGetFollowups, accUser, nil, noTok, ownObject},
		{"POST /api/journal/conversations/{id}/followups/ask", s.handleAskFollowup, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/conversations/{id}/followups/marks", s.handleMarkFollowup, accUser, nil, noTok, ownObject},
		// Translation exercises (#307): prompts, the AI review with the caller's own key, follow-ups; no tokens.
		{"GET /api/translation/prompts", s.handleTranslationPrompts, accUser, nil, noTok, ownWorkspace},
		{"GET /api/translation/prompts/ai", s.handleTranslationDrafts, accUser, nil, noTok, ownWorkspace},
		{"POST /api/translation/prompts/ai", s.handleTranslationDraftsAI, accUser, nil, noTok, ownWorkspace},
		{"GET /api/translation/exercises", s.handleListExercises, accUser, nil, noTok, ownWorkspace},
		{"POST /api/translation/exercises", s.handleCreateExercise, accUser, nil, noTok, ownWorkspace},
		// Sentence dictation: the caller's saved sentences of the workspace's language.
		{"GET /api/dictation/sentences", s.handleDictationSentences, accUser, nil, noTok, ownWorkspace},
		// Comprehension questions with the learner's own AI key (#235,
		// docs/contracts/comprehension/): nothing stored.
		{"POST /api/reader/comprehension", s.handleComprehension, accUser, nil, noTok, ownSelf},
		{"POST /api/weekly/coach", s.handleWeeklyCoach, accUser, nil, noTok, ownSelf},
		{"POST /api/exams/tutor", s.handleExamTutor, accUser, nil, noTok, ownSelf},
		// A story from the due words (docs/contracts/story/): kept as a book of the workspace.
		{"POST /api/reader/story", s.handleStory, accUser, nil, noTok, ownWorkspace},
		{"POST /api/reader/comprehension/judge", s.handleComprehensionJudge, accUser, nil, noTok, ownSelf},
		// Explain this sentence (docs/contracts/explain/): saved per sentence so it costs once.
		{"POST /api/reader/explain", s.handleExplainSentence, accUser, nil, noTok, ownSelf},
		{"GET /api/translation/exercises/{id}", s.handleGetExercise, accUser, nil, noTok, ownObject},
		{"DELETE /api/translation/exercises/{id}", s.handleDeleteExercise, accUser, nil, noTok, ownObject},
		{"GET /api/translation/exercises/{id}/followups", s.handleGetFollowups, accUser, nil, noTok, ownObject},
		{"POST /api/translation/exercises/{id}/followups/ask", s.handleAskFollowup, accUser, nil, noTok, ownObject},
		{"PUT /api/translation/exercises/{id}/followups/marks", s.handleMarkFollowup, accUser, nil, noTok, ownObject},
		{"GET /api/features", s.handleListFeatures, accUser, nil, tokReadAny, ownSelf},
		{"POST /api/library/upload", s.handleUploadBook, accUser, nil, tokWriteAny, ownWorkspace},
		{"POST /api/library/import", s.handleImportText, accUser, nil, noTok, ownWorkspace},
		{"GET /api/library/books", s.handleListBooks, accUser, nil, tokReadWS, ownWorkspace},
		{"GET /api/library/books/{id}", s.handleGetBook, accUser, nil, tokReadAny, ownObject},
		{"GET /api/library/books/{id}/chapters/{n}", s.handleGetChapter, accUser, nil, tokReadAny, ownObject},
		{"PUT /api/library/books/{id}/position", s.handleSetBookPosition, accUser, nil, tokWriteAny, ownObject},
		{"DELETE /api/library/books/{id}", s.handleDeleteBook, accUser, nil, tokWriteAny, ownObject},
		{"GET /api/library/books/{id}/bookmarks", s.handleListBookmarks, accUser, nil, tokReadAny, ownObject},
		{"POST /api/library/books/{id}/bookmarks", s.handleAddBookmark, accUser, nil, tokWriteAny, ownObject},
		{"PUT /api/library/books/{id}/bookmarks/{bid}", s.handleRenameBookmark, accUser, nil, tokWriteAny, ownObject},
		{"DELETE /api/library/books/{id}/bookmarks/{bid}", s.handleDeleteBookmark, accUser, nil, tokWriteAny, ownObject},
		{"GET /api/library/books/{id}/highlights", s.handleListHighlights, accUser, nil, tokReadAny, ownObject},
		{"POST /api/library/books/{id}/highlights", s.handleAddHighlight, accUser, nil, tokWriteAny, ownObject},
		{"PUT /api/library/books/{id}/highlights/{hid}", s.handleUpdateHighlight, accUser, nil, tokWriteAny, ownObject},
		{"DELETE /api/library/books/{id}/highlights/{hid}", s.handleDeleteHighlight, accUser, nil, tokWriteAny, ownObject},
		{"GET /api/library/sources", s.handleListSources, accUser, nil, noTok, ownServer},
		{"GET /api/library/sources/{source}/search", s.handleSearchSource, accUser, nil, noTok, ownServer},
		{"GET /api/library/sources/{source}/browse", s.handleBrowseSource, accUser, nil, noTok, ownServer},
		{"POST /api/library/sources/{source}/import", s.handleImportSource, accUser, nil, noTok, ownWorkspace},
		{"GET /api/library/graded", s.handleGradedCatalogue, accUser, nil, noTok, ownServer},
		// The audiobooks shelf (docs/contracts/audiobooks/README.md): LibriVox books, their word timings and their
		// recordings, fetched from archive.org once and served from the cache.
		{"GET /api/library/audiobooks", s.handleAudiobooks, accUser, nil, noTok, ownServer},
		{"GET /api/library/audiobooks/{id}/timing", s.handleAudiobookTiming, accUser, nil, noTok, ownServer},
		{"GET /api/library/audiobooks/{id}/chapters/{n}/audio", s.handleAudiobookAudio, accUser, nil, noTok, ownServer},
		// News and feeds (docs/contracts/library/feeds.json): suggested feeds, a feed read when
		// opened, and one of its items read into the library.
		{"GET /api/library/feeds/suggested", s.handleSuggestedFeeds, accUser, nil, noTok, ownServer},
		{"POST /api/library/feeds/read", s.handleReadFeed, accUser, nil, noTok, ownSelf},
		{"POST /api/library/feeds/import", s.handleImportFeedItem, accUser, nil, noTok, ownWorkspace},
		{"POST /api/library/read-next", s.handleReadNext, accUser, nil, noTok, ownWorkspace},
		{"PUT /api/features/{id}", s.handleSetFeature, accUser, nil, tokWriteAny, ownSelf},
		{"GET /api/rows", s.handleListRows, accUser, nil, tokReadWS, ownWorkspace},
		{"GET /api/rows/{key}", s.handleGetRow, accUser, nil, tokReadWS, ownWorkspace},
		{"PUT /api/rows/{key}", s.handlePutRow, accUser, nil, tokWriteWS, ownWorkspace},
		{"DELETE /api/rows/{key}", s.handleDeleteRow, accUser, nil, tokWriteWS, ownWorkspace},
	}
}
