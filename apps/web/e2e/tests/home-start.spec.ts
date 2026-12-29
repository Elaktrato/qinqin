// #485: opening the app (the Android app's start, a reload) shows Home from what the device already holds — the
// saved `me`, workspaces, feature switches, study rows and event log of this session, the Home layout — without
// waiting for a single answer from the server; the answers refresh it behind. Every API request is held here until
// Home has shown its head and widgets, so a first paint that awaits the network again fails this test.

import type { Page, Route } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { addCards } from '../support/study';
import { oldHomeLayout } from '../support/home';

const PHONE = { width: 360, height: 740 };
test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const WORDS = ['私', '学校', '行く', '水'];

/** Home's head (the streak over the last days, Study all with today's count) and its widgets, none of them loading. */
async function homeShown(page: Page): Promise<void> {
	await expect(page.getByRole('region', { name: 'Your streak' })).toBeVisible();
	await expect(page.getByRole('button', { name: /^Study all, \d+/ })).toBeVisible();
	const widgets = page.locator('[data-widget]:visible');
	await expect(widgets).toHaveCount(4);
	// The Flashcards widget's content, not its loading line (its own Study button went with #487).
	await expect(
		page
			.getByRole('region', { name: 'Flashcards' })
			.getByRole('progressbar', { name: 'Progress to the next level' })
	).toBeVisible();
	await expect(page.locator('main [aria-busy="true"]')).toHaveCount(0);
}

test('a start shows Home from the saved data before any API answer, and the answers refresh it', async ({
	page,
	context,
	learner
}) => {
	await oldHomeLayout(learner);
	await addCards(
		learner,
		'ja',
		WORDS.map((written) => ({ kind: 'vocab' as const, written, reviewedDaysAgo: 3 }))
	);
	// An earlier visit: the worker takes control and saves this session's answers as they come.
	await page.goto('/');
	await page.evaluate(async () => void (await navigator.serviceWorker.ready));
	await page.reload();
	await expect.poll(() => page.evaluate(() => navigator.serviceWorker.controller !== null)).toBe(true);
	await homeShown(page);
	await expect(flashcardsTotal(page)).toHaveText('4');
	await page.close();
	// Meanwhile, on another device: one card more.
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '飲む' }]);

	// The server answers nothing now: every API request (the worker's too) waits until the test lets it go.
	const held: Route[] = [];
	await context.route('**/api/**', (route) => void held.push(route));
	const start = await context.newPage();
	await start.goto('/');
	await homeShown(start);
	await expect(flashcardsTotal(start)).toHaveText('4');
	expect(held.length, 'Home asked the server, and showed before any answer').toBeGreaterThan(0);
	// Not even the worker's fallback to its saved copies (after 8 s without an answer) was needed: the note it brings
	// ("Can't reach the server") is not there.
	expect(
		await start
			.locator('[data-offline-note]')
			.filter({ hasText: /Can’t reach the server|You’re offline/ })
			.count(),
		'shown before the worker gave up on the server'
	).toBe(0);

	// The answers arrive: Home stays, and the card added on another device meanwhile replaces the saved count.
	await context.unroute('**/api/**');
	for (const route of held.splice(0)) await route.continue().catch(() => undefined);
	await expect(flashcardsTotal(start)).toHaveText('5');
	await homeShown(start);
});

/** The number of flashcards in "What you're studying". */
function flashcardsTotal(page: Page) {
	return page
		.getByRole('region', { name: 'What you’re studying' })
		.getByRole('listitem')
		.filter({ hasText: 'Flashcards' })
		.locator('.total');
}
