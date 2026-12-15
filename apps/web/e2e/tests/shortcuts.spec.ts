// Flow: keyboard shortcuts (#306). `?` opens the overlay with the study screen's shortcuts first; a key
// changed in Settings → Keyboard is saved to the account (the keyed row `shortcuts`,
// docs/contracts/shortcuts/), refused when it clashes, and grades a card in the session; the overlay is a
// sheet that fits a phone with a hardware keyboard.

import { expect, seedRandom, test } from '../support/fixtures';
import { PHONE } from '../support/layout';
import { addCards } from '../support/study';

async function startSession(page: import('@playwright/test').Page): Promise<void> {
	await page.goto('/study');
	await page
		.getByRole('dialog', { name: 'Study' })
		.getByRole('button', { name: /^Start · / })
		.click();
	await expect(page).toHaveURL(/\/study\/session$/);
	// The card is resolved once its Hint button is there.
	await expect(page.getByRole('button', { name: 'Hint' })).toBeVisible();
}

test('? lists the study shortcuts first and closes again', async ({ page, learner }) => {
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '私' }]);
	await seedRandom(page, 306);
	await startSession(page);

	await page.keyboard.press('?');
	const overlay = page.getByRole('dialog', { name: 'Keyboard shortcuts' });
	await expect(overlay).toBeVisible();
	const headings = overlay.getByRole('heading', { level: 3 });
	await expect(headings.first()).toHaveText('Studying');
	await expect(headings.last()).toHaveText('Everywhere');
	await expect(overlay.locator('[data-shortcut="study.grade.3"]')).toContainText('3');
	// Focus starts on the heading (a focused close button's tooltip would take the first Escape).
	await expect(overlay.getByRole('heading', { level: 2 })).toBeFocused();
	// A grade key under the open overlay grades nothing.
	await page.keyboard.press('3');
	await expect(overlay).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(overlay).toHaveCount(0);
	// Back in the session: the card is still unanswered.
	await expect(page.getByRole('button', { name: 'Show answer' })).toBeVisible();
});

test('a key changed in Settings is saved, refused on a clash, and grades a card', async ({ page, learner }) => {
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '私' }]);
	await seedRandom(page, 306);
	const ws = learner.workspaces.ja;
	const before = (await learner.api.reviews(ws)).length;

	await page.goto('/settings?tab=keyboard');
	const good = page.locator('[data-shortcut="study.grade.3"]');
	await good.getByRole('button', { name: /Change the key for/ }).click();
	await page.keyboard.press('z');
	await expect(page.getByRole('alert')).toHaveText('Z is already used by “Go back a card”.');
	const saved = page.waitForResponse(
		(r) => r.request().method() === 'PUT' && r.url().includes('/api/rows/shortcuts')
	);
	await page.keyboard.press('j');
	await saved;
	await expect(good).toContainText('Default: 3');
	const row = await learner.api.get<{ data: unknown; workspaceId: number | null }>('/api/rows/shortcuts');
	expect(row.workspaceId).toBeNull();
	expect(row.data).toEqual({ version: 1, keys: { 'study.grade.3': 'J' } });

	await startSession(page);
	await expect(page.getByText('You use your own keys: press ? to see them')).toBeVisible();
	await page.keyboard.press('Space');
	await expect(page.getByRole('button', { name: /^Good\b/ })).toBeVisible();
	await page.keyboard.press('3');
	await page.keyboard.press('j');
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(1);
	const review = (await learner.api.reviews(ws)).slice(before)[0];
	expect(review.payload.grade).toBe(3);
});

test.describe('on a phone with a hardware keyboard', () => {
	test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

	test('the overlay is a sheet that fits 360 px', async ({ page, learner }) => {
		await addCards(learner, 'ja', [{ kind: 'vocab', written: '私' }]);
		await seedRandom(page, 306);
		await startSession(page);
		await page.keyboard.press('?');
		const overlay = page.getByRole('dialog', { name: 'Keyboard shortcuts' });
		await expect(overlay).toBeVisible();
		const box = await overlay.boundingBox();
		expect(box?.width ?? 999).toBeLessThanOrEqual(PHONE.width);
		const overflow = await overlay.evaluate((el) => {
			const body = el.querySelector('.body') ?? el;
			return body.scrollWidth - body.clientWidth;
		});
		expect(overflow).toBeLessThanOrEqual(1);
		await overlay.getByRole('button', { name: 'Close' }).click();
		await expect(overlay).toHaveCount(0);
	});
});
