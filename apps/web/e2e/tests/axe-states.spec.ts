// axe checks on the states a page load never shows (#369 follow-up): axe.spec.ts audits every route as it loads, so
// a card's answer side, the study window, Word Salad and writing cards, the reader's lookup popup and phone sheet,
// the account menu, the shortcuts overlay and the achievement sheet are audited here, each once it is on screen. The same rules and the same
// bar as axe.spec.ts (support/axe.ts): any violation fails.

import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Locator, Page } from '@playwright/test';
import { axeFindings, type AxeFinding } from '../support/axe';
import { webRoot } from '../support/build';
import { expect, test, type Learner } from '../support/fixtures';
import { PHONE } from '../support/layout';
import { pointAt } from '../support/pointer';
import { addBook, addCards, putRow } from '../support/study';

// The app's service worker serves /hanzi/, which page.route does not see (the writing card's stroke files).
test.use({ reducedMotion: 'reduce', serviceWorkers: 'block' });

/** The study session's card on screen and its grade buttons (the answer side). */
const card = (page: Page): Locator => page.getByRole('article').first();
const grades = (page: Page): Locator => page.getByRole('group', { name: 'Grade this card' });

/** Shows the answer of the card on screen with its `reveal` button and audits both sides. */
async function auditBothSides(page: Page, name: string, found: AxeFinding[], reveal = 'Show answer'): Promise<void> {
	await expect(card(page)).toBeVisible();
	found.push(...(await axeFindings(page, `${name} (front)`)));
	await page.getByRole('button', { name: reveal }).click();
	await expect(grades(page)).toBeVisible();
	found.push(...(await axeFindings(page, `${name} (answer)`)));
}

/** Starts a study session of one writing card for 水. */
async function startWritingCard(page: Page, learner: Learner): Promise<void> {
	// The e2e server has no strokes pack: the stroke files come from the Hanzi Writer data, and the eligibility
	// answer adds the writing card (as writing-pad.spec.ts does).
	await page.route(/\/hanzi\/U[0-9A-F]+\.json/, async (route) => {
		const hex = /U([0-9A-F]+)\.json/.exec(route.request().url())![1];
		const ch = String.fromCodePoint(parseInt(hex, 16));
		const file = join(webRoot, 'node_modules', 'hanzi-writer-data', `${ch}.json`);
		await route.fulfill({ status: 200, contentType: 'application/json', body: readFileSync(file, 'utf8') });
	});
	await page.route(/\/api\/study\/eligibility$/, async (route) => {
		const response = await route.fetch();
		const body = (await response.json()) as { entries: Record<string, string[]> };
		for (const kinds of Object.values(body.entries)) if (!kinds.includes('writing')) kinds.push('writing');
		await route.fulfill({ response, json: body });
	});
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '水' }]);
	await page.goto('/study');
	const modal = page.getByRole('dialog', { name: 'Study' });
	await expect(modal).toBeVisible();
	await modal.getByRole('switch', { name: /^Writing/ }).click();
	await modal.getByRole('switch', { name: /^Vocab/ }).click();
	await expect(modal).toContainText('Start · 1');
	await modal.getByRole('button', { name: /^Start · / }).click();
	await expect(page.getByRole('article', { name: /^Write card$/ })).toBeVisible();
}

test.describe('desktop', () => {
	test('the study window, a mixed session (both sides of each card) and the done screen', async ({
		page,
		learner
	}) => {
		await addCards(
			learner,
			'ja',
			[
				{ kind: 'vocab', written: '学校' },
				{ kind: 'reverse', written: '水' },
				{ kind: 'vocab', written: '水', reviewedDaysAgo: 3 }
			],
			['reverse']
		);
		const found: AxeFinding[] = [];
		await page.goto('/study');
		const modal = page.getByRole('dialog', { name: 'Study' });
		const start = modal.getByRole('button', { name: /^Start · / });
		await expect(start).toBeEnabled();
		found.push(...(await axeFindings(page, 'study window')));
		await start.click();
		await expect(page).toHaveURL(/\/study\/session$/);
		for (const n of [1, 2]) {
			await expect(page.getByText(new RegExp(`^${n} / 2$`))).toBeVisible();
			await auditBothSides(page, `session card ${n}`, found);
			await grades(page)
				.getByRole('button', { name: /^Good\b/ })
				.click();
		}
		await expect(page.getByText('Done for now')).toBeVisible();
		found.push(...(await axeFindings(page, 'done screen')));
		expect(found, 'axe violations').toEqual([]);
	});

	test('the lookup popup, the account menu and the shortcuts overlay', async ({ page, learner }) => {
		const bookId = await addBook(learner, 'ja', '学校の本', ['私は学校に行きます。']);
		const found: AxeFinding[] = [];
		await page.goto(`/reader/book/${bookId}/0`);
		const paragraph = page.getByText('私は学校に行きます。');
		await expect(paragraph).toBeVisible();
		await pointAt(page, paragraph, '学');
		const popup = page.getByRole('dialog', { name: /学校/ });
		await expect(popup).toContainText('school');
		found.push(...(await axeFindings(page, 'reader lookup popup')));
		await page.keyboard.press('Escape');
		await expect(popup).toBeHidden();

		await page.goto('/');
		await page.getByRole('button', { name: 'Account menu' }).click();
		await expect(page.getByRole('menu')).toBeVisible();
		found.push(...(await axeFindings(page, 'account menu')));
		await page.keyboard.press('Escape');
		await expect(page.getByRole('menu')).toBeHidden();

		await page.keyboard.press('?');
		await expect(page.getByRole('dialog', { name: 'Keyboard shortcuts' })).toBeVisible();
		found.push(...(await axeFindings(page, 'shortcuts overlay')));
		expect(found, 'axe violations').toEqual([]);
	});

	test('Progress → Overview with data: recall by card type and words known over time', async ({ page, learner }) => {
		const days = [20, 18, 16, 14, 12, 10, 8, 6, 4, 2, 1];
		await addCards(
			learner,
			'ja',
			[
				{ kind: 'vocab', written: '学校', reviewedDaysAgo: 25, repeatDaysAgo: days },
				{ kind: 'listening', written: '学校', reviewedDaysAgo: 25, repeatDaysAgo: [3] }
			],
			['listening']
		);
		const entryId = await learner.entryId('ja', '水');
		await putRow(learner, learner.workspaces.ja, `known:${entryId}`, {
			version: 1,
			entryId,
			createdAt: new Date(Date.now() - 30 * 86_400_000).toISOString()
		});
		await page.goto('/stats');
		const recall = page.getByRole('region', { name: 'Recall by card type' });
		await expect(recall).toContainText('100% · 11 reviews');
		await expect(recall).toContainText('1 review, too few for a figure');
		await expect(
			page.getByRole('img', { name: /^Words known at the end of each of the last 12 weeks/ })
		).toBeVisible();
		expect(await axeFindings(page, 'progress overview with data'), 'axe violations').toEqual([]);
	});

	test('the full achievement list and a family sheet (contract 216)', async ({ page, learner }) => {
		await addCards(learner, 'ja', [
			{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 },
			{ kind: 'vocab', written: '水', reviewedDaysAgo: 1 }
		]);
		await page.goto('/stats/milestones');
		const list = page.getByRole('region', { name: 'All achievements' });
		await expect(list.getByRole('heading', { name: 'Badges' })).toBeVisible();
		const found: AxeFinding[] = [];
		found.push(...(await axeFindings(page, 'achievement list')));
		await list.getByRole('button', { name: /^Reviews\b/ }).click();
		const sheet = page.getByRole('dialog', { name: 'Reviews' });
		await expect(sheet).toContainText('100 reviews');
		found.push(...(await axeFindings(page, 'achievement sheet')));
		expect(found, 'axe violations').toEqual([]);
	});

	test('Progress → Overview: time this week as a pie', async ({ page, learner }) => {
		await addCards(learner, 'ja', [{ kind: 'vocab', written: '学校', reviewedDaysAgo: 0, answerMs: 90_000 }]);
		await page.goto('/stats');
		const week = page.getByRole('region', { name: 'Time this week' });
		await expect(week.getByRole('list', { name: 'Time this week by area' })).toContainText('Flashcards');
		await week.getByRole('radio', { name: 'Pie' }).click();
		await expect(week.locator('svg.disc')).toBeVisible();
		expect(await axeFindings(page, 'progress overview pie'), 'axe violations').toEqual([]);
		await page.reload();
		await expect(page.getByRole('region', { name: 'Time this week' }).locator('svg.disc')).toBeVisible();
	});

	test('a writing card, both sides', async ({ page, learner }) => {
		await startWritingCard(page, learner);
		const found: AxeFinding[] = [];
		await auditBothSides(page, 'writing card', found, 'Show strokes');
		expect(found, 'axe violations').toEqual([]);
	});

	test('a writing card answered by typing, both sides', async ({ page, learner }) => {
		await startWritingCard(page, learner);
		await page.getByRole('button', { name: 'Type instead' }).click();
		const field = page.getByLabel('Type the word');
		await expect(field).toBeVisible();
		const found: AxeFinding[] = [];
		found.push(...(await axeFindings(page, 'typed writing card (front)')));
		// A wrong character: the answer shows the marks.
		await field.fill('氷');
		await page.getByRole('button', { name: 'Check' }).click();
		await expect(grades(page)).toBeVisible();
		await expect(page.getByTestId('writing-marks')).toBeVisible();
		found.push(...(await axeFindings(page, 'typed writing card (answer)')));
		expect(found, 'axe violations').toEqual([]);
	});
});

test.describe('phone', () => {
	test.use({ viewport: PHONE, isMobile: true, hasTouch: true });

	test('a Word Salad card, both sides', async ({ page, learner }) => {
		await addCards(learner, 'ja', [{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 }]);
		const id = await learner.entryId('ja', '学校');
		await learner.api.post(`/api/entries/${id}/sentences`, { hanzi: '学校に行く。' });
		await page.goto('/study');
		const sheet = page.getByRole('dialog', { name: 'Study' });
		await sheet.getByRole('switch', { name: /^Word Salad/ }).click();
		await sheet.getByRole('button', { name: /^Start · / }).click();
		await expect(page.getByRole('list', { name: 'Word tiles' })).toBeVisible();
		const found: AxeFinding[] = [];
		found.push(...(await axeFindings(page, 'word salad (front)')));
		await page.getByRole('list', { name: 'Word tiles' }).getByRole('button').first().click();
		await expect(page.getByRole('list', { name: 'Your sentence' }).getByRole('button')).toHaveCount(1);
		found.push(...(await axeFindings(page, 'word salad (a tile placed)')));
		expect(found, 'axe violations').toEqual([]);
	});

	test('the lookup sheet', async ({ page, learner }) => {
		const bookId = await addBook(learner, 'ja', '水の本', ['私は水を飲みます。']);
		await page.goto(`/reader/book/${bookId}/0`);
		const paragraph = page.getByText('私は水を飲みます。');
		await expect(paragraph).toBeVisible();
		await page.getByText('私は水を飲みます。').evaluate((el) => {
			const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
			for (let node = walker.nextNode(); node; node = walker.nextNode()) {
				const at = (node as Text).data.indexOf('水');
				if (at < 0) continue;
				const range = document.createRange();
				range.setStart(node, at);
				range.setEnd(node, at + 1);
				window.getSelection()!.removeAllRanges();
				window.getSelection()!.addRange(range);
				return;
			}
		});
		const sheet = page.getByRole('dialog', { name: /水/ });
		await expect(sheet).toContainText('みず');
		expect(await axeFindings(page, 'reader lookup sheet'), 'axe violations').toEqual([]);
	});
});
