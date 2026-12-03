// Ratings and comments on shared decks (#336) on a phone: the learner publishes their General deck; another learner
// imports it, rates it and comments; the learner sees the rating and replies. Fresh accounts; the server is shared by
// the specs. Not run on the builder's machine (owner rule): CI runs it.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { Api } from '../support/api';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';
import { addCards } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('an importer rates and comments on a shared deck; its author replies', async ({ page, browser, baseURL, admin, learner }) => {
	const tag = randomBytes(3).toString('hex');
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '水' }]);
	const published = await learner.api.post<{ deck: { id: number } }>('/api/shared-decks', {
		workspaceId: learner.workspaces.ja,
		deckId: 'general',
		name: `Water ${tag}`,
		licence: 'CC-BY-4.0',
		author: learner.username
	});
	const id = published.deck.id;

	// Rin imports it (the server records the import), then rates and comments on the deck's page.
	const username = `rin-${tag}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username, password });
	const login = await fetch(`${baseURL}/api/auth/login`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ username, password }) });
	const rin = new Api(baseURL!, ((await login.json()) as { token: string }).token);
	await rin.post('/api/workspaces', { language: 'ja', name: '日本語' });
	await rin.post(`/api/shared-decks/${id}/import`);
	const ctx = await browser.newContext({
		viewport: PHONE,
		hasTouch: true,
		isMobile: true,
		storageState: { cookies: [], origins: [{ origin: baseURL!, localStorage: [{ name: 'qinqin.token', value: rin.token }] }] }
	});
	const rinPage = await ctx.newPage();
	await rinPage.goto(`/flashcards/shared/${id}`);
	const stars = rinPage.getByRole('group', { name: msg('flashcards.shared.rating.yours') });
	await stars.getByRole('button', { name: msg('flashcards.shared.rating.star', { count: 4 }) }).click();
	await expect(rinPage.getByText(msg('flashcards.shared.rating.count', { count: 1 }), { exact: false })).toBeVisible();
	const text = `Clear and short ${tag}`;
	await rinPage.getByRole('button', { name: msg('flashcards.shared.comments.write') }).click();
	const box = rinPage.getByRole('textbox', { name: msg('flashcards.shared.comments.label') });
	await box.fill(text);
	// Close the on-screen keyboard first, as a phone user does: with the field focused the bottom bar steps aside
	// (lib/frame/keyboard.ts), and a click's mousedown blurs the field, so the bar comes back between mousedown and
	// mouseup over a Post button low on the screen and swallows the click (CI at 08b0c3d5).
	await box.blur();
	await rinPage.getByRole('button', { name: msg('flashcards.shared.comments.post') }).click();
	await expect(rinPage.getByText(text)).toBeVisible();
	await expectNoSidewaysScroll(rinPage, 'a shared deck with ratings and comments');
	await ctx.close();

	// The author sees the rating and replies; the list sorts by rating.
	await page.goto(`/flashcards/shared/${id}`);
	await expect(page.getByText(msg('flashcards.shared.rating.summary', { average: 4 }), { exact: false })).toBeVisible();
	await expect(page.getByText(text)).toBeVisible();
	await page.getByRole('button', { name: msg('flashcards.shared.comments.reply') }).click();
	const reply = page.getByRole('textbox', { name: msg('flashcards.shared.comments.replyLabel') });
	await reply.fill('Thank you');
	await reply.blur(); // the keyboard closes first (see above)
	await page.getByRole('button', { name: msg('flashcards.shared.comments.post') }).click();
	await expect(page.getByText('Thank you')).toBeVisible();
	await expectNoSidewaysScroll(page, 'the author view of a shared deck');
	await page.goto('/flashcards/shared');
	await page.getByLabel(msg('flashcards.shared.sort.label')).selectOption('rating');
	await expect(page.getByRole('link', { name: `Water ${tag}` })).toBeVisible();
});
