import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/auth/admin-bulk.json';
import { bulkNeedsCode, bulkRequest, canApply, doneText, effectiveOptions, NO_OPTIONS, previewLines } from './bulkView';

describe('bulk account actions (docs/contracts/auth/admin-bulk.json)', () => {
	it('says when accounts without a password are signed out instead (#337)', () => {
		const lines = previewLines({ ...fixture.preview.body, passwordless: 2 });
		expect(lines.at(-1)).toBe('2 accounts have no password (they sign in through a sign-in service): a required password change signs them out instead.');
		expect(previewLines(fixture.preview.body).some((l) => l.includes('no password'))).toBe(false);
	});

	it('a required change also signs out and revokes tokens', () => {
		expect(effectiveOptions({ ...NO_OPTIONS, requireChange: true })).toMatchObject({ signOut: true, revokeTokens: true });
		expect(effectiveOptions({ ...NO_OPTIONS, signOut: true })).toMatchObject({ revokeTokens: false });
	});

	it('needs an action', () => {
		expect(canApply(NO_OPTIONS)).toBe(false);
		expect(canApply({ ...NO_OPTIONS, revokeTokens: true, notify: true })).toBe(false);
		expect(canApply({ ...NO_OPTIONS, signOut: true })).toBe(true);
	});

	it('builds the request of the fixture', () => {
		const body = bulkRequest({ all: true }, { ...NO_OPTIONS, requireChange: true, notify: true }, { currentPassword: 'pw', code: '123456' }, true);
		expect(Object.keys(body).sort()).toEqual(Object.keys(fixture.require_change.request.body).sort().concat('revokeTokens', 'signOut').sort());
		expect(body).toMatchObject({ scope: { all: true }, requirePasswordChange: true, signOut: true, revokeTokens: true, notify: true });
		const sel = bulkRequest({ userIds: [2, 3] }, { ...NO_OPTIONS, signOut: true, revokeTokens: true }, { passkeyConfirmation: 'c' }, false);
		expect(sel).toEqual({ ...fixture.sign_out_selected.request.body, requirePasswordChange: false, notify: false, passkeyConfirmation: 'c' });
	});

	it('never asks to mail without a mail server', () => {
		expect(bulkRequest({ all: true }, { ...NO_OPTIONS, signOut: true, notify: true }, { currentPassword: 'x' }, false).notify).toBe(false);
	});

	it('asks for a code from an administrator with any second step', () => {
		expect(bulkNeedsCode({ totp: false, passkeys: 0 }, false)).toBe(false);
		expect(bulkNeedsCode({ totp: true }, false)).toBe(true);
		expect(bulkNeedsCode({ totp: false, passkeys: 1 }, false)).toBe(true);
		expect(bulkNeedsCode(undefined, true)).toBe(true);
	});

	it('describes the preview and the result', () => {
		expect(previewLines(fixture.preview.body)).toEqual([
			'This reaches 3 people with 4 active sessions.',
			'They hold 1 access token.',
			'You are included: you stay signed in here and are not asked for a new password.'
		]);
		expect(doneText(fixture.require_change.body)).toBe('Done: 3 people affected, 4 sessions ended, 1 access token revoked. 1 email is on its way.');
		expect(doneText({ ...fixture.sign_out_selected.body, tokens: 0 })).toBe('Done: 2 people affected, 3 sessions ended, 0 access tokens revoked.');
	});
});
