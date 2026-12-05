// The views of Progress (the Stats feature) and their URLs. Pure, so the language rule and
// the keyboard model of the tablist are tested without rendering.

import { hasCharacterMap } from '#lib/languages/profiles.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { normalizePath } from '#lib/routing/routeAccess.ts';

/** The views of Progress; `week` (your week) is a page of its own under the place, not a tab. */
export type StatsTabId = 'overview' | 'characters' | 'forecast' | 'week';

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
const WEEK: StatsTab = tab('week', 'stats.week.title', '/stats/week');

/**
 * statsTabs lists the views of Progress for the workspace language (#363): Overview always; Characters (the
 * character map) for languages whose profile offers it; Forecast while flashcards are on. With no workspace chosen
 * there is no map or forecast to show. Your week is reached from the overview, not a tab.
 */
export function statsTabs(language: string | null, flashcards: boolean): StatsTab[] {
	if (language === null) return [OVERVIEW];
	return [OVERVIEW, ...(hasCharacterMap(language) ? [CHARACTERS] : []), ...(flashcards ? [FORECAST] : [])];
}

/** activeStatsTab is the view a pathname shows, or null outside Progress. */
export function activeStatsTab(path: string): StatsTabId | null {
	const normalized = normalizePath(path);
	for (const view of [OVERVIEW, CHARACTERS, FORECAST, WEEK]) if (normalized === view.href) return view.id;
	return null;
}

/** isStatsTab: the view is one of the tabs (your week is a page with its own head). */
export function isStatsTab(id: StatsTabId | null): boolean {
	return id !== null && id !== 'week';
}

/** statsPanelLabel names the panel (and the page title) of a view. */
export function statsPanelLabel(id: StatsTabId | null): string {
	if (id === 'week') return WEEK.label;
	if (id === 'characters') return CHARACTERS.label;
	if (id === 'forecast') return FORECAST.label;
	return OVERVIEW.label;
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
