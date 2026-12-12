// Read the sentence (#184), on a 360 px phone: a studied word's book
// sentence becomes a Read the sentence card from the reader's sheet; the
// session shows the sentence, then its meaning: Translate with AI (the
// server's fake provider, the learner's own key), the words not known yet
// with their readings and the source link; a word of the sentence opens the
// look-up sheet, which Escape (the Android back button's first step) closes
// without leaving the card. The grade is recorded as a `read` review. The
// entry page edits the translation by hand, which drops the AI mark.

import type { Page } from '@playwright/test';
import { expect, seedRandom, test, type Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { centreOf } from '../support/pointer';
import { addBook, addCards } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const SENTENCE = '私は水を飲みます。';

async function readCards(
	learner: Learner
): Promise<{ id: string; entryId: number; sentenceId: number | null; deletedAt: string | null }[]> {
	const page = await learner.api.get<{
		collections: {
			cards: { id: string; kind: string; entryId: number; sentenceId: number | null; deletedAt: string | null }[];
		};
	}>(`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${learner.workspaces.ja}`);
	return page.collections.cards.filter((c) => c.kind === 'read' && c.deletedAt === null);
}

async function tapIn(page: Page, text: string, word: string): Promise<void> {
	const at = await centreOf(page.getByText(text, { exact: true }), word);
	await page.touchscreen.tap(at.x, at.y);
}

test('a book sentence becomes a Read the sentence card, studied with its AI translation and its new words', async ({
	page,
	learner
}) => {
	// 水 is in study (reviewed, not due today): the session has only the new read card.
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '水', reviewedDaysAgo: 3 }]);
	const entryId = await learner.entryId('ja', '水');
	const bookId = await addBook(learner, 'ja', '水の本', [SENTENCE]);
	await learner.api.call('PUT', '/api/ai/keys/anthropic', { key: 'sk-fake-good-key-e2e184' });
	await seedRandom(page, 184);

	await page.goto(`/reader/book/${bookId}/0`);
	await expect(page.getByText(SENTENCE)).toBeVisible();
	await tapIn(page, SENTENCE, '水');
	const sheet = page.getByRole('dialog', { name: /水/ });
	await expect(sheet.getByRole('button', { name: '水 is in study' })).toBeVisible();
	const make = sheet.getByRole('button', { name: 'Make a Read the sentence card of the sentence with 水' });
	await expect(make).toBeVisible();
	await expectNoSidewaysScroll(page, 'the reader sheet with Reading card');
	await make.click();
	await expect(sheet.getByText('Sentence saved as a Read the sentence card.')).toBeVisible();
	await expect.poll(async () => (await readCards(learner)).map((c) => c.entryId)).toEqual([entryId]);

	await page.goto('/study');
	await page
		.getByRole('dialog', { name: 'Study' })
		.getByRole('button', { name: /^Start · / })
		.click();
	await expect(page).toHaveURL(/\/study\/session$/);
	const card = page.getByRole('article', { name: /^Read the sentence card/ });
	await expect(card.getByText(SENTENCE, { exact: true })).toBeVisible();
	await expect(card.getByText('No translation yet.')).toHaveCount(0);
	await expectNoSidewaysScroll(page, 'the Read the sentence card, front');

	await page.getByRole('button', { name: 'Show meaning' }).click();
	await expect(card.getByText('No translation yet.')).toBeVisible();
	const words = card.getByRole('region', { name: 'Words you are still learning' });
	await expect(words.getByText('水', { exact: true })).toBeVisible();
	await expect(card.getByRole('link', { name: 'From 水の本, chapter 1' })).toBeVisible();

	await card.getByRole('button', { name: 'Translate with AI' }).click();
	await expect(card.getByText(/^A fake translation \(\d+ characters\)\.$/)).toBeVisible();
	await expect(card.getByText('Translated by AI')).toBeVisible();
	await expectNoSidewaysScroll(page, 'the Read the sentence card, back');

	// A word of the sentence opens the look-up sheet; Escape (the back button's first step) closes it, the card stays.
	await tapIn(page, SENTENCE, '飲');
	const lookup = page.getByRole('dialog', { name: /飲/ });
	await expect(lookup).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(lookup).toBeHidden();
	await expect(page).toHaveURL(/\/study\/session$/);

	const before = (await learner.api.reviews(learner.workspaces.ja)).length;
	await page.getByRole('button', { name: /^Good\b/ }).click();
	await expect.poll(async () => (await learner.api.reviews(learner.workspaces.ja)).length - before).toBe(1);
	const review = (await learner.api.reviews(learner.workspaces.ja)).at(-1)!;
	expect(review.payload).toMatchObject({ cardId: (await readCards(learner))[0].id, mode: 'read', grade: 3 });

	// The entry page: the AI translation is marked; typing one replaces it and drops the mark.
	await page.goto(`/entry/${entryId}`);
	await expect(page.getByText('Translated by AI')).toBeVisible();
	await page.getByRole('button', { name: 'Edit translation' }).click();
	await page.getByLabel('Translation').fill('I drink water.');
	await expectNoSidewaysScroll(page, 'the entry page with the translation editor');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('I drink water.', { exact: true })).toBeVisible();
	await expect(page.getByText('Translated by AI')).toHaveCount(0);
	const entry = await learner.api.get<{
		sentences: { hanzi: string; translation: string; translationAi?: unknown }[];
	}>(`/api/entries/${entryId}`);
	expect(entry.sentences.find((s) => s.hanzi === SENTENCE)).toMatchObject({ translation: 'I drink water.' });
	expect(entry.sentences.find((s) => s.hanzi === SENTENCE)?.translationAi ?? null).toBeNull();
});
