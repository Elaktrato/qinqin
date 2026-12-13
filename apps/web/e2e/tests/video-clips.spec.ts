// Clips on cards (#554, stage 3), with the fixture video of video.spec.ts (e2e/fixtures/video: eight seconds of one
// colour and a 440 Hz tone) and its Chinese SRT: a word added from the video page keeps its line's sound, cut on the
// device and kept in its IndexedDB; the word's page and the study card play it from there. Without the clip on the
// device (cleared, another device) the source line is as before. Neither the video nor the clip is ever sent.

import type { Locator, Page } from '@playwright/test';
import { fileURLToPath } from 'node:url';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg, startButton } from '../support/messages';

const fixture = (name: string): string => fileURLToPath(new URL(`../fixtures/video/${name}`, import.meta.url));

/** Starts the fixture video with `subtitles` in `workspace`; no request may carry WebM (the video, or a clip). */
async function startVideo(page: Page, workspace: number, subtitles: string): Promise<void> {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), workspace);
	page.on('request', (r) => {
		const body = r.postDataBuffer();
		if (body?.includes(Buffer.from([0x1a, 0x45, 0xdf, 0xa3])))
			expect.soft(r.url(), 'a request carried the video or a clip').toBe('');
	});
	await page.goto('/reader/video');
	await page.getByLabel(msg('reader.video.chooseVideo')).setInputFiles(fixture('ep.webm'));
	await expect(page.getByText(msg('reader.video.chosenVideo', { name: 'ep.webm', length: '0:08' }))).toBeVisible();
	await page.getByLabel(msg('reader.video.chooseSubtitles')).setInputFiles(fixture(subtitles));
	await page.getByRole('button', { name: msg('reader.video.start') }).click();
	await expect(page).toHaveURL(/\/reader\/video\/\d+$/);
}

const bar = (page: Page): Locator => page.getByRole('group', { name: msg('reader.video.subtitles') });

async function seek(page: Page, seconds: number): Promise<void> {
	await page.locator('video').evaluate(
		(v: HTMLVideoElement, s) =>
			new Promise<void>((resolve) => {
				v.addEventListener('seeked', () => resolve(), { once: true });
				v.currentTime = s;
			}),
		seconds
	);
}

/** The clips this device keeps (IndexedDB qinqin-video-clips), each with its length and loudness as decoded here. */
function keptClips(page: Page): Promise<{ id: string; type: string; seconds: number; rms: number }[]> {
	return page.evaluate(async () => {
		const db = await new Promise<IDBDatabase>((resolve, reject) => {
			const r = indexedDB.open('qinqin-video-clips');
			r.onsuccess = () => resolve(r.result);
			r.onerror = () => reject(r.error);
		});
		if (!db.objectStoreNames.contains('data')) return [];
		const rows = await new Promise<{ id: string; type: string; data: ArrayBuffer }[]>((resolve, reject) => {
			const r = db.transaction('data', 'readonly').objectStore('data').getAll();
			r.onsuccess = () => resolve(r.result);
			r.onerror = () => reject(r.error);
		});
		db.close();
		const out = [];
		for (const row of rows) {
			const audio = await new OfflineAudioContext(1, 48_000, 48_000).decodeAudioData(row.data.slice(0));
			const samples = audio.getChannelData(0);
			let sum = 0;
			for (const s of samples) sum += s * s;
			out.push({ id: row.id, type: row.type, seconds: audio.duration, rms: Math.sqrt(sum / samples.length) });
		}
		return out;
	});
}

test.describe('on a phone', () => {
	test.use({ viewport: PHONE, hasTouch: true, isMobile: true, serviceWorkers: 'block' });

	test('a word added from the video keeps its line’s clip on the device; the word’s page and the card play it', async ({
		page,
		learner
	}) => {
		await startVideo(page, learner.workspaces.zh, 'ep.zh.srt');
		await seek(page, 1);
		await expect(bar(page)).toHaveText('你好，中国！');
		await bar(page).getByRole('button', { name: '你好' }).tap();
		const sheet = page.getByRole('dialog', { name: /你好/ });
		await sheet.getByRole('button', { name: 'Add to deck: 你好' }).click();
		await expect(sheet.getByRole('button', { name: '你好 is in study' })).toBeVisible();
		await page.keyboard.press('Escape');

		// The line (0.5 s to 2.5 s) is cut at 1× on the device: about two seconds of the tone, kept in IndexedDB.
		await expect.poll(async () => (await keptClips(page)).length, { timeout: 15_000 }).toBe(1);
		const [clip] = await keptClips(page);
		expect(clip.type).toMatch(/^audio\//);
		expect(clip.seconds).toBeGreaterThan(1.5);
		expect(clip.seconds).toBeLessThan(3);
		expect(clip.rms).toBeGreaterThan(0.05);

		// The word's page: a small play button after the source line plays it.
		const entryId = await learner.entryId('zh', '你好');
		await page.goto(`/entry/${entryId}`);
		await expect(page.getByRole('link', { name: 'From ep.zh, 0:00' })).toBeVisible();
		const play = page.getByRole('button', { name: msg('entry.sentences.playClip') });
		await expect(play).toHaveAttribute('title', msg('entry.sentences.clipKept'));
		await play.click();
		await expect(play).toHaveAttribute('aria-pressed', 'true');
		await expect(play).toHaveAttribute('aria-pressed', 'false', { timeout: 10_000 });
		await expectNoSidewaysScroll(page, 'the word page with a line clip');

		// The study card: the answer's source line has it too.
		await page.goto('/study');
		await page
			.getByRole('dialog', { name: msg('study.start.title') })
			.getByRole('button', { name: startButton() })
			.click();
		await expect(page).toHaveURL(/\/study\/session$/);
		await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
		await expect(page.getByText('From ep.zh, 0:00')).toBeVisible();
		const onCard = page.getByRole('button', { name: msg('entry.sentences.playClip') });
		await onCard.click();
		await expect(onCard).toHaveAttribute('aria-pressed', 'false', { timeout: 10_000 });
		await expectNoSidewaysScroll(page, 'the card with a line clip');

		// Without the clip on this device (cleared, or another device): the source line as before, no button.
		await page.evaluate(
			() =>
				new Promise<void>((resolve) => {
					const r = indexedDB.deleteDatabase('qinqin-video-clips');
					r.onsuccess = () => resolve();
					r.onblocked = () => resolve();
				})
		);
		await page.goto(`/entry/${entryId}`);
		await expect(page.getByRole('link', { name: 'From ep.zh, 0:00' })).toBeVisible();
		await expect(page.getByRole('button', { name: msg('entry.sentences.playClip') })).toHaveCount(0);
	});
});
