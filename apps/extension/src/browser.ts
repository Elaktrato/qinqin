// The add-on's browser calls (lib/features/reader/addon/browserApi.ts) over the WebExtension API: `browser.*` where
// it exists (Firefox, promises), else `chrome.*` (Chromium; Manifest V3 returns promises too).
import type { AddonBrowser } from '$lib/features/reader/addon/browserApi';

const SETTINGS = 'settings';

interface StorageArea {
	get(key: string | null): Promise<Record<string, unknown>>;
	set(items: Record<string, unknown>): Promise<void>;
	remove(keys: string | string[]): Promise<void>;
}
export interface MessageSender {
	id?: string;
	url?: string;
	tab?: { id?: number };
}
type OnMessage = (message: unknown, sender: MessageSender, sendResponse: (answer: unknown) => void) => boolean | undefined;
export interface Ext {
	storage: {
		local: StorageArea;
		session: StorageArea;
		onChanged: { addListener(fn: (changes: Record<string, unknown>, area: string) => void): void; removeListener(fn: unknown): void };
	};
	runtime: {
		id: string;
		getURL(path: string): string;
		sendMessage(message: unknown): Promise<unknown>;
		onMessage: { addListener(fn: OnMessage): void; removeListener(fn: OnMessage): void };
	};
	tabs: { query(q: object): Promise<{ id?: number }[]>; sendMessage(tab: number, message: unknown): Promise<unknown> };
}

const g = globalThis as unknown as { browser?: Ext; chrome?: Ext };

/** ext: the WebExtension API of this browser. */
export function ext(): Ext {
	return (g.browser ?? g.chrome) as Ext;
}

export function webExtension(): AddonBrowser {
	const api = ext();
	const ask = async (message: object): Promise<unknown> => api.runtime.sendMessage({ qinqin: 1, ...message }).catch(() => undefined);
	return {
		loadSettings: async () => (await api.storage.local.get(SETTINGS))[SETTINGS],
		saveSettings: async (settings) => api.storage.local.set({ [SETTINGS]: settings }),
		onSettingsChange(fn) {
			const listener = (changes: Record<string, unknown>, area: string): void => {
				if (area === 'local' && SETTINGS in changes) fn();
			};
			api.storage.onChanged.addListener(listener);
			return () => api.storage.onChanged.removeListener(listener);
		},
		url: (path) => api.runtime.getURL(path),
		registerFrame: async (key) => (await ask({ type: 'registerFrame', key })) === true,
		claimFrame: async (key) => (await ask({ type: 'claimFrame', key })) === true,
		pageSettings: () => ask({ type: 'pageSettings' }),
		onPageSettingsChange(fn) {
			// Only the background sends these (a message from a tab would carry `sender.tab`).
			const listener: OnMessage = (message, sender) => {
				if (sender.id === api.runtime.id && sender.tab === undefined) fn(message);
				return undefined;
			};
			api.runtime.onMessage.addListener(listener);
			return () => api.runtime.onMessage.removeListener(listener);
		}
	};
}
