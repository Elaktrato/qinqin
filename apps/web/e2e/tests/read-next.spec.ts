// Flow: "read next" (#183) at phone size. A Japanese learner who knows every word of a book but one (本) sees it at the
// target on the library page ("96% known · 1 new word"); a higher target turns it into "a stretch" and is kept; the
// optional Home widget lists it; the end of the book links back to the suggestions.

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import type { Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { addBook } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const KNOWN = '私は学校に行きます。';
const NEW = '水と本。';

async function useWorkspace(page: Page, learner: Learner, language: string): Promise<void> {
	await page.addInitScript(
		(id) => localStorage.setItem('qinqin.workspace', String(id)),
		learner.workspaces[language]
	);
}

/** Marks every word of `known` known (keyed rows known:<entryId>), as "I know this word" does. */
async function markKnown(learner: Learner, text: string): Promise<void> {
	const ws = learner.workspaces.ja;
	const { matches } = await learner.api.post<{ matches: { entries: { id: number }[]; function?: boolean }[] }>(
		'/api/segment',
		{
			lang: 'ja',
			text
		}
	);
	for (const m of matches) {
		const entryId = m.entries[0]?.id;
		if (entryId === undefined || m.function) continue;
		await learner.api.call('PUT', `/api/rows/known:${entryId}?workspace=${ws}`, {
			version: 1,
			entryId,
			createdAt: new Date().toISOString()
		});
	}
}

test('a book at the target is suggested; the target is adjustable; Home and the book link to it', async ({
	page,
	learner
}) => {
	const title = '読む本';
	const bookId = await addBook(learner, 'ja', title, [...Array.from({ length: 12 }, () => KNOWN), NEW]);
	await markKnown(learner, KNOWN + '水');
	await useWorkspace(page, learner, 'ja');

	await page.goto('/reader');
	const section = page.getByTestId('read-next');
	await expect(section.getByRole('heading', { name: 'Read next' })).toBeVisible();
	const row = section.getByRole('listitem').filter({ hasText: title });
	await expect(row).toContainText(/9[5-8]% known · 1 new word/, { timeout: 30_000 });
	await expect(row).toContainText('Chapter 1 of 1');
	await expect(section).toContainText('one new word in 20');
	await expectNoSidewaysScroll(page, '/reader (read next)');

	// Aim higher: the book is now a stretch, shown only as one of the nearest.
	await section.getByLabel('Aim for').selectOption('98');
	await expect(section).toContainText('one new word in 50');
	await expect(section).toContainText('Nothing is at 98% known yet. The nearest:');
	await expect(section.getByRole('listitem').filter({ hasText: title })).toContainText('A stretch');
	await page.reload();
	await expect(page.getByTestId('read-next').getByLabel('Aim for')).toHaveValue('98');
	await page.getByTestId('read-next').getByLabel('Aim for').selectOption('95');
	await expect(page.getByTestId('read-next')).toContainText('one new word in 20');

	// The optional Home widget.
	await learner.api.call('PUT', '/api/rows/home-layout', { version: 1, widgets: ['read-next'] });
	await page.goto('/');
	const widget = page.getByRole('region', { name: 'Read next' });
	await expect(widget.getByRole('link', { name: title })).toBeVisible({ timeout: 30_000 });
	await expectNoSidewaysScroll(page, '/ (read next widget)');
	await widget.getByRole('link', { name: title }).click();
	await expect(page).toHaveURL(new RegExp(`/reader/book/${bookId}/0$`));

	// The end of the book: what to read next.
	await page.getByRole('link', { name: 'What to read next' }).click();
	await expect(page).toHaveURL(/\/reader#read-next$/);
	await expect(page.getByTestId('read-next')).toBeVisible();
});
