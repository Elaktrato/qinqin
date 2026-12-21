// Look up from a photo (#467), on a 360 px phone: Search's camera button opens the photo lookup; a photo of a Chinese
// and of a Japanese sign (e2e/fixtures/photo-lookup, rendered by its render.py) is read by the server's Tesseract and
// gives tappable words that open the Reader's lookup sheet, add a word to a deck and count in the lookup history;
// a vertical sign is read inside a drawn box; Send to Reader keeps the text as a Reader text with the photo; and a
// device that cannot reach the server is told that reading needs it. CI installs Tesseract with the Chinese and
// Japanese models (.github/workflows/build.yml), as the published image has them.

import type { Page } from '@playwright/test';
import { fileURLToPath } from 'node:url';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true, serviceWorkers: 'block' });

const fixture = (name: string): string => fileURLToPath(new URL(`../fixtures/photo-lookup/${name}`, import.meta.url));

/** Opens the photo lookup from Search in the learner's `workspace` and chooses the fixture photo `name`. */
async function choosePhoto(page: Page, workspace: number, name: string): Promise<void> {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), workspace);
	await page.goto('/search');
	await page.getByRole('link', { name: msg('search.byPhoto') }).click();
	await expect(page).toHaveURL(/\/search\/photo$/);
	await expect(page.getByRole('heading', { level: 1, name: msg('search.photo.title') })).toBeVisible();
	await expect(page.getByText(msg('search.photo.privacy'))).toBeVisible();
	await page.getByLabel(msg('search.photo.choose')).setInputFiles(fixture(name));
	await expect(page.getByRole('application', { name: msg('search.photo.boxLabel') })).toBeVisible();
	await expect(page.getByText(msg('search.photo.offlineNote'))).toBeVisible();
}

/** Reads the chosen photo on the server and waits for the words. */
async function read(page: Page): Promise<void> {
	await page.getByRole('button', { name: msg('search.photo.read') }).click();
	await expect(page.getByText(msg('search.photo.readByServer'))).toBeVisible();
	await expect(page.getByText(msg('search.photo.tapWord'))).toBeVisible();
}

const words = (page: Page) => page.getByRole('group', { name: msg('search.photo.wordsLabel') });

test('a Chinese sign: its words open the lookup sheet, go to a deck and into the lookup history', async ({
	page,
	learner
}) => {
	await choosePhoto(page, learner.workspaces.zh, 'zh-sign.jpg');
	await read(page);
	// chi_sim+chi_tra read 烟 as its traditional form; both forms are in the dictionary.
	await expect(words(page).getByRole('button')).toHaveText(['禁止', '吸煙', '出口']);
	await expect(page.getByRole('img', { name: msg('search.photo.photoAlt') })).toBeVisible();
	await expectNoSidewaysScroll(page, '/search/photo with the words');

	// The recorder saves the look-up a few seconds after the last one (lib/lookups/recorder.ts).
	const saved = page.waitForResponse(
		(r) => r.request().method() === 'PUT' && /\/api\/rows\/lookups(\?|$)/.test(r.url()) && r.ok()
	);
	await words(page).getByRole('button', { name: '禁止' }).tap();
	const sheet = page.getByRole('dialog', { name: /禁止/ });
	await expect(sheet).toBeVisible();
	await expect(sheet).toContainText('to prohibit');
	await sheet.getByRole('button', { name: 'Add to deck: 禁止' }).click();
	await expect(sheet.getByRole('button', { name: '禁止 is in study' })).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(sheet).toBeHidden();

	// The look-up is in the history, as one from Search.
	await saved;
	await page.goto('/lookups');
	await expect(page.getByRole('main')).toContainText('禁止');
});

test('a Japanese sign: tappable words beside plain text, and Send to Reader keeps the text with its photo', async ({
	page,
	learner
}) => {
	await choosePhoto(page, learner.workspaces.ja, 'ja-sign.jpg');
	await read(page);
	await expect(words(page).getByRole('button')).toHaveText(['東京駅', '出口', 'こちら']);
	// は has no entry of its own in the test dictionary: plain text between the words.
	await expect(words(page)).toContainText('出口はこちら');

	await words(page).getByRole('button', { name: 'こちら' }).tap();
	const sheet = page.getByRole('dialog', { name: /こちら/ });
	await expect(sheet).toContainText('this way');
	await page.keyboard.press('Escape');
	await expect(sheet).toBeHidden();

	await page.getByRole('button', { name: msg('search.photo.sendToReader') }).click();
	await expect(page).toHaveURL(/\/reader\/book\/\d+\/0$/);
	await expect(page.getByText('出口はこちら')).toBeVisible();
	await page.getByRole('button', { name: msg('reader.book.photo.show') }).click();
	await expect(page.getByRole('img', { name: msg('reader.book.photo.alt') })).toBeVisible();
	await expect(page.getByText(msg('reader.book.photo.note'))).toBeVisible();
	await expectNoSidewaysScroll(page, 'the Reader text sent from a photo');
});

test('a vertical Japanese sign is read inside the box drawn around it', async ({ page, learner }) => {
	await choosePhoto(page, learner.workspaces.ja, 'ja-vertical-sign.jpg');
	// The sign fills the middle of the photo: a box from a quarter to three quarters across, 29 % to 71 % down.
	const photo = page.getByRole('application', { name: msg('search.photo.boxLabel') });
	await photo.scrollIntoViewIfNeeded();
	const area = (await photo.boundingBox())!;
	await page.mouse.move(area.x + area.width * 0.25, area.y + area.height * 0.29);
	await page.mouse.down();
	await page.mouse.move(area.x + area.width * 0.5, area.y + area.height * 0.5, { steps: 4 });
	await page.mouse.move(area.x + area.width * 0.75, area.y + area.height * 0.71, { steps: 4 });
	await page.mouse.up();
	await expect(page.getByTestId('photo-box')).toBeVisible();
	await expect(page.getByRole('button', { name: msg('search.photo.clearBox') })).toBeVisible();

	const vertical = page.getByRole('switch', { name: msg('search.photo.vertical') });
	await vertical.click();
	await expect(vertical).toHaveAttribute('aria-checked', 'true');
	await read(page);
	// One line per column, right to left.
	await expect(words(page).getByRole('button')).toHaveText(['定休日', '月曜日']);
});

test('without the server, the page says that reading a photo needs it', async ({ page, learner, context }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	// The connection goes once the page knows what the server can read: the read itself is what fails. The answer is
	// waited for in full, its body too (#765): a response's headers come first, and a body still on its way when the
	// connection goes is lost.
	const known = page.waitForResponse((r) => /\/api\/recognize\?workspace=/.test(r.url()) && r.ok());
	await page.goto('/search/photo');
	await expect(page.getByRole('heading', { level: 1, name: msg('search.photo.title') })).toBeVisible();
	expect(await (await known).finished()).toBeNull();
	await context.setOffline(true);
	await expect(page.getByText(msg('search.photo.offlineTitle'))).toBeVisible();

	await page.getByLabel(msg('search.photo.choose')).setInputFiles(fixture('zh-sign.jpg'));
	await page.getByRole('button', { name: msg('search.photo.read') }).click();
	await expect(page.getByText(msg('search.photo.offlineText'))).toBeVisible();
	await expect(page.getByRole('button', { name: msg('search.photo.read') })).toBeVisible();
	await context.setOffline(false);
});
