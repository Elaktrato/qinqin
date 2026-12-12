// The mastery map's grading (#163, #363's Change sheet) at 360 px: a Chinese
// workspace without an HSK pack starts on Common; the learner picks the
// fixture's level list in the sheet, which shows only its characters (the
// fixture's one character, 好, is in Level 1); the study levels and the outside
// switch are saved in the workspace settings and survive a reload. The map's rules themselves are the DOM tests'
// (routes/stats/characters/page.dom.test.ts).

import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const LIST = 'Chinese end-to-end test levels';

test('the map goes by one grading with study levels and the outside switch, saved for the workspace', async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	await page.goto('/stats/characters');
	const groups = page.locator('.group h3');
	const cells = page.locator('.cell');
	await expect(cells).toHaveText(['好']);

	const change = page.getByRole('button', { name: 'Change' });
	await change.click();
	const sheet = page.getByRole('dialog', { name: 'Which characters the map shows' });
	await expect(sheet.getByRole('radio', { name: 'Common' })).toHaveAttribute('aria-checked', 'true');
	await sheet.getByRole('radio', { name: LIST }).click();
	await expect(sheet.getByRole('radio', { name: LIST })).toHaveAttribute('aria-checked', 'true');
	await expect(groups).toHaveText(['Level 1']);
	const levels = sheet.getByRole('group', { name: 'Study levels' });
	const one = levels.getByRole('checkbox', { name: 'Level 1' });
	const two = levels.getByRole('checkbox', { name: 'Level 2' });
	await expect(one).toBeChecked();
	await expect(two).toBeChecked();

	// Level 1 off: 好 is a Level 1 character, so the map is empty.
	await one.uncheck();
	await expect(cells).toHaveCount(0);
	await expect(two).toBeDisabled();
	await one.check();
	await two.uncheck();
	await expect(cells).toHaveText(['好']);
	await expect(one).toBeDisabled();
	const outside = sheet.getByRole('switch', { name: new RegExp(`Include characters outside ${LIST}`) });
	await outside.click();
	await expect(outside).toHaveAttribute('aria-checked', 'true');
	await expectNoSidewaysScroll(page, '/stats/characters with the grading sheet');
	await sheet.getByRole('button', { name: 'Done' }).click();
	await expect(sheet).toHaveCount(0);
	// The fixture has no character outside the list, so no Outside group appears.
	await expect(groups).toHaveText(['Level 1']);

	await expect
		.poll(async () => {
			const list = await learner.api.get<{ id: number; settings: Record<string, unknown> }[]>('/api/workspaces');
			return list.find((w) => w.id === learner.workspaces.zh)?.settings.masteryMap;
		})
		.toMatchObject({
			grading: 'pack:e2e-zh-levels',
			includeOutside: true,
			levels: { 'e2e-zh-levels': [expect.any(Number)] }
		});

	await page.reload();
	await expect(cells.first()).toHaveText('好');
	await change.click();
	await expect(sheet.getByRole('radio', { name: LIST })).toHaveAttribute('aria-checked', 'true');
	await expect(
		sheet.getByRole('group', { name: 'Study levels' }).getByRole('checkbox', { name: 'Level 2' })
	).not.toBeChecked();
	await expect(sheet.getByRole('switch', { name: new RegExp(`Include characters outside ${LIST}`) })).toHaveAttribute(
		'aria-checked',
		'true'
	);
});
