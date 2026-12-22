import { describe, expect, it } from 'vitest';
import { formatBytes } from '#lib/i18n/format.ts';
import fixture from '../../../../../docs/contracts/storage/storage.json';
import type { StorageAnswer, StorageUser } from '#lib/api/adminStorage.ts';
import {
	CATEGORY_LABELS,
	GROUP_LABELS,
	USER_CATEGORIES,
	canClearAIAudio,
	categoryRows,
	groupRows,
	itemLine,
	packTitle,
	pollDelay,
	scanLine,
	userParts
} from './storageView';

// docs/contracts/storage/storage.json: the categories, groups and answers the server sends.
const answer = fixture.answer as unknown as StorageAnswer;
const running = fixture.running as unknown as StorageAnswer;
const report = answer.report!;

describe('the contract', () => {
	it('labels every category and group the server reports', () => {
		expect(Object.keys(CATEGORY_LABELS).sort()).toEqual([...fixture.categories].sort());
		expect(Object.keys(GROUP_LABELS).sort()).toEqual([...fixture.groups].sort());
		expect([...USER_CATEGORIES]).toEqual(fixture.userCategories);
		for (const id of fixture.categories) expect(CATEGORY_LABELS[id as keyof typeof CATEGORY_LABELS]).not.toBe('');
	});
	it('reads the fixture answers', () => {
		expect(report.categories.map((c) => c.id)).toEqual(fixture.categories);
		expect(report.database.groups.map((g) => g.id)).toEqual(fixture.groups);
		expect(fixture.usersPage.answer.users[0].username).toBe('alice');
	});
});

describe('formatBytes', () => {
	it('uses decimal units in the format locale', () => {
		expect(formatBytes(0)).toBe('0 B');
		expect(formatBytes(999)).toBe('999 B');
		expect(formatBytes(1500)).toBe('1.5 kB');
		expect(formatBytes(52_000_000)).toBe('52 MB');
		expect(formatBytes(1_771_000_000)).toBe('1.8 GB');
		expect(formatBytes(3_200_000_000_000)).toBe('3.2 TB');
	});
});

describe('categoryRows', () => {
	it('lists the used categories largest first with their share', () => {
		const rows = categoryRows(report.categories, report.totalBytes);
		expect(rows.map((r) => r.id)).toEqual([
			'database',
			'packs',
			'dataPackages',
			'books',
			'journalPhotos',
			'importedDictionaries',
			'aiAudio',
			'backups',
			'avatars',
			'cache',
			'other'
		]);
		expect(rows[0]).toMatchObject({ label: 'Database', size: '900 MB' });
		expect(rows[0].share).toBeCloseTo(900 / 1771, 5);
		expect(rows.find((r) => r.id === 'other')!.size).toBe('0 B');
	});
	it('is empty for an empty server', () => {
		expect(categoryRows([{ id: 'database', bytes: 0, files: 0 }], 0)).toEqual([]);
	});
});

describe('groupRows', () => {
	it('lists the used groups largest first', () => {
		expect(groupRows(report.database.groups, report.database.pageBytes).map((g) => g.id)).toEqual([
			'packContent',
			'userData',
			'searchIndex',
			'free',
			'server'
		]);
	});
});

describe('scanLine', () => {
	it('says what the scan is doing', () => {
		expect(scanLine(running)).toBe('Measuring… 1,200 files, 52 MB so far.');
		expect(
			scanLine({ ...running, scan: { ...running.scan, progress: { phase: 'database', files: 5, bytes: 9 } } })
		).toBe('Measuring the database…');
		expect(scanLine(answer)).toMatch(/^Measured /);
		expect(scanLine({ ...answer, scan: { ...answer.scan, failed: true } })).toContain('failed');
		expect(scanLine({ ...answer, report: null, scan: { ...answer.scan, failed: true } })).toContain('failed');
	});
});

describe('users', () => {
	const alice = report.users[0];
	it('lists the parts of a user that hold anything, the database marked as an estimate', () => {
		expect(userParts(alice).map((p) => p.label)).toEqual([
			'Books and texts',
			'Database (estimate)',
			'Search index (estimate)',
			'Journal photos',
			'Profile pictures'
		]);
		expect(userParts(alice)[0].size).toBe('50 MB');
	});
	it('offers to clear the AI audio only when there is some', () => {
		expect(canClearAIAudio(alice)).toBe(false);
		const bob: StorageUser = { ...alice, aiAudio: { bytes: 10, files: 1 } };
		expect(canClearAIAudio(bob)).toBe(true);
	});
});

describe('packTitle and itemLine', () => {
	it('names a pack, or its id when it is not installed', () => {
		expect(packTitle(report.packs[0])).toBe('CC-CEDICT');
		expect(packTitle(report.packs[1])).toBe('old-levels');
	});
	it('names an item by its kind and owner only', () => {
		expect(itemLine(report.largest[0])).toBe('Books and texts · alice');
		expect(itemLine({ ...report.largest[0], username: '' })).toBe('Books and texts · a deleted account');
	});
});

describe('pollDelay', () => {
	it('polls every second, then every three', () => {
		expect(pollDelay(0)).toBe(1000);
		expect(pollDelay(9)).toBe(1000);
		expect(pollDelay(10)).toBe(3000);
	});
});
