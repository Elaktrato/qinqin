// Flow: the reading settings (#234). This spec's server also holds the two committed Latin reading font packs
// (plugins/data/atkinson-hyperlegible, plugins/data/opendyslexic; no other spec sees them). Settings → Appearance →
// Reading saves the sizes, spacing, font, contrast and ruler to the account; the page applies them (the Latin face
// from the pack, spacing on Latin text only, the high-contrast theme), keeps them for the next start, and the reader
// draws the reading ruler behind the line under the pointer, in horizontal and vertical text.

import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { test as base, expect } from '../support/fixtures';
import { repoRoot, scratchDir } from '../support/build';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';
import { boxOf, pointAt } from '../support/pointer';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-reading-fonts-'), 'packs');
			mkdirSync(packs, { recursive: true });
			for (const id of ['atkinson-hyperlegible', 'opendyslexic']) cpSync(join(repoRoot, 'plugins/data', id), join(packs, id), { recursive: true });
			const server = await startServer(workerInfo.project.outputDir, `reading-w${workerInfo.workerIndex}`, { seed: packs });
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

/** A computed style property of the first element matching `selector`. */
function computed(page: Page, selector: string, property: string): Promise<string> {
	return page.locator(selector).first().evaluate((el, p) => getComputedStyle(el).getPropertyValue(p).trim(), property);
}

async function pick(page: Page, group: string, option: string): Promise<void> {
	await page.getByRole('group', { name: group }).getByRole('radio', { name: option, exact: true }).check();
}

test('the reading settings apply everywhere, follow the account and the next start', async ({ page, learner }) => {
	await page.goto('/settings?tab=appearance');
	await expect(page.getByRole('heading', { name: 'Reading' })).toBeVisible();
	await pick(page, 'Interface text size', '150%');
	await pick(page, 'Study text size', '200%');
	await pick(page, 'Font for Latin text', 'OpenDyslexic');
	await pick(page, 'Line spacing', 'Widest');
	await pick(page, 'Letter spacing', 'Wider');
	await pick(page, 'Word spacing', 'Wider');
	await pick(page, 'Contrast', 'High');
	await page.getByRole('checkbox', { name: 'Reading ruler in the reader' }).check();

	// The preview is the page itself: the root font size, the Latin face from the pack, spacing on Latin text only.
	await expect.poll(() => computed(page, 'html', 'font-size')).toBe('24px');
	await expect.poll(() => computed(page, 'body', 'font-family')).toContain('qq-dyslexic-Latn');
	await expect.poll(() => page.evaluate(() => document.fonts.check('16px "qq-dyslexic-Latn"', 'Read'))).toBe(true);
	const translation = '.study-sample .translation';
	await expect.poll(() => computed(page, translation, 'letter-spacing')).toBe(`${(0.12 * 24).toFixed(2).replace(/0+$/, '')}px`);
	await expect.poll(() => computed(page, '.study-sample [lang|="zh"]:not([lang|="zh-Latn"])', 'letter-spacing')).toBe('normal');
	await expect.poll(() => computed(page, '.study-sample [lang|="zh-Latn"]', 'word-spacing')).not.toBe('0px');
	// High contrast: the light high-contrast theme on this light device.
	await expect.poll(() => computed(page, 'html', '--chrome')).toBe('#f2f2f2');
	await expect(page.getByText('High contrast is on: the high-contrast theme replaces the theme you picked.')).toBeVisible();

	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByRole('status').filter({ hasText: /saved/i })).toBeVisible();
	const row = await learner.api.get<unknown>('/api/rows?prefix=appearance');
	expect(JSON.stringify(row)).toContain('"uiSize":150');
	expect(JSON.stringify(row)).toContain('"latinFont":"dyslexic"');
	expect(JSON.stringify(row)).toContain('"readingRuler":true');

	// The next start: the first paint applies this device's last reading settings before the app loads.
	const stored = await page.evaluate(() => localStorage.getItem('qinqin.reading.last.v1'));
	expect(stored).toContain('"--ui-scale":"1.5"');
	await page.reload();
	await expect.poll(() => computed(page, 'html', 'font-size')).toBe('24px');
});

test('the reading ruler follows the line under the pointer, in horizontal and vertical text', async ({ page, learner }) => {
	await learner.api.call('PUT', '/api/rows/appearance', { version: 1, readingRuler: true, studySize: 150, lineSpacing: 'relaxed' });
	const bookId = await addBook(learner, 'ja', '定規の本', ['私は学校に行きます。', '水を飲みます。', '学生は本を読みます。']);
	await page.goto(`/reader/book/${bookId}/0`);
	const column = page.locator('.chapter-text');
	await expect(column.getByText('水を飲みます。')).toBeVisible();
	// The study size and the line spacing reach the reading column: 1.25rem × 1.5, line height 2.2 × 1.2.
	await expect.poll(() => computed(page, '.chapter-text', 'font-size')).toBe('30px');
	await expect.poll(() => computed(page, '.chapter-text', 'line-height')).toBe(`${(30 * 2.2 * 1.2).toFixed(2).replace(/\.?0+$/, '')}px`);

	const ruler = page.getByTestId('reading-ruler');
	await expect(ruler).toHaveCount(0);
	await pointAt(page, column, '飲');
	await expect(ruler).toBeVisible();
	const glyph = await boxOf(column, '飲');
	const band = (await ruler.boundingBox())!;
	const col = (await column.boundingBox())!;
	expect(band.y).toBeLessThanOrEqual(glyph.y + 1);
	expect(band.y + band.height).toBeGreaterThanOrEqual(glyph.y + glyph.height - 1);
	expect(Math.abs(band.width - col.width)).toBeLessThanOrEqual(1);
	expect(Math.abs(band.height - 30 * 2.2 * 1.2)).toBeLessThanOrEqual(1);
	// Another line: the band moves.
	await pointAt(page, column, '読');
	await expect.poll(async () => (await ruler.boundingBox())!.y).toBeGreaterThan(band.y);

	// Vertical text (#150 sets the column vertical-rl): the band is a column one line wide, the column's height.
	await column.evaluate((el) => {
		el.style.writingMode = 'vertical-rl';
		el.style.height = '20rem';
	});
	await pointAt(page, column, '飲');
	await expect
		.poll(async () => {
			const b = (await ruler.boundingBox())!;
			const c = (await column.boundingBox())!;
			return Math.abs(b.height - c.height) <= 1 && Math.abs(b.width - 30 * 2.2 * 1.2) <= 1;
		})
		.toBe(true);

	// Off: no band.
	await learner.api.call('PUT', '/api/rows/appearance', { version: 1, readingRuler: false });
	await page.reload();
	await expect(column.getByText('水を飲みます。')).toBeVisible();
	await pointAt(page, column, '飲');
	await expect(ruler).toHaveCount(0);
});
