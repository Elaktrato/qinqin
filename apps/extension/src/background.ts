// The background (Chromium's service worker, Firefox's background script): the frame keys and the content script's
// part of the settings (lib/features/reader/addon/worker.ts).
import { AddonWorker } from '$lib/features/reader/addon/worker';
import { ext, webExtension } from './browser';

const api = ext();
const browser = webExtension();
const worker = new AddonWorker({ extensionId: api.runtime.id, store: api.storage.session, loadSettings: () => browser.loadSettings() });

api.runtime.onMessage.addListener((message, sender, sendResponse) => {
	const answer = worker.handle(message, sender);
	if (answer === null) return undefined;
	answer.then(sendResponse, () => sendResponse(undefined));
	return true;
});

// A settings change reaches every tab's content script as the page's part only (never the token).
browser.onSettingsChange(() => {
	void (async () => {
		const message = await worker.pageSettings();
		for (const tab of await api.tabs.query({})) {
			if (tab.id !== undefined) api.tabs.sendMessage(tab.id, message).catch(() => undefined);
		}
	})();
});
