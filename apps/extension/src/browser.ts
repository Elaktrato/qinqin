// The add-on's browser calls (lib/features/reader/addon/browserApi.ts) over the WebExtension API: `browser.*` where
// it exists (Firefox, promises), else `chrome.*` (Chromium; Manifest V3 returns promises too).
import type { AddonBrowser } from '$lib/features/reader/addon/browserApi';
import { ICON_PATH, ICON_SIZES, dimPixels, type ToolbarAction } from '$lib/features/reader/addon/toolbarIcon';

const SETTINGS = 'settings';
/** The toolbar panel's on/off switch (#372), apart from the settings: the options page writes those whole. */
const ENABLED = 'enabled';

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
		openOptionsPage(): Promise<void>;
		onMessage: { addListener(fn: OnMessage): void; removeListener(fn: OnMessage): void };
		onStartup: { addListener(fn: () => void): void };
		onInstalled: { addListener(fn: () => void): void };
	};
	tabs: {
		query(q: object): Promise<{ id?: number }[]>;
		sendMessage(tab: number, message: unknown): Promise<unknown>;
		create(props: { url: string }): Promise<unknown>;
	};
	action: ToolbarAction;
}

const g = globalThis as unknown as { browser?: Ext; chrome?: Ext };

/** ext: the WebExtension API of this browser. */
export function ext(): Ext {
	return (g.browser ?? g.chrome) as Ext;
}

export function webExtension(): AddonBrowser {
	const api = ext();
	const ask = async (message: object): Promise<unknown> => api.runtime.sendMessage({ qinqin: 1, ...message }).catch(() => undefined);
	const onLocalChange = (name: string, fn: () => void): (() => void) => {
		const listener = (changes: Record<string, unknown>, area: string): void => {
			if (area === 'local' && name in changes) fn();
		};
		api.storage.onChanged.addListener(listener);
		return () => api.storage.onChanged.removeListener(listener);
	};
	return {
		loadSettings: async () => (await api.storage.local.get(SETTINGS))[SETTINGS],
		saveSettings: async (settings) => api.storage.local.set({ [SETTINGS]: settings }),
		onSettingsChange: (fn) => onLocalChange(SETTINGS, fn),
		loadEnabled: async () => (await api.storage.local.get(ENABLED))[ENABLED],
		saveEnabled: async (on) => api.storage.local.set({ [ENABLED]: on }),
		onEnabledChange: (fn) => onLocalChange(ENABLED, fn),
		openOptions: () => api.runtime.openOptionsPage(),
		openTab: async (url) => void (await api.tabs.create({ url })),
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

/** dimmedIcon draws the add-on's icon dimmed (toolbarIcon.ts), at the toolbar's sizes. */
export async function dimmedIcon(): Promise<Record<number, ImageData>> {
	const bitmap = await createImageBitmap(await (await fetch(ext().runtime.getURL(ICON_PATH))).blob());
	const out: Record<number, ImageData> = {};
	for (const size of ICON_SIZES) {
		const ctx = new OffscreenCanvas(size, size).getContext('2d');
		if (ctx === null) throw new Error('no 2d context');
		ctx.drawImage(bitmap, 0, 0, size, size);
		const image = ctx.getImageData(0, 0, size, size);
		dimPixels(image.data);
		out[size] = image;
	}
	return out;
}
