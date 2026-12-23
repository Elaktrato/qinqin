// Pushing a planned shared-deck import (#142). The deck row with its new `shared` link is the plan's last write,
// but the server applies the rest of a chunk when it skips a row (it holds a newer one: another tab or device wrote
// it), so the link can land while a card did not. Then this plans once more against the refreshed rows from the
// link the plan started from, so the missing words are added rather than taken for words the learner took out. A
// second skip is the PartialPushError it is.

import { loadRawStudyData, type StudyState } from '#lib/studycore/data.ts';
import { pushStudy } from '#lib/studycore/commands/write.ts';
import { PartialPushError } from '#lib/sync/push.ts';
import { planSharedImport, type ImportPlan, type SharedImportSource } from './sharedImport';

/**
 * Pushes a planned shared-deck import (#142); when the server skipped rows, plans once more against the fresh rows
 * and pushes the rest.
 */
export async function pushSharedImport(
	study: StudyState,
	workspaceId: number,
	source: SharedImportSource,
	plan: ImportPlan
): Promise<void> {
	try {
		if (plan.writes.length > 0) await pushStudy(study, workspaceId, plan.writes);
	} catch (err) {
		if (!(err instanceof PartialPushError) || err.skipped === 0) throw err;
		const raw = await loadRawStudyData(study, workspaceId);
		const again = planSharedImport(source, raw, new Date(), { previous: plan.previous });
		if (again.writes.length > 0) await pushStudy(study, workspaceId, again.writes);
	}
}
