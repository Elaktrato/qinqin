// The card flush's pulls (#455, docs/contracts/pwa/outbox-v4.json `reads`): it waits for the pull window only while
// the server answers; a server that cannot be reached stops the flush at once.
import { describe, expect, it, vi } from 'vitest';
import type { StudyState } from './data';
import type { RowItem } from './outbox';
import { cardRow } from './rows';
import { flushQueuedRows, type RowFlushDeps } from './rowFlush';

const item: RowItem = {
	userId: 1,
	queuedAt: '2026-12-07T12:00:00.000Z',
	row: {
		key: 'row:7:cards:c-vocab-5',
		workspaceId: 7,
		collection: 'cards',
		mode: 'add',
		body: cardRow({ id: 'c-vocab-5', kind: 'vocab', entryId: 5, deckIds: ['d1'], createdAt: '2026-12-07T11:00:00.000Z' }),
		stamp: '2026-12-07T11:00:00.000Z'
	}
} as unknown as RowItem;

function deps(view: () => Promise<unknown>): RowFlushDeps & { wait: ReturnType<typeof vi.fn>; send: ReturnType<typeof vi.fn> } {
	const study = { deps: { alive: () => true }, cache: { view: vi.fn(view), heldRow: () => null, applyTyped: () => undefined } } as unknown as StudyState;
	// The clock moves only by the waits.
	let clock = Date.parse('2026-12-07T12:00:00.250Z');
	return {
		study,
		drop: async () => undefined,
		send: vi.fn(async () => ({ dataAccepted: 1, dataSkipped: 0, dataRefused: 0, skipped: [] })),
		now: () => clock,
		wait: vi.fn(async (ms: number) => {
			clock += ms;
		}),
		notify: () => undefined
	} as unknown as RowFlushDeps & { wait: ReturnType<typeof vi.fn>; send: ReturnType<typeof vi.fn> };
}

describe('flushQueuedRows: the pulls', () => {
	it('a server that cannot be reached stops the flush at once, without waiting for the pull window', async () => {
		const d = deps(() => Promise.reject(new TypeError('Failed to fetch')));
		expect(await flushQueuedRows(d, [item])).toEqual({ stopped: true, sent: 0 });
		expect(d.wait).not.toHaveBeenCalled();
		expect(d.send).not.toHaveBeenCalled();
	});

	it('a server that answers: a pull now, the wait for the window, then the pull the decision is made on', async () => {
		const d = deps(async () => ({}));
		expect(await flushQueuedRows(d, [item])).toEqual({ stopped: false, sent: 1 });
		expect(d.wait.mock.calls).toEqual([[1000]]);
		expect(vi.mocked(d.study.cache.view).mock.calls).toEqual([
			[7, { force: true, newRound: true }],
			[7, { force: true, newRound: true }]
		]);
	});
});
