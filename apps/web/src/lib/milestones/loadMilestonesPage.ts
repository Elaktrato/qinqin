// The Milestones page's load (#363): the current week's timelines and character universe, as your week loads them,
// so the history has every family (the replay ones too), then the milestones of the workspace with "next up".

import type { Session } from '#lib/context/session.svelte.ts';
import { loadWeek, loadWeekCharacters } from '#lib/weekly/loadWeek.ts';
import { weekOf } from '#lib/weekly/week.ts';
import { loadMilestones, type MilestonesView } from './loadMilestones';

/** The Milestones page's data for a workspace (#363); offline, the character families are left out. */
export async function loadMilestonesPage(
	session: Session,
	workspace: { id: number; language: string }
): Promise<MilestonesView> {
	const monday = weekOf(session.zone.day().today());
	const week = await loadWeek(session, workspace.id, monday, { detail: true });
	// Offline (the universe cannot be read): the character families wait; the rest is shown.
	const characters = await loadWeekCharacters(session, workspace.id, workspace.language, monday).catch(() => null);
	const timelines = week.timelines;
	const inputs =
		timelines === undefined
			? {}
			: {
					week:
						characters === null
							? { timelines, chars: null }
							: { timelines, chars: characters.universe.chars, cards: characters.universe.cards }
				};
	return loadMilestones(session, workspace.id, {
		scope: 'week',
		board: true,
		language: workspace.language,
		states: session.features,
		...inputs
	});
}
