// Settings → Appearance on a phone (owner report 2026-12-18): a theme picked and Back pressed right after stays
// picked. Each change saves itself; Back before the save has landed keeps the new look on screen, and a reload (the
// next start) shows it from the account.

import { expect, test } from '../support/fixtures';
import { PHONE } from '../support/layout';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const chrome = (page: import('@playwright/test').Page) =>
	page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue('--panel').trim());

test('a theme picked in Appearance stays after going straight back', async ({ page, learner }) => {
	await learner.api.call('PUT', '/api/rows/appearance', { version: 1, mode: 'dark' });
	await page.goto('/');
	await expect(page.getByRole('button', { name: /^Workspace:/ })).toBeVisible();
	const before = await chrome(page);

	await page.goto('/settings?tab=appearance');
	const dark = page.getByRole('group', { name: 'Dark theme' });
	await dark.getByRole('radio', { name: 'Nord' }).check();
	await expect.poll(() => chrome(page)).not.toBe(before);
	const nord = await chrome(page);
	await page.goBack();
	await expect(page).toHaveURL(/\/$/);
	await expect.poll(() => chrome(page)).toBe(nord);

	await expect
		.poll(async () => JSON.stringify(await learner.api.get<unknown>('/api/rows?prefix=appearance')))
		.toContain('"theme":"nord"');
	await page.reload();
	await expect(page.getByRole('button', { name: /^Workspace:/ })).toBeVisible();
	await expect.poll(() => chrome(page)).toBe(nord);
});
