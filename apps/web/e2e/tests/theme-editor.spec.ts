// Flow: the theme editor (#311, docs/contracts/themes/README.md "Your themes"). A learner starts from a house theme,
// a text colour too faint to read blocks saving, a readable one saves the theme to the account (private: another
// learner does not see it), "Use this theme" paints it, the theme file downloads and imports back as a draft, and the
// editor fits a 360 px phone with a 64-character name.

import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';

const nameField = (page: import('@playwright/test').Page) => page.getByRole('textbox', { name: 'Name', exact: true });

async function setHex(page: import('@playwright/test').Page, label: string, value: string): Promise<void> {
	const field = page.getByRole('textbox', { name: label, exact: true });
	await field.fill(value);
	await field.blur();
}

test('a faint text colour blocks saving; a saved theme is yours, paints, exports and imports back', async ({
	page,
	learner
}) => {
	await page.goto('/settings?tab=appearance');
	await page.getByRole('link', { name: 'Make your own theme' }).click();
	await expect(page.getByRole('heading', { level: 1, name: 'Theme editor' })).toBeVisible();
	await nameField(page).fill('Sunset');

	const save = page.getByRole('button', { name: 'Save theme' });
	const panel = await page.getByRole('textbox', { name: 'Page', exact: true }).inputValue();
	await setHex(page, 'Text', panel);
	await expect(save).toBeDisabled();
	await expect(page.locator('[data-pair="text/panel"]')).toContainText('Too low, blocks saving');

	await setHex(page, 'Text', '#000000');
	await expect(save).toBeEnabled();
	const put = page.waitForResponse((r) => r.request().method() === 'PUT' && r.url().includes('/api/themes/own/'));
	await save.click();
	expect((await put).status()).toBe(201);
	await expect(page.locator('#main-content').getByRole('status')).toContainText('“Sunset” is saved');

	const mine = await learner.api.get<{ themes: { id: string; colors: { text: string } }[] }>('/api/themes/own');
	expect(mine.themes.map((t) => [t.id, t.colors.text])).toEqual([['own-sunset', '#000000']]);

	await page.getByRole('button', { name: 'Use this theme' }).click();
	await expect(page.locator('#main-content').getByRole('status')).toContainText('is now your light theme');
	await expect
		.poll(() => page.evaluate(() => document.documentElement.style.getPropertyValue('--text')))
		.toBe('#000000');

	const download = page.waitForEvent('download');
	await page.getByRole('button', { name: 'Download theme file' }).click();
	const file = await download;
	expect(file.suggestedFilename()).toBe('sunset.json');
	const path = await file.path();

	await page.getByLabel('Import a theme file (.json)').setInputFiles(path);
	await expect(page.locator('#main-content').getByRole('status')).toContainText('Imported “Sunset”');
	await expect(page.getByRole('button', { name: 'Save theme' })).toBeVisible();
	// The import stored nothing.
	expect((await learner.api.get<{ themes: unknown[] }>('/api/themes/own')).themes).toHaveLength(1);
});

test.describe('on a phone', () => {
	test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

	test('the editor fits 360 px with a 64-character name, the preview first', async ({ page }) => {
		await page.goto('/settings/themes');
		await nameField(page).fill('x'.repeat(64));
		await page.getByRole('button', { name: 'Save theme' }).click();
		await expect(page.locator('#main-content').getByRole('status')).toContainText('is saved');
		await page.reload();
		await expect(page.getByRole('heading', { level: 1, name: 'Theme editor' })).toBeVisible();
		const preview = await page.getByRole('figure', { name: 'Preview of the theme' }).boundingBox();
		const start = await page.getByRole('combobox', { name: 'Start from' }).boundingBox();
		expect(preview!.y).toBeLessThan(start!.y);
		await expectNoSidewaysScroll(page, '/settings/themes');
	});
});
