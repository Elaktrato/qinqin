// The pure rules of the review outbox v4: who owns a queued item, which items a
// user may send and in which order, when another user's items expire, and how a
// queued card write replaces an earlier one. No storage here (outboxStore.ts
// keeps the items, events.ts sends them); the same cases are the contract
// fixtures docs/contracts/pwa/outbox-v3.json (event items) and outbox-v4.json
// (row items, #455).

import type { StudyEventBody } from '#lib/api/types.ts';
import type { StudyCollection, StudyRow, StudyRowBody } from './rows';

/** Items of another user are kept this long, never sent for anyone else. */
export const OTHER_USER_EXPIRY_MS = 30 * 24 * 60 * 60 * 1000;

interface ItemBase {
	/** The user the item was recorded for; null when no user was known yet. */
	userId: number | null;
	/** ISO time the item entered the queue (expiry clock). */
	queuedAt: string;
}

/** A review (or another study event) waiting to be posted: the v3 item. */
export interface EventItem extends ItemBase {
	event: StudyEventBody;
}

/** `add`: a new card, or a card brought back; `edit`: a change to a card the server holds. */
export type RowMode = 'add' | 'edit';

/** A typed card write the server could not take yet (#455). */
export interface QueuedRow {
	/** `row:<workspaceId>:<collection>:<id>` (rowKey). */
	key: string;
	workspaceId: number;
	collection: StudyCollection;
	mode: RowMode;
	body: StudyRowBody;
	/** The last-write-wins stamp the write was planned with (shown until it lands). */
	stamp: string;
	/** The newest stamp the server held for the row when the first queued write was planned; absent: none. */
	knownAt?: string;
	deleted?: true;
}

export interface RowItem extends ItemBase {
	row: QueuedRow;
}

export type OutboxItem = EventItem | RowItem;

/** What waits for one user, by kind (the status line, the sign-out prompt). */
export interface QueuedCounts {
	reviews: number;
	newCards: number;
	changes: number;
}

export const NO_QUEUED: QueuedCounts = { reviews: 0, newCards: 0, changes: 0 };

/** Whether an outbox item is a queued study row write. */
export function isRowItem(item: OutboxItem): item is RowItem {
	return 'row' in item;
}

/** Whether an outbox item is a queued study event. */
export function isEventItem(item: OutboxItem): item is EventItem {
	return 'event' in item;
}

/** rowKey: the outbox key of a typed row of a workspace. */
export function rowKey(workspaceId: number, collection: StudyCollection, id: string): string {
	return `row:${workspaceId}:${collection}:${id}`;
}

/** itemKey: the store key of an item (the event id, or the row key). */
export function itemKey(item: OutboxItem): string {
	return isRowItem(item) ? item.row.key : item.event.id;
}

/**
 * replaceQueued: the item a later write `next` to a queued row leaves. The write replaces the queued one, but an add
 * stays an add (the server may not hold the card yet) and the first `knownAt` stays (the queued stamps never
 * reached the server); the item keeps its place in the queue.
 */
export function replaceQueued(queued: RowItem | undefined, next: RowItem): RowItem {
	if (queued === undefined) return next;
	const { knownAt: _next, ...rest } = next.row;
	void _next;
	const row: QueuedRow = { ...rest, mode: queued.row.mode === 'add' ? 'add' : next.row.mode };
	if (queued.row.knownAt !== undefined) row.knownAt = queued.row.knownAt;
	return { userId: next.userId, queuedAt: queued.queuedAt, row };
}

/**
 * settle brings the queue into the state `userId` may use: unowned items are
 * adopted by this user (today's single-user behaviour), and other users'
 * items past the 30-day limit are removed. Own items never expire. Returns a
 * new list.
 */
export function settle<T extends OutboxItem>(state: readonly T[], userId: number, nowMs: number): T[] {
	const items: T[] = [];
	for (const item of state) {
		if (item.userId === null) {
			items.push({ ...item, userId });
		} else if (item.userId === userId) {
			items.push(item);
		} else {
			const queued = Date.parse(item.queuedAt);
			if (Number.isFinite(queued) && nowMs - queued <= OTHER_USER_EXPIRY_MS) items.push(item);
		}
	}
	return items;
}

/** flushable: the items `userId` may send, in queue order. */
export function flushable<T extends OutboxItem>(items: readonly T[], userId: number): T[] {
	return items.filter((item) => item.userId === userId);
}

/** Queue order: by queue time, then key (a replacement's ULID sorts above its target). */
export function byQueue(a: OutboxItem, b: OutboxItem): number {
	if (a.queuedAt !== b.queuedAt) return a.queuedAt < b.queuedAt ? -1 : 1;
	const x = itemKey(a);
	const y = itemKey(b);
	return x < y ? -1 : x > y ? 1 : 0;
}

/**
 * flushOrder: rows before events (a review never reaches the server before its card); rows oldest first, events in
 * the order the store keeps them (queue order).
 */
export function flushOrder<T extends OutboxItem>(items: readonly T[]): T[] {
	return [...items.filter(isRowItem).sort(byQueue), ...items.filter((item) => !isRowItem(item))];
}

/** queuedCounts: what waits for `userId`, by kind. */
export function queuedCounts(items: readonly OutboxItem[], userId: number): QueuedCounts {
	const counts = { ...NO_QUEUED };
	for (const item of flushable(items, userId)) {
		if (!isRowItem(item)) counts.reviews++;
		else if (item.row.mode === 'add') counts.newCards++;
		else counts.changes++;
	}
	return counts;
}

/** totalQueued: everything a count holds. */
export function totalQueued(counts: QueuedCounts): number {
	return counts.reviews + counts.newCards + counts.changes;
}

/** queuedAsRow: the row a queued write will be once it lands, as the study cache shows it meanwhile. */
export function queuedAsRow(row: QueuedRow): { collection: StudyCollection; row: StudyRow } {
	return {
		collection: row.collection,
		row: {
			...row.body,
			workspaceId: row.workspaceId,
			version: 0,
			updatedAt: row.stamp,
			deletedAt: row.deleted === true ? row.stamp : null
		} as StudyRow
	};
}
