// Dictation cards (#229), on a 360 px phone: a deck switches Dictation on; the session's dictation card plays the word
// (a stand-in device voice: the test browser has none), shows its meaning but never the word, and the learner types
// it. Right is Good; the kana alone is "heard right", Hard; replays beyond the three free ones count as hints, Alt+P
// replays from the field and Slower plays at 0.75×. Without a voice the card says why and Skip records nothing.

import type { Page } from '@playwright/test';
import { expect, seedRandom, test, type Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addCards } from '../support/study';
import { fakeVoice, spoken } from '../support/voice';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

async function dictationSetup(learner: Learner, page: Page): Promise<void> {
	// 水 is in study (reviewed, not due today); its dictation card is new, and General switches Dictation on.
	await addCards(
		learner,
		'ja',
		[
			{ kind: 'vocab', written: '水', reviewedDaysAgo: 3 },
			{ kind: 'dictation', written: '水' }
		],
		['dictation']
	);
	await seedRandom(page, 229);
}

async function start(page: Page): Promise<void> {
	await page.goto('/study');
	const modal = page.getByRole('dialog', { name: 'Study' });
	await expect(modal.getByRole('switch', { name: /^Dictation/ })).toBeChecked();
	await modal.getByRole('button', { name: /^Start · / }).click();
	await expect(page).toHaveURL(/\/study\/session$/);
}

test('a dictation card plays the word, takes the typed word and records a dictation review', async ({
	page,
	learner
}) => {
	await fakeVoice(page, true);
	await dictationSetup(learner, page);
	const ws = learner.workspaces.ja;
	const before = (await learner.api.reviews(ws)).length;
	await start(page);

	const card = page.getByRole('article', { name: /^Listen and type card/ });
	const field = card.getByRole('textbox', { name: 'Type what you hear' });
	await expect(field).toBeFocused();
	// It played once on its own, at the normal rate: the kana reading.
	await expect.poll(() => spoken(page)).toEqual([{ text: 'みず', rate: 1 }]);
	// The meaning is the context; the word is not shown.
	await expect(card.getByText('water').first()).toBeVisible();
	await expect(card.getByText('水', { exact: true })).toHaveCount(0);
	await expectNoSidewaysScroll(page, 'the dictation card, front');

	// Slower plays at 0.75×.
	await card.getByRole('button', { name: 'Slower' }).click();
	await expect.poll(async () => (await spoken(page)).at(-1)).toEqual({ text: 'みず', rate: 0.75 });

	await field.fill('水');
	await field.press('Enter');
	await expect(card.getByTestId('dictation-verdict')).toContainText('Correct!');
	await expectNoSidewaysScroll(page, 'the dictation card, answer');
	await page.getByRole('button', { name: /^Good\b/ }).click();
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(1);
	const review = (await learner.api.reviews(ws)).at(-1)!;
	expect(review.payload).toMatchObject({
		cardId: `c-dictation-${await learner.entryId('ja', '水')}`,
		mode: 'dictation',
		grade: 3
	});
});

test('replays beyond the free ones are hints, and the kana alone is heard right', async ({ page, learner }) => {
	await fakeVoice(page, true);
	await dictationSetup(learner, page);
	const ws = learner.workspaces.ja;
	const before = (await learner.api.reviews(ws)).length;
	await start(page);

	const card = page.getByRole('article', { name: /^Listen and type card/ });
	const field = card.getByRole('textbox', { name: 'Type what you hear' });
	await expect.poll(async () => (await spoken(page)).length).toBe(1);
	await expect(card.getByTestId('dictation-replays')).toContainText('3 free replays left');
	// Alt+P replays from the field (P alone is a letter there): three free, the fourth is a hint.
	for (let i = 0; i < 4; i++) await field.press('Alt+KeyP');
	await expect.poll(async () => (await spoken(page)).length).toBe(5);
	await expect(field).toHaveValue('');
	await expect(card.getByTestId('dictation-replays')).toContainText('Each further replay counts as a hint.');

	await field.fill('みず');
	await field.press('Enter');
	await expect(card.getByTestId('dictation-verdict')).toContainText('You heard it right');
	await expect(card.getByTestId('dictation-marks')).toBeVisible();
	await page.getByRole('button', { name: /^Hard\b/ }).click();
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(1);
	const review = (await learner.api.reviews(ws)).at(-1)!;
	expect(review.payload).toMatchObject({ mode: 'dictation', grade: 2 });
	expect(review.payload.meta).toMatchObject({ hints: 1 });
});

test('without a voice the dictation card says why, and Skip records nothing', async ({ page, learner }) => {
	await fakeVoice(page, false);
	await dictationSetup(learner, page);
	const ws = learner.workspaces.ja;
	const before = (await learner.api.reviews(ws)).length;
	await start(page);

	const card = page.getByRole('article', { name: /^Listen and type card/ });
	const status = card.getByRole('status').filter({ hasText: 'No sound for this word on this device' });
	await expect(status).toBeVisible();
	await expect(card.getByRole('textbox')).toHaveCount(0);
	await expectNoSidewaysScroll(page, 'the dictation card without a sound');
	await card.getByRole('button', { name: 'Skip for now' }).click();
	await expect(page.getByText('Skipped for now. The card stays due.')).toBeAttached();
	await expect(card).toHaveCount(0);
	expect((await learner.api.reviews(ws)).length).toBe(before);
});
