// The add-on's browser calls (lib/features/reader/addon/browserApi.ts) over the WebExtension API: `browser.*` where
// it exists (Firefox, promises), else `chrome.*` (Chromium; Manifest V3 returns promises too).
import type { AddonBrowser } from '$lib/features/reader/addon/browserApi';

const SETTINGS = 'settings';

interface StorageArea {
	get(key: string): Promise<Record<string, unknown>>;
	set(items: Record<string, unknown>): Promise<void>;
}
interface Ext {
	storage: { local: StorageArea; onChanged: { addListener(fn: (changes: Record<string, unknown>, area: string) => void): void; removeListener(fn: unknown): void } };
	runtime: { getURL(path: string): string };
}

const g = globalThis as unknown as { browser?: Ext; chrome?: Ext };

export function webExtension(): AddonBrowser {
	const ext = (g.browser ?? g.chrome) as Ext;
	return {
		loadSettings: async () => (await ext.storage.local.get(SETTINGS))[SETTINGS],
		saveSettings: async (settings) => ext.storage.local.set({ [SETTINGS]: settings }),
		onSettingsChange(fn) {
			const listener = (changes: Record<string, unknown>, area: string): void => {
				if (area === 'local' && SETTINGS in changes) fn();
			};
			ext.storage.onChanged.addListener(listener);
			return () => ext.storage.onChanged.removeListener(listener);
		},
		url: (path) => ext.runtime.getURL(path)
	};
}
