// Speaking cards (#136) and listening practice (#134), on a 360 px phone. The test browser has no microphone and no
// voice, so a stand-in microphone (an oscillator through the browser's real MediaRecorder, decoder and the pitch
// worker) and a stand-in voice stand for them; a real microphone is the Local follow-up. A deck switches Speaking on;
// the card shows the word and its reading, plays the model, records a take, plays it back and grades a `speaking`
// review; nothing of the take leaves the browser. A refused microphone never blocks the card. With Keep my
// recordings on, the graded take is kept in this browser only.

import type { Page, Request } from '@playwright/test';
import { expect, seedRandom, test, type Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addBook, addCards } from '../support/study';
import { fakeVoice, type Spoken } from '../support/voice';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

/** A stand-in microphone: getUserMedia answers a 220 Hz tone (or refuses as a person would). */
async function fakeMicrophone(page: Page, allow: boolean): Promise<void> {
	await page.addInitScript((ok) => {
		const asked: string[] = [];
		(window as unknown as { __micAsked: string[] }).__micAsked = asked;
		const media = {
			async getUserMedia() {
				asked.push('audio');
				if (!ok) throw new DOMException('refused', 'NotAllowedError');
				(window as unknown as { __micAt: number }).__micAt = performance.now();
				const ctx = new AudioContext();
				const osc = ctx.createOscillator();
				osc.frequency.value = 220;
				const out = ctx.createMediaStreamDestination();
				osc.connect(out);
				osc.start();
				return out.stream;
			}
		};
		Object.defineProperty(navigator, 'mediaDevices', { value: media, configurable: true });
	}, allow);
}

/** Lets the stand-in microphone run half a second: a take cut at once holds no audio to decode. */
async function speakAWhile(page: Page): Promise<void> {
	await expect
		.poll(() =>
			page.evaluate(() => performance.now() - ((window as unknown as { __micAt?: number }).__micAt ?? Infinity))
		)
		.toBeGreaterThan(500);
}

async function speakingSetup(learner: Learner, page: Page): Promise<void> {
	// 水 is in study (reviewed, not due today); its speaking card is new, and General switches Speaking on.
	await addCards(
		learner,
		'ja',
		[
			{ kind: 'vocab', written: '水', reviewedDaysAgo: 3 },
			{ kind: 'speaking', written: '水' }
		],
		['speaking']
	);
	await seedRandom(page, 136);
}

async function start(page: Page): Promise<void> {
	await page.goto('/study');
	const modal = page.getByRole('dialog', { name: 'Study' });
	await expect(modal.getByRole('switch', { name: /^Speaking/ })).toBeChecked();
	await modal.getByRole('button', { name: /^Start · / }).click();
	await expect(page).toHaveURL(/\/study\/session$/);
}

/** Every request the page sends from now on that could carry a recording: a body with audio, or any upload. */
function watchUploads(page: Page): Request[] {
	const suspicious: Request[] = [];
	page.on('request', (r) => {
		const type = r.headers()['content-type'] ?? '';
		const body = r.postDataBuffer();
		if (/^audio\/|multipart\/|octet-stream/.test(type) || (body !== null && body.length > 16_000))
			suspicious.push(r);
	});
	return suspicious;
}

test('a speaking card plays the model, records, plays back and records a speaking review; the take never leaves', async ({
	page,
	learner
}) => {
	await fakeVoice(page, true);
	await fakeMicrophone(page, true);
	await speakingSetup(learner, page);
	const ws = learner.workspaces.ja;
	const before = (await learner.api.reviews(ws)).length;
	const uploads = watchUploads(page);
	await start(page);

	const card = page.getByRole('article', { name: /^Say it card/ });
	await expect(card.getByText('水', { exact: true })).toBeVisible();
	await expect(card.getByText('みず')).toBeVisible();
	await expect(card.getByText('water')).toHaveCount(0);
	// Nothing plays and nothing asks for the microphone on its own.
	expect(await page.evaluate(() => (window as unknown as { __micAsked: string[] }).__micAsked)).toEqual([]);
	expect(await page.evaluate(() => (window as unknown as { __spoken: Spoken[] }).__spoken)).toEqual([]);
	await expect(
		card.getByText(
			'Your recording stays on this device unless you check whether it was understood, and is gone when you leave the card.'
		)
	).toBeVisible();
	await expectNoSidewaysScroll(page, 'the speaking card, before a take');

	await card.getByRole('button', { name: 'Play the model' }).click();
	await expect
		.poll(() => page.evaluate(() => (window as unknown as { __spoken: Spoken[] }).__spoken.map((s) => s.text)))
		.toEqual(['みず']);

	await card.getByRole('button', { name: 'Record', exact: true }).click();
	await expect(card.getByRole('status').filter({ hasText: 'Recording…' })).toBeVisible();
	expect(await page.evaluate(() => (window as unknown as { __micAsked: string[] }).__micAsked)).toEqual(['audio']);
	await speakAWhile(page);
	await card.getByRole('button', { name: 'Stop recording' }).click();

	// The take ends the card: the grades, the advice, the learner's sound wave and the meaning.
	await expect(page.getByRole('button', { name: /^Good\b/ })).toBeVisible();
	await expect(card.getByTestId('speak-advice')).not.toHaveText('');
	await expect(card.getByRole('img', { name: 'Sound wave of your recording' })).toBeVisible();
	await expect(card.getByText('water')).toBeVisible();
	await expect(card.getByRole('button', { name: 'Play your recording' })).toBeEnabled();
	await expect(card.getByRole('button', { name: 'Record again' })).toBeVisible();
	await expectNoSidewaysScroll(page, 'the speaking card, after a take');

	await page.getByRole('button', { name: /^Good\b/ }).click();
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(1);
	const review = (await learner.api.reviews(ws)).at(-1)!;
	expect(review.payload).toMatchObject({
		cardId: `c-speaking-${await learner.entryId('ja', '水')}`,
		mode: 'speaking',
		grade: 3
	});
	expect(uploads.map((r) => `${r.method()} ${r.url()}`)).toEqual([]);
	// Keep my recordings is off by default: nothing was kept in this browser.
	const kept = await page.evaluate(
		() =>
			new Promise<number>((resolve) => {
				const open = indexedDB.open('qinqin-recordings', 1);
				open.onupgradeneeded = () => open.result.createObjectStore('takes', { keyPath: 'id' });
				open.onsuccess = () => {
					const req = open.result.transaction('takes').objectStore('takes').count();
					req.onsuccess = () => resolve(req.result);
				};
			})
	);
	expect(kept).toBe(0);
});

test('a refused microphone says so and the card is still graded', async ({ page, learner }) => {
	await fakeVoice(page, true);
	await fakeMicrophone(page, false);
	await speakingSetup(learner, page);
	const ws = learner.workspaces.ja;
	const before = (await learner.api.reviews(ws)).length;
	await start(page);

	const card = page.getByRole('article', { name: /^Say it card/ });
	await card.getByRole('button', { name: 'Record', exact: true }).click();
	await expect(card.getByRole('status').filter({ hasText: 'The microphone isn’t allowed.' })).toBeVisible();
	await page.getByRole('button', { name: 'Grade without recording' }).click();
	await page.getByRole('button', { name: /^Hard\b/ }).click();
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(1);
	expect((await learner.api.reviews(ws)).at(-1)!.payload).toMatchObject({ mode: 'speaking', grade: 2 });
});

test('without any voice the speaking card says there is no model and still records', async ({ page, learner }) => {
	await fakeVoice(page, false);
	await fakeMicrophone(page, true);
	await speakingSetup(learner, page);
	await start(page);

	const card = page.getByRole('article', { name: /^Say it card/ });
	await expect(
		card.getByText('There’s no model to listen to on this device. Say it from the reading.')
	).toBeVisible();
	await expect(card.getByRole('button', { name: 'Play the model' })).toBeDisabled();
	await card.getByRole('button', { name: 'Record', exact: true }).click();
	await speakAWhile(page);
	await card.getByRole('button', { name: 'Stop recording' }).click();
	await expect(page.getByRole('button', { name: /^Good\b/ })).toBeVisible();
});

test('with Keep my recordings on, the graded take is kept in this browser and offered as the first try', async ({
	page,
	learner
}) => {
	await fakeVoice(page, true);
	await fakeMicrophone(page, true);
	await speakingSetup(learner, page);
	const me = await learner.api.get<{ id: number }>('/api/auth/me');
	await page.addInitScript((id) => localStorage.setItem(`qinqin.speaking.keep.${id}`, '1'), me.id);
	await start(page);

	const card = page.getByRole('article', { name: /^Say it card/ });
	await expect(
		card.getByText(
			'Your recordings are kept on this device only, unless you check whether one was understood. Delete them in Settings.'
		)
	).toBeVisible();
	await card.getByRole('button', { name: 'Record', exact: true }).click();
	await speakAWhile(page);
	await card.getByRole('button', { name: 'Stop recording' }).click();
	await page.getByRole('button', { name: /^Good\b/ }).click();
	await expect
		.poll(() =>
			page.evaluate(
				() =>
					new Promise<number>((resolve) => {
						const open = indexedDB.open('qinqin-recordings', 1);
						open.onsuccess = () => {
							const req = open.result.transaction('takes').objectStore('takes').count();
							req.onsuccess = () => resolve(req.result);
							req.onerror = () => resolve(-1);
						};
						open.onerror = () => resolve(-1);
					})
			)
		)
		.toBe(1);
});

test('a listening card plays slower, and its answer offers Say it', async ({ page, learner }) => {
	await fakeVoice(page, true);
	await fakeMicrophone(page, true);
	await addCards(
		learner,
		'ja',
		[
			{ kind: 'vocab', written: '水', reviewedDaysAgo: 3 },
			{ kind: 'listening', written: '水' }
		],
		['listening']
	);
	await seedRandom(page, 134);
	await page.goto('/study');
	await page
		.getByRole('dialog', { name: 'Study' })
		.getByRole('button', { name: /^Start · / })
		.click();

	const card = page.getByRole('article', { name: /^Listen card/ });
	await card.getByRole('button', { name: 'Slower', exact: true }).click();
	await expect
		.poll(() => page.evaluate(() => (window as unknown as { __spoken: Spoken[] }).__spoken.map((s) => s.rate)))
		.toEqual([1, 0.75]);
	await page.getByRole('button', { name: 'Show answer' }).click();
	await card.getByRole('button', { name: 'Say it', exact: true }).click();
	await card.getByRole('button', { name: 'Record', exact: true }).click();
	await speakAWhile(page);
	await card.getByRole('button', { name: 'Stop recording' }).click();
	await expect(card.getByRole('img', { name: 'Sound wave of your recording' })).toBeVisible();
	await expectNoSidewaysScroll(page, 'the listening answer with Say it open');
});

// --- #136 part 2: Say it outside a speaking card, and How strict ---

/** Records a short take in an open Say it panel and waits for the learner's sound wave. */
async function takeOne(page: Page, scope: ReturnType<Page['locator']>): Promise<void> {
	await scope.getByRole('button', { name: 'Record', exact: true }).click();
	await expect(scope.getByRole('status').filter({ hasText: 'Recording…' })).toBeVisible();
	await speakAWhile(page);
	await scope.getByRole('button', { name: 'Stop recording' }).click();
	await expect(scope.getByRole('img', { name: 'Sound wave of your recording' })).toBeVisible();
}

const spokenTexts = (page: Page) =>
	page.evaluate(() => (window as unknown as { __spoken: Spoken[] }).__spoken.map((s) => s.text));
const micAsked = (page: Page) => page.evaluate(() => (window as unknown as { __micAsked: string[] }).__micAsked);

test('Say it on the entry page and on a vocab answer: practice that keeps nothing, sends nothing and counts nothing', async ({
	page,
	learner
}) => {
	await fakeVoice(page, true);
	await fakeMicrophone(page, true);
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '水' }]);
	await seedRandom(page, 1362);
	const ws = learner.workspaces.ja;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	const before = (await learner.api.reviews(ws)).length;
	const uploads = watchUploads(page);

	await page.goto(`/entry/${await learner.entryId('ja', '水')}`);
	const head = page.locator('header.head');
	await head.getByRole('button', { name: 'Say it', exact: true }).click();
	const panel = head.getByRole('group', { name: 'Say it and compare' });
	await expect(
		panel.getByText(
			'Your recording stays on this device unless you check whether it was understood, and is gone when you close this.'
		)
	).toBeVisible();
	expect(await micAsked(page)).toEqual([]);
	await panel.getByRole('button', { name: 'Play the model' }).click();
	await expect.poll(() => spokenTexts(page)).toEqual(['みず']);
	await takeOne(page, panel);
	await expect(panel.getByTestId('speak-advice')).not.toHaveText('');
	await expectNoSidewaysScroll(page, 'the entry page with Say it open');

	// The vocab card's answer (FaceAnswer extras).
	await page.goto('/study');
	await page
		.getByRole('dialog', { name: 'Study' })
		.getByRole('button', { name: /^Start · / })
		.click();
	await page.getByRole('button', { name: 'Show answer' }).click();
	const answer = page.getByRole('region', { name: 'Answer' });
	await answer.getByRole('button', { name: 'Say it', exact: true }).click();
	await takeOne(page, answer.getByRole('group', { name: 'Say it and compare' }));
	await expectNoSidewaysScroll(page, 'the vocab answer with Say it open');
	// Practice is not a review: the card is graded once, by the learner.
	await page.getByRole('button', { name: /^Good\b/ }).click();
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(1);
	expect((await learner.api.reviews(ws)).at(-1)!.payload).toMatchObject({ mode: 'vocab', grade: 3 });
	expect(uploads.map((r) => `${r.method()} ${r.url()}`)).toEqual([]);
});

test('Say it on a selection in the reader, with the voice as the model', async ({ page, learner }) => {
	await fakeVoice(page, true);
	await fakeMicrophone(page, true);
	const bookId = await addBook(learner, 'ja', '水の本', ['私は水を飲みます。']);
	const uploads = watchUploads(page);
	await page.goto(`/reader/book/${bookId}/0`);
	const paragraph = page.getByText('私は水を飲みます。');
	await expect(paragraph).toBeVisible();
	await paragraph.evaluate((el) => {
		const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
		const node = walker.nextNode() as Text;
		const range = document.createRange();
		range.setStart(node, 0);
		range.setEnd(node, node.data.length);
		const selection = window.getSelection()!;
		selection.removeAllRanges();
		selection.addRange(range);
	});
	const sheet = page.getByRole('dialog').filter({ has: page.getByRole('button', { name: 'Say it', exact: true }) });
	await sheet.getByRole('button', { name: 'Say it', exact: true }).click();
	const panel = sheet.getByRole('group', { name: 'Say it and compare' });
	await panel.getByRole('button', { name: 'Play the model' }).click();
	// The selection as the popup looked it up (the full stop is trimmed).
	await expect.poll(() => spokenTexts(page)).toEqual(['私は水を飲みます']);
	await takeOne(page, panel);
	await expectNoSidewaysScroll(page, 'the reader selection with Say it open');
	expect(uploads.map((r) => `${r.method()} ${r.url()}`)).toEqual([]);
});

test('Say it under a grammar example, told apart by its sentence', async ({ page, learner }) => {
	await fakeVoice(page, true);
	await fakeMicrophone(page, true);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	// The suite installs no grammar pack: a planted lesson with two examples.
	const pack = {
		packId: 'e2e-say',
		name: 'E2E grammar',
		version: '1',
		language: 'ja',
		license: 'CC BY 4.0',
		attribution: 'qinqin tests',
		notice: '',
		levels: [{ id: 'n5', name: 'N5', schemeLevels: [] }]
	};
	const example = (id: string, text: string, translation: string) => ({
		id,
		text,
		reading: '',
		translation,
		focus: '',
		distractors: [],
		diagram: []
	});
	const lesson = {
		id: 'wa',
		level: 'n5',
		title: 'The topic particle は',
		summary: 'X は Y です',
		pattern: ['X は Y です'],
		body: ['は marks the topic.'],
		examples: [
			example('e1', '私は学生です。', 'I am a student.'),
			example('e2', '水は冷たいです。', 'The water is cold.')
		]
	};
	await page.route(/\/api\/grammar\/e2e-say\/wa$/, (route) =>
		route.fulfill({ json: { pack, lesson, prev: '', next: '' } })
	);
	await page.goto('/grammar/e2e-say/wa');
	const buttons = page.getByRole('button', { name: 'Say it', exact: true });
	await expect(buttons).toHaveCount(2);
	await expect(buttons.nth(1)).toHaveAccessibleDescription('水は冷たいです。');
	await buttons.nth(1).click();
	const panel = page.getByRole('group', { name: 'Say it and compare' });
	await panel.getByRole('button', { name: 'Play the model' }).click();
	await expect.poll(() => spokenTexts(page)).toEqual(['水は冷たいです。']);
	await takeOne(page, panel);
	await expectNoSidewaysScroll(page, 'a grammar example with Say it open');
});

test('How strict in Settings: Normal by default, a guide, kept for this person on this device', async ({
	page,
	learner
}) => {
	await page.goto('/settings?tab=sound');
	const group = page.getByRole('radiogroup', { name: 'How strict' });
	await expect(group).toHaveAccessibleDescription('The feedback is only a guide. You grade yourself.');
	await expect(group.getByRole('radio', { name: 'Normal' })).toBeChecked();
	await group.getByRole('radio', { name: 'Easy' }).click();
	const me = await learner.api.get<{ id: number }>('/api/auth/me');
	expect(await page.evaluate((id) => localStorage.getItem(`qinqin.speaking.strict.${id}`), me.id)).toBe('easy');
	await page.reload();
	await expect(
		page.getByRole('radiogroup', { name: 'How strict' }).getByRole('radio', { name: 'Easy' })
	).toBeChecked();
	await expectNoSidewaysScroll(page, 'Settings → Sound and speaking with How strict');
});
