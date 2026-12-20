// The add-on's browser calls (lib/features/reader/addon/browserApi.ts) over the WebExtension API: `browser.*` where
// it exists (Firefox, promises), else `chrome.*` (Chromium; Manifest V3 returns promises too).
import {
	ICON_PATH,
	ICON_SIZES,
	dimPixels,
	workerMessage,
	type AddonBrowser,
	type StorageArea,
	type PageSettingsMessage,
	type Sender,
	type ToolbarAction,
	type WorkerMessage,
	type WorkerRequest,
	UPDATE_CHECK,
	UPDATE_DISMISSED,
	UPDATE_STATUS
} from '#lib/features/reader/addon/index.ts';

const SETTINGS = 'settings';
/** The toolbar panel's on/off switch (#372), apart from the settings: the options page writes those whole. */
const ENABLED = 'enabled';

type OnMessage = (message: unknown, sender: Sender, sendResponse: (answer: unknown) => void) => boolean | undefined;
export interface Ext {
	storage: {
		local: StorageArea;
		session: StorageArea;
		onChanged: {
			addListener(fn: (changes: Record<string, unknown>, area: string) => void): void;
			removeListener(fn: unknown): void;
		};
	};
	runtime: {
		id: string;
		getURL(path: string): string;
		getManifest(): unknown;
		/** The add-on sends the background only its own messages (workerProtocol.ts). */
		sendMessage(message: WorkerMessage): Promise<unknown>;
		openOptionsPage(): Promise<void>;
		onMessage: { addListener(fn: OnMessage): void; removeListener(fn: OnMessage): void };
		onStartup: { addListener(fn: () => void): void };
		onInstalled: { addListener(fn: () => void): void };
	};
	tabs: {
		query(q: object): Promise<{ id?: number }[]>;
		/** The background sends the tabs only the page's part of the settings. */
		sendMessage(tab: number, message: PageSettingsMessage): Promise<unknown>;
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
	// No answer when the background cannot be reached: a rejected send, or one that throws at once (the add-on was
	// updated or removed under this page).
	const ask = async (request: WorkerRequest): Promise<unknown> => {
		try {
			return await api.runtime.sendMessage(workerMessage(request));
		} catch {
			return undefined;
		}
	};
	const onLocalChange = (names: string | string[], fn: () => void): (() => void) => {
		const watched = Array.isArray(names) ? names : [names];
		const listener = (changes: Record<string, unknown>, area: string): void => {
			if (area === 'local' && watched.some((name) => name in changes)) fn();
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
		loadUpdate: async () => {
			const got = await api.storage.local.get(null);
			return { check: got[UPDATE_CHECK], status: got[UPDATE_STATUS], dismissed: got[UPDATE_DISMISSED] };
		},
		saveUpdateCheck: async (on) => api.storage.local.set({ [UPDATE_CHECK]: on }),
		saveUpdateDismissed: async (version) => api.storage.local.set({ [UPDATE_DISMISSED]: version }),
		onUpdateChange: (fn) => onLocalChange([UPDATE_CHECK, UPDATE_STATUS, UPDATE_DISMISSED], fn),
		manifest: () => api.runtime.getManifest(),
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
