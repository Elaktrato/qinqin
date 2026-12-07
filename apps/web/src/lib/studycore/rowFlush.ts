// The flush of queued card writes (#455, docs/contracts/pwa/outbox-v4.json `flush` and `loop`): the review outbox
// hands the user's row items here before it sends any event. Per workspace the server's rows are read with a delta
// pull, then each queued row is decided against the server's row (rowMerge.ts) and pushed alone. A push the server
// skipped (a newer write landed in between) is read and merged again, at most REMERGES times, then kept for the next
// flush. A tombstone drops an edit with a note; a 4xx refusal drops the row with a note; no answer, a 5xx or a session
// problem stops the flush (nothing more is sent this round, the events wait too).

import type { PushResult } from '#lib/sync/push.ts';
import { skippedOf } from '#lib/sync/push.ts';
import { t } from '#lib/i18n/index.ts';
import type { StudyState } from './data';
import { isPermanentFailure } from './events';
import type { RowItem } from './outbox';
import { decideRow } from './rowMerge';
import { identityOf, studyKey, type StudyRow } from './rows';

/** How often one flush reads and merges a skipped row again. */
export const REMERGES = 3;

export interface RowFlushDeps {
	study: StudyState;
	/** Removes settled rows from the outbox. */
	drop(keys: readonly string[]): Promise<void>;
	/** POST /api/sync/push. */
	send(body: Record<string, unknown[]>): Promise<PushResult>;
	now(): number;
	/** A one-line notice (the session's Notices). */
	notify(text: string): void;
}

export interface RowFlushResult {
	/** The server could not be reached or the session cannot send: everything left stays queued. */
	stopped: boolean;
	/** Rows the server now holds. */
	sent: number;
}

type Outcome = 'sent' | 'deleted' | 'refused' | 'done' | 'kept' | 'stop';

function serverRow(study: StudyState, row: RowItem['row']): StudyRow | null {
	return study.cache.heldRow(row.workspaceId, studyKey(row.collection, identityOf(row.collection, row.body)));
}

async function flushOne(deps: RowFlushDeps, item: RowItem, fresh: { read: boolean }): Promise<Outcome> {
	const { study } = deps;
	const queued = item.row;
	const identity = identityOf(queued.collection, queued.body);
	for (let attempt = 0; attempt <= REMERGES; attempt++) {
		if (!study.deps.alive()) return 'stop';
		if (!fresh.read) {
			try {
				await study.cache.view(queued.workspaceId, { force: true });
			} catch {
				return 'stop';
			}
			fresh.read = true;
		}
		const decision = decideRow(queued, serverRow(study, queued), deps.now());
		if (decision.action === 'done') return 'done';
		if (decision.action === 'drop') return 'deleted';
		let result: PushResult;
		try {
			result = await deps.send({ [queued.collection]: [decision.row] });
		} catch (err) {
			return isPermanentFailure(err) ? 'refused' : 'stop';
		}
		const named = result?.skipped?.some((s) => s.collection === queued.collection && s.id === identity);
		const skippedHere = named ?? (result?.dataSkipped ?? 0) > 0;
		if (!skippedHere && skippedOf(result) > 0) return 'refused';
		if (!skippedHere) {
			const landed = { ...decision.row, version: 0, deletedAt: decision.row.deletedAt ?? null } as unknown as StudyRow;
			if (study.deps.alive()) study.cache.applyTyped(queued.workspaceId, queued.collection, [landed]);
			return 'sent';
		}
		// A newer write landed in between: read it and merge again.
		fresh.read = false;
	}
	return 'kept';
}

/** flushQueuedRows sends `rows` (one user's, oldest first) as described above. Never throws. */
export async function flushQueuedRows(deps: RowFlushDeps, rows: readonly RowItem[]): Promise<RowFlushResult> {
	const read = new Map<number, { read: boolean }>();
	let sent = 0;
	let deleted = 0;
	let refused = 0;
	let stopped = false;
	for (const item of rows) {
		const fresh = read.get(item.row.workspaceId) ?? { read: false };
		read.set(item.row.workspaceId, fresh);
		const outcome = await flushOne(deps, item, fresh);
		if (outcome === 'stop') {
			stopped = true;
			break;
		}
		if (outcome === 'kept') continue;
		if (outcome === 'sent') sent++;
		else if (outcome === 'deleted') deleted++;
		else if (outcome === 'refused') refused++;
		// Removed as soon as it is settled: a kill now loses nothing and sends nothing twice (an equal row is unchanged).
		await deps.drop([item.row.key]);
	}
	if (deleted > 0) deps.notify(t('study.outbox.rowsDeleted', { count: deleted }));
	if (refused > 0) deps.notify(t('study.outbox.rowsRefused', { count: refused }));
	return { stopped, sent };
}
