import { describe, expect, it } from 'vitest';
import errors from '../../../../../docs/contracts/auth/errors.json';
import { reauthErrorFallback, reauthBody, reauthCodeLabel, reauthError, reauthFocus, reauthNeedsCode, reauthReady } from './reauth';

describe('reauthNeedsCode', () => {
	it('asks for a code when the administrator has a second step other than email, or after the server asked for one', () => {
		expect(reauthNeedsCode({ totp: true }, false)).toBe(true);
		// #330 review accounts-1: a passkey as the second step needs a recovery code with the password
		expect(reauthNeedsCode({ totp: false, passkeys: 1 }, false)).toBe(true);
		expect(reauthNeedsCode({ totp: false, passkeys: 0 }, false)).toBe(false);
		expect(reauthNeedsCode(undefined, false)).toBe(false);
		// a stale copy of "me" (authenticator added in another tab) can still finish
		expect(reauthNeedsCode({ totp: false }, true)).toBe(true);
	});
});

describe('reauthCodeLabel', () => {
	it('names a recovery code when the second step is a passkey alone', () => {
		expect(reauthCodeLabel({ totp: true, passkeys: 1 })).toBe('admin.reauth.code');
		expect(reauthCodeLabel({ totp: false, passkeys: 2 })).toBe('admin.reauth.recoveryCode');
		expect(reauthCodeLabel(undefined)).toBe('admin.reauth.code');
	});
});

describe('reauthReady', () => {
	it('needs the password, and the code when one is asked for', () => {
		expect(reauthReady('', false, '')).toBe(false);
		expect(reauthReady('pw', false, '')).toBe(true);
		expect(reauthReady('pw', true, ' ')).toBe(false);
		expect(reauthReady('pw', true, '123456')).toBe(true);
	});
	it('is ready with a passkey confirmation alone', () => {
		expect(reauthReady('', true, '', 'conf')).toBe(true);
	});
});

describe('reauthBody', () => {
	it('sends the password, and the trimmed code only when one is asked for', () => {
		expect(reauthBody('pw', false, '123456')).toEqual({ currentPassword: 'pw' });
		expect(reauthBody('pw', true, ' 123456 ')).toEqual({ currentPassword: 'pw', code: '123456' });
		expect(reauthBody('pw', true, '')).toEqual({ currentPassword: 'pw' });
	});
	it('sends a passkey confirmation instead of the password and code', () => {
		expect(reauthBody('pw', true, '123456', 'conf')).toEqual({ passkeyConfirmation: 'conf' });
	});
});

describe('reauthError', () => {
	it('words the re-authentication refusals with fixed sentences', () => {
		expect(reauthError('wrong_password')).toBe('Your password is wrong.');
		expect(reauthError('password_required')).toBe('Enter your own password.');
		expect(reauthError('code_invalid')).toBe('That code is not right. Use a current authenticator code or an unused recovery code.');
		expect(reauthError('rate_limited')).toContain('Too many tries');
		expect(reauthError('busy')).toContain('busy');
		expect(reauthError('something_new')).toBe(reauthErrorFallback());
		expect(reauthError(undefined, 'Could not delete the account.')).toBe('Could not delete the account.');
		expect(reauthError('confirmation_invalid')).toBe('The passkey confirmation has expired or was already used. Confirm again.');
		for (const code of ['wrong_password', 'password_required', 'code_invalid', 'rate_limited', 'busy', 'confirmation_invalid']) {
			expect(Object.keys(errors)).toContain(code);
		}
	});
});

describe('reauthFocus', () => {
	it('sends focus to the field to fix and says which to clear', () => {
		expect(reauthFocus('code_invalid')).toEqual({ focus: 'code', clear: 'code' });
		expect(reauthFocus('wrong_password')).toEqual({ focus: 'password', clear: 'password' });
		expect(reauthFocus('busy')).toEqual({ focus: 'password', clear: null });
	});
});
