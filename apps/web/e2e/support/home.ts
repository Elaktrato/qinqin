// Home's layout before the design review of 2026-12-29 (DEFAULT_LAYOUT in src/lib/widgets/layout.ts is now only
// Continue course, the study plan and this week): the tests of the activity heatmap, the flashcards summary with its
// focus button and the daily goal card store it, as someone who edited the home page would have.
import type { Api } from './api';

export const OLD_HOME_LAYOUT = [
	'course-continue',
	'activity-heatmap',
	'flashcards-summary',
	'daily-goal',
	'study-plan',
	'weekly-summary'
] as const;

/** Stores the old six-widget layout (the account's home-layout row) for the learner. */
export async function oldHomeLayout(learner: { api: Api }): Promise<void> {
	await learner.api.call('PUT', '/api/rows/home-layout', { version: 1, widgets: [...OLD_HOME_LAYOUT] });
}
