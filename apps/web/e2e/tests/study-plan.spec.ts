// The study plan (#226) at 360 px: a learner sets "Level 2 by <date>" of the fixture's level list, sees the plan,
// takes the words a day as the daily goal after confirming, finds the widget on Home and removes the target again.
// The rules are the unit and DOM tests' (lib/studyplan); this checks the wiring, the stored row and the layout.

import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addCards } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const LIST = 'Chinese end-to-end test levels';

function inDays(n: number): string {
	return new Date(Date.now() + n * 86_400_000).toISOString().slice(0, 10);
}

test('a learner sets an exam target, adopts its pace as the daily goal and removes it', async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	await addCards(learner, 'zh', [{ kind: 'vocab', written: '你好', reviewedDaysAgo: 2 }]);

	await page.goto('/plan');
	await expect(page.getByRole('heading', { name: 'Set a target' })).toBeVisible();
	await page.getByLabel('Level list').selectOption({ label: LIST });
	await page.getByLabel('Level', { exact: true }).selectOption({ label: 'Level 2' });
	const date = inDays(60);
	await page.getByLabel('Date').fill(date);
	await page.getByRole('button', { name: 'Save target' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'Target saved.' })).toBeVisible();

	const summary = page.getByTestId('plan-summary');
	await expect(summary.getByRole('heading', { level: 2 })).toContainText('Level 2 by');
	// 你好 is started; 学习 and 中国 are left.
	await expect(page.getByText('2 of 3 words still to start')).toBeVisible();
	await expect(page.getByText('1 new word a day')).toBeVisible();
	await expectNoSidewaysScroll(page, '/plan with a target');

	const row = await learner.api.get<{ data: { scheme: string; date: string } }>(`/api/rows/study-plan?workspace=${learner.workspaces.zh}`);
	expect(row.data).toMatchObject({ scheme: 'e2e-zh-levels', date });

	await page.getByRole('button', { name: 'Make 1 new card a day my daily goal' }).click();
	const dialog = page.getByRole('dialog', { name: 'Change your daily goal?' });
	await expect(dialog).toBeVisible();
	await dialog.getByRole('button', { name: 'Change goal' }).click();
	await expect(page.getByText('Your daily goal is now 1 new card a day.')).toBeVisible();
	const goals = await learner.api.get<{ data: { history: { metric: string; target: number }[] } }>(`/api/rows/goals:workspace?workspace=${learner.workspaces.zh}`);
	expect(goals.data.history.at(-1)).toMatchObject({ metric: 'flashcards:new', target: 1 });

	await page.goto('/');
	const widget = page.getByTestId('study-plan-widget');
	await expect(widget).toBeVisible();
	await expect(widget.getByRole('link', { name: 'Open the plan' })).toBeVisible();
	await expectNoSidewaysScroll(page, 'Home with a study plan');

	await widget.getByRole('link', { name: 'Open the plan' }).click();
	await page.getByRole('button', { name: 'Remove target' }).click();
	await page.getByRole('dialog', { name: 'Remove your target?' }).getByRole('button', { name: 'Remove' }).click();
	await expect(page.getByRole('heading', { name: 'Set a target' })).toBeVisible();
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible();
	await page.waitForLoadState('networkidle');
	await expect(page.getByTestId('study-plan-widget')).toHaveCount(0);
});
