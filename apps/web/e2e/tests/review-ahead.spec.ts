// Flow: review ahead and cram (#303, docs/contracts/study/practice.json). Both start from the study modal's practice
// choices; their answers are `practice` events, so the review log (and with it every schedule) stays as it was,
// while the activity route counts them in a cell of their own. "Count these as real reviews" is off by default.

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import type { Learner } from '../support/fixtures';
import { msg } from '../support/messages';
import { addCards } from '../support/study';

interface LoggedEvent {
	id: string;
	type: string;
	payload: { cardId?: string; grade?: number; session?: string };
}

async function events(learner: Learner, ws: number): Promise<LoggedEvent[]> {
	const page = await learner.api.get<{ events: LoggedEvent[] }>(`/api/events?limit=500&workspace=${ws}`);
	return page.events;
}

async function openPractice(page: Page): Promise<ReturnType<Page['getByRole']>> {
	await page.goto('/study');
	const dialog = page.getByRole('dialog', { name: msg('study.start.title') });
	await dialog.getByRole('button', { name: msg('study.practice.open') }).click();
	await expect(dialog.getByRole('heading', { name: msg('study.custom.title') })).toBeVisible();
	return dialog;
}

async function gradeGood(page: Page): Promise<void> {
	await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
	await page.getByRole('button', { name: new RegExp(`^${msg('study.grade.good')}`) }).click();
}

test('review ahead practises a card due later without changing the review log; activity counts it', async ({
	page,
	learner
}) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 1 },
		{ kind: 'vocab', written: '水' }
	]);
	const ws = learner.workspaces.ja;
	const before = (await events(learner, ws)).filter((e) => e.type === 'review');
	expect(before).toHaveLength(1);

	const dialog = await openPractice(page);
	await expect(dialog.getByRole('switch', { name: new RegExp(`^${msg('study.practice.real')}`) })).not.toBeChecked();
	await dialog.getByRole('radio', { name: msg('study.practice.otherDays') }).check();
	await dialog.getByLabel(msg('study.practice.daysInput')).fill('90');
	await expect(dialog.getByText(msg('study.practice.count', { count: 1 }), { exact: false })).toBeVisible();
	await dialog.getByRole('button', { name: msg('study.practice.start') }).click();

	await expect(page).toHaveURL(/\/study\/session$/);
	await expect(page.getByText(msg('study.practice.ahead'), { exact: true })).toBeVisible();
	await gradeGood(page);
	await expect(page.getByText(msg('study.done.title'))).toBeVisible();
	await expect(page.getByText(msg('study.session.practiceUnchanged'))).toBeVisible();

	await expect.poll(async () => (await events(learner, ws)).filter((e) => e.type === 'practice').length).toBe(1);
	const log = await events(learner, ws);
	const practice = log.filter((e) => e.type === 'practice');
	expect(practice[0].payload).toMatchObject({ grade: 3, session: 'ahead' });
	// The review log is exactly what it was: no schedule can have moved.
	expect(log.filter((e) => e.type === 'review').map((e) => e.id)).toEqual(before.map((e) => e.id));

	const activity = await learner.api.get<{
		sources: { type: string }[];
		cells: { type: string; points: number; workspace: number }[];
	}>(`/api/stats/activity?workspace=${ws}`);
	expect(activity.sources.map((s) => s.type)).toContain('practice');
	expect(activity.cells.filter((c) => c.type === 'practice').reduce((n, c) => n + c.points, 0)).toBe(1);
});

test('cram takes every card of the decks, new ones included, and records practice answers only', async ({
	page,
	learner
}) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '私' },
		{ kind: 'vocab', written: '水' }
	]);
	const ws = learner.workspaces.ja;

	const dialog = await openPractice(page);
	await dialog.getByRole('radio', { name: msg('study.practice.cram') }).check();
	await expect(dialog.getByRole('switch', { name: new RegExp(`^${msg('study.practice.real')}`) })).toHaveCount(0);
	await dialog.getByRole('radio', { name: msg('study.practice.sizeAll') }).check();
	await expect(dialog.getByText(msg('study.practice.count', { count: 2 }), { exact: false })).toBeVisible();
	await dialog.getByRole('button', { name: msg('study.practice.start') }).click();

	await expect(page.getByText(msg('study.practice.cram'), { exact: true })).toBeVisible();
	await gradeGood(page);
	await gradeGood(page);
	await expect(page.getByText(msg('study.done.title'))).toBeVisible();

	await expect.poll(async () => (await events(learner, ws)).filter((e) => e.type === 'practice').length).toBe(2);
	const log = await events(learner, ws);
	expect(log.filter((e) => e.type === 'review')).toHaveLength(0);
	expect(log.filter((e) => e.type === 'practice').every((e) => e.payload.session === 'cram')).toBe(true);

	// Both cards are still new: Start studies them as new cards.
	await page.goto('/study');
	await expect(
		page
			.getByRole('dialog', { name: msg('study.start.title') })
			.getByRole('radio', { name: msg('study.start.all', { count: 2 }) })
	).toBeVisible();
});
