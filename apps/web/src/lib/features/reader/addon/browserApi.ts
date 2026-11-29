// The few browser-extension calls the add-on's pages make (#58), behind an interface so the web code never names
// `chrome` or `browser`: apps/extension/src/browser.ts implements it over `browser.*` (Firefox) or `chrome.*`.

export interface AddonBrowser {
	/** The stored settings (`chrome.storage.local`), as stored. */
	loadSettings(): Promise<unknown>;
	saveSettings(settings: object): Promise<void>;
	/** Calls `fn` when the stored settings change; returns the remover. */
	onSettingsChange(fn: () => void): () => void;
	/** The URL of a file of the add-on (`chrome.runtime.getURL`). */
	url(path: string): string;
}
