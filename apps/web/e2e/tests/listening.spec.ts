// Listening cards (#135), on a 360 px phone: a deck switches Listening on, the session's listening card plays the
// word with the device voice (a stand-in voice here: the test browser has none) and never shows it before the answer;
// the hints reveal the reading, then the written form; the answer shows the word, its reading and meaning; the grade
// is a `listening` review. Without any voice the card says why and Skip leaves it due with nothing recorded.

import type { Page } from '@playwright/test';
import { expect, seedRandom, test, type Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addCards } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

/** A stand-in speech synthesis: one Japanese voice (or none), and what it was asked to say in `window.__spoken`. */
async function fakeVoice(page: Page, withVoice: boolean): Promise<void> {
	await page.addInitScript((voice) => {
		const spoken: string[] = [];
		(window as unknown as { __spoken: string[] }).__spoken = spoken;
		const voices = voice
			? [{ lang: 'ja-JP', name: 'Stand-in', voiceURI: 'stand-in', default: true, localService: true }]
			: [];
		class Utterance {
			text: string;
			voice: unknown = null;
			lang = '';
			onend: (() => void) | null = null;
			onerror: (() => void) | null = null;
			constructor(text: string) {
				this.text = text;
			}
		}
		const synth = {
			getVoices: () => voices,
			speak(u: Utterance) {
				spoken.push(u.text);
				// Ends on the next microtask: asynchronous like a real voice, without a timer (conventions.spec).
				queueMicrotask(() => u.onend?.());
			},
			cancel() {},
			pause() {},
			resume() {},
			speaking: false,
			pending: false,
			paused: false,
			addEventListener() {},
			removeEventListener() {}
		};
		Object.defineProperty(window, 'speechSynthesis', { value: synth, configurable: true });
		Object.defineProperty(window, 'SpeechSynthesisUtterance', { value: Utterance, configurable: true });
	}, withVoice);
}

async function listeningSetup(learner: Learner, page: Page): Promise<void> {
	// 水 is in study (reviewed, not due today); its listening card is new, and General switches Listening on.
	await addCards(
		learner,
		'ja',
		[
			{ kind: 'vocab', written: '水', reviewedDaysAgo: 3 },
			{ kind: 'listening', written: '水' }
		],
		['listening']
	);
	await seedRandom(page, 135);
}

async function start(page: Page): Promise<void> {
	await page.goto('/study');
	const modal = page.getByRole('dialog', { name: 'Study' });
	await expect(modal.getByRole('switch', { name: /^Listening/ })).toBeChecked();
	await modal.getByRole('button', { name: /^Start · / }).click();
	await expect(page).toHaveURL(/\/study\/session$/);
}

test('a listening card plays the word, hides it until the answer and records a listening review', async ({
	page,
	learner
}) => {
	await fakeVoice(page, true);
	await listeningSetup(learner, page);
	const ws = learner.workspaces.ja;
	const before = (await learner.api.reviews(ws)).length;
	await start(page);

	const card = page.getByRole('article', { name: /^Listen card/ });
	const play = card.getByRole('button', { name: /^(Play the word|Play again)$/ });
	await expect(play).toBeVisible();
	// It played once on its own: the kana reading (a Japanese voice might misread the kanji).
	await expect
		.poll(() => page.evaluate(() => (window as unknown as { __spoken: string[] }).__spoken))
		.toEqual(['みず']);
	await expect(card.getByText('水', { exact: true })).toHaveCount(0);
	await expect(card.getByText('water')).toHaveCount(0);
	await expectNoSidewaysScroll(page, 'the listening card, front');

	// P plays it again (outside a field), and so does the button.
	await page.keyboard.press('p');
	await play.click();
	await expect.poll(() => page.evaluate(() => (window as unknown as { __spoken: string[] }).__spoken.length)).toBe(3);

	// Hints: the reading, then the written form.
	await page.getByRole('button', { name: 'Hint' }).click();
	await expect(card.getByText('みず')).toBeVisible();
	await page.getByRole('button', { name: 'Hint' }).click();
	await expect(card.locator('[data-hint="written"]')).toContainText('水');

	await page.getByRole('button', { name: 'Show answer' }).click();
	await expect(card.getByText('water')).toBeVisible();
	await expectNoSidewaysScroll(page, 'the listening card, answer');
	await page.getByRole('button', { name: /^Hard\b/ }).click();
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(1);
	const review = (await learner.api.reviews(ws)).at(-1)!;
	expect(review.payload).toMatchObject({
		cardId: `c-listening-${await learner.entryId('ja', '水')}`,
		mode: 'listening',
		grade: 2
	});
	expect(review.payload.meta).toMatchObject({ hints: 2 });
});

test('without a voice the listening card says why, and Skip records nothing', async ({ page, learner }) => {
	await fakeVoice(page, false);
	await listeningSetup(learner, page);
	const ws = learner.workspaces.ja;
	const before = (await learner.api.reviews(ws)).length;
	await start(page);

	const card = page.getByRole('article', { name: /^Listen card/ });
	const status = card.getByRole('status').filter({ hasText: 'No sound for this word on this device' });
	await expect(status).toBeVisible();
	await expect(status).toContainText('no voice for this language');
	await expect(card.getByRole('button', { name: 'Play the word' })).toHaveCount(0);
	await expectNoSidewaysScroll(page, 'the listening card without a sound');
	await card.getByRole('button', { name: 'Skip for now' }).click();
	await expect(page.getByText('Skipped for now. The card stays due.')).toBeAttached();
	await expect(card).toHaveCount(0);
	expect((await learner.api.reviews(ws)).length).toBe(before);
});
