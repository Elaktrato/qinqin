// The card browser's saved filters as stored (#305): the workspace row CARD_FILTERS_KEY, read when the workspace
// changes and written whole on every change. The rules of the list itself are savedFilters.ts (pure).
import { errorText } from '#lib/api/apiErrors.ts';
import type { Api } from '#lib/context/deps.ts';
import { t } from '#lib/i18n/index.ts';
import { keyedData } from '#lib/sync/keyed.ts';
import { CARD_FILTERS_KEY, parseSavedFilters, savedFiltersData, type SavedFilter } from './savedFilters';

/** What a write came to: stored, nothing to store into, or the error to show. */
export type StoreResult = 'stored' | 'no-workspace' | { error: string };

/** The workspace's saved card filters; only the latest read or write's list is kept. */
export class SavedFiltersStore {
	list = $state.raw<SavedFilter[]>([]);
	#api: Api;
	#current: () => number | null;
	/** Counts the reads and writes: only the latest one's list is kept (a slow read must not undo a write). */
	#seq = 0;

	/** `current` is the workspace shown now: an answer for another one is dropped. */
	constructor(api: Api, current: () => number | null) {
		this.#api = api;
		this.#current = current;
	}

	/** Reads workspace `ws`'s saved filters (none until they arrive; none on a failure). */
	load(ws: number | null): void {
		const mine = ++this.#seq;
		this.list = [];
		if (ws === null) return;
		keyedData(ws, this.#api)
			.find(CARD_FILTERS_KEY)
			.then((value) => {
				if (mine === this.#seq && ws === this.#current()) this.list = parseSavedFilters(value);
			})
			.catch(() => undefined);
	}

	/** Writes `next` as workspace `ws`'s saved filters; the list follows once stored. */
	async store(ws: number | null, next: SavedFilter[]): Promise<StoreResult> {
		if (ws === null) return 'no-workspace';
		try {
			await keyedData(ws, this.#api).put(CARD_FILTERS_KEY, savedFiltersData(next));
			if (ws === this.#current()) {
				this.#seq++;
				this.list = next;
			}
			return 'stored';
		} catch (err) {
			return { error: errorText(err, t('flashcards.browse.saved.failed')) };
		}
	}
}
