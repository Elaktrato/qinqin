// Speaking cards (#136) and listening practice (#134), on a 360 px phone. The test browser has no microphone and no
// voice, so a stand-in microphone (an oscillator through the browser's real MediaRecorder, decoder and the pitch
// worker) and a stand-in voice stand for them; a real microphone is the Local follow-up. A deck switches Speaking on;
// the card shows the word and its reading, plays the model, records a take, plays it back and grades a `speaking`
// review; nothing of the take leaves the browser. A refused microphone never blocks the card. With Keep my
// recordings on, the graded take is kept in this browser only.

import type { Page, Request } from '@playwright/test';
import { expect, seedRandom, test, type Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addCards } from '../support/study';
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
		.poll(() => page.evaluate(() => performance.now() - ((window as unknown as { __micAt?: number }).__micAt ?? Infinity)))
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
		if (/^audio\/|multipart\/|octet-stream/.test(type) || (body !== null && body.length > 16_000)) suspicious.push(r);
	});
	return suspicious;
}

test('a speaking card plays the model, records, plays back and records a speaking review; the take never leaves', async ({ page, learner }) => {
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
	await expect(card.getByText('Your recording stays on this device and is gone when you leave the card.')).toBeVisible();
	await expectNoSidewaysScroll(page, 'the speaking card, before a take');

	await card.getByRole('button', { name: 'Play the model' }).click();
	await expect.poll(() => page.evaluate(() => (window as unknown as { __spoken: Spoken[] }).__spoken.map((s) => s.text))).toEqual(['みず']);

	await card.getByRole('button', { name: 'Record', exact: true }).click();
	await expect(card.getByRole('status').filter({ hasText: 'Recording…' })).toBeVisible();
	expect(await page.evaluate(() => (window as unknown as { __micAsked: string[] }).__micAsked)).toEqual(['audio']);
	await speakAWhile(page);
	await card.getByRole('button', { name: 'Stop recording' }).click();

	// The take ends the card: the grades, the advice, the learner's pitch line and the meaning.
	await expect(page.getByRole('button', { name: /^Good\b/ })).toBeVisible();
	await expect(card.getByTestId('speak-advice')).not.toHaveText('');
	await expect(card.getByRole('img', { name: 'Pitch of your recording' })).toBeVisible();
	await expect(card.getByText('water')).toBeVisible();
	await expect(card.getByRole('button', { name: 'Play your recording' })).toBeEnabled();
	await expect(card.getByRole('button', { name: 'Record again' })).toBeVisible();
	await expectNoSidewaysScroll(page, 'the speaking card, after a take');

	await page.getByRole('button', { name: /^Good\b/ }).click();
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(1);
	const review = (await learner.api.reviews(ws)).at(-1)!;
	expect(review.payload).toMatchObject({ cardId: `c-speaking-${await learner.entryId('ja', '水')}`, mode: 'speaking', grade: 3 });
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
	await expect(card.getByText('There’s no model to listen to on this device. Say it from the reading.')).toBeVisible();
	await expect(card.getByRole('button', { name: 'Play the model' })).toBeDisabled();
	await card.getByRole('button', { name: 'Record', exact: true }).click();
	await speakAWhile(page);
	await card.getByRole('button', { name: 'Stop recording' }).click();
	await expect(page.getByRole('button', { name: /^Good\b/ })).toBeVisible();
});

test('with Keep my recordings on, the graded take is kept in this browser and offered as the first try', async ({ page, learner }) => {
	await fakeVoice(page, true);
	await fakeMicrophone(page, true);
	await speakingSetup(learner, page);
	const me = await learner.api.get<{ id: number }>('/api/auth/me');
	await page.addInitScript((id) => localStorage.setItem(`qinqin.speaking.keep.${id}`, '1'), me.id);
	await start(page);

	const card = page.getByRole('article', { name: /^Say it card/ });
	await expect(card.getByText('Your recordings are kept on this device only. Delete them in Settings.')).toBeVisible();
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
	await page.getByRole('dialog', { name: 'Study' }).getByRole('button', { name: /^Start · / }).click();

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
	await expect(card.getByRole('img', { name: 'Pitch of your recording' })).toBeVisible();
	await expectNoSidewaysScroll(page, 'the listening answer with Say it open');
});
