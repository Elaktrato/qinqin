// The add-on's background (#58): the one extension-only party between the content script and its frame. The frame
// page is web-accessible, so any web page can embed `frame.html#<key>` with a key it chose and post the connect
// message as the frame's parent. The content script therefore registers each frame key here
// (`runtime.sendMessage`, which no web page can call), and the frame claims it here before it reads the settings or
// starts a session; a key is good once, for a short while, from the frame page in the tab that registered it. The
// content script also asks here whether the add-on is set up, switched on (#372), and for the trigger key, so the personal access token
// never enters a web page's process (docs/contracts/addon/README.md "The frame key").

import { pageSettingsOf, readEnabled, readSettings } from './settings';
import { parseWorkerMessage, type StorageArea, type PageSettingsMessage, type Sender } from './workerProtocol';

/** How long a registered key waits for its frame's claim (the content script registers right before it connects). */
export const FRAME_KEY_TTL_MS = 30_000;
const PREFIX = 'frameKey:';

export interface WorkerDeps {
	/** The add-on's own id (`runtime.id`). */
	extensionId: string;
	/** Where the keys live (`storage.session`: the background's alone, gone when the browser closes). */
	store: StorageArea;
	loadSettings: () => Promise<unknown>;
	/** The stored on/off switch (`enabled`, #372), as stored. */
	loadEnabled: () => Promise<unknown>;
	now?: () => number;
}

/** The add-on's frame page, in either browser (and Chromium's dynamic URL), without its key. */
function fromFramePage(url: string | undefined): boolean {
	if (url === undefined) return false;
	try {
		const u = new URL(url);
		return (u.protocol === 'chrome-extension:' || u.protocol === 'moz-extension:') && u.pathname === '/frame.html';
	} catch {
		return false;
	}
}

const tabOf = (sender: Sender): number | null => (typeof sender.tab?.id === 'number' ? sender.tab.id : null);

/**
 * The add-on's background (#58): registers and hands out one-time frame keys, and answers the content script's setup
 * questions.
 */
export class AddonWorker {
	#deps: WorkerDeps;

	constructor(deps: WorkerDeps) {
		this.#deps = deps;
	}

	#now(): number {
		return (this.#deps.now ?? Date.now)();
	}

	/** handle answers a runtime message; null when it is not one of the background's (another listener's, or junk). */
	handle(data: unknown, sender: Sender): Promise<unknown> | null {
		const m = parseWorkerMessage(data);
		if (m === null || sender.id !== this.#deps.extensionId) return null;
		switch (m.type) {
			case 'registerFrame':
				return this.#register(m.key, sender);
			case 'claimFrame':
				return this.#claim(m.key, sender);
			case 'pageSettings':
				return this.pageSettings();
		}
	}

	/** pageSettings: what the content script may know of the settings (never the token or the server). */
	async pageSettings(): Promise<PageSettingsMessage> {
		const [settings, enabled] = await Promise.all([this.#deps.loadSettings(), this.#deps.loadEnabled()]);
		return { qinqin: 1, type: 'pageSettings', ...pageSettingsOf(readSettings(settings), readEnabled(enabled)) };
	}

	// Only a content script registers: it runs in a tab, on a web page (not on one of the add-on's pages).
	async #register(key: string, sender: Sender): Promise<boolean> {
		const tab = tabOf(sender);
		if (tab === null || sender.url === undefined || /^(chrome|moz)-extension:/.test(sender.url)) return false;
		await this.#prune();
		await this.#deps.store.set({ [PREFIX + key]: { tab, at: this.#now() } });
		return true;
	}

	// Only the frame page claims, once, in time, in the tab of the content script that registered the key.
	async #claim(key: string, sender: Sender): Promise<boolean> {
		if (!fromFramePage(sender.url)) return false;
		const name = PREFIX + key;
		const entry = (await this.#deps.store.get(name))[name] as { tab?: unknown; at?: unknown } | undefined;
		if (entry === undefined) return false;
		await this.#deps.store.remove(name);
		if (typeof entry.at !== 'number' || this.#now() - entry.at > FRAME_KEY_TTL_MS) return false;
		const tab = tabOf(sender);
		return tab === null || tab === entry.tab;
	}

	async #prune(): Promise<void> {
		const all = await this.#deps.store.get(null);
		const stale = Object.entries(all)
			.filter(
				([k, v]) =>
					k.startsWith(PREFIX) &&
					!(
						typeof (v as { at?: unknown })?.at === 'number' &&
						this.#now() - (v as { at: number }).at <= FRAME_KEY_TTL_MS
					)
			)
			.map(([k]) => k);
		if (stale.length > 0) await this.#deps.store.remove(stale);
	}
}
