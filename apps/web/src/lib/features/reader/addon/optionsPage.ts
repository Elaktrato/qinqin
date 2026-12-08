// The add-on's options page boot (#58): the house theme, the browser's language (#372), then AddonOptions.

import { mount } from 'svelte';
import { applyStartupTheme } from '#lib/theme/apply.ts';
import AddonOptions from './AddonOptions.svelte';
import type { AddonBrowser } from './browserApi';
import { useBrowserLanguage } from './language';

/** startOptions mounts the options page into `target`. */
export async function startOptions(browser: AddonBrowser, target: HTMLElement, win: Window): Promise<void> {
	applyStartupTheme(null);
	await useBrowserLanguage(win);
	mount(AddonOptions, { target, props: { browser, fetchFn: win.fetch.bind(win) } });
}
