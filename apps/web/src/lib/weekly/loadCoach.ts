// The weekly coach's one read (coach.ts): the workspace's study history (leeches, the mistake notebook), the study
// plan (its pace) and, with the journal on, the reviews of the week's journal entries. A part that cannot be read is
// left out; the coach never fails because of it.

import type { Session } from '#lib/context/session.svelte.ts';
import { aiOn, featureEnabled, FLASHCARDS_ID, JOURNAL_ID } from '#lib/features/index.ts';
import { withoutAiDrills } from '#lib/notebook/view.ts';
import { getFollowups } from '#lib/features/journal/followups/api.ts';
import type { FeatureSwitch } from '#lib/features/switches.svelte.ts';
import { getReview, listEntries } from '#lib/features/journal/store.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { notebookItems } from '#lib/studycore/notebook.ts';
import { loadStudyPlan } from '#lib/studyplan/load.ts';
import { addDays } from '#lib/time/studyDay.ts';
import { correctionsByCategory, weeklyCoach, type CoachEntry, type CoachItem, type CoachPlan } from './coach';

async function planOf(
	session: Session,
	workspace: { id: number; language: string },
	features: readonly FeatureSwitch[]
): Promise<CoachPlan | null> {
	try {
		const view = await loadStudyPlan(session, workspace, features);
		if (view.kind !== 'ready') return null;
		return {
			status: view.pace.status,
			perDay: view.pace.words.perDay,
			level: view.target.levelName,
			date: view.target.row.date
		};
	} catch {
		return null;
	}
}

/** The week's journal mistakes by category: the entries dated Monday … Sunday that have a review. */
async function correctionsOf(workspaceId: number, monday: string): Promise<Map<string, number> | null> {
	try {
		const sunday = addDays(monday, 6);
		const entries = (await listEntries(workspaceId)).filter((e) => e.date >= monday && e.date <= sunday);
		const read = await Promise.all(
			entries.map(async (e): Promise<CoachEntry | null> => {
				const review = await getReview(workspaceId, e.id).catch(() => null);
				if (review === null) return null;
				const followups = await getFollowups(workspaceId, 'entry', e.id).catch(() => null);
				return { text: e.text, annotations: review.annotations, notMistakes: followups?.notMistakes ?? [] };
			})
		);
		return correctionsByCategory(read.filter((entry): entry is CoachEntry => entry !== null));
	} catch {
		return null;
	}
}

/** loadCoach: next week's points for the week starting `monday`, in which `active` days were studied. */
export async function loadCoach(
	session: Session,
	workspace: { id: number; language: string },
	features: readonly FeatureSwitch[],
	monday: string,
	active: number
): Promise<CoachItem[]> {
	const journal = featureEnabled(JOURNAL_ID, features);
	const flashcards = featureEnabled(FLASHCARDS_ID, features);
	// With the AI switch off the AI status is not asked: no AI then, whatever the key.
	const ai = aiOn(features);
	const [history, plan, corrections, aiKey] = await Promise.all([
		loadStudyHistory(session.study, workspace.id),
		planOf(session, workspace, features),
		journal ? correctionsOf(workspace.id, monday) : Promise.resolve(null),
		ai ? session.ai.whenSettled() : Promise.resolve(false)
	]);
	return weeklyCoach({
		plan,
		active,
		cards: flashcards ? history.cards : [],
		// The AI drills' items are out of the notebook without AI: the switch off or no AI key (notebook/view.ts).
		notebook: withoutAiDrills(notebookItems(history), ai && aiKey),
		corrections
	});
}
