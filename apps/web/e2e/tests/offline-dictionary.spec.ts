// Flow: offline dictionaries, lookup and cards (#455). This spec's server also holds the sample dictionaries zh-mini
// and ja-mini (plugins/samples; no other spec sees them). The learner keeps one on the device; with the network off
// the search page answers from it ("Offline results"), the entry page shows its copy ("Offline copy"), the Reader
// popup matches the word on the device ("Offline match"), the word is added to a deck and studied, and back online the
// server holds the card once and its review once. Then the same at phone width with the bottom sheet.

import { test as base, expect, type Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { keepDictionary, prepareOffline, startOfflineDictionaryServer, useWorkspace } from '../support/offline';
import { pointAt, tapAt } from '../support/pointer';
import type { RunningServer } from '../support/server';
import { addBook } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startOfflineDictionaryServer(workerInfo, `offline-dict-w${workerInfo.workerIndex}`);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

/** The server's cards of `entryId` in the workspace, and its reviews of that card. */
async function serverState(
	learner: Learner,
	language: string,
	entryId: number
): Promise<{ cards: string[]; reviews: number }> {
	const ws = learner.workspaces[language];
	const pull = await learner.api.get<{ collections: { cards: { id: string; deletedAt: string | null }[] } }>(
		`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${ws}`
	);
	const cardId = `c-vocab-${entryId}`;
	const reviews = (await learner.api.reviews(ws)).filter((r) => r.payload.cardId === cardId);
	return {
		cards: pull.collections.cards.filter((c) => c.id === cardId && c.deletedAt === null).map((c) => c.id),
		reviews: reviews.length
	};
}

test('offline: search, the entry, the Reader popup, add to a deck and study; back online the server holds each once', async ({
	page,
	context,
	learner
}) => {
	await useWorkspace(context, learner, 'zh');
	const id = await learner.entryId('zh', '银行');
	const bookId = await addBook(learner, 'zh', '银行的书', ['谢谢你。我去银行。']);
	await prepareOffline(page);
	await keepDictionary(page, 'Mandarin mini dictionary (sample)');
	await expect(page.getByTestId('offline-none')).toHaveCount(0);

	// The book is not kept offline: a second tab opens its chapter while the server is still reachable.
	const reader = await context.newPage();
	await reader.goto(`/reader/book/${bookId}/0`);
	const paragraph = reader.getByText('谢谢你。我去银行。');
	await expect(paragraph).toBeVisible();

	await context.setOffline(true);

	// Search answers from the kept dictionary and says so.
	await page.goto(`/search?q=${encodeURIComponent('银行')}`);
	await expect(page.getByText('Offline results')).toBeVisible();
	const results = page.getByRole('list', { name: 'Words' });
	await expect(results.getByRole('link', { name: /^银行/ })).toContainText('bank');

	// The entry page shows the device's copy and what only the server has.
	await page.goto(`/entry/${id}`);
	await expect(page.getByRole('heading', { name: '银行', exact: true })).toBeVisible();
	await expect(page.getByText('Offline copy')).toBeVisible();
	await expect(page.getByText(/Example sentences, levels, notes and recordings need a connection/)).toBeVisible();
	// The note and the stroke order say calmly that they need a connection, not an error (no stroke file is kept: this
	// server has no strokes pack), and the frame's note stays "You’re offline" after answers from the saved copy.
	await expect(page.getByText('Your note needs a connection.')).toBeVisible();
	await expect(page.getByText('Your note could not be loaded.')).toHaveCount(0);
	await expect(page.getByText('Stroke order needs a connection.')).toBeVisible();
	await expect(page.locator('[data-offline-note]')).toContainText('You’re offline');

	// The Reader popup matches the longest word on the device, and the word goes to a deck from there.
	await reader.bringToFront();
	// The tab was in the background when the connection went: its offline note can still be on its way, and it moves
	// the text down. Point only once it shows, so the pointer lands on the word.
	await expect(reader.locator('[data-offline-note]')).toContainText('You’re offline');
	await pointAt(reader, paragraph, '银');
	const popup = reader.getByRole('dialog', { name: /银行/ });
	await expect(popup).toBeVisible();
	await expect(popup).toContainText('Offline match');
	await expect(popup).toContainText('bank');
	await popup.getByRole('button', { name: 'Add to deck: 银行' }).click();
	await expect(popup.getByRole('button', { name: '银行 is in study' })).toBeVisible();
	await reader.close();

	// The card waits on the device; nothing reached the server.
	await page.goto('/study');
	await expect(page.locator('[data-offline-note]')).toContainText(/1 new card waiting to be sent/);
	expect(await serverState(learner, 'zh', id)).toEqual({ cards: [], reviews: 0 });

	// Studied offline the same day.
	const modal = page.getByRole('dialog', { name: 'Study' });
	await modal.getByRole('button', { name: /^Start · / }).click();
	const card = page.getByRole('article', { name: 'Recognise card' });
	await expect(card).toContainText('银行');
	await page.getByRole('button', { name: 'Show answer' }).click();
	await expect(card).toContainText('bank');
	await page.getByRole('button', { name: /^Good\b/ }).click();
	await expect(page.getByText('Done for now')).toBeVisible();
	await expect(page.locator('[data-offline-note]')).toContainText(/1 review and 1 new card waiting to be sent/);

	// Back online: everything is sent, the card once and its review once.
	await context.setOffline(false);
	await expect(page.getByText('Everything saved offline is sent.')).toBeVisible();
	await expect.poll(() => serverState(learner, 'zh', id)).toEqual({ cards: [`c-vocab-${id}`], reviews: 1 });
	// A reload sends nothing twice.
	await page.goto('/study');
	await expect(page.getByRole('dialog', { name: 'Study' })).toBeVisible();
	expect(await serverState(learner, 'zh', id)).toEqual({ cards: [`c-vocab-${id}`], reviews: 1 });
});

test.describe('at phone width', () => {
	test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

	test('the bottom sheet, search and the entry offline, without sideways scrolling; the card lands once', async ({
		page,
		context,
		learner
	}) => {
		await useWorkspace(context, learner, 'ja');
		const id = await learner.entryId('ja', '食べる');
		const bookId = await addBook(learner, 'ja', 'パンの本', ['私はパンを食べる。']);
		await prepareOffline(page);
		await keepDictionary(page, 'Japanese mini dictionary (sample)');
		await expectNoSidewaysScroll(page, '/settings?tab=data with a kept dictionary');
		await page.goto('/settings?tab=about');
		await expect(page.getByTestId('offline-device')).toContainText('1 dictionary');
		await expectNoSidewaysScroll(page, '/settings?tab=about, On this device');

		// The chapter is open before the connection goes.
		await page.goto(`/reader/book/${bookId}/0`);
		const paragraph = page.getByText('私はパンを食べる。');
		await expect(paragraph).toBeVisible();
		await context.setOffline(true);
		// The offline note moves the text down: tap once it shows.
		await expect(page.locator('[data-offline-note]')).toContainText('You’re offline');

		// A tap on 食 opens the sheet with the device's longest match.
		await tapAt(paragraph, '食');
		const sheet = page.getByRole('dialog', { name: /食べる/ });
		await expect(sheet).toBeVisible();
		await expect(sheet).toContainText('Offline match');
		await expect(sheet).toContainText('to eat');
		await expectNoSidewaysScroll(page, `/reader/book/${bookId}/0 offline with the sheet`);
		await sheet.getByRole('button', { name: 'Add to deck: 食べる' }).click();
		await expect(sheet.getByRole('button', { name: '食べる is in study' })).toBeVisible();

		await page.goto(`/search?q=${encodeURIComponent('食べる')}`);
		await expect(page.getByText('Offline results')).toBeVisible();
		await expect(page.getByRole('list', { name: 'Words' }).getByRole('link', { name: /^食べる/ })).toContainText(
			'to eat'
		);
		await expectNoSidewaysScroll(page, '/search offline');

		await page.goto(`/entry/${id}`);
		await expect(page.getByText('Offline copy')).toBeVisible();
		await expectNoSidewaysScroll(page, `/entry/${id} offline`);

		await context.setOffline(false);
		await expect(page.getByText('Everything saved offline is sent.')).toBeVisible();
		await expect.poll(() => serverState(learner, 'ja', id)).toEqual({ cards: [`c-vocab-${id}`], reviews: 0 });
	});
});
