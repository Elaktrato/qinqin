// The browser add-on's public entry point (#406): everything apps/extension may use of the web code, and nothing
// else. The add-on's pages and scripts import from `#lib/features/reader/addon/index.ts` only, never from a file inside this
// folder (apps/web/tests/repo/folderRules.ts, `addonEntryFindings`), so a rename or a redesign of the web code behind
// this list shows up here, in one file, and in the add-on's checks (the `addon` job of .github/workflows/build.yml).
//
// Each script of the add-on is bundled on its own (scripts/build-extension.mjs) and takes only what it imports from
// this list: the modules behind it have no side effects at import time.

// The browser calls the add-on's pages make (apps/extension/src/browser.ts implements them).
export type { AddonBrowser } from './browserApi';
// The background worker: the settings' on/off part, the toolbar button's look, the worker itself.
export { readEnabled } from './settings';
export { ICON_PATH, ICON_SIZES, dimPixels, paintBadge, paintToolbar, type ToolbarAction } from './toolbarIcon';
export { AddonWorker } from './worker';
// The update notice of a Chromium add-on (#754): the once-a-day check and what makes the badge's dot.
export { addonVersion, updateNotice, updatesItself } from './update';
export { UPDATE_CHECK, UPDATE_DISMISSED, UPDATE_STATUS, UpdateChecker } from './updateCheck';
// The background's runtime messages and the browser objects it reads, shared with the sender (browser.ts).
export {
	workerMessage,
	type StorageArea,
	type PageSettingsMessage,
	type Sender,
	type WorkerMessage,
	type WorkerRequest
} from './workerProtocol';
// The content script: the page side.
export { startPage } from './pageAgent';
// The three pages: the lookup frame, the options page and the toolbar panel.
export { startFrame } from './frame';
export { startOptions } from './optionsPage';
export { startPopup } from './popupPage';
