import { describe, expect, it } from 'vitest';
import type { AuditEvent } from '#lib/api/adminSettings.ts';
import { AUDIT_FILTERS, auditDays, auditKind } from './auditView';

const ev = (id: number, at: string, action: string, actor: string | null = 'alice'): AuditEvent => ({
	id,
	at,
	action,
	actor: actor ? { id: 1, name: actor } : null,
	target: { id: 2, name: 'bobby' },
	detail: {}
});

describe('auditKind', () => {
	it('sorts actions into the filters', () => {
		expect(auditKind('user_disabled')).toBe('admin');
		expect(auditKind('sessions_revoked')).toBe('admin');
		expect(auditKind('password_changed')).toBe('signins');
		expect(auditKind('oidc_sign_in')).toBe('signins');
		expect(auditKind('passkey_added')).toBe('signins');
		expect(auditKind('report_created')).toBe('reports');
		expect(auditKind('shared_deck_removed')).toBe('reports');
		expect(auditKind('approve')).toBe('reports');
		expect(auditKind('something_new')).toBe('admin');
	});
	it('offers All first', () => {
		expect(AUDIT_FILTERS[0]).toBe('all');
	});
});

describe('auditDays', () => {
	const now = new Date(2026, 11, 5, 15, 0);
	const local = (d: number, h: number) => new Date(2026, 11, d, h, 30).toISOString();
	const events = [
		ev(5, local(5, 14), 'user_disabled'),
		ev(4, local(5, 9), 'password_changed'),
		ev(3, local(4, 18), 'report_created'),
		ev(2, local(1, 8), 'user_created', null)
	];

	it('groups the events by local day, newest first, Today and Yesterday by name', () => {
		const days = auditDays(events, 'all', now);
		expect(days.map((d) => d.items.map((i) => i.id))).toEqual([[5, 4], [3], [2]]);
		expect(days[0].label).toBe('Today');
		expect(days[1].label).toBe('Yesterday');
		expect(days[2].label).not.toBe('');
	});

	it('names the actor (or the server) and says what happened', () => {
		const [today] = auditDays(events, 'all', now);
		expect(today.items[0].who).toBe('alice');
		expect(today.items[0].text).toContain('bobby');
		const system = auditDays(events, 'all', now)[2].items[0];
		expect(system.who).toBe('System');
	});

	it('filters', () => {
		expect(auditDays(events, 'signins', now).flatMap((d) => d.items.map((i) => i.id))).toEqual([4]);
		expect(auditDays(events, 'reports', now).flatMap((d) => d.items.map((i) => i.id))).toEqual([3]);
		expect(auditDays(events, 'admin', now).flatMap((d) => d.items.map((i) => i.id))).toEqual([5, 2]);
	});
});
