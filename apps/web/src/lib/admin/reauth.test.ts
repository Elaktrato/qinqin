import { describe, expect, it } from 'vitest';
import errors from '../../../../../docs/contracts/auth/errors.json';
import { reauthErrorFallback, reauthError } from './reauth';

describe('reauthError', () => {
	it('words the re-authentication refusals with fixed sentences', () => {
		expect(reauthError('wrong_password')).toBe('Your password is wrong.');
		expect(reauthError('password_required')).toBe('Enter your own password.');
		expect(reauthError('code_invalid')).toBe(
			'That code is not right. Use a current authenticator code or an unused recovery code.'
		);
		expect(reauthError('rate_limited')).toContain('Too many tries');
		expect(reauthError('busy')).toContain('busy');
		expect(reauthError('something_new')).toBe(reauthErrorFallback());
		expect(reauthError(undefined, 'Could not delete the account.')).toBe('Could not delete the account.');
		expect(reauthError('confirmation_invalid')).toBe(
			'The passkey confirmation has expired or was already used. Confirm again.'
		);
		for (const code of [
			'wrong_password',
			'password_required',
			'code_invalid',
			'rate_limited',
			'busy',
			'confirmation_invalid'
		]) {
			expect(Object.keys(errors)).toContain(code);
		}
	});
});
