// The background (Chromium's service worker, Firefox's background script): the frame keys, the content script's
// part of the settings (lib/features/reader/addon/worker.ts) and the toolbar button's on/off look (#372).
import { readEnabled } from '$lib/features/reader/addon/settings';
import { paintToolbar } from '$lib/features/reader/addon/toolbarIcon';
import { AddonWorker } from '$lib/features/reader/addon/worker';
import { dimmedIcon, ext, webExtension } from './browser';

const api = ext();
const browser = webExtension();
const worker = new AddonWorker({
	extensionId: api.runtime.id,
	store: api.storage.session,
	loadSettings: () => browser.loadSettings(),
	loadEnabled: () => browser.loadEnabled()
});

api.runtime.onMessage.addListener((message, sender, sendResponse) => {
	const answer = worker.handle(message, sender);
	if (answer === null) return undefined;
	answer.then(sendResponse, () => sendResponse(undefined));
	return true;
});

// A change of the settings or the switch reaches every tab's content script as the page's part only (never the token).
function pushPageSettings(): void {
	void (async () => {
		const message = await worker.pageSettings();
		for (const tab of await api.tabs.query({})) {
			if (tab.id !== undefined) api.tabs.sendMessage(tab.id, message).catch(() => undefined);
		}
	})();
}
browser.onSettingsChange(pushPageSettings);

// The toolbar button: the add-on's icon when on, dimmed when off. A browser start resets the icon, so it is painted at
// every start of the background (onStartup and onInstalled wake it) and on every change of the switch.
function paint(): void {
	void browser.loadEnabled().then((raw) => paintToolbar(api.action, readEnabled(raw), dimmedIcon));
}
browser.onEnabledChange(() => {
	pushPageSettings();
	paint();
});
api.runtime.onStartup.addListener(paint);
api.runtime.onInstalled.addListener(paint);
paint();
