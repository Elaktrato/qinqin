// Links to the video (#554, stage 4), with the fixture video of video.spec.ts (e2e/fixtures/video: eight seconds of
// one colour and a tone) and its Chinese SRT: the source line of a sentence added from the video page ("From ep.zh,
// 0:03") opens the video page at that line, from the word's page and from a card's answer. The video was never kept,
// so the page asks for it again (as on reopening) and then shows that line, paused, rather than the saved position.
// Once the video text is removed from the library the source line is text again.

import type { Locator, Page } from '@playwright/test';
import { fileURLToPath } from 'node:url';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg, startButton } from '../support/messages';

const fixture = (name: string): string => fileURLToPath(new URL(`../fixtures/video/${name}`, import.meta.url));

/** Starts the fixture video with its Chinese subtitles in `workspace`; returns the video text's id. */
async function startVideo(page: Page, workspace: number): Promise<number> {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), workspace);
	// Nothing of the video may leave the page: no request carries a WebM file (its EBML header, 1A 45 DF A3).
	page.on('request', (r) => {
		const body = r.postDataBuffer();
		if (body?.includes(Buffer.from([0x1a, 0x45, 0xdf, 0xa3])))
			expect.soft(r.url(), 'a request carried the video').toBe('');
	});
	await page.goto('/reader/video');
	await page.getByLabel(msg('reader.video.chooseVideo')).setInputFiles(fixture('ep.webm'));
	await expect(page.getByText(msg('reader.video.chosenVideo', { name: 'ep.webm', length: '0:08' }))).toBeVisible();
	await page.getByLabel(msg('reader.video.chooseSubtitles')).setInputFiles(fixture('ep.zh.srt'));
	await page.getByRole('button', { name: msg('reader.video.start') }).click();
	await expect(page).toHaveURL(/\/reader\/video\/\d+$/);
	return Number(new URL(page.url()).pathname.split('/').pop());
}

const bar = (page: Page): Locator => page.getByRole('group', { name: msg('reader.video.subtitles') });
const video = (page: Page): Locator => page.locator('video');

async function seek(page: Page, seconds: number): Promise<void> {
	await video(page).evaluate(
		(v: HTMLVideoElement, s) =>
			new Promise<void>((resolve) => {
				v.addEventListener('seeked', () => resolve(), { once: true });
				v.currentTime = s;
			}),
		seconds
	);
}

/** Adds 学习 from the second line (3 s to 5 s), then leaves the video at the third, the text's saved position. */
async function addFromSecondLine(page: Page, learner: { api: { get<T>(path: string): Promise<T> } }): Promise<void> {
	await seek(page, 3.5);
	await expect(bar(page)).toHaveText('我学习中文。');
	await bar(page).getByRole('button', { name: '学习' }).click();
	const lookup = page.getByRole('dialog', { name: /学习/ });
	await lookup.getByRole('button', { name: 'Add to deck: 学习' }).click();
	await expect(lookup.getByRole('button', { name: '学习 is in study' })).toBeVisible();
	await page.keyboard.press('Escape');
	await seek(page, 6);
	await expect(bar(page)).toHaveText('三个人喝茶。');
	await expect
		.poll(async () => (await learner.api.get<{ position: string }[]>('/api/library/books'))[0]?.position)
		.toBe('0:2');
}

/** The video page a link opened: it asks for the video, then shows the linked line, paused at its start. */
async function expectOpenedAtLine(page: Page, id: number): Promise<void> {
	await expect(page).toHaveURL(new RegExp(`/reader/video/${id}\\?at=0:1$`));
	await expect(
		page.getByText(msg('reader.video.chooseAgainAt', { name: 'ep.webm', length: '0:08', time: '0:03' }))
	).toBeVisible();
	await expectNoSidewaysScroll(page, 'the video page opened from a sentence');
	await page.getByLabel(msg('reader.video.chooseVideo')).setInputFiles(fixture('ep.webm'));
	await expect(bar(page)).toHaveText('我学习中文。');
	await expect(page.getByText(msg('reader.video.lineOf', { n: 2, count: 3 }))).toBeVisible();
	const state = await video(page).evaluate((v: HTMLVideoElement) => ({ paused: v.paused, at: v.currentTime }));
	expect(state.paused).toBe(true);
	expect(state.at).toBeCloseTo(3, 1);
}

for (const [name, use] of [
	['on a phone', { viewport: PHONE, hasTouch: true, isMobile: true, serviceWorkers: 'block' as const }],
	['on a desktop', { viewport: { width: 1280, height: 800 }, serviceWorkers: 'block' as const }]
] as const) {
	test.describe(name, () => {
		test.use(use);

		test('a sentence’s source line opens the video at its line, from the word’s page and from a card', async ({
			page,
			learner
		}) => {
			const id = await startVideo(page, learner.workspaces.zh);
			await addFromSecondLine(page, learner);

			// The word's page: the source line is the link.
			const entryId = await learner.entryId('zh', '学习');
			await page.goto(`/entry/${entryId}`);
			await page.getByRole('link', { name: 'From ep.zh, 0:03' }).click();
			await expectOpenedAtLine(page, id);

			// A card's answer: the same line, the same link.
			await page.goto('/study');
			await page
				.getByRole('dialog', { name: msg('study.start.title') })
				.getByRole('button', { name: startButton() })
				.click();
			await expect(page).toHaveURL(/\/study\/session$/);
			await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
			await page.getByRole('link', { name: 'From ep.zh, 0:03' }).click();
			await expectOpenedAtLine(page, id);
			// Back is the session again, with the card that was not graded still to do.
			await page.goBack();
			await expect(page).toHaveURL(/\/study\/session$/);
			await expect(page.getByRole('button', { name: msg('flashcards.card.showAnswer') })).toBeVisible();

			// The text removed from the library: the source line is text, with no way to a video page.
			await learner.api.call('DELETE', `/api/library/books/${id}`);
			await page.goto(`/entry/${entryId}`);
			await expect(page.getByText(`From ep.zh, 0:03 · ${msg('entry.sentences.sourceGone')}`)).toBeVisible();
			await expect(page.getByRole('link', { name: /From ep\.zh/ })).toHaveCount(0);
		});
	});
}
