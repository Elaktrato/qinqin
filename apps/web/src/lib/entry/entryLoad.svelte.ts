// The entry page's load (EntryView): the entry of the route's id, its load state for the page and the route's
// document title, and the optional sections that load after it. The page lends the fetches and the callbacks.
import { errorText } from '#lib/api/apiErrors.ts';
import { ApiError } from '#lib/api/client.ts';
import type { Entry, EntryBase } from '#lib/api/types.ts';
import { t } from '#lib/i18n/index.ts';
import type { EntryExtras } from './extras';

export type EntryLoadState = 'loading' | 'ready' | 'notfound' | 'error';

export interface EntryLoadDeps {
	/** The entry of an id: the server's, or the copy kept on this device. */
	fetch: (id: number) => Promise<Entry>;
	/** The optional sections of a loaded entry (loadEntryExtras). */
	extras: (entry: Entry) => Promise<EntryExtras>;
	ontitle?: (written: string) => void;
	onstate?: (state: EntryLoadState) => void;
}

/** The entry page's load: the entry, its state, and the sections that load after it. */
export class EntryLoad {
	entry = $state<Entry | null>(null);
	/** The characters under a radical or a character (the extras). */
	chars = $state<EntryBase[]>([]);
	// The radical's written form, once fetched; empty shows the id instead.
	radicalWritten = $state('');
	/** The character of a word the stroke order shows, once picked. */
	chosenChar = $state<string | null>(null);
	loading = $state(true);
	notFound = $state(false);
	error = $state('');

	readonly #deps: EntryLoadDeps;
	// Guards against a slow earlier request overwriting a newer entry.
	#seq = 0;

	constructor(deps: EntryLoadDeps) {
		this.#deps = deps;
	}

	async load(id: number): Promise<void> {
		const seq = ++this.#seq;
		this.loading = true;
		this.notFound = false;
		this.error = '';
		this.entry = null;
		this.chars = [];
		this.radicalWritten = '';
		this.chosenChar = null;
		this.#deps.onstate?.('loading');
		try {
			const loaded = await this.#deps.fetch(id);
			if (seq !== this.#seq) return;
			this.entry = loaded;
			this.#deps.ontitle?.(loaded.written);
			this.#deps.onstate?.('ready');
			// The optional sections must never blank the page: they load after
			// the entry is on screen and fall back to nothing on failure.
			void this.#loadExtras(loaded, seq);
		} catch (err) {
			if (seq !== this.#seq) return;
			if (err instanceof ApiError && err.status === 404) {
				this.notFound = true;
				this.#deps.onstate?.('notfound');
			} else {
				this.error = errorText(err, t('entry.page.loadFailed'));
				this.#deps.onstate?.('error');
			}
		} finally {
			if (seq === this.#seq) this.loading = false;
		}
	}

	async #loadExtras(loaded: Entry, seq: number): Promise<void> {
		const extras = await this.#deps.extras(loaded);
		if (seq !== this.#seq) return;
		this.chars = extras.chars;
		this.radicalWritten = extras.radicalWritten;
	}

	/** No id: nothing to show; a load still in flight is dropped. */
	none(): void {
		this.#seq++;
		this.entry = null;
		this.chars = [];
		this.radicalWritten = '';
		this.loading = false;
		this.error = '';
		this.notFound = true;
		this.#deps.onstate?.('notfound');
	}

	/** An edit was saved. */
	saved(updated: Entry): void {
		// The PUT response is the caller's patched view, so it replaces
		// the entry without another GET; the route's title follows the edit.
		this.entry = updated;
		this.#deps.ontitle?.(updated.written);
	}
}
