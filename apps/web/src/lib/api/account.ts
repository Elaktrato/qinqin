import { api } from './client';
import type { SessionDto } from '#lib/account/sessionsView.ts';
import type { LoginBody } from './mfa';

export interface ChangePasswordBody {
	currentPassword?: string;
	newPassword: string;
	signOutOthers: boolean;
}

/** POST /api/account/password: changes the signed-in person's password. */
export function changePassword(body: ChangePasswordBody): Promise<{ status: 'ok' }> {
	return api<{ status: 'ok' }, 'POST /api/account/password'>('/api/account/password', { method: 'POST', body });
}

/** GET /api/account/sessions: the signed-in person's sessions; an answer without a list reads as none. */
export async function listSessions(): Promise<SessionDto[]> {
	const out = await api<{ sessions: SessionDto[] }, 'GET /api/account/sessions'>('/api/account/sessions');
	return Array.isArray(out?.sessions) ? out.sessions : [];
}

/** DELETE /api/account/sessions/{id}: signs one session out. */
export function revokeSession(id: number): Promise<void> {
	return api<void, 'DELETE /api/account/sessions/{id}'>(`/api/account/sessions/${id}`, { method: 'DELETE' });
}

/** POST /api/account/sessions/revoke: signs out every other session, or all of them; returns how many ended. */
export function revokeSessions(scope: 'others' | 'all'): Promise<{ revoked: number }> {
	return api<{ revoked: number }, 'POST /api/account/sessions/revoke'>('/api/account/sessions/revoke', {
		method: 'POST',
		body: { scope }
	});
}

/** The password policy a form shows before submit (#316, docs/contracts/auth/password-policy.json). */
export interface PasswordPolicy {
	minLength: number;
	maxLength: number;
	digit: boolean;
	upper: boolean;
	lower: boolean;
	special: boolean;
	notUsername: boolean;
	notCommon: boolean;
}

export interface AuthOptions {
	/** approval (#321): the form is open, the account waits for an administrator. */
	registration: 'closed' | 'invite' | 'approval' | 'open';
	emailPolicy: 'off' | 'optional' | 'required';
	passwordReset: boolean;
	emailCodeLogin: boolean;
	passwordMinLength: number;
	/** #316; missing from an older server. */
	passwordPolicy?: PasswordPolicy;
	/** False when the server has no usable QINQIN_SECRET: authenticator apps cannot be set up. */
	totpAvailable?: boolean;
	/** Effective: two-step sign-in is required of everyone (false while mail is not set up). */
	mfaEnforced?: boolean;
	/** The server has a public HTTPS address to bind passkeys to (#156). */
	passkeys?: boolean;
	/** The enabled sign-in providers (#337), empty without QINQIN_PUBLIC_URL. */
	providers?: { slug: string; name: string }[];
}

/** The public instance switches the sign-in pages need before anyone is signed in. */
export function getAuthOptions(): Promise<AuthOptions> {
	return api<AuthOptions, 'GET /api/auth/options'>('/api/auth/options', { auth: false });
}

/**
 * POST /api/auth/invite/check (no auth): whether an invite is still valid, its expiry and the email policy for
 * sign-up.
 */
export function checkInvite(
	invite: string
): Promise<{ expiresAt: string | null; emailPolicy: AuthOptions['emailPolicy'] }> {
	return api<{ expiresAt: string | null; emailPolicy: AuthOptions['emailPolicy'] }, 'POST /api/auth/invite/check'>(
		'/api/auth/invite/check',
		{ method: 'POST', body: { invite }, auth: false }
	);
}

/**
 * POST /api/auth/reset/check (no auth): the account and expiry a password-reset token belongs to; throws when it is
 * invalid.
 */
export function checkReset(token: string): Promise<{ username: string; expiresAt: string }> {
	return api<{ username: string; expiresAt: string }, 'POST /api/auth/reset/check'>('/api/auth/reset/check', {
		method: 'POST',
		body: { token },
		auth: false
	});
}

/** POST /api/auth/reset (no auth): sets a new password with a reset token and signs in, returning the login answer. */
export function useReset(token: string, password: string): Promise<LoginBody> {
	return api<LoginBody, 'POST /api/auth/reset'>('/api/auth/reset', {
		method: 'POST',
		body: { token, password },
		auth: false
	});
}

export interface PutEmailResult {
	email: string | null;
	emailVerified: boolean;
	/** `sent`: a code was mailed; `unavailable`: no mail server; `none`: nothing to verify. */
	verification: 'sent' | 'unavailable' | 'none';
	/** A confirmed address is not replaced at once (#378): the pending change, else null. */
	emailChange: EmailChange | null;
}

/**
 * A pending change of a confirmed address (#378, docs/contracts/auth/email-change.json): it applies when the old
 * address has agreed through its link and the new one is proven with its code. `newEmail` null: a removal.
 */
export interface EmailChange {
	newEmail: string | null;
	newConfirmed: boolean;
	oldConfirmed: boolean;
	createdAt: string;
	expiresAt: string;
}

export interface EmailChangeState {
	emailChange: EmailChange | null;
}

export interface EmailChangeLinkResult {
	status: 'confirmed' | 'changed' | 'cancelled';
}

/** GET /api/account/email/change: the pending email change, if any. */
export function getEmailChange(): Promise<EmailChangeState> {
	return api<EmailChangeState, 'GET /api/account/email/change'>('/api/account/email/change');
}

/** The session cancels its own pending change (204, also when there is none). */
export function cancelEmailChange(): Promise<void> {
	return api<void, 'DELETE /api/account/email/change'>('/api/account/email/change', { method: 'DELETE' });
}

/** The old address's link: agree to the change (once) or cancel it. No session needed. */
export function answerEmailChangeLink(action: 'confirm' | 'cancel', token: string): Promise<EmailChangeLinkResult> {
	return action === 'confirm'
		? api<EmailChangeLinkResult, 'POST /api/auth/email-change/confirm'>('/api/auth/email-change/confirm', {
				method: 'POST',
				body: { token },
				auth: false
			})
		: api<EmailChangeLinkResult, 'POST /api/auth/email-change/cancel'>('/api/auth/email-change/cancel', {
				method: 'POST',
				body: { token },
				auth: false
			});
}

/** An enrolment session sends no password (the server skips it there). */
/** `code`: the authenticator or recovery code, for accounts that have an authenticator. */
export function putEmail(
	email: string | null,
	currentPassword?: string,
	code?: string,
	passkeyConfirmation?: string
): Promise<PutEmailResult> {
	return api<PutEmailResult, 'PUT /api/account/email'>('/api/account/email', {
		method: 'PUT',
		body: {
			email,
			...(currentPassword ? { currentPassword } : {}),
			...(code ? { code } : {}),
			...(passkeyConfirmation ? { passkeyConfirmation } : {})
		}
	});
}

export interface SelfDeletionPreview {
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
	/** Clips of AI voices (#301). */
	aiAudio?: number;
	/** Indexed pieces of the own-content search (#308). */
	searchIndex?: number;
	/** Your themes (#311). */
	ownThemes?: number;
	/** People you blocked (#329). */
	blocks?: number;
	/** Moderators' warnings to you (#329). */
	warnings?: number;
	/** Your friends (#236). */
	friends?: number;
	/** Your shared journal entries (#59). */
	journalShares?: number;
	/** Your books shared with groups (#322). */
	libraryShares?: number;
	/** Your shared mnemonics and notes (#332). */
	sharedNotes?: number;
	/** Your waiting and rejected dictionary correction suggestions (#333). */
	corrections?: number;
}

/** GET /api/account/deletion-preview: what deleting the signed-in account would remove. */
export function accountDeletionPreview(): Promise<SelfDeletionPreview> {
	return api<SelfDeletionPreview, 'GET /api/account/deletion-preview'>('/api/account/deletion-preview');
}

/**
 * DELETE /api/account: deletes the signed-in account; re-authenticated by a passkey confirmation when given, else by
 * password (and code).
 */
export function deleteAccount(
	password: string,
	confirm: string,
	code?: string,
	passkeyConfirmation?: string
): Promise<void> {
	const body = passkeyConfirmation
		? { confirm, passkeyConfirmation }
		: { password, confirm, ...(code ? { code } : {}) };
	return api<void, 'DELETE /api/account'>('/api/account', { method: 'DELETE', body });
}
