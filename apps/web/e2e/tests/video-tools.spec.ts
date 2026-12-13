// The video player's study tools (#554, stage 2), with the fixture video of video.spec.ts (e2e/fixtures/video:
// eight seconds of one colour and a tone) and its Chinese SRT or Japanese ASS file: previous and next line, a second
// subtitle (an English SRT written for these tests) hidden until shown and kept on the device, pause after each
// line, slower playback, the A–B loop and the keyboard. The video itself is never sent; the second subtitle goes
// through the import's lines=1, which stores nothing. Time moves only by playing where a test is about playing.

import AxeBuilder from '@axe-core/playwright';
import type { Locator, Page } from '@playwright/test';
import { fileURLToPath } from 'node:url';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { interfaceLang, msg } from '../support/messages';

const fixture = (name: string): string => fileURLToPath(new URL(`../fixtures/video/${name}`, import.meta.url));

/** Starts the fixture video with `subtitles` in `workspace` from the video page; nothing of the video is sent. */
async function startVideo(page: Page, workspace: number, subtitles: string): Promise<void> {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), workspace);
	page.on('request', (r) => {
		const body = r.postDataBuffer();
		if (body?.includes(Buffer.from([0x1a, 0x45, 0xdf, 0xa3])))
			expect.soft(r.url(), 'a request carried the video').toBe('');
	});
	await page.goto('/reader/video');
	await page.getByLabel(msg('reader.video.chooseVideo')).setInputFiles(fixture('ep.webm'));
	await expect(page.getByText(msg('reader.video.chosenVideo', { name: 'ep.webm', length: '0:08' }))).toBeVisible();
	await page.getByLabel(msg('reader.video.chooseSubtitles')).setInputFiles(fixture(subtitles));
	await page.getByRole('button', { name: msg('reader.video.start') }).click();
	await expect(page).toHaveURL(/\/reader\/video\/\d+$/);
}

const bar = (page: Page): Locator => page.getByRole('group', { name: msg('reader.video.subtitles') });
const line = (page: Page): Locator => bar(page).locator('p[data-p]');
const video = (page: Page): Locator => page.locator('video');
const time = (page: Page): Promise<number> => video(page).evaluate((v: HTMLVideoElement) => v.currentTime);
const paused = (page: Page): Promise<boolean> => video(page).evaluate((v: HTMLVideoElement) => v.paused);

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

const rate = (n: number): string => msg('reader.video.speedRate', { rate: n.toLocaleString(interfaceLang()) });

test.describe('on a phone', () => {
	test.use({ viewport: PHONE, hasTouch: true, isMobile: true, serviceWorkers: 'block' });

	test('previous and next line, a second subtitle kept on the device, pause after each line, slower', async ({
		page,
		learner
	}) => {
		await startVideo(page, learner.workspaces.zh, 'ep.zh.srt');
		await seek(page, 1);
		await expect(line(page)).toHaveText('你好，中国！');

		// Next and previous line: the video goes to the line's start.
		await page.getByRole('button', { name: msg('reader.video.next') }).click();
		await expect(line(page)).toHaveText('我学习中文。');
		expect(await time(page)).toBeCloseTo(3, 1);
		await page.getByRole('button', { name: msg('reader.video.previous') }).click();
		await expect(line(page)).toHaveText('你好，中国！');
		expect(await time(page)).toBeCloseTo(0.5, 1);
		await expect(page.getByRole('button', { name: msg('reader.video.previous') })).toBeDisabled();

		// The study tools are one button away; the second subtitle is read by the import, which keeps nothing.
		await page.getByRole('button', { name: msg('reader.video.tools') }).click();
		const tools = page.getByRole('dialog', { name: msg('reader.video.tools') });
		await expect(tools).toBeVisible();
		const read = page.waitForRequest(
			(r) => r.url().endsWith('/api/library/import') && (r.postData() ?? '').includes('name="lines"')
		);
		await tools.getByLabel(msg('reader.video.secondAdd')).setInputFiles(fixture('ep.en.srt'));
		await read;
		await expect(tools.getByText('ep.en.srt')).toBeVisible();
		await expect(tools.getByRole('switch', { name: msg('reader.video.secondAlways') })).toHaveAttribute(
			'aria-checked',
			'false'
		);
		await expectNoSidewaysScroll(page, 'the study tools');
		await tools.getByRole('button', { name: msg('common.action.close') }).click();
		await expect(tools).toBeHidden();
		expect(await learner.api.get<unknown[]>('/api/library/books')).toHaveLength(1);

		// Hidden by default: shown for the line on screen when asked, hidden again on the next line.
		await expect(bar(page).getByText('Hello, China!')).toHaveCount(0);
		await bar(page)
			.getByRole('button', { name: msg('reader.video.secondShow') })
			.click();
		await expect(bar(page).getByText('Hello, China!')).toBeVisible();
		await page.getByRole('button', { name: msg('reader.video.next') }).click();
		await expect(line(page)).toHaveText('我学习中文。');
		await expect(bar(page).getByText('I study Chinese.')).toHaveCount(0);
		await expect(bar(page).getByRole('button', { name: msg('reader.video.secondShow') })).toBeVisible();
		await expectNoSidewaysScroll(page, 'the player with a second subtitle');

		// Pause after each line, and a slower speed, remembered on this device.
		await page.getByRole('button', { name: msg('reader.video.tools') }).click();
		await tools.getByRole('switch', { name: msg('reader.video.pauseAfter') }).click();
		await tools.getByRole('radio', { name: rate(0.75) }).click();
		await tools.getByRole('button', { name: msg('common.action.close') }).click();
		expect(await video(page).evaluate((v: HTMLVideoElement) => v.playbackRate)).toBe(0.75);
		await expect(page.getByText(msg('reader.video.pausesAfter'))).toBeVisible();
		await seek(page, 4.2);
		await video(page).evaluate((v: HTMLVideoElement) => v.play());
		await expect.poll(() => paused(page), { timeout: 10_000 }).toBe(true);
		expect(await time(page)).toBeGreaterThanOrEqual(5);
		expect(await time(page)).toBeLessThan(5.5);
		await expect(line(page)).toHaveText('我学习中文。');

		// Opened again with its video, the player finds the second subtitle and the tools on this device.
		await page.reload();
		await page.getByLabel(msg('reader.video.chooseVideo')).setInputFiles(fixture('ep.webm'));
		await expect(bar(page).getByRole('button', { name: msg('reader.video.secondShow') })).toBeVisible();
		expect(await video(page).evaluate((v: HTMLVideoElement) => v.playbackRate)).toBe(0.75);
		await page.getByRole('button', { name: msg('reader.video.tools') }).click();
		await tools.getByRole('switch', { name: msg('reader.video.secondAlways') }).click();
		await tools.getByRole('button', { name: msg('common.action.close') }).click();
		await expect(bar(page).getByText('I study Chinese.')).toBeVisible();
		await expect(bar(page).getByRole('button', { name: msg('reader.video.secondHide') })).toBeVisible();
	});
});

test.describe('on a desktop', () => {
	test.use({ viewport: { width: 1280, height: 800 }, serviceWorkers: 'block' });

	test('the keyboard: lines, play, speed, the A–B loop, the second subtitle, full screen, the ? list', async ({
		page,
		learner
	}) => {
		await startVideo(page, learner.workspaces.ja, 'ep.ja.ass');
		await seek(page, 1);
		await expect(line(page)).toHaveText('私は学生です。');
		await page.locator('body').click({ position: { x: 5, y: 5 } });

		await page.keyboard.press('.');
		await expect(line(page)).toHaveText('学校に行く。');
		await page.keyboard.press('ArrowRight');
		await expect(line(page)).toHaveText('水を飲む。本を読む。');
		await page.keyboard.press(',');
		await page.keyboard.press('ArrowLeft');
		await expect(line(page)).toHaveText('私は学生です。');

		await page.keyboard.press('s');
		expect(await video(page).evaluate((v: HTMLVideoElement) => v.playbackRate)).toBe(0.75);
		await page.keyboard.press('s');
		await page.keyboard.press('s');
		expect(await video(page).evaluate((v: HTMLVideoElement) => v.playbackRate)).toBe(1);

		await page.keyboard.press('p');
		await expect(page.getByText(msg('reader.video.pausesAfter'))).toBeVisible();
		await page.keyboard.press('p');
		await expect(page.getByText(msg('reader.video.pausesAfter'))).toHaveCount(0);

		// L on line 1 is A, L again on line 1 is B: the line plays again and again (0.5 s to 2.5 s) until stopped.
		await page.keyboard.press('l');
		await expect(page.getByText(msg('reader.video.loopFrom', { n: 1 }))).toBeVisible();
		await page.keyboard.press('l');
		await expect(page.getByText(msg('reader.video.loopingLine', { n: 1 }))).toBeVisible();
		await page.keyboard.press('Space');
		await expect.poll(() => paused(page)).toBe(false);
		await video(page).evaluate(
			(v: HTMLVideoElement) =>
				new Promise<void>((resolve) => {
					const back = (): void => {
						if (v.currentTime < 1) resolve();
						else requestAnimationFrame(back);
					};
					v.addEventListener('seeked', back, { once: true });
				})
		);
		expect(await paused(page)).toBe(false);
		await expect(line(page)).toHaveText('私は学生です。');
		await page.keyboard.press('k');
		await expect.poll(() => paused(page)).toBe(true);
		await page.getByRole('button', { name: msg('reader.video.loopStop') }).click();
		await expect(page.getByText(msg('reader.video.loopingLine', { n: 1 }))).toHaveCount(0);

		// R replays the line; T shows the second subtitle once there is one (none yet: nothing happens).
		await page.keyboard.press('t');
		await expect(bar(page).getByRole('button', { name: msg('reader.video.secondShow') })).toHaveCount(0);

		// The study tools pass the accessibility audit the other screens do (serious and critical findings).
		await page.getByRole('button', { name: msg('reader.video.tools') }).click();
		await expect(page.getByRole('dialog', { name: msg('reader.video.tools') })).toBeVisible();
		const audit = await new AxeBuilder({ page })
			.withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa'])
			.analyze();
		expect(
			audit.violations.filter((v) => v.impact === 'serious' || v.impact === 'critical').map((v) => v.id)
		).toEqual([]);
		await page.keyboard.press('Escape');
		await expect(page.getByRole('dialog', { name: msg('reader.video.tools') })).toBeHidden();

		// F: full screen with the subtitle bar; ? lists the video's keys.
		await page.keyboard.press('f');
		await expect.poll(() => page.evaluate(() => document.fullscreenElement !== null)).toBe(true);
		await page.keyboard.press('f');
		await expect.poll(() => page.evaluate(() => document.fullscreenElement === null)).toBe(true);
		await page.keyboard.press('?');
		const overlay = page.getByRole('dialog', { name: msg('app.shortcuts.title') });
		await expect(overlay.getByRole('heading', { level: 3, name: msg('app.shortcuts.scope.video') })).toBeVisible();
		await expect(overlay.locator('[data-shortcut="video.loop"]')).toContainText('L');
	});
});
