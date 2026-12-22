package api

// socialAPI is the social area: groups and classes, the activity feed, announcements, safety
// (blocks, reports, moderation), friends, challenges, shared decks and notes, corrections, shared
// journal entries and books, profiles and profile pictures (#417). It embeds the server for the
// state the areas share and owns its routes.
type socialAPI struct {
	*server
	avatarUse hourlyUse // profile picture uploads per user and hour
}

// routes is the area's part of the route table (server.routes).
func (s *socialAPI) routes() []route {
	return []route{
		// User groups (#313, docs/contracts/groups/): the caller's own groups,
		// the group admins' routes and the server admin's.
		{"GET /api/groups", s.handleListMyGroups, accUser, nil, noTok, ownSelf},
		{"POST /api/groups/join/check", s.handleCheckGroupInvite, accUser, nil, noTok, ownSelf},
		{"POST /api/groups/join", s.handleJoinGroup, accUser, nil, noTok, ownSelf},
		{"GET /api/groups/{id}", s.handleGetGroup, accUser, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/accept", s.handleAcceptGroup, accUser, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/leave", s.handleLeaveGroup, accUser, nil, noTok, ownGroup},
		{"PATCH /api/groups/{id}", s.handlePatchGroup, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/groups/{id}/members", s.handleGroupMembers, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/members", s.handleRequestGroupMember, accGroupAdmin, nil, noTok, ownGroup},
		{"DELETE /api/groups/{id}/members/{userId}", s.handleRemoveGroupMember, accGroupAdmin, nil, noTok, ownGroup},
		// #322: a group admin removes a shared book from the group.
		{"DELETE /api/groups/{id}/shared-books/{bookId}", s.handleRemoveGroupBook, accGroupAdmin, nil, noTok, ownGroup},
		// Classes (#187, docs/contracts/classes/): a group's assignments for its
		// active members, managed by its group admins (the teachers), and the
		// caller's own across their groups.
		{"GET /api/groups/{id}/assignments", s.handleGroupAssignments, accUser, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/assignments", s.handleCreateAssignment, accGroupAdmin, nil, noTok, ownGroup},
		{"PATCH /api/groups/{id}/assignments/{assignmentId}", s.handlePatchAssignment, accGroupAdmin, nil, noTok, ownGroup},
		{"DELETE /api/groups/{id}/assignments/{assignmentId}", s.handleDeleteAssignment, accGroupAdmin, nil, noTok, ownGroup},
		{"PUT /api/groups/{id}/assignments/{assignmentId}/done", s.handleMarkAssignment, accUser, nil, noTok, ownGroup},
		{"GET /api/groups/{id}/assignments/progress", s.handleAssignmentProgress, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/assignments", s.handleMyAssignments, accUser, nil, noTok, ownSelf},
		// The group activity feed (#335, docs/contracts/activity-feed/): gated
		// by shareActivity; the feed and the reaction are declared social
		// (activity_social.go). {id} is a group the caller is an active member of.
		{"GET /api/activity/sharing", s.handleActivitySharing, accUser, nil, noTok, ownSelf},
		{"PUT /api/activity/sharing", s.handlePutActivitySharing, accUser, nil, noTok, ownSelf},
		{"GET /api/groups/{id}/activity", s.handleGroupActivity, accUser, nil, noTok, ownGroup},
		{"GET /api/groups/{id}/activity/preview", s.handleActivityPreview, accUser, nil, noTok, ownGroup},
		{"PUT /api/groups/{id}/activity/reaction", s.handleActivityReaction, accUser, nil, noTok, ownGroup},
		{"GET /api/groups/{id}/invites", s.handleGroupInvites, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/invites", s.handleCreateGroupInvite, accGroupAdmin, nil, noTok, ownGroup},
		{"DELETE /api/groups/{id}/invites/{inviteId}", s.handleRevokeGroupInvite, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/admin/groups", s.handleAdminListGroups, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/groups", s.handleAdminCreateGroup, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/groups/{id}", s.handleAdminGetGroup, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/groups/{id}", s.handleAdminPatchGroup, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/groups/{id}", s.handleAdminDeleteGroup, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/groups/{id}/members/{userId}", s.handleAdminSetGroupMember, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/groups/{id}/members/{userId}", s.handleAdminRemoveGroupMember, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/users/{id}/groups", s.handleAdminUserGroups, accAdmin, nil, noTok, ownAdmin},
		// Announcements (#320, docs/contracts/announcements/): what the caller
		// sees (resolved now from active memberships; another group's answers
		// 404), the sign-in page's (active, important, to everyone), a group's
		// own for its group admins, and every one for the server admin.
		{"GET /api/announcements", s.handleListAnnouncements, accUser, nil, noTok, ownSelf},
		{"GET /api/announcements/public", s.handlePublicAnnouncements, accPublic, nil, noTok, ownServer},
		{"POST /api/announcements/{id}/dismiss", s.handleDismissAnnouncement, accUser, nil, noTok, ownObject},
		{"GET /api/groups/{id}/announcements", s.handleGroupAnnouncements, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/announcements", s.handleCreateGroupAnnouncement, accGroupAdmin, nil, noTok, ownGroup},
		{"PATCH /api/groups/{id}/announcements/{announcementId}", s.handlePatchGroupAnnouncement, accGroupAdmin, nil, noTok, ownGroup},
		{"DELETE /api/groups/{id}/announcements/{announcementId}", s.handleDeleteGroupAnnouncement, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/admin/announcements", s.handleAdminAnnouncements, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/announcements", s.handleAdminCreateAnnouncement, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/announcements/{id}", s.handleAdminPatchAnnouncement, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/announcements/{id}", s.handleAdminDeleteAnnouncement, accAdmin, nil, noTok, ownAdmin},
		// Safety (#329, docs/contracts/safety/): the caller's blocked list
		// (only ever the caller's rows: the {userId} of an unblock names the
		// other person, never an object of theirs), reports (202 whatever the
		// target), the caller's warnings, and the moderation queues of server
		// admins and of a group's group admins.
		{"GET /api/safety/blocks", s.handleListBlocks, accUser, nil, noTok, ownSelf},
		{"POST /api/safety/blocks", s.handleBlock, accUser, nil, noTok, ownSelf},
		{"DELETE /api/safety/blocks/{userId}", s.handleUnblock, accUser, nil, noTok, ownSelf},
		{"POST /api/safety/reports", s.handleReport, accUser, nil, noTok, ownSelf},
		{"GET /api/safety/warnings", s.handleListWarnings, accUser, nil, noTok, ownSelf},
		{"POST /api/safety/warnings/{id}/seen", s.handleSeeWarning, accUser, nil, noTok, ownObject},
		// Friends (#236, docs/contracts/friends/): gated by the social
		// permission and declared social. The {userId} of a friend route
		// names the other person, never an object of theirs: only the
		// caller's own friendship is read or changed.
		{"GET /api/friends", s.handleFriends, accUser, nil, noTok, ownSelf},
		{"PUT /api/friends/sharing", s.handlePutFriendSharing, accUser, nil, noTok, ownSelf},
		{"GET /api/friends/candidates", s.handleFriendCandidates, accUser, nil, noTok, ownSelf},
		{"POST /api/friend-requests", s.handleFriendRequest, accUser, nil, noTok, ownSelf},
		{"POST /api/friend-requests/{id}/accept", s.handleAcceptFriendRequest, accUser, nil, noTok, ownObject},
		{"DELETE /api/friend-requests/{id}", s.handleDeleteFriendRequest, accUser, nil, noTok, ownObject},
		{"DELETE /api/friends/{userId}", s.handleUnfriend, accUser, nil, noTok, ownSelf},
		{"PUT /api/friends/{userId}/mute", s.handleMuteFriend, accUser, nil, noTok, ownSelf},
		{"POST /api/friends/{userId}/nudges", s.handleNudgeFriend, accUser, nil, noTok, ownSelf},
		{"GET /api/friends/nudges", s.handleFriendNudges, accUser, nil, noTok, ownSelf},
		{"POST /api/friends/nudges/{id}/seen", s.handleSeeFriendNudge, accUser, nil, noTok, ownObject},
		{"PUT /api/friends/{userId}/goal", s.handlePutFriendGoal, accUser, nil, noTok, ownSelf},
		{"DELETE /api/friends/{userId}/goal", s.handleEndFriendGoal, accUser, nil, noTok, ownSelf},
		// Profiles (#364, docs/contracts/profiles/): the caller's own profile
		// and audience table (ownSelf), and another person's profile, open
		// only to people linked to them (gated by social, declared social).
		{"GET /api/profile", s.handleGetProfile, accUser, nil, noTok, ownSelf},
		{"PUT /api/profile", s.handlePutProfile, accUser, nil, noTok, ownSelf},
		{"PUT /api/profile/privacy", s.handlePutProfilePrivacy, accUser, nil, noTok, ownSelf},
		{"GET /api/profile/preview", s.handleProfilePreview, accUser, nil, noTok, ownSelf},
		{"GET /api/people/{id}", s.handleGetPerson, accUser, nil, noTok, ownShared},
		{"GET /api/admin/reports", s.handleAdminReports, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/reports/{id}/actions", s.handleAdminReportAction, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/groups/{id}/reports", s.handleGroupReports, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/reports/{reportId}/actions", s.handleGroupReportAction, accGroupAdmin, nil, noTok, ownGroup},
		// Shared decks (#142, docs/contracts/shared-decks/): what others
		// shared is seen by design (ownShared) within #329's guard; publishing
		// names the caller's workspace; unpublishing the caller's own deck; the
		// admin's approval queue and takedown.
		{"GET /api/shared-decks", s.handleListSharedDecks, accUser, nil, noTok, ownShared},
		{"POST /api/shared-decks", s.handlePublishSharedDeck, accUser, nil, noTok, ownWorkspace},
		{"POST /api/shared-decks/file", s.handleResolveDeckFile, accUser, nil, noTok, ownServer},
		{"GET /api/shared-decks/{id}", s.handleGetSharedDeck, accUser, nil, noTok, ownShared},
		{"POST /api/shared-decks/{id}/import", s.handleImportSharedDeck, accUser, nil, noTok, ownShared},
		{"GET /api/shared-decks/{id}/file", s.handleSharedDeckFile, accUser, nil, noTok, ownShared},
		{"DELETE /api/shared-decks/{id}", s.handleDeleteSharedDeck, accUser, nil, noTok, ownObject},
		// Ratings and comments on shared decks (#336): only importers rate and comment.
		{"PUT /api/shared-decks/{id}/rating", s.handleRateSharedDeck, accUser, nil, noTok, ownShared},
		{"DELETE /api/shared-decks/{id}/rating", s.handleUnrateSharedDeck, accUser, nil, noTok, ownShared},
		{"GET /api/shared-decks/{id}/comments", s.handleSharedDeckComments, accUser, nil, noTok, ownShared},
		{"POST /api/shared-decks/{id}/comments", s.handleAddSharedDeckComment, accUser, nil, noTok, ownShared},
		{"PUT /api/shared-decks/{id}/comments/{commentId}", s.handleEditSharedDeckComment, accUser, nil, noTok, ownObject},
		{"DELETE /api/shared-decks/{id}/comments/{commentId}", s.handleDeleteSharedDeckComment, accUser, nil, noTok, ownObject},
		// Group challenges (#334): the group's members; numbers only.
		{"GET /api/challenges", s.handleChallenges, accUser, nil, noTok, ownSelf},
		{"POST /api/groups/{id}/challenges", s.handleCreateChallenge, accUser, nil, noTok, ownGroup},
		{"PUT /api/groups/{id}/challenge-settings", s.handlePutChallengeSettings, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/challenges/{id}", s.handleChallenge, accUser, nil, noTok, ownObject},
		{"DELETE /api/challenges/{id}", s.handleDeleteChallenge, accUser, nil, noTok, ownObject},
		{"PUT /api/challenges/{id}/me", s.handleJoinChallenge, accUser, nil, noTok, ownObject},
		{"DELETE /api/challenges/{id}/me", s.handleLeaveChallenge, accUser, nil, noTok, ownObject},
		{"POST /api/challenges/{id}/seen", s.handleChallengeSeen, accUser, nil, noTok, ownObject},
		// The weekly group board: members who opt in see each other's week; numbers only.
		{"GET /api/groups/{id}/board", s.handleGroupBoard, accUser, nil, noTok, ownGroup},
		{"PUT /api/groups/{id}/board/me", s.handlePutGroupBoard, accUser, nil, noTok, ownGroup},
		// The Community achievements: the caller's own social counts.
		{"GET /api/milestones/community", s.handleCommunityMilestones, accUser, nil, noTok, ownSelf},
		{"GET /api/admin/shared-decks", s.handleAdminSharedDecks, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/shared-decks/settings", s.handlePutSharedDeckSettings, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/shared-decks/{id}/approve", s.handleApproveSharedDeck, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/shared-decks/{id}", s.handleAdminDeleteSharedDeck, accAdmin, nil, noTok, ownAdmin},
		// Dictionary corrections of the group's scope (#333): its group admins.
		{"GET /api/groups/{id}/corrections", s.handleGroupCorrections, accGroupAdmin, nil, noTok, ownGroup},
		{"POST /api/groups/{id}/corrections/{correctionId}/decision", s.handleGroupCorrectionDecision, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/groups/{id}/corrections/export", s.handleGroupCorrectionExport, accGroupAdmin, nil, noTok, ownGroup},
		// Profile pictures (#189): any signed-in user of the server sees a
		// picture, only its owner (or an administrator) changes it; no tokens.
		{"POST /api/account/avatar", s.handleUploadAvatar, accUser, nil, noTok, ownSelf},
		{"DELETE /api/account/avatar", s.handleRemoveAvatar, accUser, nil, noTok, ownSelf},
		{"GET /api/avatars/{user}/{hash}", s.handleGetAvatar, accUser, nil, noTok, ownShared},
		{"DELETE /api/admin/users/{id}/avatar", s.handleAdminRemoveAvatar, accAdmin, nil, noTok, ownAdmin},
		// Shared mnemonics and notes (#332, docs/contracts/shared-notes/):
		// gated by shareNotes; the list, publishing and voting are declared
		// social. {id} of a shared-notes route is a note the caller sees (vote)
		// or their own (edit, withdraw).
		{"GET /api/entries/{id}/shared-notes", s.handleSharedNotes, accUser, nil, noTok, ownSelf},
		{"GET /api/shared-notes", s.handleNotesForWords, accUser, nil, noTok, ownWorkspace},
		{"POST /api/entries/{id}/shared-notes", s.handlePublishSharedNote, accUser, nil, noTok, ownSelf},
		{"PUT /api/shared-notes/{id}", s.handleUpdateSharedNote, accUser, nil, noTok, ownObject},
		{"DELETE /api/shared-notes/{id}", s.handleWithdrawSharedNote, accUser, nil, noTok, ownObject},
		{"PUT /api/shared-notes/{id}/vote", s.handleVoteSharedNote, accUser, nil, noTok, ownObject},
		// Dictionary corrections (#333, docs/contracts/corrections/): anyone
		// signed in suggests; the scope's reviewers decide (the admin and group
		// rows below). {id} of DELETE is the caller's own waiting suggestion.
		{"POST /api/entries/{id}/corrections", s.handleSuggestCorrection, accUser, nil, noTok, ownSelf},
		{"GET /api/corrections/mine", s.handleMyCorrections, accUser, nil, noTok, ownSelf},
		{"DELETE /api/corrections/{id}", s.handleWithdrawCorrection, accUser, nil, noTok, ownObject},
		// Dictionary corrections of the server scope (#333): server admins.
		{"GET /api/admin/corrections", s.handleAdminCorrections, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/corrections/{id}/decision", s.handleAdminCorrectionDecision, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/corrections/export", s.handleAdminCorrectionExport, accAdmin, nil, noTok, ownAdmin},
		// Follow-up questions about corrections (#298): the same routes for an entry's review and a conversation.
		// Journal sharing (#59, docs/contracts/journal-sharing/): gated by
		// shareJournal and declared social. The entry routes take the
		// caller's ?workspace= like every journal route; {id} of a shared
		// route is the share, seen only by its owner and its audience.
		{"GET /api/journal/entries/{id}/share", s.handleGetEntryShare, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/entries/{id}/share", s.handlePutEntryShare, accUser, nil, noTok, ownObject},
		{"DELETE /api/journal/entries/{id}/share", s.handleDeleteEntryShare, accUser, nil, noTok, ownObject},
		{"GET /api/journal/shared", s.handleSharedJournal, accUser, nil, noTok, ownSelf},
		{"GET /api/journal/shared/{id}", s.handleSharedEntry, accUser, nil, noTok, ownObject},
		{"POST /api/journal/shared/{id}/comments", s.handleShareComment, accUser, nil, noTok, ownObject},
		{"POST /api/journal/shared/{id}/corrections", s.handleShareCorrection, accUser, nil, noTok, ownObject},
		{"PUT /api/journal/shared/{id}/corrections/{commentId}", s.handleDecideCorrection, accUser, nil, noTok, ownObject},
		{"DELETE /api/journal/shared/{id}/comments/{commentId}", s.handleDeleteShareComment, accUser, nil, noTok, ownObject},
		{"GET /api/journal/shared/notices", s.handleShareNotices, accUser, nil, noTok, ownSelf},
		{"POST /api/journal/shared/notices/seen", s.handleSeeShareNotices, accUser, nil, noTok, ownSelf},
		// The shared reading library (#322, docs/contracts/library-sharing/):
		// gated by shareTexts and declared social. {id} of a books route is the
		// caller's own book; of a shared route, a book shared with the caller.
		{"GET /api/library/books/{id}/share", s.handleGetBookShare, accUser, nil, noTok, ownObject},
		{"PUT /api/library/books/{id}/share", s.handlePutBookShare, accUser, nil, noTok, ownObject},
		{"DELETE /api/library/books/{id}/share", s.handleDeleteBookShare, accUser, nil, noTok, ownObject},
		{"GET /api/library/shared", s.handleSharedBooks, accUser, nil, noTok, ownSelf},
		{"POST /api/library/shared/{id}/open", s.handleOpenSharedBook, accUser, nil, noTok, ownObject},
		{"GET /api/library/books/{id}/shared-highlights", s.handleSharedHighlights, accUser, nil, noTok, ownObject},
		{"PUT /api/library/books/{id}/shared-highlights", s.handleShowSharedHighlights, accUser, nil, noTok, ownObject},
	}
}
