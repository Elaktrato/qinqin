// The stroke player on an entry page (#18), in a real browser at 360 px, light and dark: the loading state holds
// the player's height (nothing below it jumps when the data arrives), Play draws stroke by stroke with the
// progress line over the outline (paused at "n of 6", exactly n strokes are drawn; Play after Pause plays them all),
// Loop is a toggle, the strokes take the theme's --accent and the outline its --line, nothing paints a
// background behind the character (transparent on any surface), and a transient failure offers Try again.
//
// The e2e server installs no strokes pack: /hanzi/ is answered from the Hanzi Writer data the web app's tests
// already use, through page.route, with the service worker blocked (page.route does not see what a worker fetches).

import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Locator, Page, Route } from '@playwright/test';
import { webRoot } from '../support/build';
import { expect, test, type Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true, serviceWorkers: 'block' });

const strokeFile = (ch: string): string =>
	readFileSync(join(webRoot, 'node_modules', 'hanzi-writer-data', `${ch}.json`), 'utf8');
const STROKES_OF_HAO = (JSON.parse(strokeFile('好')) as { strokes: string[] }).strokes.length;

/** Holds every /hanzi/ request until `release` is called; `fail` answers the next ones with a 503. */
async function holdStrokes(page: Page) {
	let open!: () => void;
	const released = new Promise<void>((resolve) => (open = resolve));
	let failures = 0;
	let requests = 0;
	await page.route(/\/hanzi\/U[0-9A-F]+\.json/, async (route: Route) => {
		requests++;
		if (failures > 0) {
			failures--;
			await route.fulfill({ status: 503, contentType: 'application/json', body: '{"error":"unavailable"}' });
			return;
		}
		await released;
		const hex = /U([0-9A-F]+)\.json/.exec(route.request().url())![1];
		await route.fulfill({
			status: 200,
			contentType: 'application/json',
			body: strokeFile(String.fromCodePoint(parseInt(hex, 16)))
		});
	});
	return {
		release: () => open(),
		fail: (n: number) => (failures = n),
		requests: () => requests
	};
}

/** Opens 好's entry with the stroke data held back; returns the stroke section. */
async function openHao(page: Page, learner: Learner) {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	await page.goto(`/entry/${await learner.entryId('zh', '好')}`);
	return page.locator('section', { has: page.getByRole('heading', { name: 'Stroke order' }) });
}

/** Saves a screenshot of `locator` in the test's results (test-results/…/<name>.png) and attaches it to the report. */
async function shoot(locator: Locator, name: string): Promise<void> {
	const path = test.info().outputPath(`${name}.png`);
	await locator.screenshot({ path, animations: 'allow' });
	await test.info().attach(name, { path, contentType: 'image/png' });
}

/**
 * What the player painted: the theme's tokens as Hanzi Writer writes them (rgba), the colours of the paths that
 * are visible (opacity of the path and its groups above 0), and every background behind the character.
 */
async function painted(page: Page) {
	return page.getByRole('img', { name: 'Stroke order for 好' }).evaluate((canvas) => {
		const rgba = (hex: string) => {
			const h = hex.trim().replace('#', '');
			return `rgba(${parseInt(h.slice(0, 2), 16)},${parseInt(h.slice(2, 4), 16)},${parseInt(h.slice(4, 6), 16)},1)`;
		};
		const style = getComputedStyle(canvas);
		const svg = canvas.querySelector('svg')!;
		const visible = (el: Element) => {
			for (let at: Element | null = el; at && at !== svg; at = at.parentElement) {
				if (parseFloat(getComputedStyle(at).opacity) === 0) return false;
			}
			return true;
		};
		const accentNow = rgba(style.getPropertyValue('--accent'));
		const strokes = new Set<string>();
		let drawn = 0;
		for (const path of svg.querySelectorAll('path[stroke]')) {
			if (!visible(path)) continue;
			strokes.add(path.getAttribute('stroke')!);
			if (path.getAttribute('stroke') === accentNow) drawn++;
		}
		return {
			scheme: document.documentElement.dataset.scheme ?? '',
			accent: rgba(style.getPropertyValue('--accent')),
			line: rgba(style.getPropertyValue('--line')),
			strokes: [...strokes].sort(),
			/** Strokes of the character drawn in the accent (the outline is in the line colour). */
			drawn,
			backgrounds: [getComputedStyle(canvas).backgroundColor, getComputedStyle(svg).backgroundColor],
			// Anything that could paint a box behind the character.
			fills: [...svg.querySelectorAll('rect, circle, image, foreignObject')].length,
			filledPaths: [...svg.querySelectorAll('path')].filter(
				(p) => (p.getAttribute('fill') ?? 'none') !== 'none' && visible(p)
			).length
		};
	});
}

for (const scheme of ['light', 'dark'] as const) {
	test(`${scheme}: loading holds the height, Play and Loop, theme colours, transparent canvas at 360 px`, async ({
		page,
		learner
	}) => {
		await page.emulateMedia({ colorScheme: scheme });
		const strokes = await holdStrokes(page);
		const section = await openHao(page, learner);

		// Loading: the canvas keeps its size and a quiet line says what is happening.
		await expect(section.getByText('Loading stroke order…')).toBeVisible();
		await section.scrollIntoViewIfNeeded();
		const loading = (await section.boundingBox())!;
		await shoot(section, `${scheme}-1-loading`);
		await expectNoSidewaysScroll(page, `entry stroke player loading (${scheme})`);

		strokes.release();
		const play = section.getByRole('button', { name: 'Play' });
		await expect(play).toBeVisible();
		await expect(section.getByText(`好 · 0 of ${STROKES_OF_HAO}`)).toBeVisible();
		const ready = (await section.boundingBox())!;
		// Nothing below the player moves when the data arrives.
		expect(
			Math.abs(ready.height - loading.height),
			`section height loading ${loading.height}, ready ${ready.height}`
		).toBeLessThan(0.5);
		expect(ready.y).toBe(loading.y);

		// Colours: the strokes are the theme's accent, the outline its line colour, nothing else is visible, and
		// nothing paints a background behind the character.
		const colours = await painted(page);
		expect(colours.scheme).toBe(scheme);
		expect(colours.strokes).toEqual([colours.accent, colours.line].sort());
		expect(colours.backgrounds).toEqual(['rgba(0, 0, 0, 0)', 'rgba(0, 0, 0, 0)']);
		expect(colours.fills).toBe(0);
		expect(colours.filledPaths).toBe(0);
		await shoot(section, `${scheme}-2-ready`);

		expect(colours.drawn).toBe(STROKES_OF_HAO);

		// Play draws stroke by stroke over the outline: paused at "n of 6", exactly n strokes are drawn. The button
		// is Pause while it runs and Play again at the end.
		await play.click();
		const pause = section.getByRole('button', { name: 'Pause' });
		await expect(pause).toBeVisible();
		const progressLine = section.locator('[data-progress]');
		const strokeNow = async () => Number(/· (\d+) of/.exec((await progressLine.textContent()) ?? '')?.[1] ?? 0);
		// Polled often: a stroke takes well under a second.
		await expect.poll(strokeNow, { intervals: [50] }).toBeGreaterThanOrEqual(3);
		await pause.click();
		await expect(play).toBeVisible();
		const shown = await strokeNow();
		// Usually 3 or 4 of 6; on a very slow machine Play may have finished, and the check below still holds.
		expect(shown).toBeGreaterThanOrEqual(3);
		expect((await painted(page)).drawn).toBe(shown);
		await shoot(section, `${scheme}-3-paused`);
		await play.click();
		await expect(section.getByText(`好 · ${STROKES_OF_HAO} of ${STROKES_OF_HAO}`)).toBeVisible({ timeout: 20_000 });
		await expect(section.getByRole('button', { name: 'Play' })).toBeVisible({ timeout: 20_000 });
		expect((await painted(page)).strokes).toEqual([colours.accent, colours.line].sort());

		// Loop is a toggle; turning it off settles on the whole character.
		const loop = section.getByRole('button', { name: 'Loop' });
		await loop.click();
		await expect(loop).toHaveAttribute('aria-pressed', 'true');
		// The loop does not count strokes: the line is held empty, not a stale "6 of 6".
		await expect(progressLine).toHaveText('');
		await shoot(section, `${scheme}-4-looping`);
		await loop.click();
		await expect(loop).toHaveAttribute('aria-pressed', 'false');
		expect((await section.boundingBox())!.height).toBeCloseTo(ready.height, 0);
		await expectNoSidewaysScroll(page, `entry stroke player (${scheme})`);
		expect(strokes.requests()).toBe(1);
	});
}

test('a transient failure offers Try again, which loads the player (no reload)', async ({ page, learner }) => {
	const strokes = await holdStrokes(page);
	strokes.fail(1);
	strokes.release();
	const section = await openHao(page, learner);
	await expect(section.getByText('Stroke order could not be loaded.')).toBeVisible();
	const retry = section.getByRole('button', { name: 'Try again' });
	await expect(retry).toBeVisible();
	await shoot(section, 'failed');
	await expectNoSidewaysScroll(page, 'entry stroke player failed');
	await retry.click();
	await expect(section.getByRole('button', { name: 'Play' })).toBeVisible();
	expect(strokes.requests()).toBe(2);
});
