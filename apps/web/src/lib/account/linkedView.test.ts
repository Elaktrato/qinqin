import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import type { LinkedAccounts } from '#lib/api/oidc.ts';
import { canUnlink, linkedRows, linkedSectionShown } from './linkedView';

const fixture = JSON.parse(
	readFileSync(join(__dirname, '../../../../../docs/contracts/auth/oidc.json'), 'utf8')
) as Record<string, { body: unknown }>;
const list = fixture.list.body as LinkedAccounts;

describe('linkedRows', () => {
	it('shows every enabled provider, linked or not, and links to a provider no longer offered', () => {
		const data: LinkedAccounts = {
			...list,
			providers: [...list.providers, { slug: 'google', name: 'Google' }],
			links: [
				...list.links,
				{
					id: 9,
					providerId: 7,
					slug: 'old',
					name: 'Old SSO',
					email: null,
					createdAt: '2026-11-01T00:00:00Z',
					lastUsedAt: null
				}
			]
		};
		const rows = linkedRows(data, new Date('2026-12-02T13:00:00Z'), 'UTC');
		expect(rows.map((r) => [r.slug, r.link?.id ?? null, r.canLink])).toEqual([
			['kc', 1, false],
			['google', null, true],
			['old', 9, false]
		]);
		expect(rows[0].detail).toContain('alice@corp.example');
		expect(rows[1].detail).toBe('Not linked');
	});
});

describe('canUnlink', () => {
	it('keeps the last way to sign in', () => {
		expect(canUnlink(list)).toBe(true); // a password remains
		const only = { ...list, hasPassword: false, passkeys: 0 };
		expect(canUnlink(only)).toBe(false);
		expect(canUnlink({ ...only, passkeys: 1 })).toBe(true);
		expect(canUnlink({ ...only, links: [...list.links, { ...list.links[0], id: 2, slug: 'g' }] })).toBe(true);
	});
});

describe('linkedSectionShown', () => {
	it('hides the section on a server without providers and without links', () => {
		expect(linkedSectionShown(list)).toBe(true);
		expect(linkedSectionShown({ ...list, providers: [], links: [] })).toBe(false);
		expect(linkedSectionShown({ ...list, providers: [] })).toBe(true);
		expect(linkedSectionShown(null)).toBe(false);
	});
});
