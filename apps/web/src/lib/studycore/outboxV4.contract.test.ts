// docs/contracts/pwa/outbox-v4.json: the row items of the outbox (#455), their order, counts and the flush decision.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/pwa/outbox-v4.json';
import {
	flushOrder,
	flushable,
	itemKey,
	queuedCounts,
	replaceQueued,
	rowKey,
	settle,
	type OutboxItem,
	type QueuedRow,
	type RowItem
} from './outbox';
import { decideRow } from './rowMerge';
import { SETTLE_MS, readDue } from './rowFlush';
import type { StudyCollection, StudyRow } from './rows';

describe('outbox v4: row items', () => {
	it.each(fixture.keys)('key of $collection $id in $workspaceId', (c) => {
		expect(rowKey(c.workspaceId, c.collection as StudyCollection, c.id)).toBe(c.expect);
	});

	for (const c of fixture.replace) {
		it(`replace: ${c.name}`, () => {
			expect(replaceQueued(c.queued as unknown as RowItem, c.next as unknown as RowItem)).toEqual(c.expect);
		});
	}

	it('replace: nothing queued keeps the new write as it is', () => {
		const next = fixture.replace[0].next as unknown as RowItem;
		expect(replaceQueued(undefined, next)).toBe(next);
	});

	for (const c of fixture.settle) {
		it(`settle: ${c.name}`, () => {
			const next = settle(c.state as unknown as OutboxItem[], c.user, Date.parse(c.now));
			expect(next.map((i) => i.userId)).toEqual(c.expect.owners);
			expect(flushable(next, c.user).map(itemKey)).toEqual(c.expect.flush);
		});
	}

	for (const c of fixture.order.cases) {
		it(`order: ${c.name}`, () => {
			expect(flushOrder(c.items as unknown as OutboxItem[]).map(itemKey)).toEqual(c.expect);
		});
	}

	for (const c of fixture.counts) {
		it(`counts: ${c.name}`, () => {
			expect(queuedCounts(c.items as unknown as OutboxItem[], c.user)).toEqual(c.expect);
		});
	}

	it('settleMs', () => {
		expect(SETTLE_MS).toBe(fixture.settleMs);
	});

	const at = (iso: string | null): number | null => (iso === null ? null : Date.parse(iso));
	it.each(fixture.reads)('reads: $name', (c) => {
		expect(readDue(at(c.readAt), at(c.moment), Date.parse(c.now))).toBe(c.expect);
	});

	for (const c of fixture.flush) {
		it(`flush: ${c.name}`, () => {
			const decision = decideRow(
				c.queued as unknown as QueuedRow,
				c.server as unknown as StudyRow | null,
				Date.parse(c.now)
			);
			if (c.expect.action === 'push') {
				expect(decision.action).toBe('push');
				if (decision.action === 'push') {
					expect(decision.row).toEqual(c.expect.row);
					expect(decision.stamp).toBe(c.expect.row!.updatedAt);
				}
			} else {
				expect(decision).toEqual(c.expect);
			}
		});
	}
});
