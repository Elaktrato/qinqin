import { describe, expect, it } from 'vitest';
import type { RegistrationList, RegistrationRequest } from '#lib/api/registrations.ts';
import { API_ERROR_KEYS } from '#lib/api/apiErrors.ts';
import fixture from '../../../../../docs/contracts/auth/registrations.json';
import { decidedText, noMailReason, preselectedGroups, registrationRows } from './registrationsView';

const req = (o: Partial<RegistrationRequest> = {}): RegistrationRequest => ({
	id: 1,
	username: 'newbie',
	email: 'newbie@example.org',
	createdAt: '2026-12-02T12:00:00Z',
	expiresAt: '2027-01-01T12:00:00Z',
	group: null,
	...o
});

describe('sign-ups view (#321)', () => {
	it('rows name the address or say there is none, and the group', () => {
		const [a, b] = registrationRows([req(), req({ id: 2, email: null, group: { id: 3, name: 'Class 3B' } })]);
		expect(a).toMatchObject({ username: 'newbie', email: 'newbie@example.org', hasEmail: true, group: null });
		expect(a.when).toContain('2026');
		expect(a.when).toContain('2027');
		expect(b).toMatchObject({ email: 'No address', hasEmail: false, group: 'Class 3B' });
	});
	it('says why no mail goes out', () => {
		expect(noMailReason(req(), true)).toBe('');
		expect(noMailReason(req({ email: null }), true)).toMatch(/gave no email address/);
		expect(noMailReason(req(), false)).toMatch(/not set up/);
	});
	it('words the decision with and without a mail', () => {
		expect(decidedText('approve', 'newbie', false)).toBe('newbie can sign in now.');
		expect(decidedText('approve', 'newbie', true)).toMatch(/email was sent/);
		expect(decidedText('deny', 'newbie', false)).toMatch(/deleted/);
		expect(decidedText('deny', 'newbie', true)).toMatch(/email was sent/);
	});
	it('pre-selects the invite group only while it exists', () => {
		const r = req({ group: { id: 3, name: 'Class' } });
		expect(preselectedGroups(r, [1, 3])).toEqual([3]);
		expect(preselectedGroups(r, [1])).toEqual([]);
		expect(preselectedGroups(req(), [1, 3])).toEqual([]);
	});
});

describe('registrations contract (docs/contracts/auth/registrations.json)', () => {
	it('decodes the list and renders its rows', () => {
		const list = fixture.list.body as RegistrationList;
		expect(list.max).toBe(200);
		const [row] = registrationRows(list.requests);
		expect(row).toMatchObject({
			id: 1,
			username: 'newbie',
			email: 'newbie@example.org',
			hasEmail: true,
			group: null
		});
	});
	it('knows the pending answer and every refusal code', () => {
		expect(fixture.submit.status).toBe(202);
		expect(fixture.submit.body).toEqual({ status: 'pending' });
		for (const c of [
			fixture.pending_login,
			fixture.queue_full,
			fixture.invalid_message,
			fixture.not_found,
			fixture.username_taken
		]) {
			expect(Object.hasOwn(API_ERROR_KEYS, c.body.error)).toBe(true);
		}
		expect(typeof fixture.approve.body.notified).toBe('boolean');
		expect(typeof fixture.deny.body.notified).toBe('boolean');
	});
});
