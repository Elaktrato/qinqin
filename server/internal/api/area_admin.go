package api

import (
	"qinqin/internal/doctor"
	"qinqin/internal/offsite"
)

// adminAPI is the server administration area: users, settings, invites and registrations, health,
// storage, the activity log, backups (the server's and each user's own), off-site copies, updates,
// maintenance and permissions (#417). It embeds the server for the state the areas share and owns
// its routes.
type adminAPI struct {
	*server
	backups   backupState     // in-flight exports, restores and server backups
	storage   storageState    // the last storage report and the running scan (#310)
	overview  overviewState   // the user overview's activity cache (#315)
	health    healthState     // the health checks and the repairs running (#309)
	packRoots []string        // the seed roots the health checks read (WithPackRoots)
	doctorSet doctor.Settings // the configuration the health checks read (WithDoctorSettings)
	apply     applyState      // the deployment provider, the image and the reseed (#153, #155)
	firstSeed firstSeedState  // the first start's language choice (Setup, WithFirstSeeder)
	offsite   *offsite.Runner // off-site backups and restore tests (#233); set by newServer
}

// routes is the area's part of the route table (server.routes).
func (s *adminAPI) routes() []route {
	return []route{
		// Maintenance mode (#340, docs/contracts/maintenance/): the public
		// status the banner shows, and the administrator's switch.
		{"GET /api/maintenance", s.handleGetMaintenance, accPublic, nil, noTok, ownServer},
		{"GET /api/admin/maintenance", s.handleGetAdminMaintenance, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/maintenance", s.handlePutAdminMaintenance, accAdmin, nil, noTok, ownAdmin},
		// Branding and legal pages (#339, docs/contracts/branding/): what
		// the sign-in page and every client read before anyone signs in, and
		// the administrator's settings.
		{"GET /api/branding", s.handleGetBranding, accPublic, nil, noTok, ownServer},
		{"GET /api/branding/logo", s.handleGetBrandingLogo, accPublic, nil, noTok, ownServer},
		{"GET /api/legal/{kind}", s.handleGetLegalPage, accPublic, nil, noTok, ownServer},
		{"GET /api/admin/branding", s.handleGetAdminBranding, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/branding", s.handlePatchAdminBranding, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/branding/logo", s.handleUploadBrandingLogo, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/branding/logo", s.handleRemoveBrandingLogo, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/legal/{kind}", s.handlePutLegalPage, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/update", s.handleGetUpdate, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/update/settings", s.handlePatchUpdateSettings, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/update/check", s.handleCheckUpdate, accAdmin, nil, noTok, ownAdmin},
		// Applying an update through the configured deployment provider
		// (#153, #155): admin (anonymous 401, signed-in non-admin 403), no
		// access tokens; the apply also re-authenticates.
		{"GET /api/admin/update/apply", s.handleGetUpdateApply, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/update/apply", s.handleApplyUpdate, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/update/provider/test", s.handleTestUpdateProvider, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/update/seed", s.handleRunSeed, accAdminSignedIn, nil, noTok, ownAdmin},
		// The first start's languages (Setup): what the bundled packs
		// offer, and the first administrator's pick.
		{"GET /api/admin/setup/languages", s.handleGetFirstSeed, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/setup/languages", s.handleStartFirstSeed, accAdminSignedIn, nil, noTok, ownAdmin},
		// Later, one language at a time (Server admin → Packs).
		{"GET /api/admin/language-packs", s.handleGetLanguagePacks, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/language-packs/{code}", s.handleInstallLanguagePacks, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/language-packs/{code}", s.handleRemoveLanguagePacks, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/settings/auth", s.handleGetAuthSettings, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/settings/auth", s.handlePatchAuthSettings, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/settings/smtp", s.handleGetSMTP, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/settings/smtp", s.handlePutSMTP, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/settings/smtp", s.handleDeleteSMTP, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/settings/smtp/test", s.handleTestSMTP, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/auth/invite/check", s.handleCheckInvite, accPublic, nil, noTok, ownTicket},
		{"POST /api/admin/invites", s.handleCreateInvite, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/invites", s.handleListInvites, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/invites/{id}", s.handleRevokeInvite, accAdmin, nil, noTok, ownAdmin},
		// The registration approval queue (#321).
		{"GET /api/admin/registrations", s.handleListRegistrations, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/registrations/{id}/approve", s.handleApproveRegistration, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/registrations/{id}/deny", s.handleDenyRegistration, accAdmin, nil, noTok, ownAdmin},
		// The inactive account policy (#341): settings, the dry run, exemptions.
		{"GET /api/admin/inactivity", s.handleAdminInactivity, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/inactivity", s.handleAdminSaveInactivity, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/inactivity/preview", s.handleAdminInactivityPreview, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/users/{id}/inactivity-exempt", s.handleAdminInactivityExempt, accAdmin, nil, noTok, ownAdmin},
		// Permissions per group (#319, docs/contracts/group-permissions/): the
		// caller's own decisions, the server defaults and a group's values
		// (server admin), and a group admin's narrowing.
		{"GET /api/account/permissions", s.handleMyPermissions, accUser, nil, noTok, ownSelf},
		{"GET /api/admin/permissions", s.handleAdminGetPermissions, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/permissions", s.handleAdminPutPermissions, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/groups/{id}/permissions", s.handleAdminGetGroupPermissions, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/groups/{id}/permissions", s.handleAdminPutGroupPermissions, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/groups/{id}/permissions", s.handleGroupPermissions, accGroupAdmin, nil, noTok, ownGroup},
		// The server dashboard (#338, docs/contracts/dashboard/): totals only.
		{"GET /api/admin/dashboard", s.handleAdminDashboard, accAdminSignedIn, nil, noTok, ownAdmin},
		// The user overview (#315, docs/contracts/user-overview/): numbers only.
		{"GET /api/groups/{id}/overview", s.handleGroupOverview, accGroupAdmin, nil, noTok, ownGroup},
		// A group's dashboard (#382): the group's totals for its admins.
		{"GET /api/groups/{id}/dashboard", s.handleGroupDashboard, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/admin/user-overview", s.handleAdminUserOverview, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/admin/user-overview/{id}", s.handleAdminUserOverviewDetail, accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/groups/{id}/permissions", s.handlePutGroupPermissions, accGroupAdmin, nil, noTok, ownGroup},
		{"GET /api/admin/users", s.handleAdminListUsers, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/users", s.handleAdminCreateUser, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/users/{id}", s.handleAdminGetUser, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/users/{id}", s.handleAdminPatchUser, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/users/{id}/sessions/revoke", s.handleAdminRevokeSessions, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/users/bulk/preview", s.handleAdminBulkPreview, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/users/bulk", s.handleAdminBulk, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/users/{id}/mfa/reset", s.handleAdminResetMFA, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/users/{id}/deletion-preview", s.handleAdminDeletionPreview, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/users/{id}", s.handleAdminDeleteUser, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/audit", s.handleAdminAudit, accAdmin, nil, noTok, ownAdmin},
		// Problem reports (docs/contracts/problem-reports/): the inbox, its Markdown export and the reader keys.
		{"GET /api/admin/problem-reports", s.handleAdminProblemReports, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/problem-reports/export", s.handleAdminExportProblemReports, accAdmin, nil, noTok, ownAdmin},
		{"PATCH /api/admin/problem-reports/{id}", s.handleAdminPatchProblemReport, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/problem-reports/{id}", s.handleAdminDeleteProblemReport, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/problem-reports/keys", s.handleAdminProblemReportKeys, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/problem-reports/keys", s.handleAdminCreateProblemReportKey, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/problem-reports/keys/{id}", s.handleAdminRevokeProblemReportKey, accAdmin, nil, noTok, ownAdmin},
		// Storage overview (#310, docs/contracts/storage/): sizes and counts
		// only, never a file's content or name; admin (anonymous 401,
		// signed-in non-admin 403), no access tokens.
		{"GET /api/admin/storage", s.handleAdminStorage, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/storage/refresh", s.handleAdminStorageRefresh, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/admin/storage/users", s.handleAdminStorageUsers, accAdminSignedIn, nil, noTok, ownAdmin},
		{"DELETE /api/admin/storage/users/{id}/ai-audio", s.handleAdminClearAIAudio, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/storage/backups/prune", s.handleAdminPruneBackups, accAdminSignedIn, nil, noTok, ownAdmin},
		// Admin-provided AI with monthly budgets (#342, docs/contracts/ai-server/).
		{"GET /api/admin/ai/server", s.handleGetServerAI, accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/ai/server", s.handlePutServerAI, accAdminSignedIn, nil, noTok, ownAdmin},
		{"DELETE /api/admin/ai/server", s.handleDeleteServerAI, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/admin/ai/budgets", s.handleAdminAIBudgets, accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/ai/budgets/server", s.handleAdminPutAIBudget("server"), accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/ai/budgets/total", s.handleAdminPutAIBudget("total"), accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/ai/budgets/groups/{id}", s.handleAdminPutAIBudget("group"), accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/ai/budgets/users/{id}", s.handleAdminPutAIBudget("user"), accAdminSignedIn, nil, noTok, ownAdmin},
		// Storage quotas, the file browser and orphaned files (#317, docs/contracts/storage/quotas.json).
		{"GET /api/admin/storage/quotas", s.handleAdminStorageQuotas, accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/storage/quotas/server", s.handleAdminPutStorageQuota("server"), accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/storage/quotas/groups/{id}", s.handleAdminPutStorageQuota("group"), accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/storage/quotas/users/{id}", s.handleAdminPutStorageQuota("user"), accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/admin/storage/files", s.handleAdminStorageFiles, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/admin/storage/orphans", s.handleAdminStorageOrphans, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/storage/orphans/remove", s.handleAdminRemoveStorageOrphans, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/account/storage", s.handleMyStorage, accUser, nil, noTok, ownSelf},
		// Health checks (#309, docs/contracts/health/): qinqin doctor's quick
		// checks and its safe repairs; admin (anonymous 401, signed-in
		// non-admin 403), no access tokens.
		{"GET /api/admin/health", s.handleAdminHealth, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/health/repair", s.handleAdminHealthRepair, accAdminSignedIn, nil, noTok, ownAdmin},
		{"GET /api/admin/offsite-backup", s.handleGetOffsite, accAdminSignedIn, nil, noTok, ownAdmin},
		{"PUT /api/admin/offsite-backup", s.handlePutOffsite, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/offsite-backup/key", s.handleOffsiteKey, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/offsite-backup/run", s.handleOffsiteRun, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/offsite-backup/restore-test", s.handleOffsiteRestoreTest, accAdminSignedIn, nil, noTok, ownAdmin},
		{"POST /api/admin/backup", s.handleAdminBackupStart, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/backup/{ticket}", s.handleAdminBackupDownload, accPublic, nil, noTok, ownTicket},
		// The ticket routes are unauthenticated by design: the single-use
		// ticket in the path is the credential, and anything but a live
		// ticket is a 404 (a browser navigation cannot send a bearer token).
		{"POST /api/account/export", s.handleExportStart, accSession, []string{restrictionTerms}, noTok, ownSelf},
		{"GET /api/account/export/{ticket}", s.handleExportDownload, accPublic, nil, noTok, ownTicket},
		{"POST /api/account/restore", s.handleRestoreUpload, accUser, nil, noTok, ownSelf},
		{"POST /api/account/restore/safety-export", s.handleSafetyExportTicket, accUser, nil, noTok, ownSelf},
		{"GET /api/account/restore/safety-export/{ticket}", s.handleSafetyExportDownload, accPublic, nil, noTok, ownTicket},
		{"GET /api/account/restore/{token}", s.handleRestoreStatus, accUser, nil, noTok, ownObject},
		{"DELETE /api/account/restore/{token}", s.handleRestoreDiscard, accUser, nil, noTok, ownObject},
		{"POST /api/account/restore/{token}", s.handleRestoreApply, accUser, nil, noTok, ownObject},
		{"POST /api/admin/languages", s.handleRegisterLanguage, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/languages/{code}", s.handleDeleteLanguage, accAdmin, nil, noTok, ownAdmin},
		{"GET /api/admin/languages/usage", s.handleLanguageUsage, accAdmin, nil, noTok, ownAdmin},
	}
}
