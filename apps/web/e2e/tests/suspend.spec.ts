// Flow: suspending cards (#302, docs/contracts/study/suspend.json). In a session S (or the card menu, #359) takes the card out
// and Back (Z) undoes it with Unsuspend; the entry page suspends the word; the deck page counts it apart; the card
// browser (#305) unsuspends a selection. Each step checks the card row the server holds: `extra.suspended`.

import { expect, test } from '../support/fixtures';
import type { Learner } from '../support/fixtures';
import { msg, startButton } from '../support/messages';
import { addCards } from '../support/study';

interface PulledCard {
	id: string;
	extra: { suspended?: { at: string; reason: string }; buried?: { day: string } };
}

/** The workspace's card rows as the next pull round ships them. */
async function pulledCards(learner: Learner, ws: number): Promise<PulledCard[]> {
	const page = await learner.api.get<{ collections: { cards: PulledCard[] } }>(
		`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${ws}`
	);
	return page.collections.cards;
}

async function suspendedIds(learner: Learner, ws: number): Promise<string[]> {
	return (await pulledCards(learner, ws))
		.filter((card) => card.extra.suspended !== undefined)
		.map((card) => card.id)
		.sort();
}

test('suspend a card in a session, then undo it from Back', async ({ page, learner }) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '私' },
		{ kind: 'vocab', written: '水' }
	]);
	const ws = learner.workspaces.ja;

	await page.goto('/study');
	await page
		.getByRole('dialog', { name: msg('study.start.title') })
		.getByRole('button', { name: startButton() })
		.click();
	await expect(page).toHaveURL(/\/study\/session$/);
	await expect(page.getByRole('button', { name: msg('study.menu.open') })).toBeEnabled();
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

test('the entry page suspends a word, the deck page counts it, the card browser brings it back', async ({
	page,
	learner
}) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 },
		{ kind: 'vocab', written: '水' }
	]);
	const ws = learner.workspaces.ja;
	const entry = await learner.entryId('ja', '学校');

	await page.goto(`/entry/${entry}`);
	await page.getByRole('button', { name: msg('entry.study.suspendLabel') }).click();
	await expect(page.getByText(msg('entry.study.suspended'), { exact: true })).toBeVisible();
	await expect(page.getByRole('button', { name: msg('entry.study.suspendLabel') })).toHaveAttribute(
		'aria-pressed',
		'true'
	);
	await expect.poll(() => suspendedIds(learner, ws)).toEqual([`c-vocab-${entry}`]);

	// The deck's own page counts it (#360: the deck list shows what is due only).
	await page.goto('/flashcards/deck/general');
	await expect(page.getByText(msg('flashcards.deck.suspendedCount', { count: 1 })).first()).toBeVisible();

	// The card browser (#305): the Suspended filter lists the card; Unsuspend brings it back, undoable from the toast.
	await page.goto('/flashcards/cards?state=suspended');
	await page.getByLabel(msg('flashcards.browse.selectAll', { count: 1 })).check();
	await page.getByRole('button', { name: msg('entry.cards.unsuspend'), exact: true }).click();
	await expect(page.getByText(msg('flashcards.browse.done.unsuspended', { count: 1 }))).toBeVisible();
	await expect.poll(() => suspendedIds(learner, ws)).toEqual([]);
	await page.getByRole('button', { name: msg('common.action.undo') }).click();
	await expect.poll(() => suspendedIds(learner, ws)).toEqual([`c-vocab-${entry}`]);
});

test('the card menu: Not today buries the card until tomorrow, Undo brings it back (#359)', async ({
	page,
	learner
}) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '私' },
		{ kind: 'vocab', written: '水' }
	]);
	const ws = learner.workspaces.ja;
	const buriedIds = async () =>
		(await pulledCards(learner, ws)).filter((card) => card.extra.buried !== undefined).map((card) => card.id);

	await page.goto('/study');
	await page
		.getByRole('dialog', { name: msg('study.start.title') })
		.getByRole('button', { name: startButton() })
		.click();
	await expect(page.getByText(msg('study.session.count', { position: 1, total: 2 }))).toBeVisible();

	// The options button opens the menu as a sheet; a new card offers no Undo.
	await page.getByRole('button', { name: msg('study.menu.open') }).click();
	const menu = page.getByRole('dialog');
	await expect(menu.getByRole('button', { name: new RegExp(`^${msg('study.menu.undo')}`) })).toHaveCount(0);
	await expect(menu.getByRole('link', { name: new RegExp(`^${msg('study.menu.entry')}`) })).toBeVisible();
	await menu.getByRole('button', { name: new RegExp(`^${msg('study.menu.bury')}`) }).click();
	await expect(page.getByText(msg('study.session.count', { position: 1, total: 1 }))).toBeVisible();
	await expect.poll(async () => (await buriedIds()).length).toBe(1);

	// Undo on the strip: the card is unburied and back in the session.
	await page.getByRole('button', { name: msg('common.action.undo') }).click();
	await expect.poll(async () => (await buriedIds()).length).toBe(0);
	await expect(page.getByText(msg('study.session.count', { position: 1, total: 2 }))).toBeVisible();
});
