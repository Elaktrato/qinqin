// Flow: leeches (#66, docs/contracts/study/leeches.json). A card with 7 lapses gets its eighth in a session: the
// card is tagged `leech` and marked, the session says so and its summary links to the Leeches view of the card
// browser; Settings → Study → Leeches changes the policy (the user-global row `leech-policy`), and a session start
// applies a lowered threshold to cards that already have that many lapses.

import { expect, test } from '../support/fixtures';
import type { Learner } from '../support/fixtures';
import { ulid } from '../support/api';
import { msg, startButton } from '../support/messages';
import { addCards } from '../support/study';

const DAY = 86_400_000;

interface PulledCard {
	id: string;
	extra: { tags?: string[]; leech?: { at: string; lapses: number }; suspended?: { at: string; reason: string } };
}

async function pulledCard(learner: Learner, ws: number, id: string): Promise<PulledCard | undefined> {
	const page = await learner.api.get<{ collections: { cards: PulledCard[] } }>(
		`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${ws}`
	);
	return page.collections.cards.find((card) => card.id === id);
}

/** A first review (Good) 30 days ago, then `lapses` Again grades a day apart: the card is due now. */
async function forget(learner: Learner, language: string, written: string, lapses: number): Promise<string> {
	const ws = learner.workspaces[language];
	const id = `c-vocab-${await learner.entryId(language, written)}`;
	const start = Date.now() - 30 * DAY;
	const events = Array.from({ length: lapses + 1 }, (_, i) => {
		const ts = start + i * DAY;
		return {
			id: ulid(ts),
			workspaceId: ws,
			device: 'e2e',
			ts: new Date(ts).toISOString(),
			type: 'review',
			payload: { cardId: id, mode: 'vocab', grade: i === 0 ? 3 : 1 }
		};
	});
	await learner.api.post('/api/sync/push', { events });
	return id;
}

test('the eighth lapse makes a leech: tagged, said in the session, listed in the Leeches view', async ({
	page,
	learner
}) => {
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '水' }]);
	const ws = learner.workspaces.ja;
	const id = await forget(learner, 'ja', '水', 7);

	await page.goto('/study');
	await page
		.getByRole('dialog', { name: msg('study.start.title') })
		.getByRole('button', { name: startButton() })
		.click();
	await expect(page).toHaveURL(/\/study\/session$/);
	// Seven lapses: not a leech yet.
	expect((await pulledCard(learner, ws, id))?.extra.tags).toBeUndefined();

	await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
	await page.getByRole('button', { name: new RegExp(`^${msg('study.grade.again')}[,、，]`) }).click();
	await expect(page.locator('[data-leech-note]')).toHaveText(msg('study.session.leech.tagged', { count: 8 }));
	await expect.poll(async () => (await pulledCard(learner, ws, id))?.extra.tags).toEqual(['leech']);
	const row = await pulledCard(learner, ws, id);
	expect(row?.extra.leech?.lapses).toBe(8);
	expect(row?.extra.suspended).toBeUndefined();

	// The Leeches view: the built-in saved filter.
	await page.goto('/flashcards/cards');
	// The saved filters are a radio list in the filters (#360 CardFilters board).
	await page.getByRole('radio', { name: msg('flashcards.browse.saved.leeches') }).click();
	await expect(page).toHaveURL(/[?&]leech=1/);
	await expect(page.getByText(msg('flashcards.browse.count', { count: 1, shown: '1' }))).toBeVisible();
});

test('Settings → Leeches: a lowered threshold with suspend applies at the next session start', async ({
	page,
	learner
}) => {
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '水' }]);
	const ws = learner.workspaces.ja;
	const id = await forget(learner, 'ja', '水', 4);

	await page.goto('/settings?tab=scheduling');
	const section = page.locator('[data-leech-settings]');
	await section.getByLabel(msg('settings.leeches.threshold')).selectOption('4');
	await expect(section.getByRole('status')).toHaveText(msg('settings.leeches.saved'));
	await section.getByLabel(msg('settings.leeches.action')).selectOption('suspend');
	// Stored, and in a pull round (a round ships rows of the seconds before it): the next page load reads it.
	await expect
		.poll(async () => {
			const pulled = await learner.api.get<{
				collections: { rows: { key: string; workspaceId: number | null; data: unknown }[] };
			}>(`/api/sync/pull?v=2&collections=rows&limit=2000&workspace=${ws}`);
			return pulled.collections.rows.find((r) => r.key === 'leech-policy' && r.workspaceId === null)?.data;
		})
		.toMatchObject({ version: 1, threshold: 4, action: 'suspend' });

	// The session start suspends the card as a leech before planning: nothing is left to study.
	await page.goto('/study');
	await page
		.getByRole('dialog', { name: msg('study.start.title') })
		.getByRole('button', { name: startButton() })
		.click();
	await expect.poll(async () => (await pulledCard(learner, ws, id))?.extra.suspended?.reason).toBe('leech');
	const row = await pulledCard(learner, ws, id);
	expect(row?.extra.tags).toEqual(['leech']);
	expect(row?.extra.leech?.lapses).toBe(4);
});
