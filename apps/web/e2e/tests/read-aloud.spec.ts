// Read aloud in the reader (#232), on a 360 px phone: the device voice (a stand-in here: the test browser has none)
// reads from the paragraph in view with the sentence highlighted; pause, resume, the next sentence, the speed (saved
// to the workspace) and the keys; shadowing leaves the learner a turn and then goes on, into the next chapter; a
// selection is read exactly; without a voice the bar says why.

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addBookChapters } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

interface Said {
	text: string;
	rate: number;
}

/**
 * A stand-in speech synthesis with one Japanese voice (or none). Utterances do not end by themselves: the test ends
 * the current one with `window.__endSpeech()` (no timers, conventions.spec). `window.__said` lists what was spoken.
 */
async function fakeVoice(page: Page, withVoice: boolean): Promise<void> {
	await page.addInitScript((voice) => {
		type U = {
			text: string;
			rate: number;
			voice: unknown;
			lang: string;
			onend: (() => void) | null;
			onerror: ((e: { error: string }) => void) | null;
		};
		const w = window as unknown as { __said: { text: string; rate: number }[]; __endSpeech: () => void };
		const said: { text: string; rate: number }[] = [];
		w.__said = said;
		let current: U | null = null;
		const voices = voice
			? [{ lang: 'ja-JP', name: 'Stand-in', voiceURI: 'stand-in', default: true, localService: true }]
			: [];
		class Utterance {
			text: string;
			rate = 1;
			voice: unknown = null;
			lang = '';
			onend: (() => void) | null = null;
			onerror: ((e: { error: string }) => void) | null = null;
			constructor(text: string) {
				this.text = text;
			}
		}
		const synth = {
			getVoices: () => voices,
			get speaking() {
				return current !== null;
			},
			pending: false,
			paused: false,
			speak(u: U) {
				said.push({ text: u.text, rate: u.rate });
				current = u;
			},
			cancel() {
				const u = current;
				current = null;
				if (u) queueMicrotask(() => u.onerror?.({ error: 'interrupted' }));
			},
			pause() {},
			resume() {},
			addEventListener() {},
			removeEventListener() {}
		};
		w.__endSpeech = () => {
			const u = current;
			current = null;
			u?.onend?.();
		};
		Object.defineProperty(window, 'speechSynthesis', { value: synth, configurable: true });
		Object.defineProperty(window, 'SpeechSynthesisUtterance', { value: Utterance, configurable: true });
	}, withVoice);
}

const said = (page: Page) => page.evaluate(() => (window as unknown as { __said: Said[] }).__said.map((s) => s.text));
const lastRate = (page: Page) => page.evaluate(() => (window as unknown as { __said: Said[] }).__said.at(-1)?.rate);
const endSpeech = (page: Page) => page.evaluate(() => (window as unknown as { __endSpeech: () => void }).__endSpeech());
const highlighted = (page: Page) =>
	page.evaluate(() => {
		const h = CSS.highlights.get('reader-aloud');
		return h ? [...h].map((r) => (r as Range).toString()).join('') : null;
	});

test('reads from the paragraph in view with the sentence highlighted; pause, resume, next, speed and keys', async ({
	page,
	learner
}) => {
	await fakeVoice(page, true);
	const bookId = await addBookChapters(learner, 'ja', '水の本', [
		['私は水を飲みます。学校に行きます。', '本を読みます。']
	]);
	await page.goto(`/reader/book/${bookId}/0`);
	await expect(page.getByText('本を読みます。')).toBeVisible();

	await page.getByRole('button', { name: 'Read aloud' }).click();
	const bar = page.getByRole('region', { name: 'Read aloud' });
	await expect(bar).toBeVisible();
	await expect.poll(() => said(page)).toEqual(['私は水を飲みます。']);
	await expect.poll(() => highlighted(page)).toBe('私は水を飲みます。');
	await expect(page.getByRole('status').filter({ hasText: 'Reading aloud' })).toBeAttached();
	await expect(bar.getByRole('button', { name: 'Pause' })).toBeFocused();
	await expectNoSidewaysScroll(page, 'the read-aloud bar');

	// Pause, then resume: the sentence starts again.
	await bar.getByRole('button', { name: 'Pause' }).click();
	await expect(bar.getByRole('button', { name: 'Resume' })).toBeVisible();
	await bar.getByRole('button', { name: 'Resume' }).click();
	await expect.poll(() => said(page)).toEqual(['私は水を飲みます。', '私は水を飲みます。']);

	// The sentence ends: the next one is read and highlighted; Next skips to the next paragraph.
	await endSpeech(page);
	await expect.poll(() => highlighted(page)).toBe('学校に行きます。');
	await bar.getByRole('button', { name: 'Next sentence' }).click();
	await expect.poll(() => highlighted(page)).toBe('本を読みます。');

	// The speed: the sentence again at 1.25, and the workspace keeps it.
	await bar.getByRole('combobox', { name: 'Speed' }).selectOption('1.25');
	await expect.poll(() => lastRate(page)).toBe(1.25);
	await expect
		.poll(async () => {
			const list =
				await learner.api.get<{ id: number; settings: { readAloud?: { rate?: number } } }[]>('/api/workspaces');
			return list.find((w) => w.id === learner.workspaces.ja)?.settings.readAloud?.rate;
		})
		.toBe(1.25);

	// Keys: `,` goes back a sentence, P pauses, S stops and Read aloud comes back.
	await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
	await page.keyboard.press(',');
	await expect.poll(() => highlighted(page)).toBe('学校に行きます。');
	await page.keyboard.press('p');
	await expect(bar.getByRole('button', { name: 'Resume' })).toBeVisible();
	await page.keyboard.press('s');
	await expect(bar).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'Read aloud' })).toBeVisible();
	await expect.poll(() => highlighted(page)).toBeNull();
});

test('shadowing leaves a turn after each sentence and goes on into the next chapter', async ({ page, learner }) => {
	await fakeVoice(page, true);
	const bookId = await addBookChapters(learner, 'ja', '二章の本', [['一つ目です。'], ['二章です。']]);
	await page.goto(`/reader/book/${bookId}/0`);
	await expect(page.getByText('一つ目です。')).toBeVisible();
	await page.getByRole('button', { name: 'Read aloud' }).click();
	const bar = page.getByRole('region', { name: 'Read aloud' });
	await bar.getByRole('checkbox', { name: 'Shadowing' }).check();
	await expect.poll(() => said(page)).toEqual(['一つ目です。']);

	await endSpeech(page);
	// The learner's turn: shown, the sentence still highlighted; then the chapter turns and reading goes on.
	await expect(bar.getByText('Your turn: say the sentence.')).toBeVisible();
	await expect.poll(() => highlighted(page)).toBe('一つ目です。');
	await expect(page).toHaveURL(new RegExp(`/reader/book/${bookId}/1$`));
	await expect.poll(() => said(page)).toEqual(['一つ目です。', '二章です。']);
	await expect.poll(() => highlighted(page)).toBe('二章です。');
	await expectNoSidewaysScroll(page, 'read aloud in the next chapter');

	// The last sentence of the book: after its turn, read aloud ends and says so.
	await endSpeech(page);
	await expect(bar).toHaveCount(0);
	await expect(page.getByRole('status').filter({ hasText: 'End of the book' })).toBeAttached();
});

test('a finger selection is read exactly, from the selection bar', async ({ page, learner }) => {
	await fakeVoice(page, true);
	const bookId = await addBookChapters(learner, 'ja', '天気の本', [['今日は晴れ。明日は雨。', '三つ目。']]);
	await page.goto(`/reader/book/${bookId}/0`);
	const paragraph = page.getByText('今日は晴れ。明日は雨。');
	await expect(paragraph).toBeVisible();
	// Select 晴れ。明日は with a finger: a touch, then the selection a long press makes.
	await page.getByRole('heading', { name: 'Chapter 1' }).tap();
	await paragraph.evaluate((el) => {
		const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
		const node = walker.nextNode() as Text;
		const range = document.createRange();
		range.setStart(node, node.data.indexOf('晴'));
		range.setEnd(node, node.data.indexOf('雨'));
		const selection = window.getSelection()!;
		selection.removeAllRanges();
		selection.addRange(range);
	});
	await page.getByRole('toolbar', { name: 'Selected text' }).getByRole('button', { name: 'Listen' }).tap();
	await expect.poll(() => said(page)).toEqual(['晴れ。']);
	await endSpeech(page);
	await expect.poll(() => said(page)).toEqual(['晴れ。', '明日は']);
	await endSpeech(page);
	await expect(page.getByRole('region', { name: 'Read aloud' })).toHaveCount(0);
	await expect(page.getByRole('status').filter({ hasText: 'Finished reading the selection' })).toBeAttached();
});

test('without a voice the bar says why and closes', async ({ page, learner }) => {
	await fakeVoice(page, false);
	const bookId = await addBookChapters(learner, 'ja', '静かな本', [['声がありません。']]);
	await page.goto(`/reader/book/${bookId}/0`);
	await page.getByRole('button', { name: 'Read aloud' }).click();
	const bar = page.getByRole('region', { name: 'Read aloud' });
	await expect(bar).toContainText('There’s no Japanese voice on this device');
	await expect(bar.getByRole('button', { name: 'Try again' })).toBeFocused();
	await expectNoSidewaysScroll(page, 'read aloud without a voice');
	await bar.getByRole('button', { name: 'Close' }).click();
	await expect(bar).toHaveCount(0);
	expect(await said(page)).toEqual([]);
});

test('on a long chapter the bar stays in view, clear of the phone’s bottom bar', async ({ page, learner }) => {
	await fakeVoice(page, true);
	const paragraphs = Array.from({ length: 40 }, (_, i) => `第${i + 1}段落の文です。`);
	const bookId = await addBookChapters(learner, 'ja', '長い本', [paragraphs]);
	await page.goto(`/reader/book/${bookId}/0`);
	await page.getByRole('button', { name: 'Read aloud' }).click();
	const bar = page.getByRole('region', { name: 'Read aloud' });
	await expect.poll(() => said(page)).toEqual(['第1段落の文です。']);
	const box = await bar.boundingBox();
	expect(box, 'the bar is laid out').not.toBeNull();
	expect(box!.y + box!.height).toBeLessThanOrEqual(PHONE.height + 0.5);
	const nav = page.locator('div[data-bottom-bar]');
	if ((await nav.count()) > 0 && (await nav.isVisible())) {
		const navBox = await nav.boundingBox();
		// Within the bar's 1 px top border: the bottom bar's height is --bottom-bar-space, its border drawn on top.
		expect(box!.y + box!.height, 'the bar ends above the bottom bar').toBeLessThanOrEqual(navBox!.y + 1);
	}
});
