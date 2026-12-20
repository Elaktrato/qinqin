// The background (Chromium's service worker, Firefox's background script): the frame keys, the content script's
// part of the settings (lib/features/reader/addon/worker.ts), the toolbar button's on/off look (#372) and, in Chromium,
// the update notice's once-a-day check and its dot (#754; Firefox updates a signed add-on itself).
import {
	AddonWorker,
	UpdateChecker,
	addonVersion,
	paintBadge,
	paintToolbar,
	readEnabled,
	updateNotice,
	updatesItself
} from '#lib/features/reader/addon/index.ts';
import { dimmedIcon, ext, webExtension } from './browser';

const api = ext();
const browser = webExtension();
const worker = new AddonWorker({
	extensionId: api.runtime.id,
	store: api.storage.session,
	loadSettings: () => browser.loadSettings(),
	loadEnabled: () => browser.loadEnabled()
});

// The update check (#754): when the background starts (a browser start, an install, every wake) and when a page asks
// for its settings, which a browser in use does many times a day; the checker sends at most one request a day, and
// none with the switch off, offline or in a build Firefox updates. No alarm, so no `alarms` permission.
const updates = new UpdateChecker({
	store: api.storage.local,
	fetchFn: (input, init) => fetch(input, init),
	now: () => Date.now(),
	online: () => (globalThis.navigator as { onLine?: boolean } | undefined)?.onLine !== false,
	manifest: () => api.runtime.getManifest()
});
const checkForUpdate = (): void => void updates.run().catch(() => undefined);

api.runtime.onMessage.addListener((message, sender, sendResponse) => {
	if ((message as { type?: unknown } | null)?.type === 'pageSettings') checkForUpdate();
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

// The dot on the toolbar button while "Version X is available" shows (the panel and the options page say it).
function paintUpdate(): void {
	void browser
		.loadUpdate()
		.then((stored) =>
			paintBadge(
				api.action,
				updateNotice({ installed: addonVersion(api.runtime.getManifest()), ...stored }) !== null
			)
		);
}
if (!updatesItself(api.runtime.getManifest())) {
	browser.onUpdateChange(paintUpdate);
	api.runtime.onStartup.addListener(() => {
		paintUpdate();
		checkForUpdate();
	});
	paintUpdate();
	checkForUpdate();
}
