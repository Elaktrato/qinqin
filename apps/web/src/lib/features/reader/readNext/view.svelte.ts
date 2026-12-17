// The state of one "read next" list on screen (#183): the last answer, asked again after `retryAfter` while the
// server is still counting (at most MAX_POLLS times a load), kept across a reload so the list never blanks, and
// stopped when its component goes. A component makes one for its own lifetime (record 0009).
import type { ReadNextAnswer } from './api';

/** How many times one load asks again while texts are pending (2 s apart: about two minutes of counting). */
export const MAX_POLLS = 60;

export interface ReadNextViewDeps {
	load: () => Promise<ReadNextAnswer>;
	setTimer: (fn: () => void, ms: number) => unknown;
	clearTimer: (handle: unknown) => void;
	/** An answer held from an earlier visit (#290): shown at once, refreshed behind it. */
	initial?: ReadNextAnswer | null;
	/** Called with every answer (to hold it for the next visit). */
	onAnswer?: (answer: ReadNextAnswer) => void;
}

/**
 * One "read next" list on screen (#183): asks again while the server is still counting, and keeps the last answer
 * across reloads.
 */
export class ReadNextView {
	readonly #deps: ReadNextViewDeps;
	#status = $state<'loading' | 'ready' | 'error'>('loading');
	#answer = $state.raw<ReadNextAnswer | null>(null);
	#error = $state.raw<unknown>(null);
	#timer: unknown = null;
	#polls = 0;
	#seq = 0;
	#disposed = false;

	constructor(deps: ReadNextViewDeps) {
		this.#deps = deps;
		if (deps.initial) {
			this.#answer = deps.initial;
			this.#status = 'ready';
		}
	}

	get status(): 'loading' | 'ready' | 'error' {
		return this.#status;
	}

	get answer(): ReadNextAnswer | null {
		return this.#answer;
	}

	get error(): unknown {
		return this.#error;
	}

	/** refresh loads again (the learner's words changed, or a retry): a new load, with its own polls. */
	refresh(): Promise<void> {
		this.#polls = 0;
		return this.#load();
	}

	async #load(): Promise<void> {
		if (this.#disposed) return;
		if (this.#timer !== null) {
			this.#deps.clearTimer(this.#timer);
			this.#timer = null;
		}
		const seq = ++this.#seq;
		if (this.#answer === null) this.#status = 'loading';
		try {
			const answer = await this.#deps.load();
			if (this.#disposed || seq !== this.#seq) return;
			this.#answer = answer;
			this.#error = null;
			this.#deps.onAnswer?.(answer);
			this.#status = 'ready';
			if (answer.pending > 0 && this.#polls < MAX_POLLS) {
				this.#polls++;
				this.#timer = this.#deps.setTimer(
					() => {
						this.#timer = null;
						void this.#load();
					},
					Math.max(1, answer.retryAfter) * 1000
				);
			}
		} catch (err) {
			if (this.#disposed || seq !== this.#seq) return;
			this.#error = err;
			if (this.#answer === null) this.#status = 'error';
		}
	}

	dispose(): void {
		this.#disposed = true;
		if (this.#timer !== null) this.#deps.clearTimer(this.#timer);
		this.#timer = null;
	}
}
