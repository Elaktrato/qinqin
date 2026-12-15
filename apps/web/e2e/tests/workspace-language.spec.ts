// Flow: the interface language per workspace (#297) at phone size. Settings → Workspaces → Interface language stores
// the current workspace's own language on the server (a merge patch of its settings) and mirrors it for the next
// start; "Use my account setting" clears it. The first test runs in English throughout (no reload); the #484 tests run
// on a phone in Japanese with an account in Japanese, where saving English must turn the interface English at once
// (the language reload) and on every later start, and switching workspaces shows each one's language.

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { readLanguage } from '../../scripts/catalogue.mjs';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const LABEL = 'Interface language in this workspace';

/** A message of the `lang` catalogue (these tests choose the language themselves, not by project). */
function text(lang: string, key: string): string {
	const value = readLanguage(lang)[key];
	if (value === undefined) throw new Error(`no message ${key} in ${lang}`);
	return value;
}

/** A language's name as the app writes it in `locale` (lib/i18n/format.ts languageName). */
function languageName(page: Page, code: string, locale: string): Promise<string> {
	return page.evaluate(
		([c, l]) =>
			new Intl.DisplayNames([l], { type: 'language', fallback: 'code', languageDisplay: 'dialect' }).of(c) ?? c,
		[code, locale]
	);
}

/** Remembers `id` as the current workspace before the first start only (a later switch is kept across reloads). */
async function rememberFirst(page: Page, id: number): Promise<void> {
	await page.addInitScript((ws) => {
		if (localStorage.getItem('qinqin.workspace') === null) localStorage.setItem('qinqin.workspace', String(ws));
	}, id);
}

/**
 * The page runs in `lang`: the header's workspace button reads in it, and then `<html lang>` says it (app.html's static
 * lang="en" is there for a moment during every reload, so the attribute alone proves nothing).
 */
async function expectInterface(page: Page, lang: string): Promise<void> {
	const prefix = text(lang, 'app.workspaces.picker.current').split('{label}')[0];
	await expect(page.getByRole('banner').getByRole('button', { name: new RegExp(`^${prefix}`) })).toBeVisible();
	await expect(page.locator('html')).toHaveAttribute('lang', lang);
}

/** Switches the workspace with the header's switcher (the phone's sheet), in the interface language `lang`. */
async function switchTo(page: Page, lang: string, code: string): Promise<void> {
	const prefix = text(lang, 'app.workspaces.picker.current').split('{label}')[0];
	await page
		.getByRole('button', { name: new RegExp(`^${prefix}`) })
		.first()
		.click();
	const name = await languageName(page, code, lang);
	await page
		.getByRole('dialog', { name: text(lang, 'app.workspaces.picker.list') })
		.getByRole('button', { name: new RegExp(`^${name}`) })
		.click();
}

function saved(page: Page) {
	return page.waitForResponse((r) => r.request().method() === 'PUT' && /\/api\/workspaces\/\d+$/.test(r.url()));
}

test('a workspace chooses its interface language and goes back to the account setting', async ({ page, learner }) => {
	const zh = learner.workspaces['zh'];
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), zh);
	await page.goto('/settings?tab=workspaces');
	const select = page.getByLabel(LABEL);
	await expect(select).toHaveValue('');
	await expect(select.locator('option').first()).toHaveText('Use my account setting (English)');
	await expectNoSidewaysScroll(page, 'Settings → Workspaces with the interface language');

	// Choose English: stored with the workspace and mirrored; the page keeps running (same catalogue, no reload).
	let navigations = 0;
	page.on('framenavigated', (frame) => {
		if (frame === page.mainFrame()) navigations++;
	});
	await select.selectOption('en');
	const put = saved(page);
	await page.getByRole('button', { name: 'Save language' }).first().click();
	const body = (await put).request().postDataJSON();
	expect(body).toEqual({ settings: { interfaceLanguage: 'en' } });
	await expect
		.poll(() => page.evaluate((id) => localStorage.getItem(`qq.interfaceLanguage.workspace.${id}`), zh))
		.toBe('en');
	expect(navigations).toBe(0);
	const list = await learner.api.get<{ id: number; settings: Record<string, unknown> }[]>('/api/workspaces');
	expect(list.find((w) => w.id === zh)?.settings.interfaceLanguage).toBe('en');

	// A new start opens in it and shows the stored choice.
	await page.reload();
	await expect(page.getByLabel(LABEL)).toHaveValue('en');
	await expect(page.locator('html')).toHaveAttribute('lang', 'en');

	// Back to the account setting: the key is removed, and so is the mirror.
	await page.getByLabel(LABEL).selectOption('');
	const cleared = saved(page);
	await page.getByRole('button', { name: 'Save language' }).first().click();
	expect((await cleared).request().postDataJSON()).toEqual({ settings: { interfaceLanguage: null } });
	await expect
		.poll(() => page.evaluate((id) => localStorage.getItem(`qq.interfaceLanguage.workspace.${id}`), zh))
		.toBeNull();
	const after = await learner.api.get<{ id: number; settings: Record<string, unknown> }[]>('/api/workspaces');
	expect(after.find((w) => w.id === zh)?.settings).not.toHaveProperty('interfaceLanguage');
});

test.describe('#484: a phone in Japanese, an account in Japanese', () => {
	test.use({ locale: 'ja-JP' });

	test('saving English in the Chinese workspace turns the interface English at once and on every later start', async ({
		page,
		learner
	}) => {
		await learner.api.call('PUT', '/api/me/interface-language', { language: 'ja' });
		const zh = learner.workspaces['zh'];
		await rememberFirst(page, zh);
		await page.goto('/settings?tab=workspaces');
		await expectInterface(page, 'ja');
		const select = page.getByLabel(text('ja', 'settings.workspaces.interfaceLanguage.label'));
		await expect(select).toHaveValue('');

		// 表示言語 → English → 言語を保存: the page reloads into English (the hint says so).
		await select.selectOption('en');
		const put = saved(page);
		await page
			.getByRole('button', { name: text('ja', 'settings.workspaces.interfaceLanguage.save') })
			.first()
			.click();
		expect((await put).request().postDataJSON()).toEqual({ settings: { interfaceLanguage: 'en' } });
		await expectInterface(page, 'en');
		await expect(page.getByLabel(LABEL)).toHaveValue('en');
		await expect(page.getByRole('button', { name: 'Save language' }).first()).toBeVisible();

		// The app opened again (a new start in the same tab, and one in a new tab): English, no Japanese first.
		await page.reload();
		await expectInterface(page, 'en');
		await expect(page.getByLabel(LABEL)).toHaveValue('en');
		const again = await page.context().newPage();
		await again.goto('/settings?tab=workspaces');
		await expectInterface(again, 'en');
		await expect(again.getByLabel(LABEL)).toHaveValue('en');
		await again.close();
	});

	test("switching between the Japanese and the Chinese workspace shows each one's language", async ({
		page,
		learner
	}) => {
		await learner.api.call('PUT', '/api/me/interface-language', { language: 'ja' });
		await learner.api.call('PUT', `/api/workspaces/${learner.workspaces['zh']}`, {
			settings: { interfaceLanguage: 'en' }
		});
		await rememberFirst(page, learner.workspaces['ja']);
		await page.goto('/search');
		await expectInterface(page, 'ja');

		await switchTo(page, 'ja', 'zh');
		await expectInterface(page, 'en');
		await expect
			.poll(() => page.evaluate(() => localStorage.getItem('qinqin.workspace')))
			.toBe(String(learner.workspaces['zh']));

		await switchTo(page, 'en', 'ja');
		await expectInterface(page, 'ja');
		await page.reload();
		await expectInterface(page, 'ja');
	});
});

// #549: Chromium reports its own languages (en-US) to a page while it is being left, not the ones Playwright's locale
// emulates. A page left as soon as it showed Japanese could still be following the account's language (`me` and the
// workspace list arriving late): it mirrored English for the next start and set the language-reload marker, so the
// next page started in English and, when it was a reload, stayed in English (the boot-retry spec's flake, CI run
// 49006734621). A page load now decides with the browser languages its start read.
test.describe('#549: a browser in Japanese and an account that follows it', () => {
	test.use({ locale: 'ja-JP', serviceWorkers: 'block' });

	test('pages left as soon as they show Japanese start the next page in Japanese too', async ({ page }) => {
		for (const path of ['/stats', '/practice', '/sources']) {
			await page.goto(path);
			await expect(page.locator('html')).toHaveAttribute('lang', 'ja');
			await page.reload();
			await expect(page.locator('html')).toHaveAttribute('lang', 'ja');
		}
	});
});
