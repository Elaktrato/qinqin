// The entry page's known mark (KnownMark): a press flips it through the write, a press in flight does nothing, an
// answer for an entry no longer shown is dropped, and a failure says so.
import { describe, expect, it, vi } from 'vitest';
import { t } from '#lib/i18n/index.ts';
import { KnownMark } from './knownMark.svelte.ts';

describe('KnownMark', () => {
	it('marks the entry known and again unmarks it', async () => {
		const set = vi.fn(async () => {});
		const mark = new KnownMark({ set, shown: () => 5 });
		await mark.toggle(1, 5);
		expect(set).toHaveBeenLastCalledWith(1, 5, true);
		expect(mark.known).toBe(true);
		await mark.toggle(1, 5);
		expect(set).toHaveBeenLastCalledWith(1, 5, false);
		expect(mark.known).toBe(false);
	});

	it('is busy while the write is in flight, and a second press does nothing', async () => {
		let finish!: () => void;
		const set = vi.fn(() => new Promise<void>((res) => (finish = res)));
		const mark = new KnownMark({ set, shown: () => 5 });
		const first = mark.toggle(1, 5);
		expect(mark.busy).toBe(true);
		await mark.toggle(1, 5);
		expect(set).toHaveBeenCalledTimes(1);
		finish();
		await first;
		expect(mark.busy).toBe(false);
		expect(mark.known).toBe(true);
	});

	it('keeps the mark when another entry is on screen by the time the write answers', async () => {
		let shown = 5;
		const mark = new KnownMark({
			set: async () => {
				shown = 6;
			},
			shown: () => shown
		});
		await mark.toggle(1, 5);
		expect(mark.known).toBe(false);
	});

	it('a failed write keeps the mark and says so', async () => {
		const mark = new KnownMark({ set: () => Promise.reject(new Error('down')), shown: () => 5 });
		await mark.toggle(1, 5);
		expect(mark.known).toBe(false);
		expect(mark.busy).toBe(false);
		expect(mark.error).toBe(t('entry.known.failed'));
	});
});
