// Hands-free listening's choices as the learner left them (answer pause, say the word again, example sentences,
// session length, new words per session), remembered in this browser's localStorage only: a convenience, every access guarded, the page
// works without it.
import { LISTEN_LENGTHS, NEW_WORD_COUNTS } from './playlist';
import { ANSWER_PAUSES } from './runner.svelte';

export interface ListenPrefs {
	pause: number;
	repeatWord: boolean;
	sentences: boolean;
	length: number;
	/** New words introduced per session (0: none). */
	newWords: number;
}

/** The storage the choices are kept in (localStorage's two calls). */
export interface ListenStorage {
	getItem(key: string): string | null;
	setItem(key: string, value: string): void;
}

const KEY = 'qinqin.listen.prefs';

export const DEFAULT_LISTEN_PREFS: ListenPrefs = {
	pause: ANSWER_PAUSES[0],
	repeatWord: false,
	sentences: false,
	length: LISTEN_LENGTHS[1],
	newWords: NEW_WORD_COUNTS[1]
};

/** loadListenPrefs: the stored choices; the defaults for anything missing, malformed or unreadable. */
export function loadListenPrefs(storage: ListenStorage | null): ListenPrefs {
	try {
		const raw: unknown = JSON.parse(storage?.getItem(KEY) ?? 'null');
		const r =
			typeof raw === 'object' && raw !== null && !Array.isArray(raw) ? (raw as Record<string, unknown>) : {};
		const d = DEFAULT_LISTEN_PREFS;
		return {
			pause: typeof r.pause === 'number' && ANSWER_PAUSES.includes(r.pause) ? r.pause : d.pause,
			repeatWord: typeof r.repeatWord === 'boolean' ? r.repeatWord : d.repeatWord,
			sentences: typeof r.sentences === 'boolean' ? r.sentences : d.sentences,
			length: typeof r.length === 'number' && LISTEN_LENGTHS.includes(r.length) ? r.length : d.length,
			newWords: typeof r.newWords === 'number' && NEW_WORD_COUNTS.includes(r.newWords) ? r.newWords : d.newWords
		};
	} catch {
		return { ...DEFAULT_LISTEN_PREFS };
	}
}

/** saveListenPrefs stores the choices; a storage failure is ignored. */
export function saveListenPrefs(storage: ListenStorage | null, prefs: ListenPrefs): void {
	try {
		storage?.setItem(KEY, JSON.stringify(prefs));
	} catch {
		// Storage is a convenience; the choices still hold for this visit.
	}
}

/** listenStorage: this browser's localStorage, or null where it cannot be reached. */
export function listenStorage(): ListenStorage | null {
	try {
		return typeof localStorage === 'undefined' ? null : localStorage;
	} catch {
		return null;
	}
}
