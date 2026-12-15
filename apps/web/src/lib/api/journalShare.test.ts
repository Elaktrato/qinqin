import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/journal-sharing/api.json';
import {
	decodeSharedEntry,
	NOTICE_KINDS,
	SHARE_LIMITS,
	type EntryShare,
	type ListedShare,
	type ShareNotice
} from './journalShare';

// docs/contracts/journal-sharing/api.json (compared with a live server by contract_journal_share_test.go): every
// answer has exactly the members the client's types read.
const keys = (o: object) => Object.keys(o).sort();
const sorted = (k: string[]) => [...k].sort();

describe('journal-sharing api.json', () => {
	it('decodes a shared entry unchanged', () => {
		expect(decodeSharedEntry(fx.entry.answer)).toEqual(fx.entry.answer);
	});
	it('the other answers and the limits', () => {
		expect(keys(fx.share.answer.share)).toEqual(
			sorted(['id', 'entryId', 'createdAt', 'people', 'groups'] satisfies (keyof EntryShare)[])
		);
		for (const l of [...fx.list.answer.withMe, ...fx.list.answer.mine])
			expect(keys(l)).toEqual(
				sorted([
					'id',
					'owner',
					'title',
					'date',
					'updatedAt',
					'comments',
					'sharedAt'
				] satisfies (keyof ListedShare)[])
			);
		for (const n of fx.notices.answer.notices)
			expect(keys(n)).toEqual(
				sorted(['id', 'shareId', 'what', 'username', 'title', 'createdAt'] satisfies (keyof ShareNotice)[])
			);
		expect([...NOTICE_KINDS]).toEqual(fx.noticeKinds);
		expect(SHARE_LIMITS).toMatchObject({
			maxPeople: fx.limits.maxPeople,
			maxGroups: fx.limits.maxGroups,
			commentRunes: fx.limits.commentRunes,
			fieldRunes: fx.limits.fieldRunes
		});
	});
	it('reads a broken answer leniently', () => {
		const out = decodeSharedEntry({
			corrections: [
				{ id: 1, text: 'x', kind: 'correction' },
				{
					id: 2,
					text: 'y',
					kind: 'correction',
					annotation: { id: 'p2', quote: 'a', kind: 'bogus' },
					status: 'weird'
				}
			],
			comments: [null, { id: 3 }]
		});
		expect(out.corrections).toHaveLength(1);
		expect(out.corrections[0].status).toBe('open');
		expect(out.corrections[0].annotation?.kind).toBe('mistake');
		expect(out.comments).toEqual([]);
	});
});
