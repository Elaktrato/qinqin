import type { StudyState } from '../data';
// Keyed-row commands (#193): the study namespace's keyed rows — vacations
// (user-global), the daily goal, known marks and seen milestones — through
// commands/write.ts (lib/sync/keyed.ts underneath).

import { ApiError } from '#lib/api/client.ts';
import { GOALS_KEY, type GoalsRow } from '#lib/goals/goals.ts';
import { MILESTONE_KEY_PREFIX } from '#lib/milestones/catalogue.ts';
import { STUDY_PLAN_KEY } from '#lib/studyplan/row.ts';
import { PartialPushError } from '#lib/sync/push.ts';
import { knownMarkKey, knownMarkRow, type KnownBatch } from '../knownMarks';
import { VACATION_PREFIX, type VacationPeriod } from '../vacation';
import { LEECH_POLICY_KEY } from '../leech';
import { deleteData, pushKeyedRows, putData, replanned, requireWorkspaceArg } from './write';

/** saveVacation stores one vacation period (user-global: no workspace). */
export async function saveVacation(study: StudyState, period: VacationPeriod): Promise<void> {
	await putData(study, null, `${VACATION_PREFIX}${period.id}`, period);
}

/**
 * saveLeechPolicy stores the learner's leech policy (#66, user-global), the row
 * as given: the caller writes it with writeLeechPolicy on the row it read.
 */
export async function saveLeechPolicy(study: StudyState, row: Record<string, unknown>): Promise<void> {
	await putData(study, null, LEECH_POLICY_KEY, row);
}

/** deleteVacation tombstones one vacation period. */
export async function deleteVacation(study: StudyState, id: string): Promise<void> {
	await deleteData(study, null, `${VACATION_PREFIX}${id}`);
}

/**
 * saveGoals stores one workspace's daily goal row as given (unknown keys
 * included); the caller plans it with planGoalEdit (goals/goals.ts) and
 * passes the workspace the row was read from, never "whatever is current
 * now", so a workspace switch mid-save cannot write another workspace.
 */
export async function saveGoals(study: StudyState, workspaceId: number, row: GoalsRow): Promise<void> {
	requireWorkspaceArg(workspaceId, 'saveGoals');
	await putData(study, workspaceId, GOALS_KEY, row);
}

/**
 * saveStudyPlan stores one workspace's exam target row (#226) as given (unknown members included); the caller plans it
 * with planTargetEdit (studyplan/row.ts) on the row it read and passes that workspace, never "whatever is current now".
 */
export async function saveStudyPlan(
	study: StudyState,
	workspaceId: number,
	row: Record<string, unknown>
): Promise<void> {
	requireWorkspaceArg(workspaceId, 'saveStudyPlan');
	await putData(study, workspaceId, STUDY_PLAN_KEY, row);
}

/** deleteStudyPlan removes a workspace's exam target (a tombstone). */
export async function deleteStudyPlan(study: StudyState, workspaceId: number): Promise<void> {
	requireWorkspaceArg(workspaceId, 'deleteStudyPlan');
	await deleteData(study, workspaceId, STUDY_PLAN_KEY);
}

/**
 * setKnownMark marks (PUT) or unmarks (DELETE = tombstone) one entry as
 * known in the given workspace (the book's, never 'whatever is current').
 * Unmarking a mark the server does not hold is not an error.
 */
export async function setKnownMark(
	study: StudyState,
	workspaceId: number,
	entryId: number,
	on: boolean
): Promise<void> {
	requireWorkspaceArg(workspaceId, 'setKnownMark');
	if (on) {
		const row = knownMarkRow(entryId, new Date());
		await putData(study, workspaceId, row.key, row.data);
		return;
	}
	try {
		await deleteData(study, workspaceId, knownMarkKey(entryId));
	} catch (err) {
		if (!(err instanceof ApiError && err.status === 404)) throw err;
	}
}

/**
 * setKnownMarks marks or unmarks many entries through pushKeyedRows (200
 * rows per request). A skipped row is a PartialPushError; unmark only
 * entries whose mark is live (a tombstone for a missing row is skipped).
 */
export async function setKnownMarks(
	study: StudyState,
	workspaceId: number,
	entryIds: readonly number[],
	on: boolean,
	opts: { onProgress?: (done: number, total: number) => void; batch?: KnownBatch } = {}
): Promise<void> {
	requireWorkspaceArg(workspaceId, 'setKnownMarks');
	// Each row is stamped after the time the server holds for its key (a
	// client clock behind the server's would otherwise lose every write).
	return replanned(study, workspaceId, async ({ snapshot: { knownAt } }) => {
		const now = new Date();
		const rows = [...new Set(entryIds)].map((id) => {
			const row = knownMarkRow(id, now, opts.batch);
			const at = knownAt.get(row.key);
			const stamp = at === undefined ? {} : { knownAt: at };
			return on ? { ...row, ...stamp } : { key: row.key, data: {}, deleted: true as const, ...stamp };
		});
		await pushKeyedRows(study, workspaceId, rows, opts);
	});
}

/**
 * saveSeenMilestones writes `milestone:<id>` rows (docs/contracts/milestones/)
 * in one push: never a tombstone, the caller passes only keys that are not
 * live (seenWritePlan); a row reviving a tombstone carries its `knownAt` and
 * is stamped after it. 'done': every row was written. 'pending': the server
 * skipped a row (it holds a newer one for the key: a tombstone this client
 * has not pulled, or a clock behind the server's) or refused one; the
 * caller keeps those ids pending until the row is live in a pull. A failed
 * request rejects (also pending). Listeners are notified either way.
 */
export async function saveSeenMilestones(
	study: StudyState,
	workspaceId: number,
	rows: readonly { key: string; data: unknown; knownAt?: string }[]
): Promise<'done' | 'pending'> {
	requireWorkspaceArg(workspaceId, 'saveSeenMilestones');
	for (const row of rows) {
		if (!row.key.startsWith(MILESTONE_KEY_PREFIX)) throw new Error(`${row.key}: not a milestone row`);
	}
	if (rows.length === 0) return 'done';
	try {
		await pushKeyedRows(
			study,
			workspaceId,
			rows.map((row) => ({
				key: row.key,
				data: row.data,
				...(row.knownAt === undefined ? {} : { knownAt: row.knownAt })
			})),
			{ chunk: rows.length }
		);
	} catch (err) {
		if (err instanceof PartialPushError && err.skipped > 0) return 'pending';
		throw err;
	}
	return 'done';
}
