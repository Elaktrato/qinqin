// A European Portuguese workspace (#735) with English and with German meanings. This spec's server also holds two small
// Portuguese packs (fixtures/portuguese: e2e-pt with English meanings, e2e-pt-de with German ones, one language pair
// each; no other spec sees them). A learner creates the Portuguese workspace in Settings → Workspaces: Portuguese is
// offered with its dictionary, the header shows Portugal's flag (Portuguese plan ruling 8.8), the study text is marked
// pt-PT, and search folds accents and the cedilla (cafe finds café, acao ação) and takes a spelling from before 1990 as
// today's (acção finds ação), with English meanings first. A learner whose interface is German sees the German meanings
// first in the same workspace.

import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { test as base, expect } from '../support/fixtures';
import { fixturePortuguese } from '../support/build';
import { startServer, type RunningServer } from '../support/server';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `portuguese-w${workerInfo.workerIndex}`, {
				seed: fixturePortuguese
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

test('a Portuguese workspace is created in Settings, and its search folds accents and older spellings', async ({
	page,
	learner
}) => {
	// The fixture's first read made one workspace per installed language: remove the Portuguese one, then create it.
	await learner.api.call('DELETE', `/api/workspaces/${learner.workspaces.pt}`);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);

	await page.goto('/settings?tab=workspaces');
	const form = page.getByRole('form', { name: 'New workspace' });
	const language = form.getByRole('combobox', { name: 'Language' });
	await expect(language.getByRole('option', { name: 'Portuguese', exact: true })).toHaveCount(1);
	await language.selectOption('pt');
	await form.getByRole('button', { name: 'Create workspace' }).click();

	await expect
		.poll(async () => (await learner.api.get<{ language: string }[]>('/api/workspaces')).map((w) => w.language))
		.toContain('pt');

	await page.goto('/search');
	const picker = page.getByRole('button', { name: /^Workspace: / }).first();
	await picker.click();
	await page.getByRole('menuitemradio', { name: 'Portuguese' }).click();
	await expect(page.getByRole('button', { name: 'Workspace: Portuguese' })).toBeVisible();
	// Portugal's flag; the button names the language, not the country.
	const flag = page.getByRole('button', { name: 'Workspace: Portuguese' }).locator('svg.flag');
	await expect(flag).toBeVisible();
	await expect(flag).toHaveAttribute('data-flag', 'pt');

	// No accent: café is found, with its English meaning, and its study text is European Portuguese.
	let results = await search(page, 'en', 'cafe');
	const hit = results.getByRole('link', { name: /café/ });
	await expect(hit).toContainText('coffee');
	await expect(hit.locator('[lang="pt-PT"]').first()).toBeVisible();
	// No tilde, no cedilla.
	results = await search(page, 'en', 'acao');
	await expect(results.getByRole('link', { name: /ação/ })).toContainText('action');
	// A spelling from before 1990.
	results = await search(page, 'en', 'acção');
	await expect(results.getByRole('link', { name: /ação/ })).toContainText('action');
	// A minimal pair: both words.
	results = await search(page, 'en', 'avo');
	await expect(results.getByRole('link', { name: /avó/ })).toContainText('grandmother');
	await expect(results.getByRole('link', { name: /avô/ })).toContainText('grandfather');
});

test('a German interface shows the German meanings of a Portuguese word first', async ({ page, learner }) => {
	await learner.api.call('PUT', '/api/me/interface-language', { language: 'de' });
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.pt);
	await page.goto('/search');
	await expect(page.locator('html')).toHaveAttribute('lang', 'de');
	const results = await search(page, 'de', 'livro');
	const hit = results.getByRole('link', { name: /livro/ });
	await expect(hit).toContainText('Buch');
	const text = (await hit.textContent()) ?? '';
	if (text.includes('book')) expect(text.indexOf('Buch')).toBeLessThan(text.indexOf('book'));
});
