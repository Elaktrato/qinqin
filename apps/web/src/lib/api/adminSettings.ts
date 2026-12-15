import { api } from './client';
import type { Reauth } from '#lib/admin/reauth.ts';

/** approval (#321): anyone may ask for an account; an administrator approves it first. */
export type Registration = 'closed' | 'invite' | 'approval' | 'open';
export type EmailPolicy = 'off' | 'optional' | 'required';

export interface AuthSettings {
	registration: Registration;
	emailPolicy: EmailPolicy;
	mfaEnforced: boolean;
	/** False while no mail server is configured: enforcement is inactive then. */
	mfaEnforcedEffective?: boolean;
	emailCodeLogin: boolean;
	mail: { configured: boolean };
	/** The password policy (#316): minimum length 12–128, maximum age in days (0: off). */
	passwordMinLength: number;
	passwordMaxAgeDays: number;
	/** Whether a common-password list is installed (QINQIN_COMMON_PASSWORDS_FILE); missing from an older server. */
	commonPasswords?: { installed: boolean; entries: number };
}

export function getAuthSettings(): Promise<AuthSettings> {
	return api<AuthSettings, 'GET /api/admin/settings/auth'>('/api/admin/settings/auth');
}

export function patchAuthSettings(
	patch: Partial<
		Pick<
			AuthSettings,
			| 'registration'
			| 'emailPolicy'
			| 'mfaEnforced'
			| 'emailCodeLogin'
			| 'passwordMinLength'
			| 'passwordMaxAgeDays'
		>
	> & { signOutOthers?: boolean } & Partial<Reauth>
): Promise<AuthSettings> {
	return api<AuthSettings, 'PATCH /api/admin/settings/auth'>('/api/admin/settings/auth', {
		method: 'PATCH',
		body: patch
	});
}

export interface AuditEvent {
	id: number;
	at: string;
	action: string;
	actor: { id: number; name: string } | null;
	target: { id: number; name: string } | null;
	detail: Record<string, unknown>;
}

export function listAudit(before?: number, limit = 50): Promise<{ events: AuditEvent[]; next: number | null }> {
	const q = new URLSearchParams({ limit: String(limit) });
	if (before !== undefined) q.set('before', String(before));
	return api<{ events: AuditEvent[]; next: number | null }, 'GET /api/admin/audit'>(`/api/admin/audit?${q}`);
}

export interface InviteDto {
	id: number;
	note: string;
	maxUses: number;
	uses: number;
	expiresAt: string | null;
	createdAt: string;
	createdBy: { id: number; name: string };
	state: 'active' | 'expired' | 'used_up' | 'revoked' | 'inactive';
	/** The group a group invite adds its user to (#313); null for a plain invite. */
	group?: { id: number; name: string } | null;
}

export async function listInvites(): Promise<InviteDto[]> {
	const out = await api<{ invites: InviteDto[] }, 'GET /api/admin/invites'>('/api/admin/invites');
	return Array.isArray(out?.invites) ? out.invites : [];
}

export function createInvite(body: {
	maxUses: number;
	/** 1-90: every invite expires (#321). */
	expiresInDays: number;
	note: string;
}): Promise<{ invite: InviteDto; token: string; path: string }> {
	return api<{ invite: InviteDto; token: string; path: string }, 'POST /api/admin/invites'>('/api/admin/invites', {
		method: 'POST',
		body
	});
}

export function revokeInvite(id: number): Promise<void> {
	return api<void, 'DELETE /api/admin/invites/{id}'>(`/api/admin/invites/${id}`, { method: 'DELETE' });
}

export interface SmtpSettings {
	configured: boolean;
	host: string;
	port: number;
	tls: 'starttls' | 'tls' | 'none';
	username: string;
	/** Never the password: whether one is saved. */
	password: 'set' | 'none' | 'undecryptable';
	fromAddress: string;
	fromName: string;
	publicUrl: string;
	secret: 'ok' | 'missing' | 'invalid';
	allowPrivate: boolean;
	updatedAt: string;
	/** Users whose only second step is an emailed code: they cannot sign in while mail is down. */
	usersDependOnMail?: number;
}

export interface SmtpPayload {
	host: string;
	port: number;
	tls: string;
	username: string;
	/** Absent keeps the saved password, "" removes it, a string replaces it. */
	password?: string;
	fromAddress: string;
	fromName: string;
	publicUrl: string;
}

export const getSmtp = (): Promise<SmtpSettings> =>
	api<SmtpSettings, 'GET /api/admin/settings/smtp'>('/api/admin/settings/smtp');
/** Saving re-authenticates the acting administrator (password, and code with an authenticator). */
export const putSmtp = (body: SmtpPayload & Reauth): Promise<SmtpSettings> =>
	api<SmtpSettings, 'PUT /api/admin/settings/smtp'>('/api/admin/settings/smtp', { method: 'PUT', body });
export const deleteSmtp = (reauth: Reauth): Promise<void> =>
	api<void, 'DELETE /api/admin/settings/smtp'>('/api/admin/settings/smtp', { method: 'DELETE', body: { ...reauth } });
export const testSmtp = (body: { to?: string; draft?: SmtpPayload }): Promise<{ sent: boolean }> =>
	api<{ sent: boolean }, 'POST /api/admin/settings/smtp/test'>('/api/admin/settings/smtp/test', {
		method: 'POST',
		body
	});
