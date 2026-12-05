// The add-on's toolbar panel boot (#372): the house theme, the browser's language, then AddonPopup.

import { mount } from 'svelte';
import { applyStartupTheme } from '#lib/theme/apply.ts';
import AddonPopup from './AddonPopup.svelte';
import type { AddonBrowser } from './browserApi';
import { useBrowserLanguage } from './language';
import { PopupModel } from './popupModel.svelte';

/** startPopup mounts the toolbar panel into `target`. */
export async function startPopup(browser: AddonBrowser, target: HTMLElement, win: Window): Promise<void> {
	applyStartupTheme(null);
	await useBrowserLanguage(win);
	const model = new PopupModel({ browser, fetchFn: win.fetch.bind(win) });
	mount(AddonPopup, { target, props: { model } });
	model.start();
}
