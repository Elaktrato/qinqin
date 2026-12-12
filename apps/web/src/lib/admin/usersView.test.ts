import { DEFAULT_POLICY, failedRules } from '#lib/account/passwordRules.ts';
import { describe, expect, it } from 'vitest';
import type { AdminUserDto } from '#lib/api/adminUsers.ts';
import {
	USER_FILTERS,
	accountView,
	actionNeedsReauth,
	generateTempPassword,
	lastAdminReason,
	lastSeenLabel,
	sampleChars,
	userListRows,
	type UserFilter
} from './usersView';

const u = (id: number, o: Partial<AdminUserDto> = {}): AdminUserDto => ({
	id,
	username: `user${id}`,
	email: null,
	emailVerified: false,
	admin: false,
	disabled: false,
	mustChangePassword: false,
	createdAt: '2026-01-01T00:00:00Z',
	lastSeenAt: null,
	...o
});
const now = new Date('2026-11-15T12:00:00Z');

describe('userListRows (#367, AdminUsers)', () => {
	const users = [
		u(1, { username: 'elak', admin: true, lastSeenAt: '2026-11-15T11:59:50Z', mfa: { totp: true, email: false } }),
		u(2, { username: 'mei', admin: true, mfa: { totp: false, email: false, passkeys: 1 } }),
		u(3, { username: 'ana', email: 'ana@example.org', mfa: { totp: true, email: false } }),
		u(4, { username: 'sam', disabled: true, mfa: { totp: true, email: false } }),
		u(5, { username: 'lena', mfa: { totp: false, email: false } }),
		u(6, { username: 'tomas', mustChangePassword: true, mfa: { totp: true, email: false } })
	];

	it('names the role and when they were last seen, the own row marked', () => {
		const rows = userListRows(users, 'all', '', 1, now);
		expect(rows[0]).toMatchObject({ id: 1, username: 'elak', self: true, sub: 'Admin · Just now' });
		expect(rows[2].sub).toBe('Member · Never');
	});

	it('flags what needs attention in words', () => {
		const flag = (id: number) => userListRows(users, 'all', '', 1, now).find((r) => r.id === id)?.flag;
		expect(flag(4)).toBe('Disabled');
		expect(flag(5)).toBe('No two-step sign-in');
		expect(flag(6)).toBe('Must choose a new password');
		expect(flag(3)).toBeUndefined();
	});

	it('filters and searches by user name or address', () => {
		const ids = (f: UserFilter, q = '') => userListRows(users, f, q, 1, now).map((r) => r.id);
		expect(ids('admins')).toEqual([1, 2]);
		expect(ids('disabled')).toEqual([4]);
		expect(ids('noTwoStep')).toEqual([5]);
		expect(ids('all', 'AN')).toEqual([3]);
		expect(ids('all', 'example.org')).toEqual([3]);
		expect(USER_FILTERS).toEqual(['all', 'admins', 'disabled', 'noTwoStep']);
	});
});

describe('accountView (#367, AdminUser)', () => {
	it('keeps the own account out of disable, delete and the two-step reset', () => {
		const v = accountView(
			u(1, { admin: true, mfa: { totp: true, email: false } }),
			[u(1, { admin: true }), u(2, { admin: true })],
			1
		);
		expect(v).toMatchObject({
			self: true,
			canDisable: false,
			canDelete: false,
			canResetMfa: false,
			lastAdmin: false
		});
	});

	it('guards the last active administrator with the reason', () => {
		const v = accountView(u(1, { admin: true }), [u(1, { admin: true }), u(2)], 2);
		expect(v.lastAdmin).toBe(true);
		expect(v.lastAdminReason).toBe(lastAdminReason());
	});

	it('offers the two-step reset only to someone who has a second step, Remove picture only with a picture', () => {
		expect(accountView(u(3), [u(3)], 1).canResetMfa).toBe(false);
		expect(accountView(u(3, { mfa: { totp: false, email: true } }), [u(3)], 1).canResetMfa).toBe(true);
		expect(accountView(u(3), [u(3)], 1).hasPicture).toBe(false);
		expect(accountView(u(3, { avatarUrl: '/api/avatars/3/x' }), [u(3)], 1).hasPicture).toBe(true);
	});
});

describe('lastSeenLabel', () => {
	it('words the age from an injected now', () => {
		expect(lastSeenLabel(null, now)).toBe('Never');
		expect(lastSeenLabel('2026-11-15T11:59:50Z', now)).toBe('Just now');
		expect(lastSeenLabel('2026-11-15T11:55:00Z', now)).toBe('5 minutes ago');
		expect(lastSeenLabel('2026-11-15T09:00:00Z', now)).toBe('3 hours ago');
		expect(lastSeenLabel('2026-11-13T12:00:00Z', now)).toBe('2 days ago');
	});
});

describe('generateTempPassword', () => {
	it('returns four groups of four characters from the alphabet that meet the password policy', () => {
		for (let i = 0; i < 50; i++) {
			const pw = generateTempPassword();
			expect(pw).toMatch(/^([A-HJ-NP-Za-km-z2-9]{4}-){3}[A-HJ-NP-Za-km-z2-9]{4}$/);
			expect(failedRules(DEFAULT_POLICY, 'someone', pw)).toEqual([]);
		}
	});
	it('maps bytes with rejection sampling', () => {
		// 255 and 228 are rejected (limit 228 = 4 x 57); 0 -> 'A', 1 -> 'B'
		const bytes = [
			255, 228, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1
		];
		const pw = sampleChars(16, (b) => {
			b.set(bytes.slice(0, b.length));
			return b;
		});
		expect(pw).toBe('ABABABABABABABAB');
	});
	// The regression behind an OOM in the old accounts test (UsersAdmin, before #367): a random source that keeps giving the same byte made
	// the old "draw again until every class is there" loop run forever, allocating each round.
	it('always ends, with every character class, even when the random source repeats one byte', () => {
		for (const byte of [0, 3, 30, 56, 227]) {
			const pw = generateTempPassword((b) => b.fill(byte));
			expect(pw).toMatch(/^([A-HJ-NP-Za-km-z2-9]{4}-){3}[A-HJ-NP-Za-km-z2-9]{4}$/);
			expect(failedRules(DEFAULT_POLICY, 'someone', pw)).toEqual([]);
		}
	});
	it('refuses a random source that never gives a usable byte instead of hanging', () => {
		expect(() => generateTempPassword((b) => b.fill(255))).toThrow(/random/);
		expect(() => sampleChars(4, (b) => b.fill(255))).toThrow(/random/);
	});
});

describe('password-gated actions (admin-reauth.json, contract 146)', () => {
	it('re-authenticates every action that locks someone out, signs them out or removes their data', () => {
		const admin = { admin: true, self: false };
		const plain = { admin: false, self: false };
		const own = { admin: true, self: true };
		for (const id of [
			'makeAdmin',
			'resetLink',
			'delete',
			'disable',
			'requirePasswordChange',
			'signOutEverywhere',
			'removePicture',
			'resetMfa'
		] as const) {
			expect(actionNeedsReauth(id, plain)).toBe(true);
		}
		expect(actionNeedsReauth('removeAdmin', admin)).toBe(true);
		expect(actionNeedsReauth('removeAdmin', own)).toBe(false);
		for (const id of ['enable', 'revokeResetLink'] as const) expect(actionNeedsReauth(id, admin)).toBe(false);
	});
});
