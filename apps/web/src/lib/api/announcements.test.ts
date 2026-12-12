import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/announcements/announcements.json';
import type { Announcement, AnnouncementItem, PublicAnnouncement } from './announcements';

// docs/contracts/announcements/announcements.json (replayed against the server by contract_announcements_test.go):
// every answer has exactly the members the client's types read.
const ITEM: (keyof AnnouncementItem)[] = [
	'id',
	'group',
	'severity',
	'lang',
	'title',
	'body',
	'translations',
	'startsAt',
	'endsAt',
	'active',
	'dismissed'
];
const PUBLIC: (keyof PublicAnnouncement)[] = [
	'id',
	'severity',
	'lang',
	'title',
	'body',
	'translations',
	'startsAt',
	'endsAt'
];
const FULL: (keyof Announcement)[] = [
	'id',
	'group',
	'audience',
	'groups',
	'severity',
	'lang',
	'title',
	'body',
	'translations',
	'startsAt',
	'endsAt',
	'email',
	'mailDone',
	'author',
	'createdAt',
	'updatedAt'
];
const keys = (o: object) => Object.keys(o).sort();
const sorted = (k: string[]) => [...k].sort();

describe('announcements.json answers decode with the client types', () => {
	it('a reader never sees the author', () => {
		for (const a of fx.list.body.announcements) expect(keys(a)).toEqual(sorted(ITEM));
		for (const a of fx.public.body.announcements) expect(keys(a)).toEqual(sorted(PUBLIC));
		expect(JSON.stringify(fx.list.body)).not.toContain('author');
	});
	it('the managers', () => {
		expect(keys(fx.group_create.body.announcement)).toEqual(sorted(FULL));
		for (const a of fx.group_list.body.announcements) expect(keys(a)).toEqual(sorted(FULL));
		expect(keys(fx.admin_create.body.announcement)).toEqual(sorted(FULL));
		expect(keys(fx.admin_list.body)).toEqual(['announcements', 'mail']);
		expect(fx.admin_create.body.announcement.group).toBeNull();
	});
	it('the error codes have catalogue text', async () => {
		const { API_ERROR_KEYS } = await import('./apiErrors');
		for (const c of [fx.dismiss_not_visible, fx.group_email, fx.admin_email_unavailable])
			expect(API_ERROR_KEYS[c.body.error]).toBeTruthy();
		expect(API_ERROR_KEYS['announcement_limit']).toBeTruthy();
	});
});
