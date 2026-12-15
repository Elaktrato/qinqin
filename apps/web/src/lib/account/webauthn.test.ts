import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import {
	b64urlToBytes,
	bytesToB64url,
	creationOptions,
	credentialJSON,
	passkeysSupported,
	requestOptions
} from './webauthn';

const fixture = JSON.parse(
	readFileSync(join(__dirname, '../../../../../docs/contracts/auth/passkeys.json'), 'utf8')
) as Record<string, { status: number; body: Record<string, unknown> }>;

describe('base64url', () => {
	it('round-trips bytes without padding', () => {
		for (const n of [0, 1, 2, 3, 31, 32, 33]) {
			const bytes = new Uint8Array(n).map((_, i) => (i * 37 + 250) % 256);
			const s = bytesToB64url(bytes);
			expect(s).not.toMatch(/[=+/]/);
			expect(Array.from(b64urlToBytes(s))).toStrictEqual(Array.from(bytes));
		}
	});
	it('reads padded and standard input too', () => {
		expect(Array.from(b64urlToBytes('-_8='))).toStrictEqual([251, 255]);
		expect(Array.from(b64urlToBytes('+/8'))).toStrictEqual([251, 255]);
	});
});

describe('options from the contract', () => {
	it('decodes the creation options of register_begin', () => {
		const o = creationOptions(fixture.register_begin.body.publicKey);
		expect(o.rp).toStrictEqual({ name: 'qinqin', id: 'qinqin.example.org' });
		expect(new TextDecoder().decode(o.user.id as Uint8Array)).toBe('handle');
		expect(new TextDecoder().decode(o.challenge as Uint8Array)).toBe('challenge');
		expect(o.authenticatorSelection?.userVerification).toBe('required');
		expect(o.authenticatorSelection?.residentKey).toBe('required');
		expect(o.attestation).toBe('none');
		expect(o.pubKeyCredParams[0]).toStrictEqual({ type: 'public-key', alg: -7 });
	});
	it('decodes the request options of login_begin and confirm_begin', () => {
		const login = requestOptions(fixture.login_begin.body.publicKey);
		expect(login.rpId).toBe('qinqin.example.org');
		expect(login.userVerification).toBe('required');
		expect(login.allowCredentials).toBeUndefined();
		const confirm = requestOptions(fixture.confirm_begin.body.publicKey);
		expect(confirm.allowCredentials).toHaveLength(1);
		expect(new TextDecoder().decode(confirm.allowCredentials![0].id as Uint8Array)).toBe('cred');
		expect(confirm.allowCredentials![0].transports).toStrictEqual(['internal', 'hybrid']);
	});
	it('refuses options without a challenge', () => {
		expect(() => requestOptions({ rpId: 'x' })).toThrow();
		expect(() => creationOptions({ challenge: 'Y2g' })).toThrow();
	});
});

describe('credentialJSON', () => {
	const buf = (s: string) => new TextEncoder().encode(s).buffer;
	it('prefers the browser toJSON', () => {
		const cred = { toJSON: () => ({ id: 'from-browser' }) } as unknown as PublicKeyCredential;
		expect(credentialJSON(cred)).toStrictEqual({ id: 'from-browser' });
	});
	it('encodes an assertion like the contract', () => {
		const cred = {
			id: 'Y3JlZA',
			rawId: buf('cred'),
			type: 'public-key',
			authenticatorAttachment: 'platform',
			getClientExtensionResults: () => ({}),
			response: {
				clientDataJSON: buf('{}'),
				authenticatorData: buf('auth'),
				signature: buf('sig'),
				userHandle: buf('handle')
			}
		} as unknown as PublicKeyCredential;
		const json = credentialJSON(cred) as Record<string, unknown>;
		const want = (fixture.login_finish as unknown as { request: { body: { credential: Record<string, unknown> } } })
			.request.body.credential;
		expect(json.rawId).toBe(want.rawId);
		expect(json.response).toStrictEqual(want.response);
		expect(json.clientExtensionResults).toStrictEqual({});
	});
	it('encodes an attestation with its transports', () => {
		const cred = {
			id: 'Y3JlZA',
			rawId: buf('cred'),
			type: 'public-key',
			getClientExtensionResults: () => ({}),
			response: {
				clientDataJSON: buf('{}'),
				attestationObject: buf('att'),
				getTransports: () => ['internal', 'hybrid']
			}
		} as unknown as PublicKeyCredential;
		const json = credentialJSON(cred) as { response: Record<string, unknown> };
		expect(json.response).toStrictEqual({
			clientDataJSON: 'e30',
			attestationObject: 'YXR0',
			transports: ['internal', 'hybrid']
		});
	});
});

describe('passkeysSupported', () => {
	it('needs PublicKeyCredential and navigator.credentials', () => {
		expect(passkeysSupported({} as Window)).toBe(false);
		expect(passkeysSupported({ PublicKeyCredential: function () {}, navigator: {} } as unknown as Window)).toBe(
			false
		);
		expect(
			passkeysSupported({
				PublicKeyCredential: function () {},
				navigator: { credentials: { get() {}, create() {} } }
			} as unknown as Window)
		).toBe(true);
	});
});
