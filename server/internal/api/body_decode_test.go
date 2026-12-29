package api_test

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/problemreports"
)

// One request-body decoder (#411): every route that reads a JSON body reads
// it with decodeBody, so its errors answer alike everywhere. For each such
// route, its documented body still decodes; the same body with an unknown
// member is 400 bad_request "Malformed request body." (except the rulings
// below, which keep unknown members); a body over the route's cap is 413
// too_large. The documented body is sent last, and only "decodes" is
// checked of it (not 413, not the malformed answer): its values may fail
// the route's own checks later (a wrong password, an id of nothing).

type bodyCase struct {
	pattern string
	path    string // "" = the pattern's path; {name} are the authz world's ids
	as      string // "bob" (default), "alice", "admin" or "anon"
	body    string
	lenient bool // a ruling: unknown members are kept
	big     int  // the oversized body's size; 0 = 1 MiB + 1
	// unknown is the answer to an unknown member when it is not the
	// malformed one (a ruling): "status code".
	unknown string
	// mail: the route answers mail_unavailable or email_login_unavailable
	// before it reads the body, so it runs on a server with mail set up
	// (and sign-in by emailed code switched on) as its administrator.
	mail bool
}

const (
	malformedMessage = "Malformed request body."
	reauthBody       = `"currentPassword":"wrong-password-1","code":"000000"`
)

var bodyCases = []bodyCase{
	// Account (bob's own objects).
	{pattern: "DELETE /api/account", body: `{"password":"wrong-password-1","confirm":"bob","code":"000000"}`},
	{pattern: "POST /api/account/terms", body: `{"version":1}`},
	{pattern: "DELETE /api/account/mfa/totp", body: `{"password":"wrong-password-1","code":"000000"}`},
	{pattern: "DELETE /api/account/oidc/links/{id}", path: "/api/account/oidc/links/{link}", body: `{"password":"wrong-password-1"}`},
	{pattern: "DELETE /api/account/passkeys/{id}", path: "/api/account/passkeys/{pk}", body: `{"password":"wrong-password-1"}`},
	{pattern: "PATCH /api/account/passkeys/{id}", path: "/api/account/passkeys/{pk}", body: `{"name":"Laptop"}`},
	{pattern: "POST /api/account/default-decks/done", body: `{"workspaceId":{wsB},"key":"hsk-1"}`},
	{pattern: "POST /api/account/email/verify", body: `{"code":"000000"}`},
	{pattern: "POST /api/account/mfa/email", body: `{"enabled":false,"password":"wrong-password-1"}`},
	{pattern: "POST /api/account/mfa/email/confirm", body: `{"code":"000000"}`},
	{pattern: "POST /api/account/mfa/recovery-codes", body: `{"password":"wrong-password-1","code":"000000"}`},
	{pattern: "POST /api/account/mfa/totp/confirm", body: `{"code":"000000"}`},
	{pattern: "POST /api/account/mfa/totp/setup", body: `{"password":"wrong-password-1"}`},
	{pattern: "POST /api/account/oidc/{slug}/link", path: "/api/account/oidc/none/link", body: `{"password":"wrong-password-1"}`},
	{pattern: "POST /api/account/passkeys/confirm/finish", body: `{"ceremony":"x","credential":{"id":"x","type":"public-key"}}`},
	{pattern: "POST /api/account/passkeys/register/begin", body: `{"name":"Laptop","password":"wrong-password-1"}`},
	{pattern: "POST /api/account/passkeys/register/finish", body: `{"ceremony":"x","credential":{"id":"x","type":"public-key"}}`},
	{pattern: "POST /api/account/password", body: `{"currentPassword":"wrong-password-1","newPassword":"Another-pass-2-bob","signOutOthers":false}`},
	{pattern: "POST /api/account/restore/{token}", path: "/api/account/restore/{restore}", body: `{"confirm":"bob","password":"wrong-password-1","unresolved":"drop"}`},
	{pattern: "POST /api/account/sessions/revoke", body: `{"scope":"nothing"}`},
	{pattern: "POST /api/account/tokens", body: `{"name":"walk","scope":"read","expiresInDays":30,"currentPassword":"wrong-password-1"}`},
	{pattern: "PUT /api/account/email", body: `{"email":"bob@example.org","currentPassword":"wrong-password-1"}`},

	// Sign-in, registration, resets (anonymous).
	{pattern: "POST /api/auth/email-change/cancel", as: "anon", body: `{"token":"x"}`},
	{pattern: "POST /api/auth/email-change/confirm", as: "anon", body: `{"token":"x"}`},
	{pattern: "POST /api/auth/email-login/start", as: "anon", mail: true, body: `{"login":"nobody"}`},
	{pattern: "POST /api/auth/email-login/verify", as: "anon", mail: true, body: `{"challenge":"x","code":"000000"}`},
	{pattern: "POST /api/auth/invite/check", as: "anon", body: `{"invite":"x"}`},
	{pattern: "POST /api/auth/login", as: "anon", body: `{"username":"nobody","password":"wrong-password-1"}`},
	{pattern: "POST /api/auth/login/mfa", as: "anon", body: `{"challenge":"x","method":"totp","code":"000000"}`},
	{pattern: "POST /api/auth/login/mfa/email", as: "anon", body: `{"challenge":"x"}`},
	{pattern: "POST /api/auth/login/mfa/passkey/begin", as: "anon", body: `{"challenge":"x"}`},
	{pattern: "POST /api/auth/login/mfa/passkey/finish", as: "anon", body: `{"challenge":"x","ceremony":"x","credential":{"id":"x"}}`},
	{pattern: "POST /api/auth/oidc/complete", as: "anon", body: `{"handoff":"x","binding":"x"}`},
	{pattern: "POST /api/auth/oidc/{slug}/start", path: "/api/auth/oidc/none/start", as: "anon", body: `{"return":"web"}`},
	{pattern: "POST /api/auth/passkey/finish", as: "anon", body: `{"ceremony":"x","credential":{"id":"x"}}`},
	{pattern: "POST /api/auth/register", as: "anon", body: `{"username":"x","password":"short"}`},
	{pattern: "POST /api/auth/reset", as: "anon", body: `{"token":"x","password":"Another-pass-2-x"}`},
	{pattern: "POST /api/auth/reset-request", as: "anon", mail: true, body: `{"login":"nobody"}`},
	{pattern: "POST /api/auth/reset/check", as: "anon", body: `{"token":"x"}`},

	// Administration.
	{pattern: "DELETE /api/admin/dictionaries/{id}", path: "/api/admin/dictionaries/999999", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/groups/{id}", path: "/api/admin/groups/{grpA}", as: "admin", body: `{"confirm":"no",` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/groups/{id}/members/{userId}", path: "/api/admin/groups/{grpA}/members/{bobID}", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/languages/{code}", path: "/api/admin/languages/xx", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/packs/{type}/{packId}", path: "/api/admin/packs/dictionary/none", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/schemes/{id}", path: "/api/admin/schemes/999999", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/sentences/{pack}", path: "/api/admin/sentences/none", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/shared-decks/{id}", path: "/api/admin/shared-decks/{shdB}", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/storage/users/{id}/ai-audio", path: "/api/admin/storage/users/{bobID}/ai-audio", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/users/{id}/avatar", path: "/api/admin/users/{bobID}/avatar", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "POST /api/admin/storage/backups/prune", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "POST /api/admin/storage/orphans/remove", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "POST /api/admin/users/{id}/sessions/revoke", path: "/api/admin/users/{bobID}/sessions/revoke", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/ai/custom-providers/{id}", path: "/api/ai/custom-providers/none", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/oidc/providers/{id}", path: "/api/admin/oidc/providers/1", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/settings/smtp", as: "admin", mail: true, body: `{` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/users/{id}", path: "/api/admin/users/{bobID}", as: "admin", body: `{"confirm":"no",` + reauthBody + `}`},
	{pattern: "PATCH /api/admin/announcements/{id}", path: "/api/admin/announcements/{annB}", as: "admin", body: `{"title":"Hello"}`},
	{pattern: "PATCH /api/admin/groups/{id}", path: "/api/admin/groups/{grpA}", as: "admin", body: `{"description":"club"}`},
	{pattern: "PATCH /api/admin/settings/auth", as: "admin", body: `{"emailCodeLogin":false,` + reauthBody + `}`},
	{pattern: "PATCH /api/admin/update/settings", as: "admin", body: `{"enabled":false}`},
	{pattern: "PATCH /api/admin/users/{id}", path: "/api/admin/users/{bobID}", as: "admin", body: `{"disabled":false}`},
	{pattern: "POST /api/admin/announcements", as: "admin", body: `{"audience":"everyone","severity":"info","lang":"en","title":"Hello","body":"Text"}`},
	{pattern: "POST /api/admin/backup", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "POST /api/admin/corrections/{id}/decision", path: "/api/admin/corrections/{corrB}/decision", as: "admin", body: `{"action":"reject","note":"no"}`},
	{pattern: "POST /api/admin/defaults/apply", as: "admin", body: `{"fields":["x"],"preview":true}`},
	{pattern: "POST /api/admin/groups", as: "admin", body: `{"name":"","description":""}`},
	{pattern: "POST /api/admin/groups/{id}/defaults/apply", path: "/api/admin/groups/{grpA}/defaults/apply", as: "admin", body: `{"fields":["x"],"preview":true}`},
	{pattern: "POST /api/admin/health/repair", as: "admin", body: `{"repair":"nothing"}`},
	{pattern: "POST /api/admin/inactivity/preview", as: "admin", body: `{"enabled":false,"warnMonths":12,"disableMonths":13,"deleteMonths":24}`},
	{pattern: "POST /api/admin/invites", as: "admin", body: `{"maxUses":1,"expiresInDays":7,"note":"walk"}`},
	{pattern: "POST /api/admin/languages", as: "admin", body: `{"code":"!"}`},
	{pattern: "POST /api/admin/offsite-backup/key", as: "admin", body: `{"passphrase":"x",` + reauthBody + `}`},
	{pattern: "POST /api/admin/offsite-backup/restore-test", as: "admin", body: `{"passphrase":"x"}`},
	{pattern: "POST /api/admin/oidc/providers", as: "admin", body: `{"slug":"x","name":"x",` + reauthBody + `}`},
	{pattern: "POST /api/admin/packs/staged/{token}", path: "/api/admin/packs/staged/none", as: "admin", body: `{"license":"CC0-1.0"}`},
	{pattern: "POST /api/admin/registrations/{id}/approve", path: "/api/admin/registrations/999999/approve", as: "admin", body: `{"groupIds":[],"message":""}`},
	{pattern: "POST /api/admin/registrations/{id}/deny", path: "/api/admin/registrations/999999/deny", as: "admin", body: `{"message":""}`},
	{pattern: "POST /api/admin/reports/{id}/actions", path: "/api/admin/reports/{repB}/actions", as: "admin", body: `{"action":"none","message":""}`},
	{pattern: "POST /api/admin/settings/smtp/test", as: "admin", mail: true, body: `{"to":"root@example.org"}`},
	{pattern: "POST /api/admin/update/apply", as: "admin", body: `{"target":"none","confirm":false,` + reauthBody + `}`},
	{pattern: "POST /api/admin/users", as: "admin", body: `{"username":"","password":"","admin":false}`},
	{pattern: "POST /api/admin/users/bulk", as: "admin", body: `{"scope":{"userIds":[]},"signOut":true,` + reauthBody + `}`},
	{pattern: "POST /api/admin/users/bulk/preview", as: "admin", body: `{"scope":{"userIds":[]}}`},
	{pattern: "POST /api/admin/users/{id}/mfa/reset", path: "/api/admin/users/{bobID}/mfa/reset", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "POST /api/admin/users/{id}/reset-link", path: "/api/admin/users/{bobID}/reset-link", as: "admin", body: `{"expiresInHours":24,` + reauthBody + `}`},
	{pattern: "PUT /api/admin/defaults", as: "admin", body: `{"profile":{"version":1}}`},
	{pattern: "PUT /api/admin/groups/{id}/defaults", path: "/api/admin/groups/{grpA}/defaults", as: "admin", body: `{"profile":{"version":1}}`},
	{pattern: "PUT /api/admin/groups/{id}/members/{userId}", path: "/api/admin/groups/{grpA}/members/{bobID}", as: "admin", body: `{"role":"none"}`},
	{pattern: "PUT /api/admin/groups/{id}/permissions", path: "/api/admin/groups/{grpA}/permissions", as: "admin", body: `{"values":{}}`},
	{pattern: "PUT /api/admin/inactivity", as: "admin", body: `{"enabled":false,"warnMonths":12,"disableMonths":13,"deleteMonths":24,` + reauthBody + `}`},
	{pattern: "PUT /api/admin/maintenance", as: "admin", body: `{"active":false}`},
	{pattern: "PATCH /api/admin/branding", as: "admin", body: `{"name":"x"}`},
	{pattern: "PUT /api/admin/legal/{kind}", path: "/api/admin/legal/imprint", as: "admin", body: `{"translations":[]}`, big: 4<<20 + 1},
	{pattern: "PUT /api/admin/offsite-backup", as: "admin", body: `{"enabled":false,` + reauthBody + `}`},
	{pattern: "PUT /api/admin/oidc/providers/{id}", path: "/api/admin/oidc/providers/1", as: "admin", body: `{"name":"x",` + reauthBody + `}`},
	{pattern: "PUT /api/admin/permissions", as: "admin", body: `{"defaults":{}}`},
	{pattern: "PUT /api/admin/settings/smtp", as: "admin", mail: true, body: `{"host":"","port":587,` + reauthBody + `}`},
	{pattern: "PUT /api/admin/shared-decks/settings", as: "admin", body: `{"requireApproval":false}`},
	{pattern: "PUT /api/admin/storage/quotas/groups/{id}", path: "/api/admin/storage/quotas/groups/{grpA}", as: "admin", body: `{"limits":{}}`},
	{pattern: "PUT /api/admin/storage/quotas/server", as: "admin", body: `{"limits":{}}`},
	{pattern: "PUT /api/admin/ai/budgets/server", as: "admin", body: `{"limits":{}}`},
	{pattern: "PUT /api/admin/ai/budgets/total", as: "admin", body: `{"limits":{}}`},
	{pattern: "PUT /api/admin/ai/budgets/groups/{id}", path: "/api/admin/ai/budgets/groups/{grpA}", as: "admin", body: `{"limits":{}}`},
	{pattern: "PUT /api/admin/ai/budgets/users/{id}", path: "/api/admin/ai/budgets/users/{bobID}", as: "admin", body: `{"limits":{}}`},
	{pattern: "PUT /api/admin/ai/server", as: "admin", body: `{"provider":"anthropic","key":"","model":"",` + reauthBody + `}`},
	{pattern: "DELETE /api/admin/ai/server", as: "admin", body: `{` + reauthBody + `}`},
	{pattern: "PUT /api/admin/storage/quotas/users/{id}", path: "/api/admin/storage/quotas/users/{bobID}", as: "admin", body: `{"limits":{}}`},
	{pattern: "PUT /api/admin/users/{id}/inactivity-exempt", path: "/api/admin/users/{bobID}/inactivity-exempt", as: "admin", body: `{"exempt":false}`},
	{pattern: "PATCH /api/ai/custom-providers/{id}", path: "/api/ai/custom-providers/none", as: "admin", body: `{"defaultModel":"m"}`,
		unknown: "422 invalid_endpoint"},
	{pattern: "POST /api/ai/custom-providers", as: "admin", body: `{"name":"","baseUrl":"","defaultModel":"","vision":false,"keyRequired":false,"structured":"none"}`},

	// Groups (bob administers grpB).
	{pattern: "PATCH /api/groups/{id}", path: "/api/groups/{grpB}", body: `{"description":"club"}`},
	{pattern: "PATCH /api/groups/{id}/announcements/{announcementId}", path: "/api/groups/{grpB}/announcements/999999", body: `{"title":"Hello"}`},
	{pattern: "PATCH /api/groups/{id}/assignments/{assignmentId}", path: "/api/groups/{grpB}/assignments/{asgB}", body: `{"note":"read"}`},
	{pattern: "POST /api/groups/join", body: `{"invite":"x"}`},
	{pattern: "POST /api/groups/join/check", body: `{"invite":"x"}`},
	{pattern: "POST /api/groups/{id}/announcements", path: "/api/groups/{grpB}/announcements", body: `{"severity":"info","lang":"en","title":"","body":""}`},
	{pattern: "POST /api/groups/{id}/assignments", path: "/api/groups/{grpB}/assignments", body: `{"kind":"none","target":"","note":"","dueDate":null}`},
	{pattern: "POST /api/groups/{id}/challenges", path: "/api/groups/{grpB}/challenges", body: `{"name":"","start":"","end":""}`},
	{pattern: "POST /api/groups/{id}/corrections/{correctionId}/decision", path: "/api/groups/{grpB}/corrections/{corrB}/decision", body: `{"action":"reject","note":""}`},
	{pattern: "POST /api/groups/{id}/defaults/apply", path: "/api/groups/{grpB}/defaults/apply", body: `{"fields":["x"],"preview":true}`},
	{pattern: "POST /api/groups/{id}/invites", path: "/api/groups/{grpB}/invites", body: `{"maxUses":0,"note":""}`},
	{pattern: "POST /api/groups/{id}/members", path: "/api/groups/{grpB}/members", body: `{"username":""}`},
	{pattern: "POST /api/groups/{id}/reports/{reportId}/actions", path: "/api/groups/{grpB}/reports/{repB}/actions", body: `{"action":"none","message":""}`},
	{pattern: "PUT /api/groups/{id}/activity/reaction", path: "/api/groups/{grpB}/activity/reaction", body: `{"userId":{aliceID},"item":"none","reacted":true}`},
	{pattern: "PUT /api/groups/{id}/assignments/{assignmentId}/done", path: "/api/groups/{grpB}/assignments/{asgB}/done", body: `{"done":true}`},
	{pattern: "PUT /api/groups/{id}/challenge-settings", path: "/api/groups/{grpB}/challenge-settings", body: `{"membersCreate":false}`},
	{pattern: "PUT /api/groups/{id}/board/me", path: "/api/groups/{grpB}/board/me", body: `{"on":false}`},
	{pattern: "PUT /api/groups/{id}/defaults", path: "/api/groups/{grpB}/defaults", body: `{"profile":{"version":1}}`},
	{pattern: "PUT /api/groups/{id}/permissions", path: "/api/groups/{grpB}/permissions", body: `{"narrowed":{}}`},
	{pattern: "POST /api/challenges/{id}/seen", path: "/api/challenges/{chB}/seen", body: `{"notice":"none"}`},
	{pattern: "PUT /api/challenges/{id}/me", path: "/api/challenges/{chB}/me", body: `{"kind":"none","workspaceId":{wsB}}`},

	// Social.
	{pattern: "PUT /api/profile", body: `{"name":"","about":"","tint":null,"languages":[]}`},
	{pattern: "PUT /api/profile/privacy", body: `{"about":"me","streak":"me","goal":"me","week":"me","course":"me","shared":"me","groupRequests":true}`},
	{pattern: "POST /api/notifications/read", body: `{"ids":[1]}`},
	{pattern: "POST /api/friend-requests", body: `{"name":"nobody"}`},
	{pattern: "POST /api/friends/{userId}/nudges", path: "/api/friends/{aliceID}/nudges", body: `{"kind":"none"}`},
	{pattern: "PUT /api/friends/sharing", body: `{"streak":true}`},
	{pattern: "PUT /api/friends/{userId}/goal", path: "/api/friends/{aliceID}/goal", body: `{"minutes":10}`},
	{pattern: "PUT /api/friends/{userId}/mute", path: "/api/friends/{aliceID}/mute", body: `{"muted":false}`},
	{pattern: "PUT /api/activity/sharing", body: `{"kinds":{}}`},
	{pattern: "POST /api/safety/blocks", body: `{"userId":0}`},
	{pattern: "POST /api/safety/reports", body: `{"target":{"kind":"none"},"reason":"none"}`},
	{pattern: "POST /api/entries/{id}/corrections", path: "/api/entries/{entry}/corrections", body: `{"kind":"none","reason":""}`},
	{pattern: "POST /api/entries/{id}/shared-notes", path: "/api/entries/{entry}/shared-notes", body: `{"text":"","language":"zh"}`},
	{pattern: "PUT /api/shared-notes/{id}", path: "/api/shared-notes/{noteB}", body: `{"text":"","language":"zh"}`},
	{pattern: "PUT /api/shared-notes/{id}/vote", path: "/api/shared-notes/{noteB}/vote", body: `{"voted":false}`},
	{pattern: "POST /api/shared-decks", body: `{"workspaceId":{wsB},"deckId":"none","name":""}`},
	{pattern: "POST /api/shared-decks/{id}/comments", path: "/api/shared-decks/{shdB}/comments", body: `{"text":""}`},
	{pattern: "PUT /api/shared-decks/{id}/comments/{commentId}", path: "/api/shared-decks/{shdB}/comments/{cmtB}", body: `{"text":""}`},
	{pattern: "PUT /api/shared-decks/{id}/rating", path: "/api/shared-decks/{shdB}/rating", body: `{"stars":0}`},
	{pattern: "POST /api/journal/shared/notices/seen", body: `{"ids":[]}`},
	{pattern: "POST /api/journal/shared/{id}/comments", path: "/api/journal/shared/{shB}/comments", body: `{"text":""}`},
	{pattern: "POST /api/journal/shared/{id}/corrections", path: "/api/journal/shared/{shB}/corrections", body: `{"start":0,"end":0,"textHash":"","correction":""}`},
	{pattern: "PUT /api/journal/shared/{id}/corrections/{commentId}", path: "/api/journal/shared/{shB}/corrections/{shcB}", body: `{"status":"none"}`},
	{pattern: "PUT /api/journal/entries/{id}/share", path: "/api/journal/entries/{jentry}/share?workspace={wsB}", body: `{"people":[],"groups":[]}`},
	{pattern: "PUT /api/library/books/{id}/share", path: "/api/library/books/{book}/share", body: `{"groups":[]}`},
	{pattern: "PUT /api/library/books/{id}/shared-highlights", path: "/api/library/books/{book}/shared-highlights", body: `{"show":false}`},
	{pattern: "POST /api/library/shared/{id}/open", path: "/api/library/shared/999999/open", body: `{"workspace":{wsB}}`},

	// Study, entries, drills.
	{pattern: "POST /api/drills/conjugation/words", body: `{"ids":[{entry}]}`},
	{pattern: "POST /api/drills/measure-words/words", body: `{"ids":[{entry}]}`},
	{pattern: "POST /api/drills/collocations/words", body: `{"ids":[{entry}]}`},
	{pattern: "POST /api/entries/bases", body: `{"ids":[{entry}],"with":["glosses"]}`},
	{pattern: "POST /api/entries/frequency-ranks", body: `{"language":"zh","ids":[{entry}]}`},
	{pattern: "POST /api/entries/{id}/examples", path: "/api/entries/{entry}/examples?workspace={wsB}", body: `{"level":"none","requestId":""}`},
	{pattern: "POST /api/entries/{id}/mnemonic", path: "/api/entries/{entry}/mnemonic", body: `{"explanationLanguage":"xx"}`},
	{pattern: "POST /api/entries/{id}/sentences", path: "/api/entries/{entry}/sentences", body: `{"hanzi":"","source":{"bookId":0,"chapter":0,"paragraph":0,"start":0,"end":0}}`},
	{pattern: "PUT /api/entries/{id}", path: "/api/entries/{entry}", body: `{"written":"","readings":[{"type":"pinyin","value":"xue2 xi2"}]}`,
		lenient: true},
	{pattern: "PUT /api/entries/{id}/sentences/{sentenceId}/translation", path: "/api/entries/{entry}/sentences/{sent}/translation", body: `{"translation":"x"}`},
	{pattern: "POST /api/study/eligibility", body: `{"ids":[{entry}]}`},
	{pattern: "POST /api/audio/resolve", body: `{"entryIds":[{entry}]}`},
	{pattern: "POST /api/images/reports", body: `{"entryId":0,"packId":"","concept":"","reason":"wrong"}`},
	{pattern: "POST /api/segment", body: `{"lang":"","text":"学习"}`},
	{pattern: "POST /api/events/batch", body: `{"events":null}`, lenient: true, big: 4<<20 + 1},
	{pattern: "POST /api/sync/push", body: `{"events":[],"rows":[]}`, lenient: true, big: 8<<20 + 1},
	{pattern: "PUT /api/features/{id}", path: "/api/features/none", body: `{"enabled":true}`},
	{pattern: "PUT /api/me/interface-language", body: `{"language":"!"}`},
	{pattern: "PUT /api/me/time-zone", body: `{"zone":"Nowhere/Nothing","ifUnset":true}`},
	{pattern: "POST /api/problem-reports", body: `{"kind":"bug","summary":"x","details":"","diagnostics":null}`, big: 32<<10 + 1},
	{pattern: "PATCH /api/admin/problem-reports/{id}", path: "/api/admin/problem-reports/999999", as: "admin", body: `{"status":"seen"}`, big: 16<<10 + 1},
	{pattern: "PATCH /api/problem-reports/reader/{id}", path: "/api/problem-reports/reader/999999", as: "reader", body: `{"status":"seen"}`, big: 16<<10 + 1},
	{pattern: "POST /api/admin/problem-reports/keys", as: "admin", body: `{"name":""}`, big: 4<<10 + 1},
	{pattern: "POST /api/client-errors", body: `{"route":"/","name":"Error","message":"","version":"1","client":"web"}`, big: 2<<10 + 1},
	{pattern: "PUT /api/reminders/facts", body: `{"workspace":{wsB},"dueNow":0}`},
	{pattern: "POST /api/push/subscriptions", body: `{"endpoint":"","keys":{"p256dh":"","auth":""},"label":""}`},
	{pattern: "POST /api/reminders/test", body: `{"channel":"none"}`},
	{pattern: "POST /api/workspaces", body: `{"language":"","name":""}`},
	{pattern: "PUT /api/workspaces/{id}", path: "/api/workspaces/{wsB}", body: `{"name":""}`},

	// AI and speech.
	{pattern: "POST /api/reader/comprehension", body: `{"language":"","level":"","text":""}`},
	{pattern: "POST /api/reader/comprehension/judge", body: `{"language":"","text":"","question":"","expected":"","quote":"","answer":""}`},
	{pattern: "POST /api/reader/explain", body: `{"language":"","sentence":""}`},
	{pattern: "POST /api/weekly/coach", body: `{"language":"","facts":[]}`},
	{pattern: "POST /api/exams/tutor", body: `{"language":"","facts":[]}`},
	{pattern: "POST /api/exam-packs/words", body: `{"language":"","words":[]}`},
	{pattern: "POST /api/reader/story", body: `{"workspaceId":0,"level":"","words":[]}`},
	{pattern: "POST /api/ai/speech", body: `{"text":"","lang":"zh","provider":"none"}`},
	{pattern: "PUT /api/ai/active", body: `{"provider":"none"}`},
	{pattern: "PUT /api/ai/keys/{provider}", path: "/api/ai/keys/none", body: `{"key":"","model":""}`},
	// The natural voice (speech/api.json: a body of at most 4 KiB, decoded strictly).
	{pattern: "POST /api/speech", body: `{"lang":"zh","text":"学校","reading":"xuéxiào","voice":"female"}`, big: 4<<10 + 1},
	// Available to install and Server admin → Speech (speech/fetch.json); the
	// id has no recipe, so nothing is fetched.
	{pattern: "POST /api/admin/packs/available/{id}", path: "/api/admin/packs/available/none", as: "admin", body: `{"license":""}`, big: 4<<10 + 1},
	{pattern: "PUT /api/admin/speech", as: "admin", body: `{"enabled":true}`, big: 4<<10 + 1},
	{pattern: "PUT /api/admin/dictionaries/default-order", as: "admin", body: `{"language":"zh","order":[]}`, big: 16<<10 + 1},
	// The first start's languages (Setup); the test server has no first
	// seeder, so nothing is installed.
	{pattern: "POST /api/admin/setup/languages", as: "admin", body: `{"languages":["zh"],"meanings":[]}`, big: 4<<10 + 1},
	// One language later (Packs); the test server has no LanguagePacks, so
	// every language is unknown.
	{pattern: "POST /api/admin/language-packs/{code}", path: "/api/admin/language-packs/zh", as: "admin", body: `{"meanings":[]}`, big: 4<<10 + 1},
	{pattern: "DELETE /api/admin/language-packs/{code}", path: "/api/admin/language-packs/zh", as: "admin", body: `{` + reauthBody + `}`},

	// Journal and translation (bob's workspace).
	{pattern: "POST /api/journal/conversations", path: "/api/journal/conversations?workspace={wsB}", body: `{"topic":"","level":"none"}`},
	{pattern: "POST /api/journal/conversations/{id}/followups/ask", path: "/api/journal/conversations/{conv}/followups/ask?workspace={wsB}", body: `{"annotationId":"","text":"","turnId":""}`},
	{pattern: "POST /api/journal/conversations/{id}/save", path: "/api/journal/conversations/{conv}/save?workspace={wsB}", body: `{"entryId":"","date":""}`},
	{pattern: "POST /api/journal/conversations/{id}/turn", path: "/api/journal/conversations/{conv}/turn?workspace={wsB}", body: `{"text":"","turnId":""}`},
	{pattern: "POST /api/journal/entries/{id}/followups/ask", path: "/api/journal/entries/{jentry}/followups/ask?workspace={wsB}", body: `{"annotationId":"","text":"","turnId":""}`},
	{pattern: "POST /api/journal/review", body: `{"workspaceId":{wsB},"entryId":"E1"}`},
	{pattern: "POST /api/journal/suggestions", body: `{"workspaceId":0}`},
	{pattern: "POST /api/journal/transcribe", body: `{"workspaceId":{wsB},"photoId":"p1","engine":"offline"}`},
	{pattern: "PUT /api/journal/conversations/{id}/followups/marks", path: "/api/journal/conversations/{conv}/followups/marks?workspace={wsB}", body: `{"annotationId":"","notMistake":true}`},
	{pattern: "PUT /api/journal/entries/{id}", path: "/api/journal/entries/{jentry}?workspace={wsB}", body: `{"date":"","title":"","text":"","source":"typed"}`},
	{pattern: "PUT /api/journal/entries/{id}/followups/marks", path: "/api/journal/entries/{jentry}/followups/marks?workspace={wsB}", body: `{"annotationId":"","notMistake":true}`},
	{pattern: "PUT /api/journal/settings", path: "/api/journal/settings?workspace={wsB}", body: `{"guidance":"","explanationLanguage":"en"}`},
	{pattern: "POST /api/translation/exercises", path: "/api/translation/exercises?workspace={wsB}", body: `{"id":"","promptKey":"","answer":"","hideRomanisation":false}`},
	{pattern: "POST /api/translation/exercises/{id}/followups/ask", path: "/api/translation/exercises/{ex}/followups/ask?workspace={wsB}", body: `{"annotationId":"","text":"","turnId":""}`},
	{pattern: "POST /api/translation/prompts/ai", path: "/api/translation/prompts/ai?workspace={wsB}", body: `{"level":"none"}`},
	{pattern: "PUT /api/translation/exercises/{id}/followups/marks", path: "/api/translation/exercises/{ex}/followups/marks?workspace={wsB}", body: `{"annotationId":"","notMistake":true}`},

	// Library.
	{pattern: "POST /api/library/books/{id}/bookmarks", path: "/api/library/books/{book}/bookmarks", body: `{"position":"","label":""}`},
	{pattern: "POST /api/library/books/{id}/highlights", path: "/api/library/books/{book}/highlights", body: `{"chapter":0,"paragraph":0,"start":0,"end":0,"text":"","color":"none"}`},
	{pattern: "POST /api/library/read-next", body: `{"workspace":{wsB},"known":[]}`, big: 2<<20 + 1},
	{pattern: "POST /api/library/feeds/read", body: `{"url":"","refresh":false}`, big: 8<<10 + 1},
	{pattern: "POST /api/library/feeds/import", body: `{"workspaceId":{wsB},"url":"","key":""}`, big: 8<<10 + 1},
	{pattern: "POST /api/library/sources/{source}/import", path: "/api/library/sources/stub/import", body: `{"sourceId":"","workspaceId":{wsB}}`},
	{pattern: "PUT /api/library/books/{id}/bookmarks/{bid}", path: "/api/library/books/{book}/bookmarks/999999", body: `{"label":""}`},
	{pattern: "PUT /api/library/books/{id}/highlights/{hid}", path: "/api/library/books/{book}/highlights/999999", body: `{"color":"none"}`},
	{pattern: "PUT /api/library/books/{id}/position", path: "/api/library/books/{book}/position", body: `{"position":"0:0"}`},
}

// decodingRoutes lists the routes whose handler reads its body with
// decodeBody or decodeJSON, directly or through a helper of the package:
// read from the package's source, so a route added later cannot be missed.
func decodingRoutes(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	calls := map[string][]string{} // function (or s.method) -> what it calls
	var routes [][2]string         // pattern, handler
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			name, recv := fd.Name.Name, ""
			if fd.Recv != nil && len(fd.Recv.List) == 1 && len(fd.Recv.List[0].Names) == 1 {
				if star, ok := fd.Recv.List[0].Type.(*ast.StarExpr); ok {
					if id, ok := star.X.(*ast.Ident); ok && apiReceivers[id.Name] {
						name, recv = "s."+name, fd.Recv.List[0].Names[0].Name
					}
				}
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					switch fn := x.Fun.(type) {
					case *ast.Ident:
						calls[name] = append(calls[name], fn.Name)
					case *ast.SelectorExpr:
						if id, ok := fn.X.(*ast.Ident); ok && recv != "" && id.Name == recv {
							calls[name] = append(calls[name], "s."+fn.Sel.Name)
						}
					}
				case *ast.CompositeLit:
					if len(x.Elts) >= 2 {
						lit, ok := x.Elts[0].(*ast.BasicLit)
						if !ok || lit.Kind != token.STRING {
							return true
						}
						pattern, err := strconv.Unquote(lit.Value)
						if err != nil || !strings.Contains(pattern, " /") {
							return true
						}
						h := x.Elts[1]
						if call, ok := h.(*ast.CallExpr); ok {
							h = call.Fun // a handler factory: s.handleAdminPutStorageQuota("server")
						}
						switch h := h.(type) {
						case *ast.SelectorExpr:
							routes = append(routes, [2]string{pattern, "s." + h.Sel.Name})
						case *ast.Ident:
							routes = append(routes, [2]string{pattern, h.Name})
						}
					}
				}
				return true
			})
		}
	}
	decodes := map[string]bool{"decodeBody": true, "decodeJSON": true}
	for changed := true; changed; {
		changed = false
		for fn, callees := range calls {
			if decodes[fn] {
				continue
			}
			for _, c := range callees {
				if decodes[c] {
					decodes[fn], changed = true, true
					break
				}
			}
		}
	}
	var out []string
	for _, r := range routes {
		if decodes[r[1]] && !slices.Contains(out, r[0]) {
			out = append(out, r[0])
		}
	}
	slices.Sort(out)
	return out
}

func TestEveryRouteDecodesItsBodyAlike(t *testing.T) {
	// The table covers exactly the routes that decode a body.
	var table []string
	for _, c := range bodyCases {
		if slices.Contains(table, c.pattern) {
			t.Errorf("%s is in bodyCases twice", c.pattern)
		}
		table = append(table, c.pattern)
	}
	decoding := decodingRoutes(t)
	if len(decoding) < 150 {
		t.Fatalf("only %d routes decode a body: the source scan is broken", len(decoding))
	}
	for _, p := range decoding {
		if !slices.Contains(table, p) {
			t.Errorf("%s decodes a JSON body and has no case in bodyCases", p)
		}
	}
	for _, p := range table {
		if !slices.Contains(decoding, p) {
			t.Errorf("bodyCases has %s, which decodes no body with decodeBody", p)
		}
	}

	w := newAuthzWorld(t)
	var aliceID int64
	if err := w.db.QueryRow(`SELECT id FROM users WHERE username = 'alice'`).Scan(&aliceID); err != nil {
		t.Fatal(err)
	}
	pairs := []string{"{aliceID}", strconv.FormatInt(aliceID, 10)}
	for k, v := range w.ids {
		pairs = append(pairs, "{"+k+"}", v)
	}
	replacer := strings.NewReplacer(pairs...)
	tokens := map[string]string{"": w.bob, "bob": w.bob, "alice": w.alice, "admin": w.admin, "anon": ""}
	// The problem reports' reader routes take a reader key (docs/contracts/problem-reports/), made by an administrator.
	var rootID int64
	if err := w.db.QueryRow(`SELECT id FROM users WHERE username = 'root'`).Scan(&rootID); err != nil {
		t.Fatal(err)
	}
	readerKey, _, err := (&problemreports.Store{DB: w.db}).CreateKey(context.Background(), rootID, "body cases")
	if err != nil {
		t.Fatal(err)
	}
	tokens["reader"] = readerKey

	mailEnv := newMailEnv(t, mailOpts{configure: true})
	if r := doJSON(t, http.MethodPatch, mailEnv.ts.URL, "/api/admin/settings/auth", mailEnv.owner,
		map[string]any{"emailCodeLogin": true, "currentPassword": "Secret-pass-1-owner"}); r.StatusCode != http.StatusOK {
		t.Fatalf("switch sign-in by emailed code on: %d %s", r.StatusCode, readAll(t, r))
	}
	mailTokens := map[string]string{"admin": mailEnv.owner, "anon": ""}

	send := func(base, method, path, tok, body string) (int, string, string) {
		resp := doRaw(t, method, base, path, tok, body)
		b := readAll(t, resp)
		var e struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		json.Unmarshal([]byte(b), &e)
		return resp.StatusCode, e.Error, e.Message
	}
	for _, c := range bodyCases {
		method, p, _ := strings.Cut(c.pattern, " ")
		path := c.path
		if path == "" {
			path = p
		}
		path = replacer.Replace(path)
		body := replacer.Replace(c.body)
		base, tok := w.url, tokens[c.as]
		if c.mail {
			base, tok = mailEnv.ts.URL, mailTokens[c.as]
		}
		if !json.Valid([]byte(body)) || !strings.HasPrefix(body, "{") {
			t.Errorf("%s: the case's body is not a JSON object: %s", c.pattern, body)
			continue
		}

		// Over the cap: 413 too_large, whatever the body.
		size := c.big
		if size == 0 {
			size = 1<<20 + 1
		}
		if status, code, _ := send(base, method, path, tok, body+strings.Repeat(" ", size)); status != http.StatusRequestEntityTooLarge || code != "too_large" {
			t.Errorf("%s %s with a body over its cap = %d %s, want 413 too_large", method, path, status, code)
		}

		// An unknown member: the one malformed answer (a ruling keeps it).
		unknown := `{"zzUnknownMember":1,` + strings.TrimPrefix(body, "{")
		if body == "{}" {
			unknown = `{"zzUnknownMember":1}`
		}
		status, code, msg := send(base, method, path, tok, unknown)
		malformed := status == http.StatusBadRequest && code == "bad_request" && msg == malformedMessage
		if c.unknown != "" {
			if got := strconv.Itoa(status) + " " + code; got != c.unknown {
				t.Errorf("%s %s with an unknown member = %s %q, want %s (its ruling)", method, path, got, msg, c.unknown)
			}
		} else if c.lenient && (malformed || status == http.StatusRequestEntityTooLarge) {
			t.Errorf("%s %s with an unknown member = %d %s %q; this route keeps unknown members", method, path, status, code, msg)
		}
		if c.unknown == "" && !c.lenient && !malformed {
			t.Errorf("%s %s with an unknown member = %d %s %q, want 400 bad_request %q", method, path, status, code, msg, malformedMessage)
		}

		// The documented body decodes (what the route makes of it is its own matter).
		if status, code, msg := send(base, method, path, tok, body); status == http.StatusRequestEntityTooLarge || (status == http.StatusBadRequest && msg == malformedMessage) {
			t.Errorf("%s %s with its documented body %s = %d %s %q: it does not decode", method, path, body, status, code, msg)
		}
	}
}

// declared narrows a test's shared request body to the members the route at
// path declares: every route refuses the others (#411).
func declared(path string, union map[string]any) map[string]any {
	keep := func(keys ...string) map[string]any {
		out := map[string]any{}
		for _, k := range keys {
			if v, ok := union[k]; ok {
				out[k] = v
			}
		}
		return out
	}
	p, _, _ := strings.Cut(path, "?")
	switch {
	case strings.HasSuffix(p, "/followups/ask"):
		return keep("annotationId", "text", "turnId", "hideRomanisation")
	case strings.HasSuffix(p, "/followups/marks"):
		return keep("annotationId", "notMistake")
	case strings.HasPrefix(p, "/api/journal/conversations/") && strings.HasSuffix(p, "/turn"):
		return keep("text", "turnId")
	case strings.HasPrefix(p, "/api/journal/conversations/") && strings.HasSuffix(p, "/save"):
		return keep("entryId", "date")
	case p == "/api/journal/conversations":
		return keep("topic", "level")
	case p == "/api/translation/prompts/ai":
		return keep("level")
	case p == "/api/translation/exercises":
		return keep("id", "promptKey", "answer", "hideRomanisation")
	case p == "/api/auth/reset/check":
		return keep("token")
	}
	return union
}

// apiReceivers are the receiver types of the handlers and their helpers:
// the server and its areas (#417), which embed it, so one "s." name space.
var apiReceivers = map[string]bool{"server": true, "authAPI": true, "adminAPI": true, "socialAPI": true, "studyAPI": true, "dictAPI": true,
	"adminFetchAPI": true, "speechAPI": true}
