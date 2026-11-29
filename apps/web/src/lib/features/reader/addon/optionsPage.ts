// The add-on's options page boot (#58): the house theme, then AddonOptions.

import { mount } from 'svelte';
import { applyStartupTheme } from '$lib/theme/apply';
import AddonOptions from './AddonOptions.svelte';
import type { AddonBrowser } from './browserApi';

/** startOptions mounts the options page into `target`. */
export function startOptions(browser: AddonBrowser, target: HTMLElement, win: Window): void {
	applyStartupTheme(null);
	mount(AddonOptions, { target, props: { browser, fetchFn: win.fetch.bind(win) } });
}
