// The bell's unread count (#365): owned by the session (record 0009). Loaded when a full session starts, again when
// the tab comes back into view and after each navigation the layout reports; the inbox page sets it after marking
// items read. A failed load keeps the last count (the bell is a courtesy).
import type { Api, VisibilitySource } from '#lib/context/deps.ts';

export interface InboxDeps {
	api: Api;
	alive(): boolean;
	document: VisibilitySource | null;
}

/**
 * The bell's unread count (#365), refreshed on start, when the tab comes back and after navigations; a failure keeps
 * the last count.
 */
export class InboxState {
	readonly #deps: InboxDeps;
	#unread = $state(0);
	#started = false;
	#onVisible = () => {
		if (this.#deps.document?.visibilityState === 'visible') void this.refresh();
	};

	constructor(deps: InboxDeps) {
		this.#deps = deps;
	}

	/** The unread items behind the bell. */
	get unread(): number {
		return this.#unread;
	}

	/** start loads once and then follows the tab coming back into view (a full session only: the layout decides). */
	start(): void {
		if (this.#started) return;
		this.#started = true;
		this.#deps.document?.addEventListener('visibilitychange', this.#onVisible);
		void this.refresh();
	}

	async refresh(): Promise<void> {
		if (!this.#started) return;
		try {
			const out = await this.#deps.api<{ unread?: unknown }, 'GET /api/notifications/unread'>(
				'/api/notifications/unread'
			);
			if (!this.#deps.alive()) return;
			const n = out?.unread;
			this.#unread = typeof n === 'number' && Number.isInteger(n) && n >= 0 ? n : 0;
		} catch {
			// The last count stays; the next visit tries again.
		}
	}

	/** set takes the count an inbox answer gave (or 0 after marking all read). */
	set(unread: number): void {
		this.#unread = Math.max(0, unread);
	}

	dispose(): void {
		if (!this.#started) return;
		this.#deps.document?.removeEventListener('visibilitychange', this.#onVisible);
	}
}
