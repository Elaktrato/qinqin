import { describe, expect, it } from 'vitest';

import type { DictionaryRecord } from '#lib/offline/db.ts';
import { keepView, sizeLine, tooBig } from './keepOfflineView';

const MB = 1024 * 1024;
const ready = { state: 'ready' as const, bytes: 7.2 * MB, revision: 1 };
const withDevice = { ...ready, deviceBytes: 142_113_600 };

function kept(revision: number | null): Pick<DictionaryRecord, 'active' | 'installing' | 'updateAvailable' | 'error'> {
	return {
		active:
			revision === null
				? null
				: { revision, contentHash: 'sha256:x', formatVersion: 1, bytes: 7.2 * MB, items: 1, installedAt: 't' },
		installing: null,
		updateAvailable: null,
		error: null
	};
}

describe('keepView: the size before keeping (#455)', () => {
	it('names the download and about how much the dictionary takes on this device', () => {
		expect(sizeLine(withDevice)).toBe('7.2 MB to download · about 136 MB on this device');
		expect(keepView(undefined, withDevice, undefined).sub).toBe('7.2 MB to download · about 136 MB on this device');
	});

	it('shows the download alone when the server sends no estimate (an older server)', () => {
		expect(sizeLine(ready)).toBe('7.2 MB to download');
		expect(keepView(undefined, ready, undefined).sub).toBe('7.2 MB to download');
	});

	it('the kept line names the device size of the installed revision only', () => {
		expect(keepView(kept(1), withDevice, undefined).sub).toBe('Kept · about 136 MB on this device');
		expect(keepView(kept(1), { ...withDevice, revision: 2 }, undefined).sub).toBe('Kept · 7.2 MB');
		expect(keepView(kept(1), ready, undefined).sub).toBe('Kept · 7.2 MB');
	});
});

describe('keepView: too little room (#455)', () => {
	it('notes a free quota smaller than the device size, before keeping only', () => {
		expect(keepView(undefined, withDevice, undefined, 100 * MB).low).toBe(true);
		expect(keepView(undefined, withDevice, undefined, 200 * MB).low).toBe(false);
		expect(keepView(undefined, withDevice, undefined, null).low).toBe(false);
		expect(keepView(kept(null), withDevice, undefined, 100 * MB).low).toBe(false);
		expect(keepView(kept(1), withDevice, undefined, 100 * MB).low).toBe(false);
	});

	it('compares the download when there is no estimate, and nothing for a row without a file', () => {
		expect(tooBig(ready, 5 * MB)).toBe(true);
		expect(tooBig(ready, 8 * MB)).toBe(false);
		expect(tooBig({ state: 'building', bytes: 0 }, 0)).toBe(false);
		expect(tooBig(undefined, 0)).toBe(false);
	});
});
