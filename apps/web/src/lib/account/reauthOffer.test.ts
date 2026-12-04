// The confirm sheet's ways to re-authenticate (docs/contracts/auth/reauth-offer.json, #355) and the bodies a proof
// becomes for an own-account route and an administrator route.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/auth/reauth-offer.json';
import { ACCOUNT_ROUTE, ADMIN_ROUTE, adminReauthBody, ownProofBody, reauthOffer, type ReauthProof } from './reauthOffer';

describe('reauthOffer (contract fixture)', () => {
	it.each(fixture.cases)('$name', (c) => {
		const person = { hasPassword: c.person.hasPassword, mfa: { totp: c.person.totp, passkeys: c.person.passkeys }, linked: c.person.linked };
		expect(reauthOffer(person, c.route, c.env)).toEqual(c.offer);
	});

	it('names the routes as the fixture does', () => {
		expect(ACCOUNT_ROUTE).toEqual({ password: true, passkey: true, provider: true });
		expect(ADMIN_ROUTE).toEqual({ password: true, passkey: true, provider: false });
	});
});

describe('proof bodies', () => {
	const cases: { proof: ReauthProof; own: object; admin: object | null }[] = [
		{ proof: { kind: 'password', password: 'pw' }, own: { password: 'pw' }, admin: { currentPassword: 'pw' } },
		{ proof: { kind: 'password', password: 'pw', code: ' 123456 ' }, own: { password: 'pw', code: '123456' }, admin: { currentPassword: 'pw', code: '123456' } },
		{ proof: { kind: 'passkey', confirmation: 'pk' }, own: { passkeyConfirmation: 'pk' }, admin: { passkeyConfirmation: 'pk' } },
		{ proof: { kind: 'provider', confirmation: 'pc', code: '1' }, own: { providerConfirmation: 'pc', code: '1' }, admin: null },
		{ proof: { kind: 'provider', confirmation: 'pc', code: '' }, own: { providerConfirmation: 'pc' }, admin: null }
	];
	it.each(cases)('$proof.kind', ({ proof, own, admin }) => {
		expect(ownProofBody(proof)).toEqual(own);
		if (admin) expect(adminReauthBody(proof)).toEqual(admin);
		else expect(() => adminReauthBody(proof)).toThrow();
	});
});
