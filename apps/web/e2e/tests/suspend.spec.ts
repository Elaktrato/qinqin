// Flow: suspending cards (#302, docs/contracts/study/suspend.json). In a session Suspend (or S) takes the card out
// and Back (Z) undoes it with Unsuspend; the entry page suspends the word; the decks list counts it apart; the card
// manager suspends and unsuspends a selection. Each step checks the card row the server holds: `extra.suspended`.

import { expect, test } from '../support/fixtures';
import type { Learner } from '../support/fixtures';
import { msg } from '../support/messages';
import { addCards } from '../support/study';

interface PulledCard {
	id: string;
	extra: { suspended?: { at: string; reason: string } };
}

/** The workspace's card rows as the next pull round ships them. */
async function pulledCards(learner: Learner, ws: number): Promise<PulledCard[]> {
	const page = await learner.api.get<{ collections: { cards: PulledCard[] } }>(
		`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${ws}`
	);
	return page.collections.cards;
}

async function suspendedIds(learner: Learner, ws: number): Promise<string[]> {
	return (await pulledCards(learner, ws)).filter((card) => card.extra.suspended !== undefined).map((card) => card.id).sort();
}

test('suspend a card in a session, then undo it from Back', async ({ page, learner }) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '私' },
		{ kind: 'vocab', written: '水' }
	]);
	const ws = learner.workspaces.ja;

	await page.goto('/study');
	await page.getByRole('dialog', { name: msg('study.modal.title') }).getByRole('button', { name: msg('study.summary.start') }).click();
	await expect(page).toHaveURL(/\/study\/session$/);
	const suspend = page.getByRole('button', { name: msg('study.session.suspendLabel') });
	await expect(suspend).toBeEnabled();
	await expect(page.getByText(msg('study.session.count', { position: 1, total: 2 }))).toBeVisible();

	await page.keyboard.press('s');
	await expect(page.getByText(msg('study.session.suspendedNote', { key: 'Z' }))).toBeAttached();
	// The next card is on screen, and the session holds one card now.
	await expect(page.getByText(msg('study.session.count', { position: 1, total: 1 }))).toBeVisible();
	await expect.poll(async () => (await suspendedIds(learner, ws)).length).toBe(1);
	const [suspendedId] = await suspendedIds(learner, ws);
	const row = (await pulledCards(learner, ws)).find((card) => card.id === suspendedId);
	expect(row?.extra.suspended?.reason).toBe('manual');

	// Back shows the suspended card with Unsuspend in place of the grades.
	await page.keyboard.press('z');
	await expect(page.getByText(msg('study.session.suspendedChip'), { exact: true })).toBeVisible();
	await page.getByRole('button', { name: msg('study.session.unsuspend') }).click();
	await expect(page.getByText(msg('study.session.unsuspendedNote'))).toBeAttached();
	await expect.poll(() => suspendedIds(learner, ws)).toEqual([]);
	// It comes again after the current card.
	await expect(page.getByText(msg('study.session.count', { position: 1, total: 2 }))).toBeVisible();
});

test('the entry page suspends a word, the decks list counts it, the card manager brings it back', async ({ page, learner }) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 },
		{ kind: 'vocab', written: '水' }
	]);
	const ws = learner.workspaces.ja;
	const entry = await learner.entryId('ja', '学校');

	await page.goto(`/entry/${entry}`);
	await page.getByRole('button', { name: msg('entry.study.suspendLabel') }).click();
	await expect(page.getByText(msg('entry.study.suspended'), { exact: true })).toBeVisible();
	await expect(page.getByRole('button', { name: msg('entry.study.unsuspend') })).toBeVisible();
	await expect.poll(() => suspendedIds(learner, ws)).toEqual([`c-vocab-${entry}`]);

	await page.goto('/flashcards');
	await expect(page.getByText(msg('flashcards.deck.suspendedCount', { count: 1 })).first()).toBeVisible();

	// The card manager: the Suspended filter lists the word; Unsuspend brings it back, undoable from the toast.
	await page.goto('/study/advanced');
	await page.getByText(msg('entry.cards.title', { count: 2 })).click();
	await page.getByLabel(msg('entry.cards.show')).selectOption(':suspended');
	await page.getByLabel(msg('entry.cards.selectAll', { count: 1 })).check();
	await page.getByRole('button', { name: msg('entry.cards.unsuspend'), exact: true }).click();
	await expect(page.getByText(msg('study.actions.unsuspended', { count: 1 }))).toBeVisible();
	await expect.poll(() => suspendedIds(learner, ws)).toEqual([]);
	await page.getByRole('button', { name: msg('common.action.undo') }).click();
	await expect.poll(() => suspendedIds(learner, ws)).toEqual([`c-vocab-${entry}`]);
});
