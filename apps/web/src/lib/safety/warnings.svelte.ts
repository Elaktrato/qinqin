// The signed-in user's warnings from moderators (#329): owned by the session (record 0009). Loaded once when the
// session starts; each shows once as a banner until the person closes it, which tells the server.
import type { Warning } from '#lib/api/safety.ts';
import type { Api } from '#lib/context/deps.ts';

export interface WarningsDeps {
	api: Api;
	alive(): boolean;
}

/** The person's moderation warnings (#329), each shown once as a banner until closed. */
export class Warnings {
	readonly #deps: WarningsDeps;
	#list = $state<Warning[]>([]);
	#started = false;

	constructor(deps: WarningsDeps) {
		this.#deps = deps;
	}

	/** start loads once (a full session only: the layout decides). */
	start(): void {
		if (this.#started) return;
		this.#started = true;
		void this.load();
	}

	/** The unseen warnings, oldest first. */
	get list(): Warning[] {
		return this.#list;
	}

	async load(): Promise<void> {
		try {
			const out = await this.#deps.api<{ warnings: Warning[] }, 'GET /api/safety/warnings'>(
				'/api/safety/warnings'
			);
			if (!this.#deps.alive()) return;
			this.#list = Array.isArray(out?.warnings) ? out.warnings : [];
		} catch {
			// Shown again at the next session start: a failed load shows nothing now.
		}
	}

	/** seen hides the warning now and records it; a failure brings it back. */
	async seen(id: number): Promise<void> {
		const before = this.#list;
		this.#list = this.#list.filter((w) => w.id !== id);
		try {
			await this.#deps.api<void, 'POST /api/safety/warnings/{id}/seen'>(`/api/safety/warnings/${id}/seen`, {
				method: 'POST'
			});
		} catch (err) {
			if (this.#deps.alive()) this.#list = before;
			throw err;
		}
	}
}
