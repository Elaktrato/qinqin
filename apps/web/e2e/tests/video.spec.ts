// Video with subtitles (#470, stage 1): a video from the device (e2e/fixtures/video/ep.webm, made by make-video.sh
// beside it: eight seconds of one colour and a tone) with a Chinese SRT and a Japanese ASS file written for these
// tests. The subtitles become a video text; the subtitle bar follows the video; its words open the Reader's lookup,
// and Add to deck keeps the line as the card's example with its time; Replay line plays the line again and stops at
// its end; furigana show as the Reader's setting says; the video itself is never sent. The video's time is set
// directly (currentTime) where a test needs a line, so nothing waits on playback except Replay line itself.

import AxeBuilder from '@axe-core/playwright';
import type { Locator, Page } from '@playwright/test';
import { fileURLToPath } from 'node:url';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

const fixture = (name: string): string => fileURLToPath(new URL(`../fixtures/video/${name}`, import.meta.url));

/** Opens the video page from Import in `workspace` and starts the fixture video with the subtitles `subtitles`. */
async function startVideo(page: Page, workspace: number, subtitles: string): Promise<void> {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), workspace);
	// Nothing of the video may leave the page: no request carries a WebM file (its EBML header, 1A 45 DF A3).
	page.on('request', (r) => {
		const body = r.postDataBuffer();
		if (body?.includes(Buffer.from([0x1a, 0x45, 0xdf, 0xa3])))
			expect.soft(r.url(), 'a request carried the video').toBe('');
	});
	await page.goto('/reader/import');
	await page.getByRole('link', { name: msg('reader.import.watchVideo') }).click();
	await expect(page).toHaveURL(/\/reader\/video$/);
	await expect(page.getByRole('heading', { level: 1, name: msg('reader.video.title') })).toBeVisible();
	await expect(page.getByText(msg('reader.video.privacy'))).toBeVisible();
	await expectNoSidewaysScroll(page, 'the new video page');

	await page.getByLabel(msg('reader.video.chooseVideo')).setInputFiles(fixture('ep.webm'));
	await expect(page.getByText(msg('reader.video.chosenVideo', { name: 'ep.webm', length: '0:08' }))).toBeVisible();
	await page.getByLabel(msg('reader.video.chooseSubtitles')).setInputFiles(fixture(subtitles));
	await page.getByRole('button', { name: msg('reader.video.start') }).click();
	await expect(page).toHaveURL(/\/reader\/video\/\d+$/);
	await expect(page.getByText(msg('reader.video.beforeFirst'))).toBeVisible();
}

const bar = (page: Page): Locator => page.getByRole('group', { name: msg('reader.video.subtitles') });
const video = (page: Page): Locator => page.locator('video');

/** Moves the video to `seconds` (paused) and waits for the bar to follow. */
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

test.describe('on a phone', () => {
	test.use({ viewport: PHONE, hasTouch: true, isMobile: true, serviceWorkers: 'block' });

	test('a Chinese SRT: the line follows the video, a word goes to a deck with its line and time, Replay line', async ({
		page,
		learner
	}) => {
		await startVideo(page, learner.workspaces.zh, 'ep.zh.srt');
		await seek(page, 1);
		await expect(bar(page)).toHaveText('你好，中国！');
		await expect(bar(page).getByRole('button')).toHaveText(['你好', '中国']);
		await expect(page.getByText(msg('reader.video.lineOf', { n: 1, count: 3 }))).toBeVisible();
		await expectNoSidewaysScroll(page, 'the video player');

		// The same lines are the video's own captions track (off until chosen), so the browser can show them too.
		const cues = await video(page).evaluate(
			(v: HTMLVideoElement) =>
				new Promise<string[]>((resolve) => {
					const track = v.querySelector('track')!;
					const read = () => resolve(Array.from(track.track.cues ?? [], (c) => (c as VTTCue).text));
					track.track.mode = 'hidden';
					if (track.readyState === 2) read();
					else track.addEventListener('load', read, { once: true });
				})
		);
		expect(cues).toEqual(['你好，中国！', '我学习中文。', '三个人喝茶。']);

		// Markup in a subtitle is text, never elements: the import dropped the tags.
		await seek(page, 3.5);
		await expect(bar(page)).toHaveText('我学习中文。');
		await expect(bar(page).locator('img, b, script, [onclick], [onerror]')).toHaveCount(0);

		// A tap pauses the video and opens the Reader's lookup sheet; Add to deck keeps the line and its time.
		await seek(page, 1);
		await bar(page).getByRole('button', { name: '你好' }).tap();
		const sheet = page.getByRole('dialog', { name: /你好/ });
		await expect(sheet).toContainText('hello');
		await sheet.getByRole('button', { name: 'Add to deck: 你好' }).click();
		await expect(sheet.getByRole('button', { name: '你好 is in study' })).toBeVisible();
		await page.keyboard.press('Escape');
		await expect(sheet).toBeHidden();

		const entryId = await learner.entryId('zh', '你好');
		const entry = await learner.api.get<{ sentences: { userId: number | null; hanzi: string; source?: object }[] }>(
			`/api/entries/${entryId}`
		);
		const own = entry.sentences.filter((s) => s.userId !== null);
		expect(own).toEqual([
			expect.objectContaining({
				hanzi: '你好，中国！',
				source: expect.objectContaining({ title: 'ep.zh', chapter: 0, paragraph: 0, time: 500 })
			})
		]);

		// Replay line: from the line's start, stopping at its end (2.5 s), the line still on screen.
		await seek(page, 2);
		await page.getByRole('button', { name: msg('reader.video.replay') }).click();
		await expect.poll(() => video(page).evaluate((v: HTMLVideoElement) => !v.paused)).toBe(true);
		await expect
			.poll(() => video(page).evaluate((v: HTMLVideoElement) => v.paused && v.currentTime), { timeout: 10_000 })
			.toBeGreaterThanOrEqual(2.5);
		expect(await video(page).evaluate((v: HTMLVideoElement) => v.currentTime)).toBeLessThan(3);
		await expect(bar(page)).toHaveText('你好，中国！');

		// The word's page names the video and the line's time.
		await page.goto(`/entry/${entryId}`);
		await expect(page.getByRole('link', { name: 'From ep.zh, 0:00' })).toBeVisible();
	});

	test('a video text from the library asks for its video again, which stays on the device', async ({
		page,
		learner
	}) => {
		await startVideo(page, learner.workspaces.zh, 'ep.zh.srt');
		await seek(page, 6);
		await expect(bar(page)).toHaveText('三个人喝茶。');
		// The line on screen is the text's reading position.
		await expect
			.poll(async () => (await learner.api.get<{ title: string; position: string }[]>('/api/library/books'))[0])
			.toMatchObject({ title: 'ep.zh', position: '0:2' });

		await page.goto('/reader');
		await page.getByRole('link', { name: /ep\.zh/ }).click();
		await expect(page).toHaveURL(/\/reader\/video\/\d+$/);
		await expect(
			page.getByText(msg('reader.video.chooseAgain', { name: 'ep.webm', length: '0:08' }))
		).toBeVisible();
		await expect(page.getByText(msg('reader.video.stays'))).toBeVisible();
		await page.getByLabel(msg('reader.video.chooseVideo')).setInputFiles(fixture('ep.webm'));
		// It opens where the learner was.
		await expect(bar(page)).toHaveText('三个人喝茶。');

		await page.getByRole('link', { name: msg('reader.video.readText') }).click();
		await expect(page).toHaveURL(/\/reader\/book\/\d+\/0$/);
		await expect(page.getByText('三个人喝茶。')).toBeVisible();
	});

	test('a file the browser cannot play is said so before anything is sent', async ({ page, learner }) => {
		await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
		await page.goto('/reader/video');
		await page.getByLabel(msg('reader.video.chooseVideo')).setInputFiles(fixture('ep.zh.srt'));
		await expect(page.getByText(msg('reader.video.unplayable'))).toBeVisible();
		await expect(page.getByRole('button', { name: msg('reader.video.start') })).toBeDisabled();
	});
});

test.describe('on a desktop', () => {
	test.use({ viewport: { width: 1280, height: 800 }, serviceWorkers: 'block' });

	test('a Japanese ASS: overrides and drawings left out, furigana as in the Reader, the popup, full screen', async ({
		page,
		learner
	}) => {
		await startVideo(page, learner.workspaces.ja, 'ep.ja.ass');
		await seek(page, 1);
		await expect(bar(page)).toHaveText('私は学生です。');
		await expect(bar(page).getByRole('button')).toHaveText(['私', '学生']);
		await seek(page, 3.5);
		await expect(bar(page)).toHaveText('学校に行く。');

		// Readings over words: the Reader's setting, changed here for the workspace.
		await page.getByRole('radio', { name: msg('reader.display.always') }).click();
		await expect(bar(page).locator('rt')).toHaveText(['がっこう', 'い']);
		await seek(page, 1);
		await expect(bar(page).locator('rt')).toHaveText(['わたし', 'がくせい']);

		// The player passes the accessibility audit the other screens do (axe.spec.ts: serious and critical findings).
		const audit = await new AxeBuilder({ page })
			.withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa'])
			.analyze();
		expect(
			audit.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical').map((v) => v.id)
		).toEqual([]);

		await bar(page).getByRole('button', { name: /学生/ }).click();
		await expect(page.getByRole('dialog', { name: /学生/ })).toContainText('student');
		await page.keyboard.press('Escape');

		// Full screen takes the video and the bar together.
		await page.getByRole('button', { name: msg('reader.video.fullScreen') }).click();
		await expect
			.poll(() =>
				page.evaluate(() => document.fullscreenElement?.contains(document.querySelector('video')) ?? false)
			)
			.toBe(true);
		expect(
			await page.evaluate(() =>
				document.fullscreenElement?.contains(document.querySelector('[role="group"][aria-label]'))
			)
		).toBe(true);
		await page.getByRole('button', { name: msg('reader.video.exitFullScreen') }).click();
		await expect.poll(() => page.evaluate(() => document.fullscreenElement === null)).toBe(true);
	});
});
