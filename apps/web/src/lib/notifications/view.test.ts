import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/notifications/items.json';
import { decodeInbox, type NotificationItem } from '#lib/api/notifications.ts';
import { groupItems, itemHref, itemText } from './view.ts';

const items = decodeInbox(fx.list.answer).items;
const byKind = (k: string) => items.find((i) => i.kind === k)!;

describe('inbox view', () => {
	it('words every kind of the contract', () => {
		expect(items.map(itemText)).toEqual([
			'lena wants to be friends',
			'mei cheered you on',
			'4 people upvoted your mnemonic for 故乡',
			'Announcement: The server updates on Sunday at 22:00',
			'ana replied to your comment on “Market words”',
			'Your correction to 斤 was accepted',
			'Book club: “Reach your unit” is halfway through',
			'mei suggested 2 corrections to your journal entry',
			'ana and others left 3 comments on “Taipei trip”',
			'mei commented on your shared journal entry'
		]);
	});
	it('the other phases and counts', () => {
		const ch = byKind('challenge');
		expect(itemText({ ...ch, phase: 'start' })).toBe('Book club: “Reach your unit” starts today');
		expect(itemText({ ...ch, phase: 'lastDay' })).toBe('Book club: last day of “Reach your unit”');
		expect(itemText({ ...byKind('cheer'), phase: 'studyTogether' })).toBe('mei asks to study together');
		expect(itemText({ ...byKind('upvote'), count: 1 })).toBe('1 person upvoted your mnemonic for 故乡');
	});
	it('where each item opens', () => {
		expect(items.map(itemHref)).toEqual([
			'/people/12',
			'/people/7',
			'/entry/5120',
			'/announcements',
			'/flashcards/shared/17',
			'/corrections',
			'/challenges/6',
			'/shared-journal/14',
			'/flashcards/shared/21',
			'/shared-journal/14'
		]);
		expect(itemHref({ ...byKind('cheer'), actor: null })).toBe('/notifications');
	});
	it('groups into Today, This week and Earlier by the local day', () => {
		const at = (iso: string): NotificationItem => ({ ...items[0], at: iso });
		const now = new Date('2026-12-05T12:00:00');
		const groups = groupItems(
			[
				at('2026-12-05T08:00:00'),
				at('2026-12-04T22:00:00'),
				at('2026-11-29T10:00:00'),
				at('2026-11-28T10:00:00')
			],
			now
		);
		expect(groups.map((g) => [g.label, g.items.length])).toEqual([
			['Today', 1],
			['This week', 2],
			['Earlier', 1]
		]);
		expect(groupItems([], now)).toEqual([]);
	});
});
