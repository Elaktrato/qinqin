import { api } from './client';
import type { Reauth } from '#lib/admin/reauth.ts';

export interface AdminUserDto {
	id: number;
	username: string;
	email: string | null;
	emailVerified: boolean;
	admin: boolean;
	disabled: boolean;
	mustChangePassword: boolean;
	createdAt: string;
	lastSeenAt: string | null;
	/** Which second steps the user has (never a secret); absent from servers before v0.3.0. */
	mfa?: { totp: boolean; email: boolean; passkeys?: number };
	/** The profile picture's path, or null (docs/contracts/auth/avatar.json). */
	avatarUrl?: string | null;
}

export interface DeletionPreview {
	workspaces: number;
	studyEvents: number;
	keyedRows: number;
	/** Live flashcards (typed study rows; absent from servers before v0.4.0). */
	cards?: number;
	books: number;
	/** Journal entries (typed storage since #199). */
	journalEntries?: number;
	/** Open conversations of the partner (#185). */
	journalConversations?: number;
	/** Translation exercises (#307). */
	translationExercises?: number;
	journalPhotos: number;
	aiKeys: number;
	sessions: number;
	overlays: number;
	sentences: number;
	/** Reports of AI example sentences (#186). */
	exampleReports?: number;
	/** Reports of wrong pictures (#274). */
	pictureReports?: number;
	/** Personal access tokens (absent from servers before #83). */
	accessTokens?: number;
	/** 1 when the account has a profile picture (#189). */
	avatar?: number;
	/** Registered passkeys (#156). */
	passkeys?: number;
	/** Linked sign-in accounts (#337). */
	linkedAccounts?: number;
	/** Clips of AI voices (#301). */
	aiAudio?: number;
	/** Indexed pieces of the own-content search (#308). */
	searchIndex?: number;
	/** Your themes (#311). */
	ownThemes?: number;
	/** Group memberships and requests that end (#313). */
	groups?: number;
	/** People the account blocked (#329). */
	blocks?: number;
	/** Moderators' warnings to the account (#329). */
	warnings?: number;
	/** Personal dictionaries (#318). */
	dictionaries?: number;
	/** Friends (#236). */
	friends?: number;
	/** Shared journal entries (#59). */
	journalShares?: number;
	/** Books shared with groups (#322). */
	libraryShares?: number;
	/** Shared mnemonics and notes (#332). */
	sharedNotes?: number;
	/** Waiting and rejected dictionary correction suggestions (#333). */
	corrections?: number;
	/** Shared decks the account published (#142). */
	sharedDecks?: number;
	/** Done marks of class assignments (#187). */
	assignmentMarks?: number;
	/** Comments on shared decks (#336). */
	deckComments?: number;
	/** Group challenges the account made (#334). */
	challenges?: number;
}

/** GET /api/admin/users: every account; none when the answer has no list. */
export async function listUsers(): Promise<AdminUserDto[]> {
	const out = await api<{ users: AdminUserDto[] }, 'GET /api/admin/users'>('/api/admin/users');
	return Array.isArray(out?.users) ? out.users : [];
}

/** POST /api/admin/users: creates an account; creating an administrator needs re-authentication. */
export function createUser(body: {
	username: string;
	password: string;
	email?: string;
	admin: boolean;
	/** Creating an administrator: the acting administrator's re-authentication. */
	currentPassword?: string;
	code?: string;
	passkeyConfirmation?: string;
	providerConfirmation?: string;
}): Promise<AdminUserDto> {
	return api<AdminUserDto, 'POST /api/admin/users'>('/api/admin/users', { method: 'POST', body });
}

/** PATCH /api/admin/users/{id}: changes an account's flags or email. */
export function patchUser(
	id: number,
	body: {
		admin?: boolean;
		disabled?: boolean;
		mustChangePassword?: true;
		email?: string | null;
		/** The acting administrator's re-authentication (admin-reauth.json says when). */
		currentPassword?: string;
		code?: string;
		passkeyConfirmation?: string;
		providerConfirmation?: string;
	}
): Promise<AdminUserDto> {
	return api<AdminUserDto, 'PATCH /api/admin/users/{id}'>(`/api/admin/users/${id}`, { method: 'PATCH', body });
}

/** Signs an account out on every device; re-authenticated (#367, contract 146). */
export function revokeUserSessions(id: number, reauth: Reauth): Promise<{ revoked: number }> {
	return api<{ revoked: number }, 'POST /api/admin/users/{id}/sessions/revoke'>(
		`/api/admin/users/${id}/sessions/revoke`,
		{ method: 'POST', body: { ...reauth } }
	);
}

/**
 * POST /api/admin/users/{id}/reset-link: issues a password-reset link (re-authenticated); returns its path and
 * expiry.
 */
export function issueResetLink(
	id: number,
	reauth: Reauth,
	expiresInHours?: number
): Promise<{ path: string; expiresAt: string }> {
	return api<{ path: string; expiresAt: string }, 'POST /api/admin/users/{id}/reset-link'>(
		`/api/admin/users/${id}/reset-link`,
		{
			method: 'POST',
			body: expiresInHours === undefined ? { ...reauth } : { ...reauth, expiresInHours }
		}
	);
}

/** DELETE /api/admin/users/{id}/reset-link: revokes the account's open reset link. */
export function revokeResetLink(id: number): Promise<void> {
	return api<void, 'DELETE /api/admin/users/{id}/reset-link'>(`/api/admin/users/${id}/reset-link`, {
		method: 'DELETE'
	});
}

/** GET /api/admin/users/{id}/deletion-preview: what deleting the account would remove. */
export function deletionPreview(id: number): Promise<DeletionPreview> {
	return api<DeletionPreview, 'GET /api/admin/users/{id}/deletion-preview'>(
		`/api/admin/users/${id}/deletion-preview`
	);
}

/**
 * DELETE /api/admin/users/{id}: deletes an account; `confirm` is the text the administrator typed to confirm, and
 * the administrator re-authenticates.
 */
export function deleteUser(id: number, confirm: string, reauth: Reauth): Promise<void> {
	return api<void, 'DELETE /api/admin/users/{id}'>(`/api/admin/users/${id}`, {
		method: 'DELETE',
		body: { confirm, ...reauth }
	});
}

/**
 * resetUserMfa removes another user's second steps and signs them out
 * everywhere, confirmed with the acting administrator's own password and,
 * when they have an authenticator, their code.
 */
export function resetUserMfa(id: number, reauth: Reauth): Promise<void> {
	return api<void, 'POST /api/admin/users/{id}/mfa/reset'>(`/api/admin/users/${id}/mfa/reset`, {
		method: 'POST',
		body: { ...reauth }
	});
}

/** The accounts of a bulk action (#316, docs/contracts/auth/admin-bulk.json): everyone, a selection or a group's active members. */
export type BulkScope = { all: true } | { userIds: number[] } | { groupId: number };

export interface BulkPreview {
	users: number;
	sessions: number;
	tokens: number;
	tokenOwners: number;
	reachableByEmail: number;
	includesSelf: boolean;
	/** Accounts without a password (#337): a required change signs them out instead. */
	passwordless?: number;
	mail: { configured: boolean };
}

export interface BulkRequest {
	scope: BulkScope;
	requirePasswordChange: boolean;
	signOut: boolean;
	revokeTokens: boolean;
	notify: boolean;
	currentPassword?: string;
	code?: string;
	passkeyConfirmation?: string;
	providerConfirmation?: string;
}

export interface BulkResult {
	users: number;
	sessions: number;
	tokens: number;
	skippedSelf: boolean;
	/** Accounts without a password signed out instead of flagged (#337). */
	skippedPasswordless?: number;
	emailsQueued: number;
}

/** POST /api/admin/users/bulk/preview: the accounts a bulk action would touch. */
export function previewBulk(scope: BulkScope): Promise<BulkPreview> {
	return api<BulkPreview, 'POST /api/admin/users/bulk/preview'>('/api/admin/users/bulk/preview', {
		method: 'POST',
		body: { scope }
	});
}

/** POST /api/admin/users/bulk: runs a bulk action on accounts. */
export function runBulk(body: BulkRequest): Promise<BulkResult> {
	return api<BulkResult, 'POST /api/admin/users/bulk'>('/api/admin/users/bulk', { method: 'POST', body });
}
