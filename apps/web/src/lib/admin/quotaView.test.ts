import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/storage/quotas.json';
import {
	QUOTA_KEYS,
	type MyStorage,
	type QuotaLimits,
	type QuotasAnswer,
	type StorageFilesPage,
	type OrphansAnswer
} from '#lib/api/adminStorage.ts';
import { limitText, limitsLine, manageLink, parseLimit, parseLimits, usageLine, usageNotice } from './quotaView';

// docs/contracts/storage/quotas.json (#317): the keys and the answers the server sends decode into the web's types.
describe('docs/contracts/storage/quotas.json', () => {
	it('has the web keys', () => {
		expect(fixture.keys).toEqual(QUOTA_KEYS);
	});
	it('decodes the answers', () => {
		const q = fixture.answers.quotas.answer as QuotasAnswer;
		expect(q.groups[0].limits.avatars).toBe(0);
		expect(limitsLine(q.server)).toContain('GB');
		const files = fixture.answers.files.answer as StorageFilesPage;
		expect(Object.keys(files.files[0]).sort()).toEqual([
			'bytes',
			'category',
			'files',
			'modifiedAt',
			'userId',
			'username'
		]);
		const o = fixture.answers.orphans.answer as OrphansAnswer;
		expect(o.files).toBe(o.orphans.reduce((n, x) => n + x.files, 0));
		const mine = fixture.answers.mine.answer as MyStorage;
		expect(usageNotice(mine)?.level).toBe('near');
	});
	it('names the refusal the error catalogue maps', () => {
		expect(fixture.refusal).toMatchObject({ status: 413, code: 'quota_exceeded' });
	});
});

describe('limit fields', () => {
	it('round-trips megabytes', () => {
		expect(limitText(null)).toBe('');
		expect(limitText(0)).toBe('0');
		expect(limitText(1_500_000)).toBe('1.5');
		expect(parseLimit('')).toBeNull();
		expect(parseLimit(' 0 ')).toBe(0);
		expect(parseLimit('1,5')).toBe(1_500_000);
		expect(parseLimit('-1')).toBeUndefined();
		expect(parseLimit('abc')).toBeUndefined();
	});
	it('parses a form or names the bad key', () => {
		expect(parseLimits({ total: '100', books: '', journalPhotos: '0', avatars: '' })).toEqual({
			limits: { total: 100_000_000, books: null, journalPhotos: 0, avatars: null } satisfies QuotaLimits
		});
		expect(parseLimits({ total: '1', books: 'x', journalPhotos: '', avatars: '' })).toEqual({ bad: 'books' });
	});
});

describe('the user view', () => {
	const base: MyStorage = { categories: [], totalBytes: 0, totalLimitBytes: 0, near: [], full: [] };
	it('has no notice without a quota', () => {
		expect(usageNotice(base)).toBeNull();
	});
	it('prefers a full limit to a near one', () => {
		const n = usageNotice({
			...base,
			near: [{ key: 'total', usedBytes: 9, limitBytes: 10 }],
			full: [{ key: 'books', usedBytes: 5, limitBytes: 5 }]
		});
		expect(n?.level).toBe('full');
	});
	it('shows a limit only when one applies', () => {
		expect(usageLine(2000, 0)).not.toContain('5');
		expect(usageLine(2000, 5000)).toContain('5');
		expect(manageLink('books')).toBe('/reader');
		expect(manageLink('aiAudio')).toBe('');
	});
});
