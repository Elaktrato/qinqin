// Flow: the card browser (#305, docs/contracts/study/card-browser.json). Filters live in the address and survive a
// reload; a saved filter is stored in the workspace row `card-filters`; a bulk tag is undone from the toast; a reset
// asks with the count and writes `extra.reset`; a card's panel opens from its row (Back closes it) and lists the
// reviews before the reset. Each write is checked on the card rows the server holds.

import { expect, test } from '../support/fixtures';
import type { Learner } from '../support/fixtures';
import { msg } from '../support/messages';
import { addCards } from '../support/study';

interface PulledCard {
	id: string;
	extra: { tags?: string[]; reset?: { at: string } };
}

async function pulledCards(learner: Learner, ws: number): Promise<PulledCard[]> {
	const page = await learner.api.get<{ collections: { cards: PulledCard[] } }>(
		`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${ws}`
	);
	return page.collections.cards;
}

async function tagged(learner: Learner, ws: number): Promise<string[]> {
	return (await pulledCards(learner, ws))
		.filter((c) => (c.extra.tags ?? []).includes('verbs'))
		.map((c) => c.id)
		.sort();
}

test('filters in the address, a saved filter, a bulk tag with undo, a reset and the card panel', async ({
	page,
	learner
}) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 },
		{ kind: 'vocab', written: '水' },
		{ kind: 'vocab', written: '私', reviewedDaysAgo: 2 }
	]);
	const ws = learner.workspaces.ja;
	const school = await learner.entryId('ja', '学校');

	await page.goto('/flashcards');
	await page.getByRole('searchbox', { name: msg('flashcards.list.search') }).press('Enter');
	await expect(page).toHaveURL(/\/flashcards\/cards$/);
	await expect(page.getByText(msg('flashcards.browse.count', { count: 3, shown: '3' }))).toBeVisible();

	// A filter goes to the address and is still there after a reload.
	await page.getByRole('checkbox', { name: msg('flashcards.browse.state.new'), exact: true }).check();
	await expect(page).toHaveURL(/state=new/);
	await expect(page.getByText(msg('flashcards.browse.count', { count: 3, shown: '1' }))).toBeVisible();
	await page.reload();
	await expect(page.getByRole('checkbox', { name: msg('flashcards.browse.state.new'), exact: true })).toBeChecked();
	await expect(page.getByText(msg('flashcards.browse.count', { count: 3, shown: '1' }))).toBeVisible();

	// Saved as a named filter in the workspace.
	await page.getByRole('button', { name: msg('flashcards.browse.saved.save') }).click();
	await page.getByLabel(msg('flashcards.browse.saved.name')).fill('New words');
	await page
		.getByRole('dialog')
		.getByRole('button', { name: msg('common.action.save') })
		.click();
	await expect
		// The row may not exist on the server yet (404 until the write lands): keep polling.
		.poll(async () =>
			learner.api
				.get<{ data: { filters: { name: string; query: string }[] } }>(`/api/rows/card-filters?workspace=${ws}`)
				.then((row) => row.data.filters)
				.catch(() => null)
		)
		.toEqual([expect.objectContaining({ name: 'New words', query: 'state=new' })]);

	// Every card tagged at once, then undone from the toast.
	await page.getByRole('button', { name: msg('flashcards.browse.filter.clear') }).click();
	await expect(page.getByText(msg('flashcards.browse.count', { count: 3, shown: '3' }))).toBeVisible();
	await page.getByLabel(msg('flashcards.browse.selectAll', { count: 3 })).check();
	await page.getByRole('button', { name: msg('flashcards.browse.bulk.addTag') }).click();
	await page.getByRole('dialog').getByLabel(msg('flashcards.browse.tag.label')).fill('verbs');
	await page
		.getByRole('dialog')
		.getByRole('button', { name: msg('flashcards.browse.tag.add') })
		.click();
	const toast = page.getByText(msg('flashcards.browse.done.tagged', { count: 3, tag: 'verbs' }));
	await expect(toast).toBeVisible();
	// The toast offers Undo for 10 s (UNDO_MS) unless the pointer rests on it; under load the server poll below can
	// take longer than that, so the pointer holds the toast open first.
	await toast.hover();
	await expect.poll(() => tagged(learner, ws)).toHaveLength(3);
	await page.getByRole('button', { name: msg('common.action.undo') }).click();
	await expect.poll(() => tagged(learner, ws)).toEqual([]);

	// A reset asks first, naming the count.
	await page.getByLabel(msg('flashcards.browse.selectAll', { count: 3 })).uncheck();
	await page.getByLabel(msg('flashcards.browse.selectRow', { word: '学校' })).check();
	await page.getByRole('button', { name: msg('flashcards.browse.bulk.reset') }).click();
	await expect(page.getByRole('dialog').getByText(msg('flashcards.browse.reset.text', { count: 1 }))).toBeVisible();
	await page
		.getByRole('dialog')
		.getByRole('button', { name: msg('flashcards.browse.reset.confirm', { count: 1 }) })
		.click();
	await expect
		.poll(async () => (await pulledCards(learner, ws)).find((c) => c.id === `c-vocab-${school}`)?.extra.reset)
		.toEqual(expect.objectContaining({ at: expect.any(String) }));

	// The card's panel: its own address, the review before the reset marked; Back closes it.
	await page.getByRole('button', { name: '学校', exact: true }).click();
	await expect(page).toHaveURL(new RegExp(`card=c-vocab-${school}`));
	const panel = page.getByRole('dialog', { name: '学校' });
	// Every review is one tap below the grade trail (#360 CardDetail board).
	await panel.locator('details.all summary').click();
	await expect(panel.getByText(msg('flashcards.browse.panel.beforeReset'))).toBeVisible();
	await page.goBack();
	await expect(panel).toBeHidden();
	await expect(page).not.toHaveURL(/card=/);

	// Cram these cards (#303): a practice session over exactly the selection.
	await page.getByLabel(msg('flashcards.browse.selectRow', { word: '学校' })).uncheck();
	await page.getByLabel(msg('flashcards.browse.selectRow', { word: '水' })).check();
	await page.getByLabel(msg('flashcards.browse.selectRow', { word: '私' })).check();
	await page.getByRole('button', { name: msg('flashcards.browse.bulk.cram') }).click();
	await expect(page).toHaveURL(/\/study\/session$/);
	await expect(page.getByText(msg('study.practice.cram'), { exact: true })).toBeVisible();
	await expect(page.getByText(msg('study.session.count', { position: 1, total: 2 }))).toBeVisible();
});

test('the search field follows Back and Forward', async ({ page, learner }) => {
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '水' }]);
	await page.goto('/flashcards/cards?q=%E6%B0%B4');
	const search = page.getByLabel(msg('flashcards.browse.search'));
	await expect(search).toHaveValue('水');
	await page.getByRole('link', { name: msg('flashcards.deck.back') }).click();
	await page.getByRole('searchbox', { name: msg('flashcards.list.search') }).press('Enter');
	await expect(page).toHaveURL(/\/flashcards\/cards$/);
	await expect(search).toHaveValue('');
	await page.goBack();
	await page.goBack();
	await expect(page).toHaveURL(/q=/);
	await expect(search).toHaveValue('水');
	await page.goForward();
	await page.goForward();
	await expect(search).toHaveValue('');
});
