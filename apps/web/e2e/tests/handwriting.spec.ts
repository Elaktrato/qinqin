// Handwriting lookup (#70), on a 360 px phone: the search's "Draw a character" page finds 好 drawn in reverse stroke
// order and opens its entry; the dictation card's "Write by hand" types 水 into the answer. The e2e server has no
// strokes pack: GET /api/stroke-shapes is answered with the whole Hanzi Writer set (support/strokeShapes.ts).
//
// QINQIN_E2E_HANDWRITING_SPEED=1 also measures the lookup on a phone-class CPU (DevTools CPU throttle 4×) and
// prints the times; it asserts nothing about them (the numbers are in the #70 plan).

import type { Page } from '@playwright/test';
import { expect, seedRandom, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addCards } from '../support/study';
import { drawCharacter, mediansOf, serveStrokeShapes } from '../support/strokeShapes';
import { fakeVoice } from '../support/voice';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true, serviceWorkers: 'block' });

async function padBox(page: Page) {
	const pad = page.getByTestId('handwriting-pad');
	await expect(pad).toBeVisible();
	// The 52 px buttons (#355) push the pad below the fold on a phone, behind the sticky answer bar: draw on it the way
	// a person would, after scrolling it to the middle of the screen.
	await pad.evaluate((el) => el.scrollIntoView({ block: 'center' }));
	return (await pad.boundingBox())!;
}

test('search: 好 drawn in reverse stroke order is the first match and opens its entry', async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	await serveStrokeShapes(page, 'zh');
	await page.goto('/search');
	await page.getByRole('link', { name: 'Draw a character' }).click();
	await expect(page).toHaveURL(/\/search\/draw$/);
	await expect(page.getByRole('heading', { level: 1, name: 'Draw a character' })).toBeVisible();
	await expect(page.getByText('Matches appear after each stroke.')).toBeVisible();

	const hao = mediansOf('好');
	await drawCharacter(page, await padBox(page), hao, [5, 4, 3, 2, 1, 0]);
	const results = page.getByRole('list', { name: 'Matching characters' });
	await expect(results.getByRole('link').first()).toHaveText('好');
	await expect(page.getByRole('status').filter({ hasText: /\d+ matches/ })).toBeAttached();
	await expectNoSidewaysScroll(page, 'the draw page with results');

	// Undo takes the last stroke back (the ranking runs again); drawing it again brings 好 back first.
	const lookups = () => page.evaluate(() => performance.getEntriesByName('handwriting:recognise').length);
	const before = await lookups();
	await page.getByRole('button', { name: 'Undo stroke' }).click();
	await expect.poll(lookups).toBe(before + 1);
	await drawCharacter(page, await padBox(page), hao, [0]);
	await expect.poll(lookups).toBe(before + 2);
	await expect(results.getByRole('link').first()).toHaveText('好');

	// A match is a stage mark: its name says your stage of it ("好, Not studied").
	await results.getByRole('link', { name: /^好, / }).click();
	await expect(page).toHaveURL(/\/entry\/\d+$/);
	await expect(page.getByRole('heading', { level: 1 }).first()).toContainText('好');
});

test('dictation: Write by hand types the chosen character into the answer', async ({ page, learner }) => {
	await fakeVoice(page, true);
	await addCards(
		learner,
		'ja',
		[
			{ kind: 'vocab', written: '水', reviewedDaysAgo: 3 },
			{ kind: 'dictation', written: '水' }
		],
		['dictation']
	);
	await seedRandom(page, 70);
	await serveStrokeShapes(page, 'ja');
	await page.goto('/study');
	const modal = page.getByRole('dialog', { name: 'Study' });
	await expect(modal.getByRole('switch', { name: /^Dictation/ })).toBeChecked();
	await modal.getByRole('button', { name: /^Start · / }).click();

	const card = page.getByRole('article', { name: /^Listen and type card/ });
	const field = card.getByRole('textbox', { name: 'Type what you hear' });
	await expect(field).toBeVisible();
	await card.getByRole('button', { name: 'Write by hand' }).click();
	await expect(card.getByRole('button', { name: 'Write by hand' })).toHaveAttribute('aria-pressed', 'true');
	const shui = mediansOf('水');
	await drawCharacter(page, await padBox(page), shui, [3, 2, 1, 0]);
	const pick = card.getByRole('list', { name: 'Matching characters' }).getByRole('button', { name: '水' });
	await expect(pick).toBeVisible();
	await expectNoSidewaysScroll(page, 'the dictation card with the writing pad');
	await pick.click();
	await expect(field).toHaveValue('水');
	// The pad is cleared for the next character.
	await expect(card.getByText('Matches appear after each stroke.')).toBeVisible();
	await field.press('Enter');
	await expect(card.getByTestId('dictation-verdict')).toContainText('Correct!');
});

test('speed on a phone-class CPU (4× throttle)', async ({ page, learner }) => {
	test.skip(process.env.QINQIN_E2E_HANDWRITING_SPEED !== '1', 'set QINQIN_E2E_HANDWRITING_SPEED=1 to measure');
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	await serveStrokeShapes(page, 'zh');
	const cdp = await page.context().newCDPSession(page);
	await cdp.send('Emulation.setCPUThrottlingRate', { rate: 4 });
	await page.goto('/search/draw');
	const chars = ['好', '我', '看', '学', '水', '永', '鸡', '喝', '国', '藏'];
	let drawn = 0;
	for (const ch of chars) {
		const medians = mediansOf(ch);
		const order = medians.map((_, i) => i).reverse();
		await drawCharacter(page, await padBox(page), medians, order);
		drawn += medians.length;
		await expect
			.poll(() => page.evaluate(() => performance.getEntriesByName('handwriting:recognise').length))
			.toBe(drawn);
		await expect(page.getByRole('list', { name: 'Matching characters' }).getByRole('link').first()).toHaveText(ch);
		await page.getByRole('button', { name: 'Clear' }).click();
	}
	const times = await page.evaluate(() => ({
		build: performance.getEntriesByName('handwriting:build').map((e) => e.duration),
		recognise: performance.getEntriesByName('handwriting:recognise').map((e) => e.duration)
	}));
	const sorted = [...times.recognise].sort((a, b) => a - b);
	const q = (p: number) => sorted[Math.min(sorted.length - 1, Math.floor(p * sorted.length))].toFixed(1);
	console.log(
		`handwriting at 4x CPU throttle: build ${times.build.map((t) => t.toFixed(0)).join(', ')} ms; ` +
			`${sorted.length} lookups: median ${q(0.5)} ms, p90 ${q(0.9)} ms, max ${sorted.at(-1)!.toFixed(1)} ms`
	);
	expect(sorted.length).toBe(drawn);
});
