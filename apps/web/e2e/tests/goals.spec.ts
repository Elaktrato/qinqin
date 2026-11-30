// Several daily goals per workspace (#162) at 360 px: a learner with a main goal adds a second goal in Settings →
// Study, finds it in the list under the ring on Home, makes it the main goal and removes the other one. The rules
// are the unit and DOM tests' (lib/goals, lib/settings); this checks the wiring, the stored row and the layout.

import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { putRow } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

type GoalsRow = { history: { metric: string | null; target: number | null }[]; others?: { id: string; history: { metric: string | null; target: number | null }[] }[] };

test('a learner adds a second daily goal, sees it on Home, makes it the main goal and removes the other', async ({ page, learner }) => {
	const ws = learner.workspaces.zh;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await putRow(learner, ws, 'goals:workspace', {
		version: 1,
		showStreak: true,
		history: [{ from: '2026-01-01', metric: 'flashcards:new', target: 5 }]
	});
	const stored = async () => (await learner.api.get<{ data: GoalsRow }>(`/api/rows/goals:workspace?workspace=${ws}`)).data;

	await page.goto('/settings?tab=study');
	await expect(page.getByRole('heading', { name: 'More goals' })).toBeVisible();
	await page.getByRole('button', { name: 'Add a goal' }).click();
	const added = page.getByRole('form', { name: 'New goal' });
	await added.getByLabel('Count').selectOption({ label: 'Flashcard study time' });
	await added.getByLabel('Target').fill('15');
	await added.getByRole('button', { name: 'Save goal' }).click();
	const other = page.getByRole('form', { name: 'Goal: 15 minutes of flashcard study' });
	await expect(other).toBeVisible();
	await expectNoSidewaysScroll(page, 'Settings → Study with two goals');
	await expect.poll(async () => (await stored()).others?.[0]?.history.at(-1)).toMatchObject({ metric: 'flashcards:studyTime', target: 15 });

	await page.goto('/');
	const list = page.getByRole('list', { name: 'More goals' });
	await expect(list.getByText('0 of 15 minutes of flashcard study today')).toBeVisible();
	await expect(page.getByRole('region', { name: 'Daily goals' }).getByRole('progressbar', { name: 'Daily goal' })).toHaveAttribute('aria-valuetext', '0 of 5 new cards today');
	await expectNoSidewaysScroll(page, 'Home with two goals');

	await page.goto('/settings?tab=study');
	await page.getByRole('form', { name: 'Goal: 15 minutes of flashcard study' }).getByRole('button', { name: 'Make main goal' }).click();
	await expect(page.getByRole('form', { name: 'Goal: 5 new cards' })).toBeVisible();
	await page.getByRole('form', { name: 'Goal: 5 new cards' }).getByRole('button', { name: 'Remove goal' }).click();
	await expect(page.getByRole('form', { name: 'Goal: 5 new cards' })).toHaveCount(0);
	await expect.poll(async () => (await stored()).history.at(-1)).toMatchObject({ metric: 'flashcards:studyTime', target: 15 });
	// The slot was added today, so removing it today leaves no trace.
	await expect.poll(async () => (await stored()).others ?? []).toEqual([]);

	await page.goto('/');
	await expect(page.getByRole('region', { name: 'Daily goals' }).getByRole('progressbar', { name: 'Daily goal' })).toHaveAttribute('aria-valuetext', '0 of 15 minutes of flashcard study today');
	await expect(page.getByRole('list', { name: 'More goals' })).toHaveCount(0);
});
