// The dictionaries installed for the person (GET /api/dictionaries), one list per session (record 0009): what the
// default dictionary order (dictionaryPrefs.ts `defaultDictionaryOrder`, the dictionaries in the interface language
// first), a gloss's `lang` (each dictionary's `glossLanguage`) and Setup's meaning choice (each dictionary's
// `language`) are read from. The service worker keeps the answer (pwa/sw/classify.ts), so the list is there offline
// too once it was read online. Until the answer is in, or when it fails, the list is empty: the server's order stays
// and a gloss's language is unknown (its `lang` is left out).
import type { Api } from '#lib/context/deps.ts';
import type { Dictionary, Workspace } from '#lib/api/types.ts';
import {
	dictionaryPrefs,
	glossLanguageOf,
	type DictionaryPrefs,
	type GlossDictionary,
	type GlossView
} from './dictionaryPrefs';

/** An installed dictionary as the session keeps it: its id, the language it covers and its meaning language. */
export interface InstalledDictionary extends GlossDictionary {
	/** The study language it covers ('' when the server names none). */
	language: string;
	glossLanguage: string;
}

export interface InstalledDictionariesDeps {
	api: Api;
	/** False once the session ended: a late answer then sets nothing. */
	alive(): boolean;
	/** The interface language (the default order puts its dictionaries first). */
	language(): string;
}

/** InstalledDictionaries: the session's list of installed dictionaries, loaded once on first read. */
export class InstalledDictionaries {
	readonly #deps: InstalledDictionariesDeps;
	#list = $state.raw<readonly InstalledDictionary[]>([]);
	#loaded = $state(false);
	#pending: Promise<void> | null = null;

	constructor(deps: InstalledDictionariesDeps) {
		this.#deps = deps;
	}

	/** The installed dictionaries (id, language, gloss language, default rank), in the server's order; empty until loaded. */
	get list(): readonly InstalledDictionary[] {
		return this.#list;
	}

	/** Whether a load has answered (or a test set the list): an empty list then means none is installed. */
	get loaded(): boolean {
		return this.#loaded;
	}

	/** The interface language the default order puts first. */
	get language(): string {
		return this.#deps.language();
	}

	/** view: these dictionaries and the interface language, as dictionaryPrefs and cardDictionaries take them. */
	get view(): GlossView {
		return { dictionaries: this.#list, language: this.language };
	}

	/** set replaces the list (a test, or the answer of a load). */
	set(list: readonly (GlossDictionary & { language?: string })[]): void {
		this.#list = list.map((d) => ({
			id: d.id,
			language: d.language ?? '',
			glossLanguage: glossLanguageOf(d),
			...(d.defaultRank ? { defaultRank: d.defaultRank } : {})
		}));
		this.#loaded = true;
	}

	/** load fetches the installed dictionaries; never throws (a failure keeps what is there). */
	load(): Promise<void> {
		const pending = this.#fetch().finally(() => {
			if (this.#pending === pending) this.#pending = null;
		});
		this.#pending = pending;
		return pending;
	}

	async #fetch(): Promise<void> {
		try {
			const list = await this.#deps.api<Dictionary[], 'GET /api/dictionaries'>('/api/dictionaries');
			if (this.#deps.alive() && Array.isArray(list)) this.set(list);
		} catch {
			// Offline (and never kept by the worker) or refused: the server order stays, gloss languages are unknown.
		}
	}

	/**
	 * ready: settles once the list is as known as it gets: at once when it was loaded, else after the load in flight
	 * (or a new one). Never rejects. A reader that keeps what it computes (the course glosses) waits for it.
	 */
	ready(): Promise<void> {
		if (this.#loaded) return Promise.resolve();
		return this.#pending ?? this.load();
	}

	/** glossLanguage: the language of a dictionary's meanings; undefined for a dictionary not (yet) known. */
	glossLanguage(id: number): string | undefined {
		return this.#list.find((d) => d.id === id)?.glossLanguage;
	}

	/** prefs: the workspace's dictionary settings with the default order of these dictionaries (dictionaryPrefs). */
	prefs(ws: Workspace | null | undefined): DictionaryPrefs {
		return dictionaryPrefs(ws, this.view);
	}
}
