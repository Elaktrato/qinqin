// Flow: focus sessions (#76, docs/contracts/study/focus.json). The mastery map's "Practise weak characters" opens the
// study window on the weakest characters; the home widget's "Practise weak spots" opens it too, where the leeches
// (#66) are the other source. A focus session's answers are ordinary `review` events (the schedule and the map follow
// them), never `practice` events.

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import type { Learner } from '../support/fixtures';
import { ulid } from '../support/api';
import { msg } from '../support/messages';
import { addCards } from '../support/study';
import { oldHomeLayout } from '../support/home';

const DAY = 86_400_000;

interface LoggedEvent {
	id: string;
	type: string;
	payload: { cardId?: string; grade?: number };
}

async function events(learner: Learner, ws: number): Promise<LoggedEvent[]> {
	const page = await learner.api.get<{ events: LoggedEvent[] }>(`/api/events?limit=500&workspace=${ws}`);
	return page.events;
}

async function gradeGood(page: Page): Promise<void> {
	await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
	await page.getByRole('button', { name: new RegExp(`^${msg('study.grade.good')}`) }).click();
}

/** A vocab card tagged `leech` (#66) with one review 3 days ago, shipped by a pull round before the page loads. */
async function addLeech(learner: Learner, language: string, written: string): Promise<string> {
	const ws = learner.workspaces[language];
	const entryId = await learner.entryId(language, written);
	const id = `c-vocab-${entryId}`;
	const now = Date.now();
	const ts = now - 3 * DAY;
	await learner.api.post('/api/sync/push', {
		cards: [
			{
				workspaceId: ws,
				id,
				kind: 'vocab',
				entryId,
				written,
				entryKind: null,
				sentenceId: null,
				skipKinds: [],
				deckIds: ['general'],
				createdAt: new Date(now - 10 * DAY).toISOString(),
				extra: { tags: ['leech'] },
				updatedAt: new Date(now).toISOString(),
				deletedAt: null
			}
		],
		events: [
			{
				id: ulid(ts),
				workspaceId: ws,
				device: 'e2e',
				ts: new Date(ts).toISOString(),
				type: 'review',
				payload: { cardId: id, mode: 'vocab', grade: 1 }
			}
		]
	});
	await expect
		.poll(async () => {
			const pulled = await learner.api.get<{ collections: { cards: { id: string }[] } }>(
				`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${ws}`
			);
			return pulled.collections.cards.some((card) => card.id === id);
		})
		.toBe(true);
	return id;
}

test('the mastery map starts a focus session of the weakest characters; its answers are reviews', async ({
	page,
	learner
}) => {
	await addCards(learner, 'zh', [
		{ kind: 'vocab', written: '你好', reviewedDaysAgo: 2 },
		{ kind: 'vocab', written: '喝' }
	]);
	const ws = learner.workspaces.zh;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);

	await page.goto('/stats/characters');
	await page.getByRole('button', { name: msg('stats.map.practiseWeak') }).click();
	const dialog = page.getByRole('dialog', { name: msg('study.start.title') });
	await expect(dialog.getByRole('heading', { name: msg('study.custom.title') })).toBeVisible();
	await expect(dialog.getByRole('radio', { name: msg('study.focus.sourceWeak') })).toBeChecked();
	await expect(dialog.getByRole('radio', { name: '20' })).toBeChecked();
	// 你 and 好 are reviewed and below the learned edge; 喝 is new. One card per word.
	const count = dialog.locator('[data-focus-count]');
	await expect(count).toContainText(msg('study.focus.weakCount', { count: 2 }));
	await expect(count).toContainText(msg('study.focus.count', { count: 1 }));
	await dialog.getByRole('button', { name: msg('study.focus.start') }).click();

	await expect(page).toHaveURL(/\/study\/session$/);
	await expect(page.getByText(msg('study.focus.tag'), { exact: true })).toBeVisible();
	await gradeGood(page);
	await expect(page.getByText(msg('study.done.title'))).toBeVisible();

	await expect.poll(async () => (await events(learner, ws)).filter((e) => e.type === 'review').length).toBe(2);
	expect((await events(learner, ws)).filter((e) => e.type === 'practice')).toHaveLength(0);
});

test('the home widget opens the focus view; the leeches are a session of their own', async ({ page, learner }) => {
	await oldHomeLayout(learner);
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '学校', reviewedDaysAgo: 1 }]);
	const ws = learner.workspaces.ja;
	const id = await addLeech(learner, 'ja', '水');

	await page.goto('/');
	await page.getByRole('button', { name: msg('flashcards.widget.focus') }).click();
	const dialog = page.getByRole('dialog', { name: msg('study.start.title') });
	await expect(dialog.getByRole('heading', { name: msg('study.custom.title') })).toBeVisible();
	await dialog.getByRole('radio', { name: msg('study.focus.sourceLeeches') }).check();
	await expect(dialog.locator('[data-focus-count]')).toContainText(msg('study.focus.count', { count: 1 }));
	await dialog.getByRole('radio', { name: msg('study.practice.sizeAll') }).check();
	await dialog.getByRole('button', { name: msg('study.focus.start') }).click();

	await expect(page.getByText(msg('study.focus.tag'), { exact: true })).toBeVisible();
	await gradeGood(page);
	await expect(page.getByText(msg('study.done.title'))).toBeVisible();
	await expect
		.poll(
			async () => (await events(learner, ws)).filter((e) => e.type === 'review' && e.payload.cardId === id).length
		)
		.toBe(2);
});
