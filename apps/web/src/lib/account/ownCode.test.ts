import { describe, expect, it } from 'vitest';
import { ownCodeKind } from './ownCode';

describe('ownCodeKind', () => {
	it('asks for what the account signs in with (#424)', () => {
		expect(ownCodeKind({ mfa: { totp: true, passkeys: 1 }, emailStep: false })).toBe('totp');
		expect(ownCodeKind({ mfa: { totp: false, passkeys: 2 } })).toBe('recovery');
		expect(ownCodeKind({ mfa: { totp: false, passkeys: 0 }, emailStep: true })).toBe('email');
		expect(ownCodeKind({ mfa: { totp: false, passkeys: 0 }, emailStep: false })).toBe('none');
		expect(ownCodeKind(null)).toBe('none');
	});
});
