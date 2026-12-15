// The phone's own navigation bar (#483): on Android the app draws edge to edge, under the system bars, so every bar
// pinned to the bottom must keep its buttons above the navigation bar (gesture or 3-button). The Android shell
// reports the bars as env(safe-area-inset-*) (WebView 140+), or in Capacitor's `css` mode as --safe-area-inset-* on
// :root, exactly as this spec sets them; a phone browser and the installed app report env(), which the spec emulates
// through the DevTools protocol. 48 px is the 3-button navigation bar (gesture navigation is shorter).

import type { Locator, Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { PHONE } from '../support/layout';
import { addCards } from '../support/study';
import { msg, startButton } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const NAV_BAR = 48;
/** The status bar at the top (24 dp on most phones). */
const STATUS_BAR = 24;

const GLOSS: Record<string, string> = { 你好: 'hello', 学习: 'to study', 中国: 'China' };

/** The Android shell's way: the insets as CSS variables on :root (set again on every page load, like the shell). */
async function shellNavigationBar(page: Page): Promise<void> {
	await page.addInitScript(
		(px) => {
			const set = () => {
				document.documentElement.style.setProperty('--safe-area-inset-top', `${px.top}px`);
				document.documentElement.style.setProperty('--safe-area-inset-bottom', `${px.bottom}px`);
			};
			if (document.documentElement) set();
			else document.addEventListener('readystatechange', set, { once: true });
		},
		{ top: STATUS_BAR, bottom: NAV_BAR }
	);
}

/** A phone browser's way: env(safe-area-inset-bottom), emulated by Chromium. */
async function browserNavigationBar(page: Page): Promise<void> {
	const cdp = await page.context().newCDPSession(page);
	await cdp.send(
		'Emulation.setSafeAreaInsetsOverride' as never,
		{ insets: { top: STATUS_BAR, left: 0, right: 0, bottom: NAV_BAR } } as never
	);
}

/** The element's bottom edge is above the navigation bar. */
async function expectAboveNavigationBar(target: Locator, what: string): Promise<void> {
	await expect(target).toBeVisible();
	const box = await target.boundingBox();
	expect(box, `${what} is rendered`).not.toBeNull();
	const bottom = box!.y + box!.height;
	expect(
		bottom,
		`${what}: bottom edge at ${bottom}, the navigation bar starts at ${PHONE.height - NAV_BAR}`
	).toBeLessThanOrEqual(PHONE.height - NAV_BAR + 0.5);
}

async function switchToChinese(page: Page): Promise<void> {
	await page.goto('/search');
	await page.getByRole('button', { name: 'Workspace: Japanese' }).click();
	await page
		.getByRole('dialog', { name: 'Workspaces' })
		.getByRole('button', { name: /^Chinese/ })
		.click();
	await expect(page.getByRole('button', { name: 'Workspace: Chinese' })).toBeVisible();
}

for (const [how, setUp] of [
	['the Android shell', shellNavigationBar],
	['a phone browser', browserNavigationBar]
] as const) {
	test(`the course player's buttons stay above the navigation bar (${how})`, async ({ page }) => {
		await setUp(page);
		await switchToChinese(page);
		await page.goto('/courses/play/e2e-zh-course/first/words-1');
		await expect(page.getByRole('navigation', { name: 'Main' })).toHaveCount(0);
		await expectAboveNavigationBar(page.getByRole('button', { name: 'Start lesson' }), 'Start lesson');
		await page.getByRole('button', { name: 'Start lesson' }).click();
		await expect(page.getByLabel('New word')).toBeVisible();
		await expectAboveNavigationBar(page.getByRole('button', { name: 'Continue' }), 'Continue');
		// Through the lesson to its summary: its actions end the page.
		for (let i = 0; i < 2; i++) {
			await expect(page.getByLabel('New word')).toBeVisible();
			await page.getByRole('button', { name: 'Continue' }).click();
		}
		for (let i = 0; i < 6 && (await page.locator('.question').count()) > 0; i++) {
			const prompt = (await page.locator('.question .prompt').textContent())?.trim() ?? '';
			const pair = Object.entries(GLOSS).find(([word, gloss]) => word === prompt || gloss === prompt)!;
			await page.getByRole('button', { name: pair[0] === prompt ? pair[1] : pair[0], exact: true }).click();
			await expectAboveNavigationBar(page.getByRole('button', { name: 'Continue' }), 'Continue after an answer');
			await page.getByRole('button', { name: 'Continue' }).click();
		}
		await expect(page.getByRole('heading', { level: 1, name: 'Lesson done' })).toBeVisible();
		// The summary's actions end the page (not pinned): scrolled to the end, they clear the navigation bar.
		await page.evaluate(() => window.scrollTo(0, document.scrollingElement!.scrollHeight));
		await expectAboveNavigationBar(page.getByRole('link', { name: 'Back to the course' }), 'Back to the course');
	});

	test(`the bottom bar's places and a sheet's last row stay above the navigation bar (${how})`, async ({ page }) => {
		await setUp(page);
		await page.goto('/search');
		const bar = page.getByRole('navigation', { name: 'Main' });
		await expect(bar.getByRole('link')).toHaveCount(5);
		for (const link of await bar.getByRole('link').all())
			await expectAboveNavigationBar(link, `bottom bar ${await link.textContent()}`);
		// The bar's band (its background) still reaches the screen's bottom edge, under the navigation bar.
		const box = (await page.locator('div[data-bottom-bar]').boundingBox())!;
		expect(Math.abs(box.y + box.height - PHONE.height)).toBeLessThanOrEqual(1);

		await page.getByRole('button', { name: 'Workspace: Japanese' }).click();
		const sheet = page.getByRole('dialog', { name: 'Workspaces' });
		const last = sheet.getByRole('button').last();
		await last.scrollIntoViewIfNeeded();
		await expectAboveNavigationBar(last, 'the last row of the Workspaces sheet');
	});

	test(`the study session's answer buttons stay above the navigation bar (${how})`, async ({ page, learner }) => {
		await addCards(learner, 'ja', [{ kind: 'vocab', written: '水' }]);
		await setUp(page);
		await page.goto('/study');
		await page
			.getByRole('dialog', { name: msg('study.start.title') })
			.getByRole('button', { name: startButton() })
			.click();
		const show = page.getByRole('button', { name: msg('flashcards.card.showAnswer') });
		await expectAboveNavigationBar(show, 'Show answer');
		await show.click();
		await expectAboveNavigationBar(page.getByRole('button', { name: /^Good/ }), 'Good');
	});
}

/** The status bar strip of the frame (routes/+layout.svelte, .frame::before): fixed at the top, its height. */
async function statusStrip(page: Page): Promise<{ position: string; height: number; zIndex: string }> {
	return page.evaluate(() => {
		const st = getComputedStyle(document.querySelector('.frame')!, '::before');
		return { position: st.position, height: parseFloat(st.height) || 0, zIndex: st.zIndex };
	});
}

for (const [how, setUp] of [
	['the Android shell', shellNavigationBar],
	['a phone browser', browserNavigationBar]
] as const) {
	test(`the top bar starts below the status bar and scrolled content never shows through it (${how})`, async ({
		page
	}) => {
		await setUp(page);
		await page.goto('/settings?tab=appearance');
		const banner = page.getByRole('banner').first();
		await expect(banner).toBeVisible();
		expect((await banner.boundingBox())!.y, 'the top bar starts below the status bar').toBeGreaterThanOrEqual(
			STATUS_BAR - 0.5
		);
		await page.evaluate(() => window.scrollTo(0, 400));
		await expect.poll(() => page.evaluate(() => window.scrollY)).toBeGreaterThan(100);
		// The strip covers the status bar, over the page content (the top bar scrolled away with the page).
		expect(await statusStrip(page)).toEqual({ position: 'fixed', height: STATUS_BAR, zIndex: '50' });
	});
}

test('without a status bar (a desktop or phone browser without insets) there is no strip and no gap', async ({
	page
}) => {
	await page.goto('/settings?tab=appearance');
	const banner = page.getByRole('banner').first();
	await expect(banner).toBeVisible();
	expect((await banner.boundingBox())!.y).toBe(0);
	expect((await statusStrip(page)).height).toBe(0);
});
