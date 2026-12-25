// Flow: the printable sheets. From the card browser the learner opens Export → Print or save as PDF: the print view
// shows the word list of the shown cards (one line per word), the writing sheet draws each character's stroke order,
// and the page printed to PDF holds the sheet alone (the app behind it is not printed). On a phone the view fits the
// screen width.
//
// The e2e server has no strokes pack (an empty pack root): the stroke files are served from the Hanzi Writer data the
// web app's tests already use, through page.route.

import { readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { webRoot } from '../support/build';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';
import { addCards } from '../support/study';

// page.route does not see what a service worker fetches, and the app's worker serves /hanzi/.
test.use({ serviceWorkers: 'block' });

async function serveStrokes(page: Page): Promise<void> {
	await page.route(/\/hanzi\/U[0-9A-F]+\.json/, async (route) => {
		const hex = /U([0-9A-F]+)\.json/.exec(route.request().url())![1];
		const ch = String.fromCodePoint(parseInt(hex, 16));
		try {
			const body = readFileSync(join(webRoot, 'node_modules', 'hanzi-writer-data', `${ch}.json`), 'utf8');
			await route.fulfill({ status: 200, contentType: 'application/json', body });
		} catch {
			await route.fulfill({ status: 404, body: '' });
		}
	});
}

async function openPrintView(page: Page, count: number) {
	await page.goto('/flashcards/cards');
	await page.getByRole('button', { name: msg('flashcards.browse.export.open') }).click();
	const dialog = page.getByRole('dialog', { name: msg('flashcards.browse.export.title', { count }) });
	await dialog.getByRole('radio', { name: new RegExp(msg('flashcards.browse.export.print')) }).click();
	await dialog.getByRole('button', { name: msg('flashcards.browse.export.printConfirm') }).click();
	const view = page.getByRole('dialog', { name: msg('flashcards.print.title') });
	await expect(view).toBeVisible();
	return view;
}

test('print a word list and a writing sheet of the shown cards', async ({ page, learner }, testInfo) => {
	await serveStrokes(page);
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校' },
		{ kind: 'listening', written: '学校' },
		{ kind: 'vocab', written: '水' }
	]);
	const view = await openPrintView(page, 3);

	// One line per word.
	await expect(view.getByText(msg('flashcards.print.wordsHead', { count: 2 }), { exact: false })).toBeVisible();
	await expect(view.getByRole('table').getByRole('row')).toHaveCount(3);

	// The writing sheet: 学, 校 and 水, each with its stroke order.
	await view.getByRole('tab', { name: msg('flashcards.print.writing') }).click();
	await expect(view.getByText(msg('flashcards.print.charsHead', { count: 3 }), { exact: false })).toBeVisible();
	const water = view.getByRole('region', { name: '水' });
	await expect(water.getByText(msg('flashcards.print.strokes', { count: 4 }))).toBeVisible();
	await expect(water.locator('.steps svg')).toHaveCount(4);
	await expect(view.getByRole('button', { name: msg('flashcards.print.print') })).toBeEnabled();

	// On paper only the sheet: the app's own page is not printed.
	await page.emulateMedia({ media: 'print' });
	await expect(page.locator('.print-root .sheet')).toBeVisible();
	await expect(page.locator('.print-root .tools')).toBeHidden();
	await expect(page.locator('#qq-root')).toBeHidden();
	await expect(page.getByRole('button', { name: msg('flashcards.browse.export.open') })).toBeHidden();
	const pdf = await page.pdf({ format: 'A4' });
	expect(pdf.subarray(0, 4).toString()).toBe('%PDF');
	writeFileSync(testInfo.outputPath('writing-sheet.pdf'), pdf);
	await page.emulateMedia({ media: 'screen' });

	// Close returns to the card browser.
	await view.getByRole('button', { name: msg('flashcards.print.close') }).click();
	await expect(view).toBeHidden();
	await expect(page.getByRole('button', { name: msg('flashcards.browse.export.open') })).toBeVisible();
});

test('the print view fits a phone', async ({ page, learner }) => {
	await page.setViewportSize(PHONE);
	await serveStrokes(page);
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '学校' }]);
	const view = await openPrintView(page, 1);
	await view.getByRole('tab', { name: msg('flashcards.print.writing') }).click();
	await expect(view.getByRole('region', { name: '学' }).locator('.steps svg')).toHaveCount(8);
	await expectNoSidewaysScroll(page, 'the print view');
});
