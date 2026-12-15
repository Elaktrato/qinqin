// Passkeys (#156, docs/contracts/auth/passkeys.json). Every route answers
// {error, message} on failure; ceremonies are begin + finish.

import { api } from './client';
import type { LoginBody } from './mfa';

/** A ceremony's options: `publicKey` is the WebAuthn options JSON (base64url values). */
export interface PasskeyBegin {
	ceremony: string;
	publicKey: unknown;
	expiresAt: string;
}

export interface PasskeyDto {
	id: number;
	name: string;
	createdAt: string;
	lastUsedAt: string | null;
	transports: string[];
	/** The authenticator reported the key as synced (a password manager), not bound to one device. */
	backedUp: boolean;
}

export interface PasskeyList {
	passkeys: PasskeyDto[];
	available: boolean;
	max: number;
	rpId?: string;
	origin?: string;
	reason?: string;
}

/** Re-authentication of a sensitive change: the password (+ code), or a passkey confirmation. */
export interface OwnProof {
	password?: string;
	code?: string;
	passkeyConfirmation?: string;
}

export function passkeyLoginBegin(): Promise<PasskeyBegin> {
	return api<PasskeyBegin, 'POST /api/auth/passkey/begin'>('/api/auth/passkey/begin', {
		method: 'POST',
		body: {},
		auth: false
	});
}

export function passkeyLoginFinish(ceremony: string, credential: unknown): Promise<LoginBody> {
	return api<LoginBody, 'POST /api/auth/passkey/finish'>('/api/auth/passkey/finish', {
		method: 'POST',
		body: { ceremony, credential },
		auth: false
	});
}

export function passkeyMfaBegin(challenge: string): Promise<PasskeyBegin> {
	return api<PasskeyBegin, 'POST /api/auth/login/mfa/passkey/begin'>('/api/auth/login/mfa/passkey/begin', {
		method: 'POST',
		body: { challenge },
		auth: false
	});
}

export function passkeyMfaFinish(challenge: string, ceremony: string, credential: unknown): Promise<LoginBody> {
	return api<LoginBody, 'POST /api/auth/login/mfa/passkey/finish'>('/api/auth/login/mfa/passkey/finish', {
		method: 'POST',
		body: { challenge, ceremony, credential },
		auth: false
	});
}

export function listPasskeys(): Promise<PasskeyList> {
	return api<PasskeyList, 'GET /api/account/passkeys'>('/api/account/passkeys');
}

export function passkeyRegisterBegin(name: string, proof: OwnProof): Promise<PasskeyBegin> {
	return api<PasskeyBegin, 'POST /api/account/passkeys/register/begin'>('/api/account/passkeys/register/begin', {
		method: 'POST',
		body: { name, ...proof }
	});
}

export function passkeyRegisterFinish(
	ceremony: string,
	credential: unknown
): Promise<{ passkey: PasskeyDto; recoveryCodes?: string[] }> {
	return api<{ passkey: PasskeyDto; recoveryCodes?: string[] }, 'POST /api/account/passkeys/register/finish'>(
		'/api/account/passkeys/register/finish',
		{ method: 'POST', body: { ceremony, credential } }
	);
}

export function renamePasskey(id: number, name: string): Promise<void> {
	return api<void, 'PATCH /api/account/passkeys/{id}'>(`/api/account/passkeys/${id}`, {
		method: 'PATCH',
		body: { name }
	});
}

export function removePasskey(id: number, proof: OwnProof): Promise<void> {
	return api<void, 'DELETE /api/account/passkeys/{id}'>(`/api/account/passkeys/${id}`, {
		method: 'DELETE',
		body: proof
	});
}

export function passkeyConfirmBegin(): Promise<PasskeyBegin> {
	return api<PasskeyBegin, 'POST /api/account/passkeys/confirm/begin'>('/api/account/passkeys/confirm/begin', {
		method: 'POST',
		body: {}
	});
}

export function passkeyConfirmFinish(
	ceremony: string,
	credential: unknown
): Promise<{ confirmation: string; expiresAt: string }> {
	return api<{ confirmation: string; expiresAt: string }, 'POST /api/account/passkeys/confirm/finish'>(
		'/api/account/passkeys/confirm/finish',
		{ method: 'POST', body: { ceremony, credential } }
	);
}
