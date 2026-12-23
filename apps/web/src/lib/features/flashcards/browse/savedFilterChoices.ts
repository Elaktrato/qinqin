// The saved filters as the card browser offers them (#305, #360 CardFilters board): the built-in Leeches view (#66)
// first, then the workspace's own; choosing one gives the query to show.
import { t } from '#lib/i18n/index.ts';
import { LEECHES_QUERY } from '../session/leechStep';
import { parseQuery, type BrowseQuery } from './query';
import type { SavedFilter } from './savedFilters';

/** The built-in Leeches view: first in the list, not stored, never deleted. */
export const LEECHES_ID = 'builtin:leeches';

/** The saved filters to choose from: the built-in Leeches view first, then the workspace's own. */
export function savedFilterChoices(saved: readonly SavedFilter[]): { id: string; name: string }[] {
	return [
		{ id: LEECHES_ID, name: t('flashcards.browse.saved.leeches') },
		...saved.map((f) => ({ id: f.id, name: f.name }))
	];
}

/** The id the filters show as chosen for the canonical query: a saved filter's, the Leeches view's, or none. */
export function selectedChoice(current: SavedFilter | null, canonical: string): string {
	return current?.id ?? (canonical === LEECHES_QUERY ? LEECHES_ID : '');
}

/** The query of a choice, or null for an id that is not (any longer) in the list. */
export function choiceQuery(id: string, saved: readonly SavedFilter[]): BrowseQuery | null {
	if (id === LEECHES_ID) return parseQuery(LEECHES_QUERY);
	const filter = saved.find((f) => f.id === id);
	return filter === undefined ? null : parseQuery(filter.query);
}
