// 200 % text at 360 px (#369, WCAG 1.4.4 and 1.4.10): with the root font size doubled — what a phone's largest text
// setting or the browser's text size does to rem-based type — no page scrolls sideways and nothing sticks out of the
// screen. One learner with cards and a book; the main page of every place, the Settings list and its busiest
// screens, the sign-in page. Every page's findings are collected, so one run lists them all.

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { PHONE, sidewaysOverflow } from '../support/layout';
import { addBook, addCards } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true, reducedMotion: 'reduce' });
test.describe.configure({ timeout: 300_000 });

async function findings(page: Page, path: string): Promise<string[]> {
	await page.goto(path);
	await expect(page.locator('h1').first()).toBeVisible();
	await page.waitForLoadState('networkidle');
	// After the app has painted: its theme writes the root's inline style when it starts (the text-size setting).
	await page.evaluate(() => document.documentElement.style.setProperty('font-size', '200%', 'important'));
	await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));
	expect(await page.evaluate(() => getComputedStyle(document.documentElement).fontSize), 'the root font size').toBe(
		'32px'
	);
	const report = await sidewaysOverflow(page);
	const out = report.offenders.map((o) => `${path}: ${o}`);
	if (report.innerWidth !== report.screenWidth)
		out.push(`${path}: the page widened the viewport to ${report.innerWidth}`);
	if (report.scrollWidth > report.innerWidth) out.push(`${path}: the page scrolls sideways (${report.scrollWidth})`);
	return out;
}

test('every place at 200 % text fits a 360 px phone', async ({ page, learner }) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 },
		{ kind: 'vocab', written: '水' }
	]);
	const book = await addBook(learner, 'ja', '学校の本', ['私は学校に行きます。', '水を飲みます。']);
	const entry = await learner.entryId('ja', '学校');
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	const paths = [
		'/',
		'/study',
		'/flashcards',
		'/flashcards/deck/general',
		'/grammar',
		'/scripts',
		'/practice',
		'/reader',
		`/reader/book/${book}/0`,
		'/journal',
		'/search',
		`/search?q=${encodeURIComponent('学校')}`,
		`/entry/${entry}`,
		'/stats',
		'/stats/goals',
		'/stats/forecast',
		'/community',
		'/notifications',
		'/profile',
		'/settings',
		'/settings?tab=account',
		'/settings?tab=study',
		'/settings?tab=display',
		'/settings?tab=appearance',
		'/settings/themes',
		'/study/scheduling',
		'/sources'
	];
	const all: string[] = [];
	for (const path of paths) await test.step(path, async () => void all.push(...(await findings(page, path))));
	expect(all, 'pages that do not fit at 200 % text').toEqual([]);
});

test.describe('signed out', () => {
	test.use({ signedIn: false });
	test('the sign-in page at 200 % text fits a 360 px phone', async ({ page }) => {
		expect(await findings(page, '/login')).toEqual([]);
	});
});
