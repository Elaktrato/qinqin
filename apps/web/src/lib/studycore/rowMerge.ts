// What a flush does with one queued card write (#455, docs/contracts/pwa/outbox-v4.json `flush`), given the row the
// server holds now: push a row, drop it with a note, or nothing more to do. Pure: the flush (rowFlush.ts) reads the
// server's row and sends what this decides.
//
// A server row stamped at or before the queued write's `knownAt` is the row the write was planned against: the
// queued body goes as it is (last write wins). A live row written later (another device) is merged with the queued
// card on the one id by the survivor rules of study/canonical.json. A tombstone drops an edit and is brought back by
// an add.

import { stampOf } from '#lib/sync/push.ts';
import { newestOf } from './readModel';
import type { QueuedRow } from './outbox';
import { bodyOf, type CardBody, type StudyRow, type StudyRowBody } from './rows';
import { CARD_KINDS } from './types';

export type RowDecision =
	| { action: 'push'; row: Record<string, unknown>; stamp: string }
	| { action: 'drop'; note: 'deleted' }
	| { action: 'done' };

/** unionSkipKinds: the known kinds of either list in kind order, then unknown tokens as given (the first list's first). */
export function unionSkipKinds(first: readonly string[], second: readonly string[]): string[] {
	const all = [...first, ...second];
	const known = CARD_KINDS.filter((kind) => kind !== 'vocab' && all.includes(kind));
	const unknown: string[] = [];
	for (const token of all) {
		if (!(CARD_KINDS as readonly string[]).includes(token) && !unknown.includes(token)) unknown.push(token);
	}
	return [...known, ...unknown];
}

function earliest(a: string, b: string): string {
	const x = Date.parse(a);
	const y = Date.parse(b);
	if (Number.isNaN(x)) return b;
	if (Number.isNaN(y)) return a;
	return y < x ? b : a;
}

/**
 * mergeCards: one card written on two devices, kept as one row. The queued body's members, the earliest createdAt,
 * deckIds the server's first then the queued ones it lacks, the union of skipKinds, a null written/entryKind/
 * sentenceId filled from the server, extra the server's members overlaid by the queued ones.
 */
export function mergeCards(server: CardBody, queued: CardBody): CardBody {
	const deckIds = [...server.deckIds];
	for (const id of queued.deckIds) if (!deckIds.includes(id)) deckIds.push(id);
	return {
		...queued,
		written: queued.written ?? server.written,
		entryKind: queued.entryKind ?? server.entryKind,
		sentenceId: queued.sentenceId ?? server.sentenceId,
		skipKinds: unionSkipKinds(queued.skipKinds, server.skipKinds),
		deckIds,
		createdAt: earliest(server.createdAt, queued.createdAt),
		extra: { ...server.extra, ...queued.extra }
	};
}

function wire(queued: QueuedRow, body: StudyRowBody, stamp: string): RowDecision {
	const row: Record<string, unknown> = { ...body, workspaceId: queued.workspaceId, updatedAt: stamp };
	if (queued.deleted === true) row.deletedAt = stamp;
	return { action: 'push', row, stamp };
}

/** decideRow: what the flush does with `queued`, given the server's row now (null: none). */
export function decideRow(queued: QueuedRow, server: StudyRow | null, nowMs: number): RowDecision {
	const serverStamp = server === null ? undefined : newestOf([server.updatedAt, server.deletedAt]);
	const stamp = stampOf(nowMs, serverStamp ?? queued.knownAt);
	const live = server !== null && server.deletedAt === null;
	if (queued.deleted === true) return live ? wire(queued, queued.body, stamp) : { action: 'done' };
	if (server === null) return wire(queued, queued.body, stamp);
	if (!live) return queued.mode === 'add' ? wire(queued, queued.body, stamp) : { action: 'drop', note: 'deleted' };
	const unchanged =
		queued.knownAt !== undefined &&
		serverStamp !== undefined &&
		Date.parse(serverStamp) <= Date.parse(queued.knownAt);
	if (unchanged || queued.collection !== 'cards') return wire(queued, queued.body, stamp);
	return wire(queued, mergeCards(bodyOf(server) as CardBody, queued.body as CardBody), stamp);
}
