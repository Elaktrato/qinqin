import { describe, expect, it, vi } from 'vitest';
import type { EntryBaseRow } from '#lib/api/types.ts';
import { BASES_STEP, BrowseBases, type BasesLoader } from './browseBases.svelte';

function base(id: number): EntryBaseRow {
	return { id, written: `w${id}`, readings: [] } as unknown as EntryBaseRow;
}

const answering: BasesLoader = async (ids) => new Map(ids.map((id) => [id, base(id)]));

describe('BrowseBases', () => {
	it('loads every id, in steps of BASES_STEP', async () => {
		const loader = vi.fn(answering);
		const bases = new BrowseBases(loader);
		const ids = Array.from({ length: BASES_STEP + 3 }, (_, i) => i + 1);
		await bases.load(ids);
		expect(loader.mock.calls.map(([part]) => part.length)).toEqual([BASES_STEP, 3]);
		expect(bases.bases.size).toBe(ids.length);
		expect(bases.bases.get(1)?.written).toBe('w1');
		expect(bases.missing(ids)).toBe(0);
		expect(bases.failed).toBe(false);
	});

	it('counts the ids without a base', async () => {
		const bases = new BrowseBases(async () => new Map([[1, base(1)]]));
		await bases.load([1, 2, 3]);
		expect(bases.missing([1, 2, 3])).toBe(2);
	});

	it('marks a failed load and keeps what arrived', async () => {
		let calls = 0;
		const bases = new BrowseBases(async (ids) => {
			if (++calls > 1) throw new Error('offline');
			return answering(ids);
		});
		await bases.load(Array.from({ length: BASES_STEP + 1 }, (_, i) => i + 1));
		expect(bases.failed).toBe(true);
		expect(bases.bases.size).toBe(BASES_STEP);
	});

	it('drops the answers of a load a newer one replaced', async () => {
		let release!: () => void;
		const bases = new BrowseBases(async (ids) => {
			if (ids[0] === 1) await new Promise<void>((res) => (release = res));
			return answering(ids);
		});
		const old = bases.load([1]);
		await bases.load([2]);
		release();
		await old;
		expect([...bases.bases.keys()]).toEqual([2]);
	});

	it('a newer load clears the failure of an older one', async () => {
		let fail = true;
		const bases = new BrowseBases(async (ids) => {
			if (fail) throw new Error('offline');
			return answering(ids);
		});
		await bases.load([1]);
		expect(bases.failed).toBe(true);
		fail = false;
		await bases.load([1]);
		expect(bases.failed).toBe(false);
	});
});
