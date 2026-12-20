// The add-on's options page boot (#58): the house theme, the browser's language (#372), then AddonOptions.

import { mount } from 'svelte';
import { applyStartupTheme } from '#lib/theme/apply.ts';
import AddonOptions from './AddonOptions.svelte';
import type { AddonBrowser } from './browserApi';
import { useBrowserLanguage } from './language';
import { UpdateModel } from './updateModel.svelte';

/** startOptions mounts the options page into `target`. */
export async function startOptions(browser: AddonBrowser, target: HTMLElement, win: Window): Promise<void> {
	applyStartupTheme(null);
	await useBrowserLanguage(win);
	const update = new UpdateModel({ browser });
	mount(AddonOptions, { target, props: { browser, fetchFn: win.fetch.bind(win), update } });
}
