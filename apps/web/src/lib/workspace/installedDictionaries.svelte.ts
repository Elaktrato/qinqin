// The dictionaries installed for the person (GET /api/dictionaries), one list per session (record 0009): what the
// default dictionary order (dictionaryPrefs.ts `defaultDictionaryOrder`, the dictionaries in the interface language
// first) and a gloss's `lang` (each dictionary's `glossLanguage`) are read from. Until the answer is in, or when it
// fails (offline), the list is empty: the server's order stays and every gloss reads as English.
import type { Api } from '#lib/context/deps.ts';
import type { Dictionary, Workspace } from '#lib/api/types.ts';
import { getLanguage } from '#lib/i18n/index.ts';
import {
	dictionaryPrefs,
	glossLanguageOf,
	type DictionaryPrefs,
	type GlossDictionary,
	type GlossView
} from './dictionaryPrefs';

export interface InstalledDictionariesDeps {
	api: Api;
	/** False once the session ended: a late answer then sets nothing. */
	alive(): boolean;
	/** The interface language; `getLanguage()` by default. */
	language?(): string;
}

export class InstalledDictionaries {
	readonly #deps: InstalledDictionariesDeps;
	#list = $state.raw<readonly GlossDictionary[]>([]);

	constructor(deps: InstalledDictionariesDeps) {
		this.#deps = deps;
	}

	/** The installed dictionaries (id and gloss language), in the server's order; empty until loaded. */
	get list(): readonly GlossDictionary[] {
		return this.#list;
	}

	/** The interface language the default order puts first. */
	get language(): string {
		return this.#deps.language?.() ?? getLanguage();
	}

	/** view: these dictionaries and the interface language, as dictionaryPrefs and cardDictionaries take them. */
	get view(): GlossView {
		return { dictionaries: this.#list, language: this.language };
	}

	/** set replaces the list (a test, or the answer of a load). */
	set(list: readonly GlossDictionary[]): void {
		this.#list = list.map((d) => ({ id: d.id, glossLanguage: glossLanguageOf(d) }));
	}

	/** load fetches the installed dictionaries; never throws (a failure keeps what is there). */
	async load(): Promise<void> {
		try {
			const list = await this.#deps.api<Dictionary[], 'GET /api/dictionaries'>('/api/dictionaries');
			if (this.#deps.alive() && Array.isArray(list)) this.set(list);
		} catch {
			// Offline or refused: the server order and English stay.
		}
	}

	/** glossLanguage: the language of a dictionary's meanings, English when unknown. */
	glossLanguage(id: number): string {
		return this.#list.find((d) => d.id === id)?.glossLanguage ?? 'en';
	}

	/** prefs: the workspace's dictionary settings with the default order of these dictionaries (dictionaryPrefs). */
	prefs(ws: Workspace | null | undefined): DictionaryPrefs {
		return dictionaryPrefs(ws, this.view);
	}
}
