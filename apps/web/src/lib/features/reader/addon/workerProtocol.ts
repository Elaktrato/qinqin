// The runtime messages between the add-on's background (worker.ts) and its content script and frame page
// (docs/contracts/addon/README.md "The frame key", messages.json `toBackground` and `pageSettings`): what is sent, how
// a received message is decoded, and the shape of the browser objects the background reads. Both sides import it from
// here, so the page side never depends on the background's module, and the sender (apps/extension/src/browser.ts)
// builds its messages with `workerMessage` against the same types the background decodes.

import { readSettings, type PageSettings } from './settings';

/** What a page of the add-on asks the background, before the wire envelope. */
export type WorkerRequest =
	{ type: 'registerFrame'; key: string } | { type: 'claimFrame'; key: string } | { type: 'pageSettings' };

/** The messages to the background (`runtime.sendMessage`). */
export type WorkerMessage = WorkerRequest & { qinqin: 1 };

/** The message the background sends every tab when the settings change (`tabs.sendMessage`). */
export interface PageSettingsMessage extends PageSettings {
	qinqin: 1;
	type: 'pageSettings';
}

/** What the browser says about a message's sender (`runtime.MessageSender`), as far as the checks need it. */
export interface Sender {
	id?: string;
	url?: string;
	tab?: { id?: number };
}

/** A storage area (`storage.local`, `storage.session`), as far as the add-on uses one. */
export interface StorageArea {
	get(key: string | null): Promise<Record<string, unknown>>;
	set(items: Record<string, unknown>): Promise<void>;
	remove(keys: string | string[]): Promise<void>;
}

/** isFrameKey: a key as the content script makes it (pageAgent.ts randomKey: 16 bytes, hex). */
export function isFrameKey(v: unknown): v is string {
	return typeof v === 'string' && /^[0-9a-f]{32}$/.test(v);
}

/** workerMessage: the wire form of a message to the background. */
export function workerMessage(m: WorkerRequest): WorkerMessage {
	return { qinqin: 1, ...m };
}

/** parseWorkerMessage: the message, or null when it is not one. */
export function parseWorkerMessage(data: unknown): WorkerMessage | null {
	if (typeof data !== 'object' || data === null) return null;
	const m = data as Record<string, unknown>;
	if (m.qinqin !== 1) return null;
	if ((m.type === 'registerFrame' || m.type === 'claimFrame') && isFrameKey(m.key))
		return { qinqin: 1, type: m.type, key: m.key };
	if (m.type === 'pageSettings') return { qinqin: 1, type: 'pageSettings' };
	return null;
}

/** parsePageSettingsMessage: the page settings a `pageSettings` message carries, or null. */
export function parsePageSettingsMessage(data: unknown): PageSettings | null {
	if (typeof data !== 'object' || data === null) return null;
	const m = data as Record<string, unknown>;
	if (m.qinqin !== 1 || m.type !== 'pageSettings' || typeof m.configured !== 'boolean') return null;
	// An older background sent no `enabled`: on, as before the switch existed.
	if (m.enabled !== undefined && typeof m.enabled !== 'boolean') return null;
	return {
		configured: m.configured,
		enabled: m.enabled !== false,
		trigger: readSettings({ trigger: m.trigger }).trigger
	};
}
