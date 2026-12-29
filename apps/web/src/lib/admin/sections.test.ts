import { describe, expect, it } from 'vitest';
import { formatBytes } from '#lib/i18n/format.ts';
import {
	ADMIN_GROUPS,
	ADMIN_SECTIONS,
	ADMIN_SECTION_LABELS,
	adminHomeHref,
	adminSectionHref,
	adminSectionSub,
	adminTiles,
	adminUserHref,
	parseAdminSection
} from './sections';

describe('admin sections (#367)', () => {
	it('opens the home without a section, and for an unknown one', () => {
		expect(parseAdminSection(null)).toBe('home');
		expect(parseAdminSection('')).toBe('home');
		expect(parseAdminSection('nope')).toBe('home');
		expect(parseAdminSection('users')).toBe('users');
		expect(parseAdminSection('user')).toBe('user');
		expect(parseAdminSection('audit')).toBe('audit');
	});

	it('keeps the old addresses of merged sections', () => {
		expect(parseAdminSection('invites')).toBe('signups');
		expect(parseAdminSection('maintenance')).toBe('announcements');
		expect(parseAdminSection('corrections')).toBe('reports');
	});

	it('builds the addresses', () => {
		expect(adminHomeHref()).toBe('/settings?tab=admin');
		expect(adminSectionHref('security')).toBe('/settings?tab=admin&section=security');
		expect(adminUserHref(7)).toBe('/settings?tab=admin&section=user&id=7');
	});

	it('names every section', () => {
		for (const s of ADMIN_SECTIONS) expect(ADMIN_SECTION_LABELS[s]).not.toBe('');
	});

	it('lays the home out in six groups, every place at most once (the designer review)', () => {
		expect(ADMIN_GROUPS.map((g) => [g.id, g.tiles])).toEqual([
			['people', ['users', 'signups', 'groups', 'roles', 'overview']],
			['security', ['security', 'signin']],
			['content', ['languages', 'packs', 'speech', 'defaults']],
			['server', ['email', 'ai', 'branding', 'storage', 'inactivity']],
			['community', ['reports', 'problems', 'announcements']],
			['maintenance', ['health', 'backup', 'updates', 'audit', 'dashboard']]
		]);
		const ids = ADMIN_GROUPS.flatMap((g) => g.tiles);
		expect(new Set(ids).size).toBe(ids.length);
		for (const id of ids) expect(adminSectionSub(id), id).not.toBe('');
	});

	it('gives tiles their badges from the server totals only', () => {
		const groups = adminTiles({
			people: 14,
			waitingSignUps: 2,
			openReports: 0,
			newProblems: 3,
			healthToCheck: 1,
			storageBytes: 2048
		});
		const tile = (id: string) => groups.flatMap((g) => g.tiles).find((t) => t.id === id)!;
		expect(tile('users').badge).toBe('14');
		expect(tile('signups').badge).toBe('2');
		expect(tile('signups').badgeLabel).toMatch(/2/);
		expect(tile('reports').badge).toBeUndefined();
		expect(tile('problems').badge).toBe('3');
		expect(tile('problems').badgeLabel).toBe('3 new problem reports');
		expect(tile('health').badge).toBe('1');
		expect(tile('storage').badge).toBe(formatBytes(2048));
		expect(tile('packs').href).toBe('/settings?tab=admin&section=packs');
		expect(tile('languages').href).toBe('/settings?tab=admin&section=languages');
		expect(tile('ai').href).toBe('/settings?tab=admin&section=ai');
		expect(tile('speech').href).toBe('/settings?tab=admin&section=speech');
		expect(tile('speech').icon).toBe('sound');
		expect(tile('roles').href).toBe('/settings?tab=admin&section=roles');
	});

	it('shows no badges before the totals arrive', () => {
		for (const t of adminTiles(null).flatMap((g) => g.tiles)) expect(t.badge).toBeUndefined();
	});
});
