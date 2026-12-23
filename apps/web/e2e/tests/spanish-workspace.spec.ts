// A Spanish workspace (#207, Spanish plan S8) with English and with German meanings. This spec's server also holds two
// small Spanish packs (fixtures/spanish: e2e-es with English meanings, e2e-es-de with German ones, one language pair
// each; no other spec sees them). A learner creates the Spanish workspace in Settings → Workspaces: Spanish is offered
// with its dictionary, the header shows Spain's flag, the study text is marked es-ES, the Spanish profile's features
// are on (the gender, plural and verb-form drills in Practice), and search folds accents and the tilde (cancion
// finds canción, nino niño), with English meanings first. A learner whose interface is German sees the German meanings
// first in the same workspace.

import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { test as base, expect } from '../support/fixtures';
import { fixtureSpanish } from '../support/build';
import { msg } from '../support/messages';
import { startServer, type RunningServer } from '../support/server';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `spanish-w${workerInfo.workerIndex}`, {
				seed: fixtureSpanish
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

test('a Spanish workspace is created in Settings, with its profile’s features, and its search folds accents', async ({
	page,
	learner
}) => {
	// The fixture's first read made one workspace per installed language: remove the Spanish one, then create it.
	await learner.api.call('DELETE', `/api/workspaces/${learner.workspaces.es}`);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);

	await page.goto('/settings?tab=workspaces');
	const form = page.getByRole('form', { name: 'New workspace' });
	const language = form.getByRole('combobox', { name: 'Language' });
	await expect(language.getByRole('option', { name: 'Spanish', exact: true })).toHaveCount(1);
	await language.selectOption('es');
	await form.getByRole('button', { name: 'Create workspace' }).click();

	await expect
		.poll(async () => (await learner.api.get<{ language: string }[]>('/api/workspaces')).map((w) => w.language))
		.toContain('es');

	await page.goto('/search');
	const picker = page.getByRole('button', { name: /^Workspace: / }).first();
	await picker.click();
	await page.getByRole('menuitemradio', { name: 'Spanish' }).click();
	await expect(page.getByRole('button', { name: 'Workspace: Spanish' })).toBeVisible();
	// Spain's flag; the button names the language, not the country.
	const flag = page.getByRole('button', { name: 'Workspace: Spanish' }).locator('svg.flag');
	await expect(flag).toBeVisible();
	await expect(flag).toHaveAttribute('data-flag', 'es');

	// No accent: canción is found, with its English meaning, and its study text is the Spanish of Spain.
	let results = await search(page, 'en', 'cancion');
	const hit = results.getByRole('link', { name: /canción/ });
	await expect(hit).toContainText('song');
	await expect(hit.locator('[lang="es-ES"]').first()).toBeVisible();
	// No tilde.
	results = await search(page, 'en', 'nino');
	await expect(results.getByRole('link', { name: /niño/ })).toContainText('child');
	// A pair told apart by the accent only: both words.
	results = await search(page, 'en', 'papa');
	await expect(results.getByRole('link', { name: /papá/ })).toContainText('dad');
	await expect(results.getByRole('link', { name: /^papa\b/ })).toContainText('potato');

	// The profile's grammar drills: noun gender, plurals and verb forms; no Russian drill.
	// The init script above opens Japanese on each page load: open the new workspace's Practice instead.
	const es = (await learner.api.get<{ id: number; language: string }[]>('/api/workspaces')).find(
		(w) => w.language === 'es'
	)!.id;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), es);
	await page.goto('/practice');
	await expect(page.getByRole('button', { name: 'Workspace: Spanish' })).toBeVisible();
	// Listed before any noun is studied (nothing to practise yet).
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.genders.title')}`) })).toBeVisible();
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.plurals.title')}`) })).toBeVisible();
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.verbForms.title')}`) })).toBeVisible();
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.caseEndings.title')}`) })).toHaveCount(0);
});

test('a German interface shows the German meanings of a Spanish word first', async ({ page, learner }) => {
	await learner.api.call('PUT', '/api/me/interface-language', { language: 'de' });
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.es);
	await page.goto('/search');
	await expect(page.locator('html')).toHaveAttribute('lang', 'de');
	const results = await search(page, 'de', 'libro');
	const hit = results.getByRole('link', { name: /libro/ });
	await expect(hit).toContainText('Buch');
	const text = (await hit.textContent()) ?? '';
	if (text.includes('book')) expect(text.indexOf('Buch')).toBeLessThan(text.indexOf('book'));
});
