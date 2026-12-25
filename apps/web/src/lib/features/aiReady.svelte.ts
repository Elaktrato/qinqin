// Whether this person has AI (owner rule): the AI features show only when the person has an AI key, their own or
// the one the administrator provides for them (#342), which is what GET /api/ai/status answers with `available`.
// One per session (record 0009): the first read fetches the status, Settings → AI hands over every fresh status it
// gets, and the page coming back into view asks again (at most once a minute), so a key changed by the
// administrator or on another device, or a budget run out, shows without a reload. A load that failed (offline, an
// error, or no answer within AI_STATUS_TIMEOUT_MS) counts as no AI; it is asked again when the browser is online
// again, and on a read after a short wait.
import type { AiStatus } from '#lib/api/ai.ts';
import type { EventSource, Timers, VisibilitySource } from '#lib/context/deps.ts';
import { aiOn } from './index.ts';
import type { FeatureSwitch } from './switches.svelte.ts';

export interface AiAvailabilityDeps {
	/** GET /api/ai/status; the signal aborts it when it takes too long. */
	status(signal: AbortSignal): Promise<AiStatus>;
	/** The timers: a load with no answer after AI_STATUS_TIMEOUT_MS counts as failed. */
	timers: Pick<Timers, 'set' | 'clear'>;
	/** False once the session ended: a late answer then sets nothing. */
	alive(): boolean;
	/** The clock (ms): spaces out the refresh on a return to the page and the retry after a failure. */
	now(): number;
}

/** The page coming back into view asks again at most this often (ms). */
export const AI_VISIBLE_REFRESH_MS = 60_000;
/** A load with no answer after this long (ms) is given up and counts as failed (a connection up but not answering). */
export const AI_STATUS_TIMEOUT_MS = 8_000;
/** A read asks again this long (ms) after a failed load. */
export const AI_RETRY_MS = 15_000;

/** The session's AI status: fetched on first read; null until it is in, or when it could not be had. */
export class AiAvailability {
	readonly #deps: AiAvailabilityDeps;
	#value = $state.raw<{ status: AiStatus | null; settled: boolean }>({ status: null, settled: false });
	// Not state: whether a load was started, so a read in a template never writes state.
	#requested = false;
	#failed = false;
	#loading = false;
	// When the last load started or a fresh status was handed over (the clock's ms); -Infinity: never.
	#asked = -Infinity;
	#seq = 0;
	#pending: Promise<void> | null = null;

	constructor(deps: AiAvailabilityDeps) {
		this.#deps = deps;
	}

	/** The last status (null before the first answer, and while no load has ever succeeded). */
	get status(): AiStatus | null {
		this.#start();
		return this.#value.status;
	}

	/** The person has an AI key that works now: AI-powered controls show. */
	get available(): boolean {
		return this.status?.available === true;
	}

	/** The status is known: an answer came, or the load failed. */
	get settled(): boolean {
		this.#start();
		return this.#value.settled;
	}

	/** Known to have no AI: settled and not available. */
	get unavailable(): boolean {
		return this.settled && !this.available;
	}

	/**
	 * Known to have no AI key: an answer came and said not available. A failed load (offline) is not that, so what
	 * needs only a key already used (the AI voice's saved clips) keeps working offline.
	 */
	get knownNoKey(): boolean {
		return this.status?.available === false;
	}

	/** whenSettled resolves once the status is known (fetching it if no one has yet), with whether AI is available. */
	async whenSettled(): Promise<boolean> {
		this.#start();
		// A refresh started meanwhile replaces the load awaited (whose answer is then dropped): await the newest one.
		while (!this.#value.settled && this.#pending !== null) {
			const pending = this.#pending;
			await pending;
			if (pending === this.#pending) break;
		}
		return this.available;
	}

	/** set takes a fresh status (Settings → AI after a change of key, model or provider). */
	set(status: AiStatus): void {
		this.#requested = true;
		this.#failed = false;
		this.#loading = false;
		this.#asked = this.#deps.now();
		this.#seq++;
		this.#value = { status, settled: true };
	}

	/** refresh fetches the status again; never throws. A failure keeps the last answer, or counts as no AI if none came. */
	refresh(): Promise<void> {
		this.#requested = true;
		this.#asked = this.#deps.now();
		this.#loading = true;
		const run = this.#load(++this.#seq);
		this.#pending = run;
		return run;
	}

	async #load(seq: number): Promise<void> {
		try {
			const status = await this.#fetch();
			if (!this.#deps.alive() || seq !== this.#seq) return;
			this.#loading = false;
			this.#failed = false;
			this.#value = { status, settled: true };
		} catch {
			if (!this.#deps.alive() || seq !== this.#seq) return;
			this.#loading = false;
			this.#failed = true;
			// A failed refresh keeps a good answer from before (a network blip on coming back to the page must not
			// hide every AI control); only a first load that fails counts as no AI.
			this.#value = { status: this.#value.status, settled: true };
		}
	}

	// One GET /api/ai/status, given up (aborted, and rejected even if the fetch ignores the signal) after the timeout.
	async #fetch(): Promise<AiStatus> {
		const { timers } = this.#deps;
		const controller = new AbortController();
		let handle: unknown;
		const timeout = new Promise<never>((_, reject) => {
			handle = timers.set(() => {
				controller.abort();
				reject(new Error('AI status timed out'));
			}, AI_STATUS_TIMEOUT_MS);
		});
		try {
			return await Promise.race([this.#deps.status(controller.signal), timeout]);
		} finally {
			timers.clear(handle);
		}
	}

	/**
	 * watch asks again after a failed load when the browser comes back online (the window's `online`), and when the
	 * page comes back into view (the document's `visibilitychange`) at most once a minute; returns the stop.
	 */
	watch(target: EventSource | null, document: VisibilitySource | null = null): () => void {
		const online = (): void => {
			if (this.#failed && !this.#loading) void this.refresh();
		};
		const visible = (): void => {
			if (document?.visibilityState !== 'visible' || !this.#requested || this.#loading) return;
			if (this.#deps.now() - this.#asked >= AI_VISIBLE_REFRESH_MS) void this.refresh();
		};
		target?.addEventListener('online', online);
		document?.addEventListener('visibilitychange', visible);
		return () => {
			target?.removeEventListener('online', online);
			document?.removeEventListener('visibilitychange', visible);
		};
	}

	// The first read starts the load; a read a short while after a failed load asks again. Neither writes state
	// before the answer, so a read in a template stays a read.
	#start(): void {
		if (!this.#requested) {
			this.#requested = true;
			void this.refresh();
			return;
		}
		if (this.#failed && !this.#loading && this.#deps.now() - this.#asked >= AI_RETRY_MS) void this.refresh();
	}
}

/** What aiReady reads of a session. */
export interface AiReadySource {
	features: { list: readonly FeatureSwitch[] };
	ai: Pick<AiAvailability, 'available'>;
}

/**
 * aiReady: an AI-powered control shows. The AI switch is on and the person has an AI key that works now; otherwise
 * the control is left out, with no "set up AI" hint (Settings → AI is where a key is added). Null (signed out): no.
 */
export function aiReady(session: AiReadySource | null | undefined): boolean {
	if (!session || !aiOn(session.features.list)) return false;
	return session.ai.available;
}
