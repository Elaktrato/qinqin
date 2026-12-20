// A Russian workspace (#709) with English and with German meanings. This spec's server also holds two small Russian
// packs (fixtures/russian: e2e-ru with English meanings, e2e-ru-de with German ones, one language pair each; no other
// spec sees them). A learner creates the Russian workspace in Settings → Workspaces: Russian is offered with its
// dictionary, the header shows its letter badge (Я, plan ruling 8.8), and search folds stress and ё (еще finds ещё,
// молоко́ finds молоко) with English meanings first. A learner whose interface is German sees the German meanings
// first in the same workspace.

import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { test as base, expect } from '../support/fixtures';
import { fixtureRussian } from '../support/build';
import { startServer, type RunningServer } from '../support/server';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `russian-w${workerInfo.workerIndex}`, {
				seed: fixtureRussian
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

/** Searches the dictionary for `query` in the interface language `lang` and returns the hit list. */
async function search(page: Page, lang: string, query: string) {
	const text = readLanguage(lang);
	const box = page.getByRole('searchbox', { name: text['search.input.label'] });
	await box.fill(query);
	await box.press('Enter');
	return page.getByRole('list', { name: text['search.section.wordsList'] });
}

test('a Russian workspace is created in Settings, and its search folds stress and ё', async ({ page, learner }) => {
	// The fixture's first read made one workspace per installed language: remove the Russian one, then create it.
	await learner.api.call('DELETE', `/api/workspaces/${learner.workspaces.ru}`);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);

	await page.goto('/settings?tab=workspaces');
	const form = page.getByRole('form', { name: 'New workspace' });
	const language = form.getByRole('combobox', { name: 'Language' });
	await expect(language.getByRole('option', { name: 'Russian', exact: true })).toHaveCount(1);
	await language.selectOption('ru');
	await form.getByRole('button', { name: 'Create workspace' }).click();

	await expect
		.poll(async () => (await learner.api.get<{ language: string }[]>('/api/workspaces')).map((w) => w.language))
		.toContain('ru');

	await page.goto('/search');
	const picker = page.getByRole('button', { name: /^Workspace: / }).first();
	await picker.click();
	await page.getByRole('menuitemradio', { name: 'Russian' }).click();
	await expect(page.getByRole('button', { name: 'Workspace: Russian' })).toBeVisible();
	// The letter badge Я (drawn, not a state flag); the button names the language.
	const badge = page.getByRole('button', { name: 'Workspace: Russian' }).locator('svg.flag');
	await expect(badge).toBeVisible();
	await expect(badge).toHaveAttribute('data-flag', 'ya');

	// е for ё: ещё is found, with its English meaning.
	let results = await search(page, 'en', 'еще');
	await expect(results.getByRole('link', { name: /ещё/ })).toContainText('still');
	// A stress mark in the query is ignored.
	results = await search(page, 'en', 'молоко́');
	await expect(results.getByRole('link', { name: /молоко/ })).toContainText('milk');
});

test('a German interface shows the German meanings of a Russian word first', async ({ page, learner }) => {
	await learner.api.call('PUT', '/api/me/interface-language', { language: 'de' });
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	await page.goto('/search');
	await expect(page.locator('html')).toHaveAttribute('lang', 'de');
	const results = await search(page, 'de', 'книга');
	const hit = results.getByRole('link', { name: /книга/ });
	await expect(hit).toContainText('Buch');
	const text = (await hit.textContent()) ?? '';
	expect(text.indexOf('Buch')).toBeGreaterThanOrEqual(0);
	if (text.includes('book')) expect(text.indexOf('Buch')).toBeLessThan(text.indexOf('book'));
});
