// The flush of queued card writes (#455, docs/contracts/pwa/outbox-v4.json `flush` and `loop`): the review outbox
// hands the user's row items here before it sends any event. Per workspace the server's rows are read with a delta
// pull, then each queued row is decided against the server's row (rowMerge.ts) and pushed alone. A push the server
// skipped (a newer write landed in between) is read and merged again, at most REMERGES times, then kept for the next
// flush. A tombstone drops an edit with a note; a 4xx refusal drops the row with a note; no answer, a 5xx or a session
// problem stops the flush (nothing more is sent this round, the events wait too).
//
// The pull a decision is made on must see what another device wrote just before, but a pull's window ends at the start
// of the server's current second: a row written in the same second as the pull only shows in a later one. So a
// decision's pull starts at least SETTLE_MS after the moment it must cover (contract `reads`): the flush's start for the
// first decision on a row that is not a deletion, and the arrival of the answer after a skipped push. The wait is at
// most a second per pull and happens only while queued card writes are sent and the server answers: a flush first
// pulls at once, so an unreachable server stops it without a wait.
//
// A write that lands between the pull and the push (in the same second, which the pull cannot see) is not
// overwritten: every push carries a version check (contract 159, docs/contracts/sync/push-versions.json, `baseVersions`)
// naming the server version of the row the decision was made on (null: none), and the server skips the row when its
// version moved since. The skip is read and merged again like any other. A held row of version 0 is one this tab wrote,
// whose server version it does not know: a round from scratch reads it before the decision.

import type { PushResult } from '#lib/sync/push.ts';
import { skippedOf } from '#lib/sync/push.ts';
import { t } from '#lib/i18n/index.ts';
import { STUDY_SETTLE_MS } from './cache';
import type { StudyState } from './data';
import { isPermanentFailure } from './events';
import type { RowItem } from './outbox';
import { decideRow } from './rowMerge';
import { identityOf, studyKey, type StudyRow } from './rows';

/** How often one flush reads and merges a skipped row again. */
export const REMERGES = 3;

/** How long after a moment a pull must start to see every row the server wrote before that moment. */
export const SETTLE_MS = STUDY_SETTLE_MS;

/**
 * readDue: whether a decision needs a new pull (contract `reads`). `readAt` is when the workspace's last pull of this
 * flush was sent (null: none), `moment` what it must cover (null: a deletion, any pull will do). null: the held pull
 * covers it; a number: wait that many milliseconds, then pull.
 */
export function readDue(readAt: number | null, moment: number | null, now: number): number | null {
	if (moment === null) return readAt === null ? 0 : null;
	if (readAt !== null && readAt >= moment + SETTLE_MS) return null;
	return Math.max(0, moment + SETTLE_MS - now);
}

export interface RowFlushDeps {
	study: StudyState;
	/** Removes settled rows from the outbox. */
	drop(keys: readonly string[]): Promise<void>;
	/** POST /api/sync/push. */
	send(body: Record<string, unknown[]>): Promise<PushResult>;
	now(): number;
	/** Resolves after `ms` milliseconds (the session's timers). */
	wait(ms: number): Promise<void>;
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

/** The workspace's last pull in this flush: when it was sent (null: none yet). */
interface Pulled {
	readAt: number | null;
}

/**
 * pullNow reads the workspace's rows with a round of its own (`full`: from scratch, every row with its server
 * version). false: no answer, stop the flush.
 */
async function pullNow(deps: RowFlushDeps, workspaceId: number, pulled: Pulled, full = false): Promise<boolean> {
	if (!deps.study.deps.alive()) return false;
	pulled.readAt = deps.now();
	try {
		await deps.study.cache.view(
			workspaceId,
			full ? { force: true, newRound: true, full: true } : { force: true, newRound: true }
		);
	} catch {
		return false;
	}
	return true;
}

/** pullCovering makes the held rows cover `moment` (readDue), waiting first when needed. false: stop the flush. */
async function pullCovering(
	deps: RowFlushDeps,
	workspaceId: number,
	pulled: Pulled,
	moment: number | null
): Promise<boolean> {
	let due = readDue(pulled.readAt, moment, deps.now());
	if (due === null) return true;
	// Nothing pulled yet: a pull now first, so a server that cannot be reached stops the flush without a wait.
	if (due > 0 && pulled.readAt === null) {
		if (!(await pullNow(deps, workspaceId, pulled))) return false;
		due = readDue(pulled.readAt, moment, deps.now());
		if (due === null) return true;
	}
	// A timer may fire a little before the clock agrees: wait again until it does.
	while (due > 0) {
		await deps.wait(due);
		due = readDue(pulled.readAt, moment, deps.now()) ?? 0;
	}
	return pullNow(deps, workspaceId, pulled);
}

async function flushOne(deps: RowFlushDeps, item: RowItem, pulled: Pulled, start: number): Promise<Outcome> {
	const { study } = deps;
	const queued = item.row;
	const identity = identityOf(queued.collection, queued.body);
	// A deletion only asks whether the row is live; anything else may be merged with what another device just wrote.
	let moment: number | null = queued.deleted === true ? null : start;
	for (let attempt = 0; attempt <= REMERGES; attempt++) {
		if (!study.deps.alive()) return 'stop';
		if (!(await pullCovering(deps, queued.workspaceId, pulled, moment))) return 'stop';
		let server = serverRow(study, queued);
		// Version 0: a row this tab wrote, held as it sent it; a delta need not bring the server's copy back over it
		// (the server's stamp is to the second). A round from scratch reads its version.
		if (server !== null && server.version === 0) {
			if (!(await pullNow(deps, queued.workspaceId, pulled, true))) return 'stop';
			server = serverRow(study, queued);
		}
		const decision = decideRow(queued, server, deps.now());
		if (decision.action === 'done') return 'done';
		if (decision.action === 'drop') return 'deleted';
		// The version check (contract 159): the push applies only while the server's row is still the one decided on.
		const check = {
			collection: queued.collection,
			workspaceId: queued.workspaceId,
			id: identity,
			version: server === null ? null : server.version
		};
		let result: PushResult;
		try {
			result = await deps.send({ [queued.collection]: [decision.row], baseVersions: [check] });
		} catch (err) {
			return isPermanentFailure(err) ? 'refused' : 'stop';
		}
		const named = result?.skipped?.some((s) => s.collection === queued.collection && s.id === identity);
		const skippedHere = named ?? (result?.dataSkipped ?? 0) > 0;
		if (!skippedHere && skippedOf(result) > 0) return 'refused';
		if (!skippedHere) {
			const landed = {
				...decision.row,
				version: 0,
				deletedAt: decision.row.deletedAt ?? null
			} as unknown as StudyRow;
			if (study.deps.alive()) study.cache.applyTyped(queued.workspaceId, queued.collection, [landed]);
			return 'sent';
		}
		// A newer write landed before this answer: read it once the pull window covers the answer, and merge again.
		moment = deps.now();
	}
	return 'kept';
}

/** flushQueuedRows sends `rows` (one user's, oldest first) as described above. Never throws. */
export async function flushQueuedRows(deps: RowFlushDeps, rows: readonly RowItem[]): Promise<RowFlushResult> {
	const start = deps.now();
	const pulls = new Map<number, Pulled>();
	let sent = 0;
	let deleted = 0;
	let refused = 0;
	let stopped = false;
	for (const item of rows) {
		const pulled = pulls.get(item.row.workspaceId) ?? { readAt: null };
		pulls.set(item.row.workspaceId, pulled);
		const outcome = await flushOne(deps, item, pulled, start);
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
