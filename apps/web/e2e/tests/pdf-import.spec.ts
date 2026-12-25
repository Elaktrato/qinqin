// PDFs in the Reader (#469): a Chinese PDF with a text layer is read on the device (pdf.js in its worker, under the
// app's content security policy and Trusted Types) and added as one chapter per page, read with the lookup popup and
// its page shown beside the text from the PDF kept on this device; a Japanese PDF set vertically with a predefined
// CMap opens as vertical text; a scanned Chinese PDF is read page by page with the server's Tesseract, each page's
// picture beside its text, and added. The fixtures are made by e2e/fixtures/pdf/render.py. CI installs Tesseract with
// the Chinese models (.github/workflows/build.yml), as the published image has them.

import AxeBuilder from '@axe-core/playwright';
import type { Page } from '@playwright/test';
import { fileURLToPath } from 'node:url';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg, msgPattern } from '../support/messages';
import { pointAt } from '../support/pointer';

// As in vertical-text.spec.ts: no transition moves the vertical column while it is pointed at.
test.use({ reducedMotion: 'reduce' });

const fixture = (name: string): string => fileURLToPath(new URL(`../fixtures/pdf/${name}`, import.meta.url));

/** The serious and critical WCAG 2.2 AA findings inside the page's main region (as axe.spec.ts audits a route). */
async function axeFindings(page: Page): Promise<string[]> {
	const tags = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa'];
	const result = await new AxeBuilder({ page }).include('main').withTags(tags).analyze();
	return result.violations
		.filter((v) => v.impact === 'serious' || v.impact === 'critical')
		.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(' | ')}`);
}

/** Opens Add text in the learner's `workspace` and chooses the fixture PDF `name` in the File tab. */
async function choosePdf(page: Page, workspace: number, name: string): Promise<void> {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), workspace);
	await page.goto('/reader/import');
	await page.getByRole('tab', { name: msg('reader.import.tab.file') }).click();
	await expect(page.getByText(msg('reader.import.fileHint'))).toBeVisible();
	await page.getByLabel(msg('reader.import.fileLabel')).setInputFiles(fixture(name));
	await page.getByRole('button', { name: msg('reader.import.next') }).click();
	await expect(page.getByText(msg('reader.pdf.privacy'))).toBeVisible();
}

/** The check step: the title, the format and the pages as chapters; Import adds the book and Read opens it. */
async function importChecked(page: Page, title: string, chapters: string[]): Promise<void> {
	const confirm = page.getByRole('region', { name: msg('reader.import.confirmHeading') });
	await expect(confirm).toBeVisible();
	await expect(confirm.getByLabel(msg('reader.import.titleLabel'))).toHaveValue(title);
	await expect(confirm).toContainText(msg('reader.import.format.pdf'));
	await expect(confirm.getByRole('list', { name: /chapters?$/ }).getByRole('listitem')).toHaveText(chapters);
	await confirm.getByRole('button', { name: msg('reader.import.import') }).click();
	await page.getByRole('link', { name: msg('reader.import.read') }).click();
	await expect(page).toHaveURL(/\/reader\/book\/\d+\/0$/);
}

test('a Chinese PDF with a text layer: one chapter per page, looked up, its page shown from this device', async ({
	page,
	learner
}) => {
	// Only the pages' text goes to the server: the import's file part is JSON, never the PDF.
	const sent: string[] = [];
	page.on('request', (r) => {
		if (r.url().endsWith('/api/library/import')) sent.push(r.postData() ?? '');
	});
	await choosePdf(page, learner.workspaces.zh, 'zh-text.pdf');
	// Back from the check step keeps the pages read: Next checks them again without reading the PDF again.
	const confirm = page.getByRole('region', { name: msg('reader.import.confirmHeading') });
	await confirm.getByRole('button', { name: msg('common.action.back') }).click();
	await expect(confirm).toBeHidden();
	await page.getByRole('button', { name: msg('reader.import.next') }).click();
	await importChecked(page, '中文课本', ['p. 1', 'p. 2']);
	expect(sent.length).toBe(3);
	for (const body of sent) {
		expect(body).toContain('application/json');
		expect(body).toContain('"page":1');
		expect(body).not.toContain('%PDF');
	}

	await expect(page.getByRole('heading', { level: 2, name: 'p. 1' })).toBeVisible();
	// The page's toggle shows once this device's copy of the PDF is found (above the text: wait before pointing).
	await expect(page.getByRole('button', { name: msg('reader.pdf.showPage') })).toBeVisible();
	const paragraph = page.getByText('你好！我在中国学习。我喝茶。');
	await expect(paragraph).toBeVisible();
	await pointAt(page, paragraph, '学');
	const popup = page.getByRole('dialog', { name: /学习/ });
	await expect(popup).toBeVisible();
	await expect(popup).toContainText('to study');
	await page.keyboard.press('Escape');
	await expect(popup).toBeHidden();

	// The page, drawn on the device from the PDF this device keeps.
	await page.getByRole('button', { name: msg('reader.pdf.showPage') }).click();
	const image = page.getByRole('img', { name: msg('reader.pdf.pageAlt', { page: 1 }) });
	await expect(image).toBeVisible();
	expect(await image.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(1000);
	await expect(page.getByText(msg('reader.pdf.pageNote'))).toBeVisible();

	// The next page is the next chapter.
	await page.getByRole('link', { name: msgPattern('reader.book.nextChapterOf') }).click();
	await expect(page.getByRole('heading', { level: 2, name: 'p. 2' })).toBeVisible();
	await expect(page.getByText('你好，我们一起学习吧。')).toBeVisible();
});

test('a Japanese PDF set vertically (a predefined CMap, fonts not embedded) opens as vertical text', async ({
	page,
	learner
}) => {
	await choosePdf(page, learner.workspaces.ja, 'ja-vertical.pdf');
	await importChecked(page, '日本語の本', ['p. 1', 'p. 2']);
	await expect(page.locator('article.vertical')).toBeVisible();
	await expect(page.getByRole('button', { name: msg('reader.pdf.showPage') })).toBeVisible();
	await expect(page.getByText('私は学校に行きます。')).toBeVisible();
	// The indented column is a paragraph of its own.
	const paragraph = page.getByText('水を飲みます。');
	await expect(paragraph).toBeVisible();
	await pointAt(page, paragraph, '水');
	const popup = page.getByRole('dialog', { name: /水/ });
	await expect(popup).toContainText('water');
});

test.describe('on a phone', () => {
	test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

	test('a scanned Chinese PDF is read page by page by the server, each page beside its text, and added', async ({
		page,
		learner
	}) => {
		await choosePdf(page, learner.workspaces.zh, 'zh-scanned.pdf');
		await expect(page.getByText(msg('reader.pdf.scannedAll', { count: 2 }))).toBeVisible();
		await expect(page.getByText(msg('reader.pdf.offlineNote'))).toBeVisible();
		await page.getByRole('button', { name: msg('reader.pdf.readPages', { count: 2 }) }).click();

		const scans = page.getByRole('list', { name: msg('reader.pdf.scansLabel') });
		await expect(scans.getByRole('img')).toHaveCount(2);
		await expect(page.getByText(msg('reader.pdf.readByServer'))).toBeVisible();
		const first = scans.getByLabel(msg('reader.pdf.pageText', { page: 1 }));
		await expect(first).toHaveValue(/你好/);
		await expect(first).toHaveValue(/中[国國]/);
		await expect(scans.getByLabel(msg('reader.pdf.pageText', { page: 2 }))).toHaveValue(/茶/);
		await expectNoSidewaysScroll(page, 'the scanned pages of a PDF');
		expect(await axeFindings(page)).toEqual([]);
		// A correction is kept.
		await first.fill('你好！\n我在中国学习。');

		await page.getByRole('button', { name: msg('reader.import.next') }).click();
		await importChecked(page, 'zh-scanned', ['p. 1', 'p. 2']);
		await expect(page.getByText('我在中国学习。')).toBeVisible();
		await page.getByRole('button', { name: msg('reader.pdf.showPage') }).click();
		await expect(page.getByRole('img', { name: msg('reader.pdf.pageAlt', { page: 1 }) })).toBeVisible();
		await expectNoSidewaysScroll(page, 'a PDF page in the Reader');
		expect(await axeFindings(page)).toEqual([]);
	});
});
