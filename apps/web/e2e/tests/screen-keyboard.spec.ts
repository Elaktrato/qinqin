// The on-screen Cyrillic keyboard (#712, Russian plan R11) on a server with the small Russian packs
// (fixtures/russian). In a Russian workspace a reverse card's answer field has a keyboard toggle; the keys type the
// answer, the card checks it, and the choice is remembered for the workspace on this device, so Search shows the
// keyboard too and its Search key searches. From the keyboard the keys are one tab stop with arrow keys between them.
// axe audits the card and Search with the keyboard open, at desktop and phone width, and on the phone the keyboard
// fits the 360px screen.

import type { Page } from '@playwright/test';
import { axeFindings } from '../support/axe';
import { fixtureRussian } from '../support/build';
import { test as base, expect, type Learner } from '../support/fixtures';
import { PHONE, sidewaysOverflow } from '../support/layout';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `keyboard-w${workerInfo.workerIndex}`, {
				seed: fixtureRussian
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

test.use({ reducedMotion: 'reduce' });

/** Opens a study session of one Russian reverse card (книга, "book") in the Russian workspace. */
async function startReverseCard(page: Page, learner: Learner): Promise<void> {
	// A reverse card is offered once its word has been studied (the vocab card, three days ago, is not due).
	await addCards(
		learner,
		'ru',
		[
			{ kind: 'reverse', written: 'книга' },
			{ kind: 'vocab', written: 'книга', reviewedDaysAgo: 3 }
		],
		['reverse']
	);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	await page.goto('/study');
	const modal = page.getByRole('dialog', { name: 'Study' });
	await expect(modal).toBeVisible();
	await modal.getByRole('button', { name: /^Start · / }).click();
	await expect(page.getByRole('textbox', { name: 'Type the word' })).toBeVisible();
}

const keyboard = (page: Page) => page.getByRole('group', { name: 'Russian keyboard' });

async function typeWithKeys(page: Page, text: string): Promise<void> {
	for (const letter of text) await keyboard(page).getByRole('button', { name: letter, exact: true }).click();
}

test('a reverse card is answered with the keys; Search remembers the keyboard and searches with it', async ({
	page,
	learner
}) => {
	await startReverseCard(page, learner);
	const answer = page.getByRole('textbox', { name: 'Type the word' });
	const toggle = page.getByRole('button', { name: 'On-screen keyboard' });
	await expect(toggle).toHaveAttribute('aria-pressed', 'false');
	await expect(keyboard(page)).toHaveCount(0);

	await toggle.click();
	await expect(toggle).toHaveAttribute('aria-pressed', 'true');
	await expect(keyboard(page)).toBeVisible();
	await expect(answer).toBeFocused();
	await expect(answer).toHaveAttribute('inputmode', 'none');
	expect(await axeFindings(page, 'reverse card with the keyboard')).toEqual([]);

	await typeWithKeys(page, 'книгв');
	// A pointer press leaves the focus (and the caret) in the field.
	await expect(answer).toBeFocused();
	await keyboard(page).getByRole('button', { name: 'Backspace' }).click();
	await typeWithKeys(page, 'а');
	await expect(answer).toHaveValue('книга');
	await page.getByRole('button', { name: 'Check' }).click();
	await expect(page.getByText('Correct!')).toBeVisible();
	await expect(keyboard(page)).toHaveCount(0);

	// The workspace keeps it on: Search shows it, and its Search key searches (е for ё: еще finds ещё).
	await page.goto('/search');
	await expect(page.getByRole('button', { name: 'On-screen keyboard' })).toHaveAttribute('aria-pressed', 'true');
	await typeWithKeys(page, 'еще');
	await expect(page.getByRole('searchbox', { name: 'Search entries' })).toHaveValue('еще');
	await keyboard(page).getByRole('button', { name: 'Search', exact: true }).click();
	await expect(page.getByRole('list', { name: 'Words' }).getByRole('link', { name: /ещё/ })).toBeVisible();
	expect(await axeFindings(page, 'search with the keyboard')).toEqual([]);

	// The phonetic order is a key of its own, remembered with the rest.
	await keyboard(page).getByRole('button', { name: 'Phonetic' }).click();
	await expect(keyboard(page).getByRole('button').first()).toHaveText('я');
	await page.reload();
	await expect(keyboard(page).getByRole('button', { name: 'Phonetic' })).toHaveAttribute('aria-pressed', 'true');
	await expect(keyboard(page).getByRole('button').first()).toHaveText('я');
});

test('from the keyboard: Tab reaches the keys once, arrow keys move, Enter types', async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	await page.goto('/search');
	const field = page.getByRole('searchbox', { name: 'Search entries' });
	await expect(field).toBeEnabled();
	await page.getByRole('button', { name: 'On-screen keyboard' }).focus();
	await page.keyboard.press('Enter');
	await expect(keyboard(page)).toBeVisible();
	await expect(field).toBeFocused();

	// The field, the toggle, then one key of the keyboard.
	await page.keyboard.press('Tab');
	await expect(page.getByRole('button', { name: 'On-screen keyboard' })).toBeFocused();
	await page.keyboard.press('Tab');
	const first = keyboard(page).getByRole('button', { name: 'й', exact: true });
	await expect(first).toBeFocused();
	await page.keyboard.press('ArrowRight');
	await expect(keyboard(page).getByRole('button', { name: 'ц', exact: true })).toBeFocused();
	await page.keyboard.press('ArrowDown');
	await expect(keyboard(page).getByRole('button', { name: 'ы', exact: true })).toBeFocused();
	await page.keyboard.press('Enter');
	await page.keyboard.press(' ');
	await expect(field).toHaveValue('ыы');
	// One tab stop: the next Tab leaves the keyboard.
	await page.keyboard.press('Tab');
	expect(await keyboard(page).evaluate((el) => el.contains(document.activeElement))).toBe(false);
});

test.describe('phone', () => {
	test.use({ viewport: PHONE, isMobile: true, hasTouch: true });

	test('the keyboard fits the phone and passes axe', async ({ page, learner }) => {
		await startReverseCard(page, learner);
		await page.getByRole('button', { name: 'On-screen keyboard' }).tap();
		await expect(keyboard(page)).toBeVisible();
		const report = await sidewaysOverflow(page);
		expect(report.offenders).toEqual([]);
		expect(report.scrollWidth).toBeLessThanOrEqual(report.screenWidth);
		// Every key at least 24px wide (WCAG 2.5.8) and 44px high.
		const sizes = await keyboard(page)
			.getByRole('button')
			.evaluateAll((keys) => keys.map((k) => k.getBoundingClientRect()));
		for (const box of sizes) {
			expect(box.width).toBeGreaterThanOrEqual(24);
			expect(box.height).toBeGreaterThanOrEqual(44);
		}
		await keyboard(page).getByRole('button', { name: 'к', exact: true }).tap();
		await expect(page.getByRole('textbox', { name: 'Type the word' })).toHaveValue('к');
		expect(await axeFindings(page, 'reverse card with the keyboard (phone)')).toEqual([]);
	});
});
