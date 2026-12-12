// Courses on Home (#225, #358), on a phone: a fresh Chinese workspace gets the start offer (the course first, or
// finding your place) and the "Continue course" widget; the first lesson is one tap away; once it is done, Home shows the next
// lesson, the first course milestone, and the start card is gone.

import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const GLOSS: Record<string, string> = { 你好: 'hello', 学习: 'to study', 中国: 'China' };

test('a new learner starts the course from Home and comes back to the next lesson', async ({ page }) => {
	await page.goto('/search');
	await page.getByRole('button', { name: 'Workspace: Japanese' }).click();
	// On the phone the flag opens the workspace switcher sheet (#356).
	await page
		.getByRole('dialog', { name: 'Workspaces' })
		.getByRole('button', { name: /^Chinese/ })
		.click();
	await expect(page.getByRole('button', { name: 'Workspace: Chinese' })).toBeVisible();

	await page.getByRole('banner').getByRole('link', { name: 'qinqin, home' }).click();
	const start = page.getByTestId('start-offer');
	await expect(start.getByRole('heading', { name: 'How would you like to start?' })).toBeVisible();
	// One choice (#358 StartOffer board): the course first, finding your place among the ways.
	const ways = start.getByRole('radiogroup', { name: 'How would you like to start?' });
	await expect(ways.getByRole('radio', { name: /^Follow the course/ })).toHaveAttribute('aria-checked', 'true');
	await expect(ways.getByRole('radio', { name: /^Find my level first/ })).toBeVisible();
	const widget = page.getByTestId('course-widget');
	await expect(widget.getByRole('link', { name: 'Start: New words 1' })).toHaveAttribute(
		'href',
		'/courses/play/e2e-zh-course/first/words-1'
	);
	await expectNoSidewaysScroll(page, 'Home with the course start card and widget');

	await start.getByRole('button', { name: 'Start', exact: true }).click();
	await expect(page).toHaveURL(/\/courses\/play\/e2e-zh-course\/first\/words-1$/);
	await page.getByRole('button', { name: 'Start lesson' }).click();
	for (let i = 0; i < 2; i++) {
		await expect(page.getByLabel('New word')).toBeVisible();
		await page.getByRole('button', { name: 'Continue' }).click();
	}
	for (let i = 0; i < 6 && (await page.locator('.question').count()) > 0; i++) {
		const prompt = (await page.locator('.question .prompt').textContent())?.trim() ?? '';
		const pair = Object.entries(GLOSS).find(([word, gloss]) => word === prompt || gloss === prompt)!;
		await page.getByRole('button', { name: pair[0] === prompt ? pair[1] : pair[0], exact: true }).click();
		await page.getByRole('button', { name: 'Continue' }).click();
	}
	await expect(page.getByRole('heading', { level: 1, name: 'Lesson done' })).toBeVisible();

	// Back home (the player has no bottom bar: through the course).
	await page.getByRole('link', { name: 'Back to the course' }).click();
	await page.getByRole('banner').getByRole('link', { name: 'qinqin, home' }).click();
	await expect(page.getByTestId('course-widget').getByRole('link', { name: 'Continue: Practice' })).toHaveAttribute(
		'href',
		'/courses/play/e2e-zh-course/first/practice'
	);
	await expect(page.getByTestId('course-widget').getByText('0 of 2 units done · 2 of 3 words met')).toBeVisible();
	await expect(page.getByText(/^First course lesson, reached /)).toBeVisible();
	await expect(page.getByTestId('start-offer')).toHaveCount(0);
	await expectNoSidewaysScroll(page, 'Home with the course widget and a course milestone');
});
