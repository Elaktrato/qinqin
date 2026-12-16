import { describe, expect, it, vi } from 'vitest';
import { t } from '#lib/i18n/index.ts';
import { manualTimers } from '#lib/testing/context.ts';
import { card } from '#lib/testing/study.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { PartialCardsError } from '../commands/cards';
import { UNDO_MS } from '../decks/cardActions';
import { BulkRun, type BulkRunDeps } from './bulkRun.svelte';

function setup(over: Partial<BulkRunDeps> = {}) {
	const timers = manualTimers();
	const deps = {
		timers,
		bulk: vi.fn<BulkRunDeps['bulk']>(async (_ws, ids) => ids.map((id) => card({ id }))),
		restore: vi.fn<BulkRunDeps['restore']>(async () => undefined),
		reload: vi.fn<BulkRunDeps['reload']>(async () => undefined),
		deckName: (id: string) => `Deck ${id}`,
		onDeleted: vi.fn<BulkRunDeps['onDeleted']>(),
		...over
	};
	return { timers, deps, bulk: new BulkRun(deps) };
}

describe('BulkRun.run', () => {
	it('does nothing without a workspace or ids', async () => {
		const { deps, bulk } = setup();
		await bulk.run(null, { type: 'suspend' }, ['a']);
		await bulk.run(7, { type: 'suspend' }, []);
		expect(deps.bulk).not.toHaveBeenCalled();
		expect(deps.reload).not.toHaveBeenCalled();
	});

	it('writes, offers the undo with the toast text, and reloads the workspace', async () => {
		const { deps, bulk } = setup();
		await bulk.run(7, { type: 'move', deckId: 'd1' }, ['a', 'b']);
		expect(deps.bulk).toHaveBeenCalledWith(7, ['a', 'b'], { type: 'move', deckId: 'd1' }, expect.anything());
		expect(bulk.undo).toEqual({
			ws: 7,
			rows: [card({ id: 'a' }), card({ id: 'b' })],
			revive: false,
			text: t('flashcards.browse.done.moved', { count: 2, deck: 'Deck d1' })
		});
		expect(bulk.busy).toBe(false);
		expect(bulk.progress).toBeNull();
		expect(deps.reload).toHaveBeenCalledWith(7);
	});

	it('counts only the asked cards when stored duplicates changed too', async () => {
		const { bulk } = setup({ bulk: async () => [card({ id: 'a' }), card({ id: 'dup' })] });
		await bulk.run(7, { type: 'reset' }, ['a']);
		expect(bulk.undo?.text).toBe(t('flashcards.browse.done.reset', { count: 1 }));
	});

	it('counts every changed row when none of them is an asked id', async () => {
		const { bulk } = setup({ bulk: async () => [card({ id: 'x' }), card({ id: 'y' })] });
		await bulk.run(7, { type: 'reset' }, ['a']);
		expect(bulk.undo?.text).toBe(t('flashcards.browse.done.reset', { count: 2 }));
	});

	it('offers no undo when nothing changed', async () => {
		const { bulk } = setup({ bulk: async () => [] });
		await bulk.run(7, { type: 'suspend' }, ['a']);
		expect(bulk.undo).toBeNull();
	});

	it('shows the progress while it writes', async () => {
		let seen: unknown = null;
		const { bulk } = setup({
			bulk: async (_ws, _ids, _change, opts) => {
				opts.onProgress?.(1, 3);
				seen = bulk.progress;
				return [];
			}
		});
		await bulk.run(7, { type: 'suspend' }, ['a']);
		expect(seen).toEqual({ done: 1, total: 3 });
		expect(bulk.progress).toBeNull();
	});

	it('runs one change at a time', async () => {
		let finish!: (rows: StudyCard[]) => void;
		const { deps, bulk } = setup({ bulk: vi.fn(() => new Promise<StudyCard[]>((res) => (finish = res))) });
		const first = bulk.run(7, { type: 'suspend' }, ['a']);
		expect(bulk.busy).toBe(true);
		await bulk.run(7, { type: 'unsuspend' }, ['a']);
		expect(deps.bulk).toHaveBeenCalledTimes(1);
		finish([]);
		await first;
		expect(bulk.busy).toBe(false);
	});

	it('drops deleted cards from the selection and revives them on undo', async () => {
		const { deps, bulk } = setup();
		await bulk.run(7, { type: 'delete' }, ['a']);
		expect(deps.onDeleted).toHaveBeenCalledWith(new Set(['a']));
		expect(bulk.undo?.revive).toBe(true);
	});

	it('shows the error and offers the undo of the rows a partial write changed', async () => {
		const { deps, bulk } = setup({
			bulk: async () => {
				throw new PartialCardsError('half', [card({ id: 'a' })], null);
			}
		});
		await bulk.run(7, { type: 'tag', tag: ' verbs ' }, ['a', 'b']);
		expect(bulk.error).toBe('half');
		expect(bulk.undo?.rows).toEqual([card({ id: 'a' })]);
		expect(bulk.undo?.text).toBe(t('flashcards.browse.done.tagged', { count: 1, tag: 'verbs' }));
		expect(deps.reload).toHaveBeenCalledWith(7);
	});

	it('shows the generic error for a failure without a message of its own', async () => {
		const { bulk } = setup({
			bulk: async () => {
				throw new Error('boom');
			}
		});
		await bulk.run(7, { type: 'suspend' }, ['a']);
		expect(bulk.error).not.toBe('');
		expect(bulk.undo).toBeNull();
	});

	it('clears the last error and undo when a new change starts', async () => {
		const { bulk } = setup();
		bulk.error = 'old';
		await bulk.run(7, { type: 'suspend' }, ['a']);
		expect(bulk.error).toBe('');
	});
});

describe('the undo toast', () => {
	it('goes after UNDO_MS', async () => {
		const { timers, bulk } = setup();
		await bulk.run(7, { type: 'suspend' }, ['a']);
		timers.advance(UNDO_MS - 1);
		expect(bulk.undo).not.toBeNull();
		timers.advance(1);
		expect(bulk.undo).toBeNull();
	});

	it('stays while paused and gets its full time again on resume', async () => {
		const { timers, bulk } = setup();
		await bulk.run(7, { type: 'suspend' }, ['a']);
		bulk.pause();
		timers.advance(UNDO_MS * 2);
		expect(bulk.undo).not.toBeNull();
		bulk.resume();
		timers.advance(UNDO_MS - 1);
		expect(bulk.undo).not.toBeNull();
		timers.advance(1);
		expect(bulk.undo).toBeNull();
	});

	it('arms no timer for a change made while paused', async () => {
		const { timers, bulk } = setup();
		bulk.pause();
		await bulk.run(7, { type: 'suspend' }, ['a']);
		expect(timers.pending()).toBe(0);
	});

	it('undoLast writes the rows back and reloads', async () => {
		const { timers, deps, bulk } = setup();
		await bulk.run(7, { type: 'delete' }, ['a']);
		await bulk.undoLast();
		expect(deps.restore).toHaveBeenCalledWith(7, [card({ id: 'a' })], expect.objectContaining({ revive: true }));
		expect(bulk.undo).toBeNull();
		expect(timers.pending()).toBe(0);
		expect(deps.reload).toHaveBeenCalledTimes(2);
	});

	it('undoLast without an undo does nothing', async () => {
		const { deps, bulk } = setup();
		await bulk.undoLast();
		expect(deps.restore).not.toHaveBeenCalled();
	});

	it('undoLast shows the error of a failed restore', async () => {
		const { bulk } = setup({
			restore: async () => {
				throw new PartialCardsError('undo broke', [], null);
			}
		});
		await bulk.run(7, { type: 'suspend' }, ['a']);
		await bulk.undoLast();
		expect(bulk.error).toBe('undo broke');
		expect(bulk.busy).toBe(false);
	});

	it('dispose cancels the timer', async () => {
		const { timers, bulk } = setup();
		await bulk.run(7, { type: 'suspend' }, ['a']);
		bulk.dispose();
		expect(timers.pending()).toBe(0);
	});
});
