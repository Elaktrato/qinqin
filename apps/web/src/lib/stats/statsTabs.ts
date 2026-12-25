// The views of Progress (the Stats feature) and their URLs. Pure, so the language rule and
// the keyboard model of the tablist are tested without rendering.

import { hasCharacterMap } from '#lib/languages/profiles.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { normalizePath } from '#lib/routing/routeAccess.ts';

/** The views of Progress; `week` (your week), `year` (your year) and `milestones` are pages of their own under the place, not tabs. */
export type StatsTabId = 'overview' | 'characters' | 'forecast' | 'goals' | 'week' | 'year' | 'milestones';

export interface StatsTab {
	id: StatsTabId;
	label: string;
	href: string;
}

function tab(id: StatsTabId, label: MessageKey, href: string): StatsTab {
	return {
		id,
		get label() {
			return t(label);
		},
		href
	};
}

const OVERVIEW: StatsTab = tab('overview', 'stats.tabs.overview', '/stats');
const CHARACTERS: StatsTab = tab('characters', 'stats.tabs.characters', '/stats/characters');
const FORECAST: StatsTab = tab('forecast', 'stats.tabs.forecast', '/stats/forecast');
const GOALS: StatsTab = tab('goals', 'stats.tabs.goals', '/stats/goals');
const WEEK: StatsTab = tab('week', 'stats.week.title', '/stats/week');
const YEAR: StatsTab = tab('year', 'stats.year.title', '/stats/year');
const MILESTONES: StatsTab = tab('milestones', 'milestones.section', '/stats/milestones');
const VIEWS = [OVERVIEW, CHARACTERS, FORECAST, GOALS, WEEK, YEAR, MILESTONES];

/**
 * statsTabs lists the views of Progress for the workspace language (#363): Overview always; Characters (the
 * character map) for languages whose profile offers it; Forecast while flashcards are on; Goals (the daily goals).
 * With no workspace chosen there is no map, forecast or goal to show. Your week and milestones are reached from the
 * views, not tabs.
 */
export function statsTabs(language: string | null, flashcards: boolean): StatsTab[] {
	if (language === null) return [OVERVIEW];
	return [OVERVIEW, ...(hasCharacterMap(language) ? [CHARACTERS] : []), ...(flashcards ? [FORECAST] : []), GOALS];
}

/** activeStatsTab is the view a pathname shows, or null outside Progress. */
export function activeStatsTab(path: string): StatsTabId | null {
	const normalized = normalizePath(path);
	for (const view of VIEWS) if (normalized === view.href) return view.id;
	return null;
}

/** isStatsTab: the view is one of the tabs (your week, your year and milestones are pages with their own head). */
export function isStatsTab(id: StatsTabId | null): boolean {
	return id !== null && id !== 'week' && id !== 'year' && id !== 'milestones';
}

/** statsPanelLabel names the panel (and the page title) of a view. */
export function statsPanelLabel(id: StatsTabId | null): string {
	return (VIEWS.find((view) => view.id === id) ?? OVERVIEW).label;
}

/**
 * tabKeyTarget is the index of the tab a key moves to in a horizontal
 * tablist (ArrowLeft/ArrowRight wrap round, Home and End jump), or null
 * when the key is not a tablist key. A current index of -1 (no tab
 * selected) starts from the edges. The settings tabs re-export it.
 */
export function tabKeyTarget(key: string, index: number, count: number): number | null {
	if (count <= 0) return null;
	switch (key) {
		case 'ArrowRight':
			return index < 0 ? 0 : (index + 1) % count;
		case 'ArrowLeft':
			return index < 0 ? count - 1 : (index - 1 + count) % count;
		case 'Home':
			return 0;
		case 'End':
			return count - 1;
		default:
			return null;
	}
}
