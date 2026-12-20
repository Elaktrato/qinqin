// The few browser-extension calls the add-on's pages make (#58), behind an interface so the web code never names
// `chrome` or `browser`: apps/extension/src/browser.ts implements it over `browser.*` (Firefox) or `chrome.*`.
// The content script uses only `url`, `registerFrame`, `pageSettings` and `onPageSettingsChange` (it never reads the
// stored settings: they hold the token); the frame, options and toolbar panel pages read the settings themselves.

export interface AddonBrowser {
	/** The stored settings (`chrome.storage.local`), as stored. Never called in the content script. */
	loadSettings(): Promise<unknown>;
	saveSettings(settings: object): Promise<void>;
	/** Calls `fn` when the stored settings change; returns the remover. Never called in the content script. */
	onSettingsChange(fn: () => void): () => void;
	/** The toolbar panel's on/off switch (`enabled` in `chrome.storage.local`, #372), as stored. */
	loadEnabled(): Promise<unknown>;
	saveEnabled(on: boolean): Promise<void>;
	/** Calls `fn` when the stored on/off switch changes; returns the remover. */
	onEnabledChange(fn: () => void): () => void;
	/** Opens the add-on's options page (`runtime.openOptionsPage`). */
	openOptions(): Promise<void>;
	/** Opens a web address in a new tab (`tabs.create`, which needs no permission). */
	openTab(url: string): Promise<void>;
	/** The URL of a file of the add-on (`chrome.runtime.getURL`). */
	url(path: string): string;
	/** The content script registers its frame's key with the background (worker.ts); false when it was refused. */
	registerFrame(key: string): Promise<boolean>;
	/** The frame asks the background whether its key was registered (once); false otherwise. */
	claimFrame(key: string): Promise<boolean>;
	/** The content script's part of the settings, from the background (the `pageSettings` message), as sent. */
	pageSettings(): Promise<unknown>;
	/** Calls `fn` with the background's `pageSettings` message when the settings change; returns the remover. */
	onPageSettingsChange(fn: (message: unknown) => void): () => void;
	/**
	 * The update notice's stored keys (#754, updateCheck.ts), as stored: the switch (`updateCheck`), the background's
	 * last request (`updateStatus`) and Later (`updateDismissed`).
	 */
	loadUpdate(): Promise<{ check: unknown; status: unknown; dismissed: unknown }>;
	saveUpdateCheck(on: boolean): Promise<void>;
	saveUpdateDismissed(version: string): Promise<void>;
	/** Calls `fn` when one of the three changes; returns the remover. */
	onUpdateChange(fn: () => void): () => void;
	/** The add-on's manifest (`runtime.getManifest()`): its version, and whether Firefox updates it. */
	manifest(): unknown;
}
