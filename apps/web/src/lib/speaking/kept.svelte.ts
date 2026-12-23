// Keep my recordings (#136), per session: whether this person keeps speaking takes on this device, and their store.
// The setting lives in this browser only (recordings.ts): never synced, never on the server. Turning it off and
// signing out delete the takes.

import { createRecordingStore, readKeepRecordings, writeKeepRecordings, type RecordingStore } from './recordings';

export interface KeptRecordingsDeps {
	indexedDB: IDBFactory | null;
	local: () => Storage | null;
	/** The signed-in user's id; null until known. */
	user: () => number | null;
}

/**
 * Whether this person keeps their speaking takes on this device, and the store of them (#136); turning it off
 * deletes the takes.
 */
export class KeptRecordings {
	#deps: KeptRecordingsDeps;
	#store: { user: number; store: RecordingStore } | null = null;
	/** Bumped on every change, so readers of `on` follow a change made elsewhere in the page. */
	#version = $state(0);

	constructor(deps: KeptRecordingsDeps) {
		this.#deps = deps;
	}

	/** Whether takes are kept on this device for this person (off by default). */
	get on(): boolean {
		void this.#version;
		return readKeepRecordings(this.#deps.local(), this.#deps.user());
	}

	/** Whether this browser can keep takes at all. */
	get available(): boolean {
		return this.#deps.indexedDB !== null;
	}

	/** The person's kept takes here; null before the user is known. */
	get store(): RecordingStore | null {
		const user = this.#deps.user();
		if (user === null) return null;
		if (this.#store?.user !== user)
			this.#store = { user, store: createRecordingStore({ indexedDB: this.#deps.indexedDB, user }) };
		return this.#store.store;
	}

	/** setOn turns keeping on or off; off deletes every kept take of this person here. */
	async setOn(on: boolean): Promise<void> {
		const user = this.#deps.user();
		if (user === null) return;
		writeKeepRecordings(this.#deps.local(), user, on);
		this.#version += 1;
		if (!on) await this.store?.clear();
	}

	/** forget (sign-out): the setting and the takes of this person go. */
	async forget(): Promise<void> {
		const user = this.#deps.user();
		if (user === null) return;
		const store = this.store;
		writeKeepRecordings(this.#deps.local(), user, false);
		this.#version += 1;
		await store?.clear();
	}
}
