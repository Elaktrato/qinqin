// The confirm sheet's ways to re-authenticate (docs/contracts/auth/reauth-offer.json, #355) and the bodies a proof
// becomes for an own-account route and an administrator route.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/auth/reauth-offer.json';
import {
	ACCOUNT_ROUTE,
	ADMIN_ROUTE,
	adminReauthBody,
	ownProofBody,
	passkeyConfirmer,
	reauthOffer,
	type ReauthProof
} from './reauthOffer';

describe('reauthOffer (contract fixture)', () => {
	it.each(fixture.cases)('$name', (c) => {
		const person = {
			hasPassword: c.person.hasPassword,
			mfa: { totp: c.person.totp, passkeys: c.person.passkeys },
			linked: c.person.linked
		};
		expect(reauthOffer(person, c.route, c.env)).toEqual(c.offer);
	});

	it('names the routes as the fixture does', () => {
		expect(ACCOUNT_ROUTE).toEqual({ password: true, passkey: true, provider: true });
		expect(ADMIN_ROUTE).toEqual({ password: true, passkey: true, provider: true });
	});
});

describe('proof bodies', () => {
	const cases: { proof: ReauthProof; own: object; admin: object | null }[] = [
		{ proof: { kind: 'password', password: 'pw' }, own: { password: 'pw' }, admin: { currentPassword: 'pw' } },
		{
			proof: { kind: 'password', password: 'pw', code: ' 123456 ' },
			own: { password: 'pw', code: '123456' },
			admin: { currentPassword: 'pw', code: '123456' }
		},
		{
			proof: { kind: 'passkey', confirmation: 'pk' },
			own: { passkeyConfirmation: 'pk' },
			admin: { passkeyConfirmation: 'pk' }
		},
		// #367 (contract 146): administrator routes take a linked-account confirmation too.
		{
			proof: { kind: 'provider', confirmation: 'pc', code: '1' },
			own: { providerConfirmation: 'pc', code: '1' },
			admin: { providerConfirmation: 'pc', code: '1' }
		},
		{
			proof: { kind: 'provider', confirmation: 'pc', code: '' },
			own: { providerConfirmation: 'pc' },
			admin: { providerConfirmation: 'pc' }
		}
	];
	it.each(cases)('$proof.kind', ({ proof, own, admin }) => {
		expect(ownProofBody(proof)).toEqual(own);
		expect(adminReauthBody(proof)).toEqual(admin);
	});
});

describe('passkeyConfirmer', () => {
	const options = { challenge: 'Y2hhbGxlbmdl', rpId: 'qinqin.example.org', userVerification: 'required' };
	const api = {
		passkeyConfirmBegin: async () => ({ ceremony: 'k', publicKey: options, expiresAt: '' }),
		passkeyConfirmFinish: async () => ({ confirmation: 'conf', expiresAt: '' })
	};
	const browser = (get: () => Promise<Credential | null>) =>
		({ navigator: { credentials: { get, create: async () => null } } }) as unknown as Window;
	const cred = { toJSON: () => ({ id: 'Y3JlZA' }) } as unknown as Credential;

	it('resolves to the confirmation token', async () => {
		expect(
			await passkeyConfirmer(
				browser(async () => cred),
				api
			)()
		).toBe('conf');
	});

	it('resolves to null when the person cancelled the dialog', async () => {
		expect(
			await passkeyConfirmer(
				browser(async () => null),
				api
			)()
		).toBeNull();
		const closed = async () => {
			throw new DOMException('closed', 'NotAllowedError');
		};
		expect(await passkeyConfirmer(browser(closed), api)()).toBeNull();
	});

	it('throws when it failed or the browser has no passkeys', async () => {
		const broken = async () => {
			throw new DOMException('bad', 'SecurityError');
		};
		await expect(passkeyConfirmer(browser(broken), api)()).rejects.toThrow();
		await expect(passkeyConfirmer({ navigator: {} } as unknown as Window, api)()).rejects.toThrow(
			'passkeys unavailable'
		);
	});
});
