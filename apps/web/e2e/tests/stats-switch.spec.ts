// Stats as a feature a learner can switch off (#295), at 360 px with the
// bottom bar: Settings → Features switches it off; the bar has no Progress,
// Home drops the heatmap but keeps This week (without its link into Stats), and
// a Stats page says it is switched off with the way back. Switched on, Stats is
// back.

import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { oldHomeLayout } from '../support/home';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('switching Stats off hides its pages, section and widgets; switching it on brings them back', async ({
	page,
	learner
}) => {
	await oldHomeLayout(learner);
	const statsSwitch = page.getByRole('checkbox', { name: 'Stats' });
	await page.goto('/settings?tab=features');
	await expect(statsSwitch).toBeChecked();
	await statsSwitch.uncheck();
	await expect(page.getByText('Saved', { exact: true })).toBeVisible();

	await page.goto('/');
	const bar = page.getByRole('navigation', { name: 'Main' });
	await expect(page.getByRole('heading', { name: 'This week' })).toBeVisible();
	await expect(page.locator('[data-widget="activity-heatmap"]')).toHaveCount(0);
	await expect(page.getByRole('link', { name: 'See the week' })).toHaveCount(0);
	// The five places less Progress fit without More (#356).
	await expect(bar.getByRole('link')).toHaveText(['Study', 'Read', 'Dictionary', 'Community']);
	await expect(bar.getByRole('button', { name: 'More' })).toHaveCount(0);

	for (const path of ['/stats', '/stats/week', '/stats/milestones', '/stats/characters', '/stats/forecast']) {
		await page.goto(path);
		await expect(page.getByRole('heading', { level: 1, name: 'Stats are switched off' })).toBeVisible();
		await expect(page.getByRole('navigation', { name: 'Progress views' })).toHaveCount(0);
		await expectNoSidewaysScroll(page, path);
	}
	// The daily goals moved into Progress (#363) and stay reachable.
	await page.goto('/stats/goals');
	await expect(page.getByRole('heading', { level: 1, name: 'Goals' })).toBeVisible();
	await expect(page.getByRole('navigation', { name: 'Progress views' })).toHaveCount(0);
	await page.goto('/stats');
	await page.getByRole('link', { name: 'Turn it on in Settings' }).click();
	await expect(page).toHaveURL(/\/settings\?tab=features$/);
	await statsSwitch.check();
	await expect(page.getByText('Saved', { exact: true })).toBeVisible();

	await page.goto('/stats');
	await expect(page.getByRole('heading', { level: 1, name: 'Progress' })).toBeAttached();
	await expect(page.getByRole('navigation', { name: 'Progress views' })).toBeVisible();
	await page.goto('/');
	await expect(page.locator('[data-widget="activity-heatmap"]')).toHaveCount(1);
	await expect(page.getByRole('link', { name: 'See the week' })).toBeVisible();
});
