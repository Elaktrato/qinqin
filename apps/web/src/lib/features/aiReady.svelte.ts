// Whether this person has AI (owner rule): the AI features show only when the person has an AI key, their own or
// the one the administrator provides for them (#342), which is what GET /api/ai/status answers with `available`.
// One per session (record 0009): the first read fetches the status, Settings → AI hands over every fresh status it
// gets, and a load that failed (offline, an error) counts as no AI until the browser is online again.
import type { AiStatus } from '#lib/api/ai.ts';
import type { EventSource } from '#lib/context/deps.ts';
import { aiOn } from './index.ts';
import type { FeatureSwitch } from './switches.svelte.ts';

export interface AiAvailabilityDeps {
	/** GET /api/ai/status. */
	status(): Promise<AiStatus>;
	/** False once the session ended: a late answer then sets nothing. */
	alive(): boolean;
}

/** The session's AI status: fetched on first read; null until it is in, or when it could not be had. */
export class AiAvailability {
	readonly #deps: AiAvailabilityDeps;
	#value = $state.raw<{ status: AiStatus | null; settled: boolean }>({ status: null, settled: false });
	// Not state: whether a load was started, so a read in a template never writes state.
	#requested = false;
	#failed = false;
	#seq = 0;
	#pending: Promise<void> | null = null;

	constructor(deps: AiAvailabilityDeps) {
		this.#deps = deps;
	}

	/** The last status (null before the first answer and after a failed load). */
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
		if (!this.#value.settled && this.#pending !== null) await this.#pending;
		return this.available;
	}

	/** set takes a fresh status (Settings → AI after a change of key, model or provider). */
	set(status: AiStatus): void {
		this.#requested = true;
		this.#failed = false;
		this.#seq++;
		this.#value = { status, settled: true };
	}

	/** refresh fetches the status again; never throws. A failure counts as no AI. */
	refresh(): Promise<void> {
		this.#requested = true;
		const run = this.#load(++this.#seq);
		this.#pending = run;
		return run;
	}

	async #load(seq: number): Promise<void> {
		try {
			const status = await this.#deps.status();
			if (!this.#deps.alive() || seq !== this.#seq) return;
			this.#failed = false;
			this.#value = { status, settled: true };
		} catch {
			if (!this.#deps.alive() || seq !== this.#seq) return;
			this.#failed = true;
			this.#value = { status: null, settled: true };
		}
	}

	/** watch refreshes after a failed load when the browser comes back online; returns the stop. */
	watch(target: EventSource | null): () => void {
		if (target === null) return () => undefined;
		const online = (): void => {
			if (this.#failed) void this.refresh();
		};
		target.addEventListener('online', online);
		return () => target.removeEventListener('online', online);
	}

	#start(): void {
		if (this.#requested) return;
		this.#requested = true;
		void this.refresh();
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
