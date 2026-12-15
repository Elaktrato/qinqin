import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import { adminPerson, confirmRefusal } from './adminConfirm.svelte.ts';

describe('adminPerson', () => {
	it('takes the enabled linked accounts and the two-step state', () => {
		const linked = {
			available: true,
			providers: [{ slug: 'google', name: 'Google' }],
			links: [
				{ id: 1, providerId: 1, slug: 'google', name: 'Google', email: null, createdAt: '', lastUsedAt: null },
				{ id: 2, providerId: 2, slug: 'gone', name: 'Old SSO', email: null, createdAt: '', lastUsedAt: null }
			],
			hasPassword: false,
			passkeys: 0
		};
		expect(adminPerson(linked, { totp: true })).toEqual({
			hasPassword: false,
			mfa: { totp: true },
			linked: [{ slug: 'google', name: 'Google' }]
		});
	});
	it('falls back to a password and no links when the list is unknown', () => {
		expect(adminPerson(null, undefined)).toEqual({ hasPassword: true, mfa: undefined, linked: [] });
	});
});

describe('confirmRefusal', () => {
	const err = (code: string, status = 403) =>
		new ApiError(status, JSON.stringify({ error: code, message: 'server words' }));
	it('words a refused confirmation and says which field to fix', () => {
		expect(confirmRefusal(err('wrong_password'))).toMatchObject({ reauth: true, focus: 'password' });
		expect(confirmRefusal(err('code_invalid'))).toMatchObject({ reauth: true, focus: 'code' });
		expect(confirmRefusal(err('confirmation_invalid'))).toMatchObject({ reauth: true, focus: null });
		expect(confirmRefusal(err('wrong_password')).text).not.toBe('');
	});
	it('leaves other errors to the action', () => {
		expect(confirmRefusal(err('last_admin', 409)).reauth).toBe(false);
		expect(confirmRefusal(new Error('net')).reauth).toBe(false);
	});
});
