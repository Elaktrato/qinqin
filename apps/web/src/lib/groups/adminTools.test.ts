import { describe, expect, it } from 'vitest';
import { adminNeeds, adminTools } from './adminTools.ts';

describe('the group admin page (#364 GroupAdmin board)', () => {
	it('lists what needs the group admin, with counts, only when there is something', () => {
		expect(adminNeeds(7, { reports: 1, corrections: 2 }).map((r) => [r.id, r.count, r.href])).toEqual([
			['reports', 1, '/groups/7/admin/reports'],
			['corrections', 2, '/groups/7/admin/corrections']
		]);
		expect(adminNeeds(7, { reports: 0, corrections: 2 }).map((r) => r.id)).toEqual(['corrections']);
		expect(adminNeeds(7, { reports: 0, corrections: 0 })).toEqual([]);
	});
	it('lists the tools of the group, the feed only while shareActivity is allowed', () => {
		const ids = (feed: boolean) => adminTools(7, { feed }).map((r) => r.id);
		expect(ids(true)).toEqual([
			'manage',
			'invites',
			'announcements',
			'permissions',
			'defaults',
			'dictionaries',
			'activity',
			'feed',
			'class'
		]);
		expect(ids(false)).not.toContain('feed');
		for (const r of adminTools(7, { feed: true })) expect(r.href.startsWith('/groups/7/')).toBe(true);
	});
});
