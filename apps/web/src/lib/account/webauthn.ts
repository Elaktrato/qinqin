// WebAuthn encoding for passkeys (#156, docs/contracts/auth/passkeys.json):
// the server sends the options as JSON with base64url binary values; the
// browser wants ArrayBuffers, and its answer goes back as JSON again. Pure,
// so the ceremonies can be tested without an authenticator.

/** base64url (padding and the standard alphabet tolerated) to bytes. */
export function b64urlToBytes(s: string): Uint8Array<ArrayBuffer> {
	const std = s.replace(/-/g, '+').replace(/_/g, '/').replace(/=+$/, '');
	const bin = atob(std + '='.repeat((4 - (std.length % 4)) % 4));
	const out = new Uint8Array(new ArrayBuffer(bin.length));
	for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
	return out;
}

/** Bytes to base64url without padding. */
export function bytesToB64url(input: ArrayBuffer | ArrayBufferView): string {
	const bytes =
		input instanceof ArrayBuffer
			? new Uint8Array(input)
			: new Uint8Array(input.buffer, input.byteOffset, input.byteLength);
	let bin = '';
	for (const b of bytes) bin += String.fromCharCode(b);
	return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

type Json = Record<string, unknown>;

function obj(v: unknown): Json {
	if (typeof v !== 'object' || v === null) throw new Error('webauthn: options are not an object');
	return v as Json;
}

function str(v: unknown, what: string): string {
	if (typeof v !== 'string' || v === '') throw new Error(`webauthn: ${what} missing`);
	return v;
}

function descriptors(v: unknown): PublicKeyCredentialDescriptor[] | undefined {
	if (!Array.isArray(v)) return undefined;
	return v.map((d) => {
		const o = obj(d);
		const out: PublicKeyCredentialDescriptor = {
			type: 'public-key',
			id: b64urlToBytes(str(o.id, 'credential id'))
		};
		if (Array.isArray(o.transports)) out.transports = o.transports as AuthenticatorTransport[];
		return out;
	});
}

/** The server's creation options (register_begin.publicKey) for navigator.credentials.create. */
export function creationOptions(json: unknown): PublicKeyCredentialCreationOptions {
	const o = obj(json);
	const user = obj(o.user);
	const rp = obj(o.rp);
	const out: PublicKeyCredentialCreationOptions = {
		rp: { name: str(rp.name, 'rp name'), ...(typeof rp.id === 'string' ? { id: rp.id } : {}) },
		user: {
			id: b64urlToBytes(str(user.id, 'user id')),
			name: str(user.name, 'user name'),
			displayName: String(user.displayName ?? user.name)
		},
		challenge: b64urlToBytes(str(o.challenge, 'challenge')),
		pubKeyCredParams: Array.isArray(o.pubKeyCredParams)
			? (o.pubKeyCredParams as PublicKeyCredentialParameters[])
			: []
	};
	if (typeof o.timeout === 'number') out.timeout = o.timeout;
	if (o.authenticatorSelection)
		out.authenticatorSelection = o.authenticatorSelection as AuthenticatorSelectionCriteria;
	if (typeof o.attestation === 'string') out.attestation = o.attestation as AttestationConveyancePreference;
	const exclude = descriptors(o.excludeCredentials);
	if (exclude) out.excludeCredentials = exclude;
	return out;
}

/** The server's request options (login_begin.publicKey and friends) for navigator.credentials.get. */
export function requestOptions(json: unknown): PublicKeyCredentialRequestOptions {
	const o = obj(json);
	const out: PublicKeyCredentialRequestOptions = { challenge: b64urlToBytes(str(o.challenge, 'challenge')) };
	if (typeof o.timeout === 'number') out.timeout = o.timeout;
	if (typeof o.rpId === 'string') out.rpId = o.rpId;
	if (typeof o.userVerification === 'string')
		out.userVerification = o.userVerification as UserVerificationRequirement;
	const allow = descriptors(o.allowCredentials);
	if (allow) out.allowCredentials = allow;
	return out;
}

/**
 * credentialJSON is PublicKeyCredential.toJSON(): the browser's own when it
 * has one, else built here (older Safari and WebViews).
 */
export function credentialJSON(cred: PublicKeyCredential): unknown {
	const own = (cred as unknown as { toJSON?: () => unknown }).toJSON;
	if (typeof own === 'function') return own.call(cred);
	const r = cred.response as AuthenticatorResponse &
		Partial<AuthenticatorAssertionResponse & AuthenticatorAttestationResponse>;
	const response: Json = { clientDataJSON: bytesToB64url(r.clientDataJSON) };
	if (r.attestationObject) {
		response.attestationObject = bytesToB64url(r.attestationObject);
		if (typeof r.getTransports === 'function') response.transports = r.getTransports();
	}
	if (r.authenticatorData) response.authenticatorData = bytesToB64url(r.authenticatorData);
	if (r.signature) response.signature = bytesToB64url(r.signature);
	if (r.userHandle) response.userHandle = bytesToB64url(r.userHandle);
	const out: Json = {
		id: cred.id,
		rawId: bytesToB64url(cred.rawId),
		type: cred.type,
		response,
		clientExtensionResults: cred.getClientExtensionResults()
	};
	if (cred.authenticatorAttachment) out.authenticatorAttachment = cred.authenticatorAttachment;
	return out;
}

/**
 * passkeysSupported: this browser can run WebAuthn at all. The Android
 * shell's WebView has no PublicKeyCredential until the shell turns WebAuthn
 * on, so every passkey control stays hidden there.
 */
export function passkeysSupported(win: Window | undefined): boolean {
	const w = win as (Window & { PublicKeyCredential?: unknown }) | undefined;
	return typeof w?.PublicKeyCredential === 'function' && typeof w.navigator?.credentials?.get === 'function';
}

/** The browser offers passkeys in the username field's autofill (conditional UI). */
export async function conditionalSupported(win: Window | undefined): Promise<boolean> {
	if (!passkeysSupported(win)) return false;
	const pkc = (
		win as unknown as { PublicKeyCredential: { isConditionalMediationAvailable?: () => Promise<boolean> } }
	).PublicKeyCredential;
	try {
		return (
			typeof pkc.isConditionalMediationAvailable === 'function' && (await pkc.isConditionalMediationAvailable())
		);
	} catch {
		return false;
	}
}
