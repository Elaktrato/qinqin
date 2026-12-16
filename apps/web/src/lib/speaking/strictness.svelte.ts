// How strict (#136 part 2), per session: this person's level on this device (strictness.ts), readable by every
// recorder on the page and changed in Settings → Sound and speaking.

import { readStrictness, writeStrictness, type Strictness } from './strictness';

export interface SpeakingStrictnessDeps {
	local: () => Storage | null;
	/** The signed-in user's id; null until known. */
	user: () => number | null;
}

/** The person's speaking strictness on this device, shared by every recorder on the page (#136). */
export class SpeakingStrictness {
	#deps: SpeakingStrictnessDeps;
	/** Bumped on every change, so readers of `level` follow a change made elsewhere in the page. */
	#version = $state(0);

	constructor(deps: SpeakingStrictnessDeps) {
		this.#deps = deps;
	}

	/** The level (Normal until the person picks one). */
	get level(): Strictness {
		void this.#version;
		return readStrictness(this.#deps.local(), this.#deps.user());
	}

	set(level: Strictness): void {
		const user = this.#deps.user();
		if (user === null) return;
		writeStrictness(this.#deps.local(), user, level);
		this.#version += 1;
	}
}
