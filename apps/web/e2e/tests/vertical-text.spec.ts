// Japanese vertical text (#150): a book that declares vertical (spine page-progression-direction="rtl") opens as one
// column, lines right to left, scrolling sideways inside a page that never does; up to two digits stand upright; ruby
// sits on the right. The lookup (popup and phone sheet), highlights, the reading position and its restore, a saved
// sentence's ?at= jump and read aloud work as in horizontal text. The Display panel's switch is remembered per book;
// a Chinese book stays horizontal.

import type { Locator, Page } from '@playwright/test';
import { expect, test, type Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { boxOf, centreOf, pointAt } from '../support/pointer';
import { addBookChapters } from '../support/study';
import { fakeVoice } from '../support/voice';

test.use({ reducedMotion: 'reduce' });

const FILLER = Array.from({ length: 30 }, (_, i) => `${i + 1}番目の段落です。私は学校に行きます。`);
const DIGITS = '第12章は2026年の話です。';
const RUBY = '<ruby>学校<rt>がっこう</rt></ruby>に行きます。';
// 水 low in the first line: the phone sheet comes up over it.
const LOW = `私は${'とても'.repeat(7)}水を飲みます。`;

function verticalBook(learner: Learner, title: string): Promise<number> {
	return addBookChapters(learner, 'ja', title, [[LOW, DIGITS, RUBY, ...FILLER]], { rtl: true });
}

const column = (page: Page) => page.locator('article.vertical');

/** The paragraph's box lies inside the column's left and right edges. */
async function inColumn(page: Page, paragraph: number): Promise<boolean> {
	return page.evaluate((p) => {
		const col = document.querySelector('article.vertical')?.getBoundingClientRect();
		const el = document.querySelector(`p[data-p="${p}"]`)?.getBoundingClientRect();
		// Not rendered yet (the chapter still loading) counts as not there.
		return !!col && !!el && el.right > col.left + 1 && el.left < col.right - 1;
	}, paragraph);
}

async function savedPosition(learner: Learner, bookId: number): Promise<string> {
	return (await learner.api.get<{ position: string }>(`/api/library/books/${bookId}`)).position;
}

async function writingModes(learner: Learner): Promise<Record<string, string> | undefined> {
	const list =
		await learner.api.get<
			{ id: number; settings: { reader?: { writingModes?: Record<string, string> } } | null }[]
		>('/api/workspaces');
	return list.find((w) => w.id === learner.workspaces.ja)?.settings?.reader?.writingModes;
}

test('a declared vertical book: one column, upright digits, ruby on the right, lookup, highlights and the position', async ({
	page,
	learner
}) => {
	const bookId = await verticalBook(learner, '縦の本');
	await page.goto(`/reader/book/${bookId}/0`);
	const col = column(page);
	await expect(col).toBeVisible();
	await expect(col).toHaveAttribute('role', 'region');
	expect(await page.locator('.chapter-text').evaluate((el) => getComputedStyle(el).writingMode)).toBe('vertical-rl');
	// The column scrolls sideways; the page does not.
	expect(await col.evaluate((el) => el.scrollWidth > el.clientWidth + 10)).toBe(true);
	await expectNoSidewaysScroll(page, 'the vertical reader');

	// 縦中横: 12 upright, 2026 sideways.
	const upright = page.locator('.tcy');
	await expect(upright.first()).toHaveText('12');
	expect(await upright.first().evaluate((el) => getComputedStyle(el).textCombineUpright)).toBe('all');
	await expect(page.locator('.tcy', { hasText: '2026' })).toHaveCount(0);

	// The book's ruby on the right of its base.
	const ruby = page.locator('p[data-p="2"] ruby').first();
	const sides = await ruby.evaluate((el) => {
		const rt = el.querySelector('rt')!.getBoundingClientRect();
		const range = document.createRange();
		range.selectNodeContents(el.firstChild!);
		const base = range.getBoundingClientRect();
		return { rtLeft: rt.left, baseRight: base.right, rtTop: rt.top, baseBottom: base.bottom };
	});
	expect(sides.rtLeft).toBeGreaterThanOrEqual(sides.baseRight - 1);
	expect(sides.rtTop).toBeLessThan(sides.baseBottom);

	// The lookup popup opens beside the word, inside the window.
	const first = page.locator('p[data-p="0"]');
	await pointAt(page, first, '水');
	const popup = page.getByRole('dialog', { name: /水/ });
	await expect(popup).toContainText('water');
	const box = (await popup.boundingBox())!;
	const viewport = page.viewportSize()!;
	expect(box.x).toBeGreaterThanOrEqual(0);
	expect(box.x + box.width).toBeLessThanOrEqual(viewport.width);
	await page.keyboard.press('Escape');
	await expect(popup).toBeHidden();

	// A highlight over the upright digits: one highlight, the digits still upright inside it.
	await learner.api.post(`/api/library/books/${bookId}/highlights`, {
		chapter: 0,
		paragraph: 1,
		start: 0,
		end: 4,
		text: '第12章',
		color: 'green'
	});
	await page.reload();
	await expect(page.locator('mark.hl')).toHaveCount(3);
	await expect(page.locator('mark.hl.tcy')).toHaveText('12');

	// The position: the column scrolled on to a later paragraph is saved, and opening the book again goes back there.
	await col.evaluate((el) => {
		const p = el.querySelector('p[data-p="20"]')!;
		el.scrollBy({ left: p.getBoundingClientRect().right - el.getBoundingClientRect().right });
	});
	await expect.poll(() => savedPosition(learner, bookId)).toMatch(/^0:(19|2\d)$/);
	const saved = Number((await savedPosition(learner, bookId)).split(':')[1]);
	await page.goto('/reader');
	await page.goto(`/reader/book/${bookId}/0`);
	await expect(col).toBeVisible();
	await expect.poll(() => inColumn(page, saved)).toBe(true);
	expect(await col.evaluate((el) => el.scrollLeft)).toBeLessThan(-50);

	// A saved sentence's link (#280): ?at= scrolls the column to the word and marks it.
	await page.goto(`/reader/book/${bookId}/0?at=30:0-2`);
	await expect.poll(() => inColumn(page, 30)).toBe(true);
	await expect.poll(() => page.evaluate(() => CSS.highlights.has('reader-source'))).toBe(true);
});

test('the switch is remembered per book; a Chinese book stays horizontal', async ({ page, learner }) => {
	const bookId = await verticalBook(learner, '切り替えの本');
	await page.goto(`/reader/book/${bookId}/0`);
	await expect(column(page)).toBeVisible();
	await page.getByRole('tab', { name: 'Display' }).click();
	const group = page.getByRole('radiogroup', { name: 'Writing direction' });
	await expect(page.getByText('This book is set vertically.')).toBeVisible();
	await group.getByRole('radio', { name: 'Horizontal' }).click();
	await expect(column(page)).toHaveCount(0);
	await expect(page.locator('.tcy')).toHaveCount(0);
	await expect.poll(() => writingModes(learner)).toEqual({ [String(bookId)]: 'horizontal' });
	await page.reload();
	await expect(page.locator('p[data-p="0"]')).toBeVisible();
	await expect(column(page)).toHaveCount(0);

	const zh = await addBookChapters(learner, 'zh', '竖排的书', [['你好世界。']], { rtl: true });
	await page.goto(`/reader/book/${zh}/0`);
	await expect(page.getByText('你好世界。')).toBeVisible();
	await expect(column(page)).toHaveCount(0);
	await page.getByRole('tab', { name: 'Display' }).click();
	await expect(page.getByRole('radiogroup', { name: 'Writing direction' })).toHaveCount(0);
});

test.describe('on a phone', () => {
	test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

	test('the sheet keeps a word at the foot of the column above it; read aloud follows the column', async ({
		page,
		learner
	}) => {
		await fakeVoice(page, true);
		const bookId = await verticalBook(learner, '電話の本');
		await page.goto(`/reader/book/${bookId}/0`);
		const col = column(page);
		await expect(col).toBeVisible();
		await expectNoSidewaysScroll(page, 'the vertical reader on a phone');

		const paragraph = page.locator('p[data-p="0"]');
		const word = await centreOf(paragraph, '水');
		expect(word.y, '水 sits low in the column').toBeGreaterThan(PHONE.height * 0.45);
		await page.touchscreen.tap(word.x, word.y);
		const sheet = page.getByRole('dialog', { name: /水/ });
		await expect(sheet).toContainText('water');
		await expectAboveSheet(page, sheet, paragraph, '水');
		await expectNoSidewaysScroll(page, 'the vertical reader with the sheet');
		await page.keyboard.press('Escape');
		await expect(sheet).toBeHidden();

		// Read aloud from the paragraph in view to the chapter's end: the column scrolls along to the last paragraph.
		await page.evaluate(() => window.scrollTo(0, 0));
		await page.getByRole('button', { name: 'Read aloud' }).click();
		await expect
			.poll(
				() =>
					page.evaluate(() =>
						(window as unknown as { __spoken: { text: string }[] }).__spoken.map((s) => s.text)
					),
				{ timeout: 20_000 }
			)
			.toContain(`${FILLER.length}番目の段落です。`);
		await expect.poll(() => inColumn(page, 3 + FILLER.length - 1), { timeout: 10_000 }).toBe(true);
		expect(await col.evaluate((el) => el.scrollLeft)).toBeLessThan(-50);
	});
});

/** Once the sheet has slid in, the word's box ends above its top edge and is still on the screen. */
async function expectAboveSheet(page: Page, sheet: Locator, paragraph: Locator, word: string): Promise<void> {
	await sheet.evaluate((el) => Promise.all(el.getAnimations().map((a) => a.finished)));
	await expect
		.poll(
			async () => {
				const top = (await sheet.boundingBox())?.y ?? 0;
				const w = await boxOf(paragraph, word);
				return { onScreen: w.y >= 0, above: top - (w.y + w.height) > 0 };
			},
			{ message: `${word} above the sheet and on the screen` }
		)
		.toEqual({ onScreen: true, above: true });
	expect(await page.evaluate(() => CSS.highlights.has('reader-lookup')), 'the looked-up word stays marked').toBe(
		true
	);
}
