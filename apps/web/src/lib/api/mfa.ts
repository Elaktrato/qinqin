// Two-step sign-in, sign-in codes, email verification and two-factor setup.
// Every route here answers {error, message} on failure (docs/contracts/auth).

import { api } from './client';
import type { EmailChange } from './account';
import type { OwnProof } from './passkeys';

/** A login-shaped answer: a session (`session`: the cookie's key; `token` for a bearer sign-in), or `mfa_required` with a challenge. */
export interface LoginBody {
	status: string;
	session?: string;
	token?: string;
	challenge?: string;
	methods?: string[];
	emailHint?: string | null;
	expiresAt?: string;
}

/** POST /api/auth/login/mfa (no auth): finishes a sign-in with the second-factor code. */
export function mfaStep(challenge: string, method: string, code: string): Promise<LoginBody> {
	return api<LoginBody, 'POST /api/auth/login/mfa'>('/api/auth/login/mfa', {
		method: 'POST',
		body: { challenge, method, code },
		auth: false
	});
}

/** POST /api/auth/login/mfa/email (no auth): mails a sign-in code; `resendAfter` is in seconds. */
export function mfaSendEmail(challenge: string): Promise<{ resendAfter: number }> {
	return api<{ resendAfter: number }, 'POST /api/auth/login/mfa/email'>('/api/auth/login/mfa/email', {
		method: 'POST',
		body: { challenge },
		auth: false
	});
}

export interface EmailLoginStarted {
	challenge: string;
	resendAfter: number;
	expiresAt: string;
}

/** POST /api/auth/email-login/start (no auth): starts a sign-in by emailed code. */
export function emailLoginStart(login: string): Promise<EmailLoginStarted> {
	return api<EmailLoginStarted, 'POST /api/auth/email-login/start'>('/api/auth/email-login/start', {
		method: 'POST',
		body: { login },
		auth: false
	});
}

/** POST /api/auth/email-login/verify (no auth): finishes a sign-in by emailed code. */
export function emailLoginVerify(challenge: string, code: string): Promise<LoginBody> {
	return api<LoginBody, 'POST /api/auth/email-login/verify'>('/api/auth/email-login/verify', {
		method: 'POST',
		body: { challenge, code },
		auth: false
	});
}

/** Always 202 for a known or unknown account; 409 mail_unavailable when mail is not set up. */
export function resetRequest(login: string): Promise<Record<string, never>> {
	return api<Record<string, never>, 'POST /api/auth/reset-request'>('/api/auth/reset-request', {
		method: 'POST',
		body: { login },
		auth: false
	});
}

export interface TotpSetup {
	secret: string;
	otpauthUri: string;
	expiresAt: string;
}

/** POST /api/account/mfa/totp/setup: starts authenticator setup (secret and otpauth URI); re-authenticated. */
export function totpSetup(body: OwnProof): Promise<TotpSetup> {
	return api<TotpSetup, 'POST /api/account/mfa/totp/setup'>('/api/account/mfa/totp/setup', { method: 'POST', body });
}

/** POST /api/account/mfa/totp/confirm: confirms the authenticator with a code; returns the new recovery codes. */
export function totpConfirm(code: string): Promise<{ recoveryCodes: string[] }> {
	return api<{ recoveryCodes: string[] }, 'POST /api/account/mfa/totp/confirm'>('/api/account/mfa/totp/confirm', {
		method: 'POST',
		body: { code }
	});
}

/** The proof is the password and code, or a passkey confirmation (#156). */
export function totpDisable(proof: OwnProof): Promise<void> {
	return api<void, 'DELETE /api/account/mfa/totp'>('/api/account/mfa/totp', { method: 'DELETE', body: proof });
}

/** POST /api/account/mfa/recovery-codes: replaces the recovery codes; re-authenticated. */
export function newRecoveryCodes(proof: OwnProof): Promise<{ recoveryCodes: string[] }> {
	return api<{ recoveryCodes: string[] }, 'POST /api/account/mfa/recovery-codes'>('/api/account/mfa/recovery-codes', {
		method: 'POST',
		body: proof
	});
}

/** Enabling in an enrolment session answers 202 {confirm: true}: a code was mailed, confirm it next. */
/**
 * A full session confirms like any own-account change (#424 review): the password and, on an account that has a
 * second step, its code, or a passkey confirmation instead.
 */
export function setEmailMethod(
	enabled: boolean,
	proof?: OwnProof
): Promise<{ email?: boolean; confirm?: boolean; resendAfter?: number }> {
	return api<{ email?: boolean; confirm?: boolean; resendAfter?: number }, 'POST /api/account/mfa/email'>(
		'/api/account/mfa/email',
		{
			method: 'POST',
			body: { enabled, ...(proof ?? {}) }
		}
	);
}

/**
 * Turning emailed codes off confirms like any own-account change (#424): the password and the account's second step
 * (its code, or one mailed for this), or a passkey confirmation instead.
 */
export function emailMethodOff(proof: OwnProof): Promise<{ email?: boolean }> {
	return api<{ email?: boolean }, 'POST /api/account/mfa/email'>('/api/account/mfa/email', {
		method: 'POST',
		body: { enabled: false, ...proof }
	});
}

/** `emailChange`: the pending change of a confirmed address after this code (#378), null when none is left. */
export function verifyEmailCode(code: string): Promise<{ emailVerified: boolean; emailChange: EmailChange | null }> {
	return api<{ emailVerified: boolean; emailChange: EmailChange | null }, 'POST /api/account/email/verify'>(
		'/api/account/email/verify',
		{ method: 'POST', body: { code } }
	);
}

/** POST /api/account/email/resend: mails the email-change code again; `resendAfter` is in seconds. */
export function resendEmailCode(): Promise<{ resendAfter: number }> {
	return api<{ resendAfter: number }, 'POST /api/account/email/resend'>('/api/account/email/resend', {
		method: 'POST',
		body: {}
	});
}

/** The mailed code that turns the email method on (and ends an enrolment restriction). */
export function confirmEmailMethod(code: string): Promise<{ email: boolean }> {
	return api<{ email: boolean }, 'POST /api/account/mfa/email/confirm'>('/api/account/mfa/email/confirm', {
		method: 'POST',
		body: { code }
	});
}

/**
 * Mails the code that confirms a sensitive change of an account whose second step is an emailed code (#424): the
 * forms send it as `code`. 409 no_email_step for any other account; a repeat resends within the send limits.
 */
export function confirmCodeSend(): Promise<{ confirm: boolean; resendAfter: number }> {
	return api<{ confirm: boolean; resendAfter: number }, 'POST /api/account/confirm/code'>(
		'/api/account/confirm/code',
		{ method: 'POST', body: {} }
	);
}
