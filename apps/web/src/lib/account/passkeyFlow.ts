// The passkey ceremonies (#156): ask the server for options, ask the
// browser's authenticator, send the answer back. The components only call
// these; the browser and the API are passed in so tests run without either.

import * as passkeyApi from '#lib/api/passkeys.ts';
import type { LoginBody } from '#lib/api/mfa.ts';
import { creationOptions, credentialJSON, requestOptions } from './webauthn';

type Api = typeof passkeyApi;

export interface PasskeyDeps {
	credentials: Pick<CredentialsContainer, 'create' | 'get'>;
	api?: Partial<Api>;
}

function apiOf(deps: PasskeyDeps): Api {
	return { ...passkeyApi, ...deps.api };
}

/** The person closed the browser's passkey dialog (or it timed out): not an error to show loudly. */
export class PasskeyCancelled extends Error {
	constructor() {
		super('passkey cancelled');
	}
}

async function get(
	deps: PasskeyDeps,
	options: unknown,
	extra: Partial<CredentialRequestOptions> = {}
): Promise<unknown> {
	let cred: Credential | null;
	try {
		cred = await deps.credentials.get({ publicKey: requestOptions(options), ...extra });
	} catch (err) {
		if (err instanceof DOMException && (err.name === 'NotAllowedError' || err.name === 'AbortError'))
			throw new PasskeyCancelled();
		throw err;
	}
	if (!cred) throw new PasskeyCancelled();
	return credentialJSON(cred as PublicKeyCredential);
}

/**
 * signIn runs a username-less sign-in. With `conditional`, the browser
 * offers the passkeys in the username field's autofill and the promise
 * waits until one is picked (or `signal` aborts it).
 */
export async function passkeySignIn(
	deps: PasskeyDeps,
	opts: { conditional?: boolean; signal?: AbortSignal } = {}
): Promise<LoginBody> {
	const a = apiOf(deps);
	const begun = await a.passkeyLoginBegin();
	const extra: Partial<CredentialRequestOptions> = {};
	if (opts.conditional) extra.mediation = 'conditional';
	if (opts.signal) extra.signal = opts.signal;
	return a.passkeyLoginFinish(begun.ceremony, await get(deps, begun.publicKey, extra));
}

/** The second step of a password sign-in, answered with a passkey. */
export async function passkeySecondStep(deps: PasskeyDeps, challenge: string): Promise<LoginBody> {
	const a = apiOf(deps);
	const begun = await a.passkeyMfaBegin(challenge);
	return a.passkeyMfaFinish(challenge, begun.ceremony, await get(deps, begun.publicKey));
}

/** A confirmation for a sensitive action (single use, five minutes). */
export async function passkeyConfirm(deps: PasskeyDeps): Promise<string> {
	const a = apiOf(deps);
	const begun = await a.passkeyConfirmBegin();
	return (await a.passkeyConfirmFinish(begun.ceremony, await get(deps, begun.publicKey))).confirmation;
}

/** Registers a new passkey; recoveryCodes come with the account's first second step. */
export async function passkeyRegister(
	deps: PasskeyDeps,
	name: string,
	proof: passkeyApi.OwnProof
): Promise<{ passkey: passkeyApi.PasskeyDto; recoveryCodes?: string[] }> {
	const a = apiOf(deps);
	const begun = await a.passkeyRegisterBegin(name, proof);
	let cred: Credential | null;
	try {
		cred = await deps.credentials.create({ publicKey: creationOptions(begun.publicKey) });
	} catch (err) {
		if (err instanceof DOMException && (err.name === 'NotAllowedError' || err.name === 'AbortError'))
			throw new PasskeyCancelled();
		// InvalidStateError: this authenticator already holds a passkey of this account.
		if (err instanceof DOMException && err.name === 'InvalidStateError') throw new PasskeyAlreadyHere();
		throw err;
	}
	if (!cred) throw new PasskeyCancelled();
	return a.passkeyRegisterFinish(begun.ceremony, credentialJSON(cred as PublicKeyCredential));
}

/** The authenticator already has a passkey of this account (excludeCredentials matched). */
export class PasskeyAlreadyHere extends Error {
	constructor() {
		super('passkey already on this device');
	}
}

/** The browser's credentials container, when there is one. */
export function browserPasskeys(win: Window | undefined): PasskeyDeps | null {
	const c = win?.navigator?.credentials;
	return c && typeof c.get === 'function' ? { credentials: c } : null;
}
