// Several daily goals per workspace (#162) at 360 px, in Progress → Goals (#363): a learner with a main goal adds a
// second goal in the goal sheet, finds it under the ring on Home, makes it the main goal and removes the other one.
// The rules are the unit and DOM tests' (lib/goals, routes/stats/goals); this checks the wiring, the stored row and the
// layout.

import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { putRow } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

type GoalsRow = {
	history: { metric: string | null; target: number | null }[];
	others?: { id: string; history: { metric: string | null; target: number | null }[] }[];
};

test('a learner adds a second daily goal, sees it on Home, makes it the main goal and removes the other', async ({
	page,
	learner
}) => {
	const ws = learner.workspaces.zh;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await putRow(learner, ws, 'goals:workspace', {
		version: 1,
		showStreak: true,
		history: [{ from: '2026-01-01', metric: 'flashcards:new', target: 5 }]
	});
	const stored = async () =>
		(await learner.api.get<{ data: GoalsRow }>(`/api/rows/goals:workspace?workspace=${ws}`)).data;

	// Settings → Study keeps its way to the goals.
	await page.goto('/settings?tab=study');
	await page.getByRole('link', { name: /Daily goals/ }).click();
	await expect(page).toHaveURL(/\/stats\/goals$/);
	await expect(page.getByRole('heading', { name: 'Main goal' })).toBeVisible();
	await expect(page.getByText('5 new cards a day')).toBeVisible();

	await page.getByRole('button', { name: 'Add a goal' }).click();
	const added = page.getByRole('dialog', { name: 'New goal' });
	await added.getByRole('radio', { name: 'Flashcard study time' }).click();
	await expect(added.getByRole('group', { name: 'How many a day' }).getByRole('status')).toHaveText('20');
	await added.getByRole('button', { name: 'More: How many a day' }).click();
	await expect(added.getByRole('group', { name: 'How many a day' }).getByRole('status')).toHaveText('25');
	await added.getByRole('button', { name: 'Less: How many a day' }).click();
	await added.getByRole('button', { name: 'Less: How many a day' }).click();
	await added.getByRole('button', { name: 'Save' }).click();
	await expect(added).toHaveCount(0);
	await expect(page.getByRole('button', { name: /15 minutes of flashcard study/ })).toBeVisible();
	await expectNoSidewaysScroll(page, 'Progress → Goals with two goals');
	await expect
		.poll(async () => (await stored()).others?.[0]?.history.at(-1))
		.toMatchObject({ metric: 'flashcards:studyTime', target: 15 });

	await page.goto('/');
	const list = page.getByRole('list', { name: 'More goals' });
	await expect(list.getByText('0 of 15 minutes of flashcard study today')).toBeVisible();
	await expect(
		page.getByRole('region', { name: 'Daily goals' }).getByRole('progressbar', { name: 'Daily goal' })
	).toHaveAttribute('aria-valuetext', '0 of 5 new cards today');
	await expect(
		page.getByRole('region', { name: 'Daily goals' }).getByRole('link', { name: 'Edit goal' })
	).toHaveAttribute('href', '/stats/goals');
	await expectNoSidewaysScroll(page, 'Home with two goals');

	await page.goto('/stats/goals');
	await page.getByRole('button', { name: /15 minutes of flashcard study/ }).click();
	await page.getByRole('dialog', { name: 'Goal' }).getByRole('button', { name: 'Make main goal' }).click();
	await expect(page.getByText('15 minutes of flashcard study a day')).toBeVisible();
	await page.getByRole('button', { name: /5 new cards/ }).click();
	await page.getByRole('dialog', { name: 'Goal' }).getByRole('button', { name: 'Remove goal' }).click();
	await expect(page.getByRole('button', { name: /5 new cards/ })).toHaveCount(0);
	await expect
		.poll(async () => (await stored()).history.at(-1))
		.toMatchObject({ metric: 'flashcards:studyTime', target: 15 });
	// The slot was added today, so removing it today leaves no trace.
	await expect.poll(async () => (await stored()).others ?? []).toEqual([]);

	await page.goto('/');
	await expect(
		page.getByRole('region', { name: 'Daily goals' }).getByRole('progressbar', { name: 'Daily goal' })
	).toHaveAttribute('aria-valuetext', '0 of 15 minutes of flashcard study today');
	await expect(page.getByRole('list', { name: 'More goals' })).toHaveCount(0);
});
