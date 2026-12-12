import { describe, expect, it } from 'vitest';
import { fakeApi, fakeDocument } from '#lib/testing/context.ts';
import type { AnnouncementItem } from '#lib/api/announcements.ts';
import { Announcements } from './state.svelte';

const item = (o: Partial<AnnouncementItem>): AnnouncementItem => ({
	id: 1,
	group: null,
	severity: 'info',
	lang: 'en',
	title: 't',
	body: 'b',
	translations: [],
	startsAt: '2026-12-02T09:00:00Z',
	endsAt: null,
	active: true,
	dismissed: false,
	...o
});
const now = Date.parse('2026-12-02T10:00:00Z');

describe('Announcements', () => {
	it('loads on start, shows the banner order and follows the tab coming back', async () => {
		let list = [
			item({ id: 1 }),
			item({ id: 2, severity: 'important', startsAt: '2026-12-01T00:00:00Z' }),
			item({ id: 3, dismissed: true }),
			item({ id: 4, active: false })
		];
		const api = fakeApi({ 'GET /api/announcements': () => ({ announcements: list }) });
		const doc = fakeDocument();
		const s = new Announcements({ api, now: () => now, alive: () => true, document: doc });
		s.start();
		s.start(); // once
		await Promise.resolve();
		await Promise.resolve();
		expect(api).toHaveBeenCalledTimes(1);
		expect(s.banner.map((a) => a.id)).toEqual([2, 1]);
		list = [item({ id: 5 })];
		doc.dispatch(new Event('visibilitychange'));
		await Promise.resolve();
		await Promise.resolve();
		expect(s.list.map((a) => a.id)).toEqual([5]);
		s.dispose();
		doc.dispatch(new Event('visibilitychange'));
		expect(api).toHaveBeenCalledTimes(2);
	});
	it('dismiss hides at once and brings the banner back when the server refuses', async () => {
		let fail = false;
		const api = fakeApi({
			'GET /api/announcements': { announcements: [item({ id: 1 })] },
			'POST /api/announcements/1/dismiss': () => {
				if (fail) throw new Error('offline');
				return undefined;
			}
		});
		const s = new Announcements({ api, now: () => now, alive: () => true, document: null });
		await s.load();
		await s.dismiss(1);
		expect(s.banner).toEqual([]);
		await s.load();
		fail = true;
		await expect(s.dismiss(1)).rejects.toThrow();
		expect(s.banner.map((a) => a.id)).toEqual([1]);
	});
	it('a load that fails shows nothing; a late answer after the session ended is dropped', async () => {
		let alive = true;
		const api = fakeApi({ 'GET /api/announcements': () => ({ announcements: [item({ id: 1 })] }) });
		const s = new Announcements({ api, now: () => now, alive: () => alive, document: null });
		const p = s.load();
		alive = false;
		await p;
		expect(s.list).toEqual([]);
		const failing = new Announcements({ api: fakeApi({}), now: () => now, alive: () => true, document: null });
		await failing.load();
		expect(failing.failed).toBe(true);
		expect(failing.banner).toEqual([]);
	});
});
