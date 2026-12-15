// Flow: a Yomitan dictionary (#299). The administrator picks the plain Yomitan zip (the fixture dictionary, CC0,
// server/internal/yomitan/testdata/fixture) in the Data tab's file picker on a 360 px phone, reviews and installs it;
// the entry page then shows its structured content (a table and a picture) and its kanji info, and the Sources page
// credits it as the server's own copy. This spec's server is its own: no other spec sees the dictionary.
// #503: with the Yomitan dictionary first in the learner's order, a card back shows it first and the fixture pack
// after it, both open under their names, with no "more meanings" fold.

import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';
import { test as base, expect } from '../support/fixtures';
import { signInPage } from '../support/api';
import { repoRoot, ADMIN } from '../support/build';
import { zip } from '../support/epub';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';
import type { Api } from '../support/api';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `yomitan-w${workerInfo.workerIndex}`);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const fixture = join(repoRoot, 'server', 'internal', 'yomitan', 'testdata', 'fixture');

/** The fixture dictionary as the plain Yomitan zip a learner has. */
function fixtureZip(): Buffer {
	const files: { name: string; data: Buffer }[] = [];
	const walk = (dir: string) => {
		for (const name of readdirSync(dir).sort()) {
			const path = join(dir, name);
			if (statSync(path).isDirectory()) walk(path);
			else files.push({ name: relative(fixture, path).split('\\').join('/'), data: readFileSync(path) });
		}
	};
	walk(fixture);
	return zip(files);
}

test('a Yomitan zip is picked, installed and shown at phone width', async ({ page, admin }) => {
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	await page.goto('/settings?tab=admin&section=packs');
	await page
		.getByLabel('Pack zip')
		.setInputFiles({ name: 'fixture-yomitan.zip', mimeType: 'application/zip', buffer: fixtureZip() });
	await page.getByRole('button', { name: 'Upload', exact: true }).click();

	const review = page.getByRole('region', { name: 'Review before installing' });
	await expect(review).toContainText('qinqin fixture Yomitan dictionary');
	await expect(review).toContainText('yomitan-qinqin-fixture-yomitan-dictionary');
	await expect(review).toContainText('Your own copy: the terms are those its attribution states');
	await expectNoSidewaysScroll(page, 'Settings → Data reviewing a Yomitan dictionary');
	await review.getByRole('switch').click();
	await review.getByRole('button', { name: 'Install' }).click();
	await expect(page.getByText(/Installed qinqin fixture Yomitan dictionary: 7 entries, 9 senses/)).toBeVisible({
		timeout: 30_000
	});
	await expectNoSidewaysScroll(page, 'Settings → Data with a Yomitan dictionary');

	// The entry the dictionary made, with its table and picture.
	const hits = await admin.get<{ id: number; written: string }[]>(
		`/api/search?q=${encodeURIComponent('猫又')}&lang=ja`
	);
	const id = hits.find((h) => h.written === '猫又')?.id;
	expect(id, 'the dictionary made 猫又').toBeTruthy();
	await page.goto(`/entry/${id}`);
	await expect(page.getByRole('heading', { name: /qinqin fixture Yomitan dictionary/ })).toBeVisible();
	await expect(page.getByRole('cell', { name: 'a yōkai' })).toBeVisible();
	const picture = page.getByRole('img', { name: 'a two-tailed cat' });
	await expect(picture).toBeVisible();
	await expect.poll(() => picture.evaluate((img: HTMLImageElement) => img.naturalWidth)).toBeGreaterThan(0);
	await expectNoSidewaysScroll(page, `/entry/${id} with a structured-content table and picture`);

	// The kanji sense of 猫, with its readings and stats.
	const kanji = await admin.get<{ id: number; written: string; kind: string }[]>(
		`/api/search?q=${encodeURIComponent('猫')}&lang=ja&kind=character`
	);
	const cat = kanji.find((h) => h.written === '猫' && h.kind === 'character')?.id;
	expect(cat, 'the dictionary made the character 猫').toBeTruthy();
	await page.goto(`/entry/${cat}`);
	await expect(page.getByText('Stroke count')).toBeVisible();
	await expectNoSidewaysScroll(page, `/entry/${cat} with kanji info`);

	await page.goto('/sources');
	await expect(
		page.getByText(/Your own copies, imported from Yomitan files: qinqin fixture Yomitan dictionary/).first()
	).toBeVisible();
	await expectNoSidewaysScroll(page, '/sources with a local dictionary');
});

/** installFixture installs the fixture dictionary through the API unless the first test already did. */
async function installFixture(admin: Api): Promise<void> {
	const hits = await admin.get<{ written: string; glosses?: { dictionaryId: number }[] }[]>(
		`/api/search?q=${encodeURIComponent('猫又')}&lang=ja`
	);
	if (hits.some((h) => h.written === '猫又')) return;
	const form = new FormData();
	form.append('pack', new Blob([new Uint8Array(fixtureZip())], { type: 'application/zip' }), 'fixture-yomitan.zip');
	const staged = await admin.call<{ token: string; manifest: { license: string } }>('POST', '/api/admin/packs', form);
	await admin.call('POST', `/api/admin/packs/staged/${encodeURIComponent(staged.token)}`, {
		license: staged.manifest.license
	});
	await expect
		.poll(
			async () =>
				(await admin.get<{ status: string }>(`/api/admin/packs/staged/${encodeURIComponent(staged.token)}`))
					.status,
			{ timeout: 30_000 }
		)
		.toBe('done');
}

test('a card back follows the dictionary order: every dictionary open, under its name (#503)', async ({
	page,
	admin,
	learner
}) => {
	await installFixture(admin);
	const hits = await learner.api.get<{ written: string; glosses?: { dictionaryId: number; gloss: string }[] }[]>(
		`/api/search?q=${encodeURIComponent('学校')}&lang=ja`
	);
	const glosses = hits.find((h) => h.written === '学校')?.glosses ?? [];
	const ids = [...new Set(glosses.map((g) => g.dictionaryId))];
	expect(ids, '学校 has meanings from the fixture pack and the Yomitan dictionary').toHaveLength(2);
	// The Yomitan dictionary is the newer one: the higher id. Put it first.
	const [pack, yomitan] = [...ids].sort((a, b) => a - b);
	await learner.api.call('PUT', `/api/workspaces/${learner.workspaces.ja}`, {
		settings: { dictionaryOrder: [yomitan, pack] }
	});
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '学校' }]);

	await page.goto('/study');
	await page
		.getByRole('dialog', { name: 'Study' })
		.getByRole('button', { name: /^Start · / })
		.click();
	await expect(page).toHaveURL(/\/study\/session$/);
	await page.getByRole('button', { name: 'Show answer' }).click();
	const answer = page.getByRole('region', { name: 'Answer' });
	await expect(answer.locator('article.dictionary .fa-source')).toHaveText([
		'qinqin fixture Yomitan dictionary',
		'Japanese end-to-end test dictionary'
	]);
	// The structured content shows as a list, as in the popup.
	await expect(answer.getByText('school (institution)')).toBeVisible();
	await expect(answer.getByRole('button', { name: /more meaning/ })).toHaveCount(0);
	await expectNoSidewaysScroll(page, 'card back with two dictionaries');
});
