// Flow: offline dictionaries, lookup and cards (#455). This spec's server also holds the sample dictionaries zh-mini
// and ja-mini (plugins/samples; no other spec sees them). The learner keeps one on the device; with the network off
// the search page answers from it ("Offline results"), the entry page shows its copy ("Offline copy"), the Reader
// popup matches the word on the device ("Offline match"), the word is added to a deck and studied, and back online the
// server holds the card once and its review once. Then the same at phone width with the bottom sheet.

import { cpSync, mkdirSync, mkdtempSync } from 'node:fs';
import { join } from 'node:path';
import type { BrowserContext, Page } from '@playwright/test';
import { test as base, expect, type Learner } from '../support/fixtures';
import { repoRoot } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			// Only the two sample dictionaries: the other samples (courses, level lists) are not this spec's.
			mkdirSync(workerInfo.project.outputDir, { recursive: true });
			const seed = mkdtempSync(join(workerInfo.project.outputDir, 'offline-dictionary-packs-'));
			for (const pack of ['zh-mini', 'ja-mini']) cpSync(join(repoRoot, 'plugins', 'samples', pack), join(seed, pack), { recursive: true });
			const server = await startServer(workerInfo.project.outputDir, `offline-dict-w${workerInfo.workerIndex}`, { seed });
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

/** Every page of the context opens in the workspace of `language`. */
async function useWorkspace(context: BrowserContext, learner: Learner, language: string): Promise<void> {
	await context.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces[language]);
}

/** Online: the worker takes control after a reload, then the app prepares for offline use (no cards yet). */
async function prepareOffline(page: Page): Promise<void> {
	await page.goto('/');
	await page.evaluate(async () => {
		await navigator.serviceWorker.ready;
	});
	await page.reload();
	await expect.poll(() => page.evaluate(() => navigator.serviceWorker.controller !== null)).toBe(true);
	await page.goto('/settings?tab=about');
	await expect(page.getByText(/Offline: ready - 0 cards saved/)).toBeVisible({ timeout: 30_000 });
}

/** Online: Settings → Dictionaries keeps `name` on this device, and the switch says it is kept. */
async function keepDictionary(page: Page, name: string): Promise<void> {
	await page.goto('/settings?tab=data');
	const keep = page.getByRole('switch', { name: new RegExp(name.replace(/[()]/g, '\\$&')) });
	await expect(keep).toBeVisible({ timeout: 30_000 });
	await expect(keep).toHaveAttribute('aria-checked', 'false');
	await keep.click();
	await expect(keep).toHaveAttribute('aria-checked', 'true');
	// The server builds the offline files at start; the download starts once they are ready.
	await expect(keep).toContainText(/Kept · /, { timeout: 60_000 });
}

/** The server's cards of `entryId` in the workspace, and its reviews of that card. */
async function serverState(learner: Learner, language: string, entryId: number): Promise<{ cards: string[]; reviews: number }> {
	const ws = learner.workspaces[language];
	const pull = await learner.api.get<{ collections: { cards: { id: string; deletedAt: string | null }[] } }>(
		`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${ws}`
	);
	const cardId = `c-vocab-${entryId}`;
	const reviews = (await learner.api.reviews(ws)).filter((r) => r.payload.cardId === cardId);
	return { cards: pull.collections.cards.filter((c) => c.id === cardId && c.deletedAt === null).map((c) => c.id), reviews: reviews.length };
}

test('offline: search, the entry, the Reader popup, add to a deck and study; back online the server holds each once', async ({ page, context, learner }) => {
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

	// The Reader popup matches the longest word on the device, and the word goes to a deck from there.
	await reader.bringToFront();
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

	test('the bottom sheet, search and the entry offline, without sideways scrolling; the card lands once', async ({ page, context, learner }) => {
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

		// A tap on 食 opens the sheet with the device's longest match.
		const box = await paragraph.boundingBox();
		expect(box, 'the paragraph is rendered').not.toBeNull();
		const at = await paragraph.evaluate((el) => {
			const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
			for (let node = walker.nextNode(); node; node = walker.nextNode()) {
				const i = (node as Text).data.indexOf('食');
				if (i < 0) continue;
				const range = document.createRange();
				range.setStart(node, i);
				range.setEnd(node, i + 1);
				const r = range.getBoundingClientRect();
				return { x: r.x + r.width / 2, y: r.y + r.height / 2 };
			}
			return null;
		});
		expect(at, '食 is in the paragraph').not.toBeNull();
		await paragraph.tap({ position: { x: at!.x - box!.x, y: at!.y - box!.y } });
		const sheet = page.getByRole('dialog', { name: /食べる/ });
		await expect(sheet).toBeVisible();
		await expect(sheet).toContainText('Offline match');
		await expect(sheet).toContainText('to eat');
		await expectNoSidewaysScroll(page, `/reader/book/${bookId}/0 offline with the sheet`);
		await sheet.getByRole('button', { name: 'Add to deck: 食べる' }).click();
		await expect(sheet.getByRole('button', { name: '食べる is in study' })).toBeVisible();

		await page.goto(`/search?q=${encodeURIComponent('食べる')}`);
		await expect(page.getByText('Offline results')).toBeVisible();
		await expect(page.getByRole('list', { name: 'Words' }).getByRole('link', { name: /^食べる/ })).toContainText('to eat');
		await expectNoSidewaysScroll(page, '/search offline');

		await page.goto(`/entry/${id}`);
		await expect(page.getByText('Offline copy')).toBeVisible();
		await expectNoSidewaysScroll(page, `/entry/${id} offline`);

		await context.setOffline(false);
		await expect(page.getByText('Everything saved offline is sent.')).toBeVisible();
		await expect.poll(() => serverState(learner, 'ja', id)).toEqual({ cards: [`c-vocab-${id}`], reviews: 0 });
	});
});
