// The card browser's search field (#305): what is typed reaches the address after a short pause; a change of the
// address the page did not write itself (Back, Forward, a saved filter) replaces the field's text (searchText.ts).
// Timers come from the session's deps (record 0009).
import type { Timers } from '#lib/context/deps.ts';
import { searchTextAfter } from './searchText';

/** The pause between the last keystroke and the address following. */
export const SEARCH_PAUSE_MS = 200;

/**
 * The card browser's search field: typing reaches the address after a pause, and address changes from elsewhere
 * replace the text.
 */
export class SearchBox {
	text = $state('');
	/** The text this page last wrote to the address: anything else came from Back, Forward or a saved filter. */
	#sent: string;
	#timer: unknown = undefined;
	#timers: Timers;
	#commit: (q: string) => void;

	/** `initial` is the address's text; `commit` writes a text to the address. */
	constructor(timers: Timers, initial: string, commit: (q: string) => void) {
		this.#timers = timers;
		this.#commit = commit;
		this.text = initial;
		this.#sent = initial;
	}

	/** A keystroke: the field shows it now, the address follows after the pause. */
	input(value: string): void {
		this.text = value;
		this.#timers.clear(this.#timer);
		this.#timer = this.#timers.set(() => this.#commit(value), SEARCH_PAUSE_MS);
	}

	/** A saved filter sets the text: a pending keystroke's write must not replace it. */
	set(q: string): void {
		this.#timers.clear(this.#timer);
		this.text = q;
		this.#sent = q;
	}

	/** The page is writing `q` to the address. */
	sent(q: string): void {
		this.#sent = q;
	}

	/** The address now carries `urlQ`. */
	follow(urlQ: string): void {
		const next = searchTextAfter(urlQ, this.#sent, this.text);
		if (next !== this.text) {
			this.#timers.clear(this.#timer);
			this.text = next;
		}
		this.#sent = urlQ;
	}

	dispose(): void {
		this.#timers.clear(this.#timer);
	}
}
