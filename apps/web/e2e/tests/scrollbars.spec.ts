// Scrollbars follow the theme (owner request, 2026-11-25): a thin bar in the
// theme's muted colour on a clear track, never the system's grey bar with
// arrow buttons. Checked on the home page: the page itself, and the activity
// heatmap's garden strip (HeatmapGarden.svelte), which scrolls sideways when
// the window is narrower than a year of weeks: 52 columns of at least 0.85rem
// with 0.2rem gaps come to about 877 px, so the 760 px window here always
// scrolls it. The strip is found by its day tiles, not as "the first thing that
// scrolls sideways": a toggle-tab row (FilterTabs) scrolls sideways too and hides
// its bar on purpose (#487).

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { oldHomeLayout } from '../support/home';

/** The garden grid: the element in the home heatmap widget that holds the day tiles. */
const STRIP = '[data-widget="activity-heatmap"] div:has(> [data-day])';

type Scrollbar = { width: string; colour: string; muted: string };

/** The scrollbar width and colour the element computes (the page when `selector` is null), and the theme's --muted. */
async function scrollbarOf(page: Page, selector: string | null): Promise<Scrollbar> {
	return page.evaluate((sel) => {
		const el = sel === null ? document.documentElement : document.querySelector<HTMLElement>(sel)!;
		const cs = getComputedStyle(el);
		const muted = getComputedStyle(document.documentElement).getPropertyValue('--muted').trim();
		return { width: cs.scrollbarWidth, colour: cs.scrollbarColor, muted };
	}, selector);
}

function expectThemed(style: Scrollbar): void {
	expect(style.width).toBe('thin');
	expect(style.colour).not.toBe('auto');
	// The track is clear; the thumb is a colour, not the system default.
	expect(style.colour).toMatch(/(transparent|rgba\(0, 0, 0, 0\))$/);
	expect(style.muted).not.toBe('');
}

test('scrollbars are thin and themed: the page and the heatmap strip', async ({ page, learner }) => {
	await oldHomeLayout(learner);
	await page.setViewportSize({ width: 760, height: 900 });
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();

	expectThemed(await scrollbarOf(page, null));

	// The strip appears once the heatmap's data is in; it really scrolls sideways at this width.
	const strip = page.locator(STRIP);
	await expect(strip).toHaveCount(1);
	const scrolls = await strip.evaluate((el) => ({
		overflowX: getComputedStyle(el).overflowX,
		sideways: el.scrollWidth > el.clientWidth + 1
	}));
	expect(scrolls).toEqual({ overflowX: 'auto', sideways: true });
	expectThemed(await scrollbarOf(page, STRIP));
});
