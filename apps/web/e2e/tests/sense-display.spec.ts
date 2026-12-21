// Flow: vulgar senses at phone size (#345, #789, docs/contracts/senses). 鸡's "(slang) prostitute" (vulgar by its
// explicit word) never shows first: the card back folds it behind "Show 1 more meaning · vulgar", the reader's lookup
// sheet lists it last behind "Show 1 more sense · vulgar", and the full word page shows it last, marked "vulgar". No
// sideways scroll at 360 px.

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import type { Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addBook, addCards } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const SLANG = '(slang) prostitute';

async function useWorkspace(page: Page, learner: Learner, language: string): Promise<void> {
	await page.addInitScript(
		(id) => localStorage.setItem('qinqin.workspace', String(id)),
		learner.workspaces[language]
	);
}

test('the card back folds the vulgar meaning behind a button that names it', async ({ page, learner }) => {
	await useWorkspace(page, learner, 'zh');
	await addCards(learner, 'zh', [{ kind: 'vocab', written: '鸡' }]);
	await page.goto('/study');
	await page
		.getByRole('dialog', { name: 'Study' })
		.getByRole('button', { name: /^Start · / })
		.click();
	await expect(page).toHaveURL(/\/study\/session$/);
	await page.getByRole('button', { name: 'Show answer' }).click();

	const answer = page.getByRole('region', { name: 'Answer' });
	await expect(answer).toContainText('chicken');
	await expect(answer).not.toContainText('prostitute');
	await expectNoSidewaysScroll(page, 'card back');
	await answer.getByRole('button', { name: 'Show 1 more meaning · vulgar' }).click();
	await expect(answer.getByText(SLANG)).toBeVisible();
	await expect(answer.getByText('vulgar', { exact: true })).toBeVisible();
	await expectNoSidewaysScroll(page, 'card back, all meanings');
});

test('the lookup sheet lists the vulgar sense last, behind "Show 1 more sense · vulgar"', async ({ page, learner }) => {
	await useWorkspace(page, learner, 'zh');
	const bookId = await addBook(learner, 'zh', '鸡的书', ['我有一只鸡。']);
	await page.goto(`/reader/book/${bookId}/0`);
	const paragraph = page.getByText('我有一只鸡。');
	await expect(paragraph).toBeVisible();
	await paragraph.evaluate((el) => {
		const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
		for (let node = walker.nextNode(); node; node = walker.nextNode()) {
			const at = (node as Text).data.indexOf('鸡');
			if (at < 0) continue;
			const range = document.createRange();
			range.setStart(node, at);
			range.setEnd(node, at + 1);
			window.getSelection()!.removeAllRanges();
			window.getSelection()!.addRange(range);
			return;
		}
	});
	const sheet = page.getByRole('dialog', { name: /鸡/ });
	await expect(sheet).toContainText('chicken');
	await expect(sheet).not.toContainText('prostitute');
	await sheet.getByRole('button', { name: 'Show 1 more sense · vulgar' }).click();
	await expect(sheet).toContainText(SLANG);
	await expectNoSidewaysScroll(page, 'lookup sheet');
});

test('the word page shows every meaning, the vulgar one last and marked', async ({ page, learner }) => {
	await useWorkspace(page, learner, 'zh');
	const id = await learner.entryId('zh', '鸡');
	await page.goto(`/entry/${id}`);
	const senses = page.getByRole('region', { name: 'Senses' });
	const items = senses.getByRole('listitem');
	await expect(items).toHaveText(['chicken', 'fowl', `vulgar${SLANG}`]);
	await expectNoSidewaysScroll(page, 'word page');
});

// #346: the Starter words keep their pinned readings. 喝 is pinned to hē: its card back says "to drink", never "to
// shout" (hè); 三's surname line comes after "three" on its card.
test('a Starter word shows only its pinned reading, surname lines last', async ({ page, learner }) => {
	await useWorkspace(page, learner, 'zh');
	await page.goto('/settings?tab=studymore');
	const add = page.getByTestId('starter-add');
	await add.getByRole('button', { name: 'Add the Starter words to my decks' }).click();
	await expect(add.getByRole('status')).toContainText(/Added \d+ Starter words?\./);

	// The copy's deck page studies that deck.
	await add.getByRole('link', { name: 'Open my copy' }).click();
	await page.getByRole('button', { name: 'Study this deck' }).click();
	await expect(page).toHaveURL(/\/study\/session$/);
	const seen: string[] = [];
	for (let i = 0; i < 6 && seen.length < 2; i++) {
		await page.getByRole('button', { name: 'Show answer' }).click();
		const answer = page.getByRole('region', { name: 'Answer' });
		await expect(answer).toBeVisible();
		const text = await answer.innerText();
		if (text.includes('to drink')) {
			expect(text).not.toContain('to shout');
			seen.push('喝');
		} else if (text.includes('three')) {
			expect(text.indexOf('three')).toBeLessThan(text.indexOf('surname San'));
			seen.push('三');
		}
		await expectNoSidewaysScroll(page, 'Starter card back');
		await page.getByRole('button', { name: /^Good\b/ }).click();
	}
	expect(seen.sort()).toEqual(['三', '喝']);
});
