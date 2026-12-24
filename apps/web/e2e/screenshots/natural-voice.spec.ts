// Screenshot baselines of the natural voice's screens (plan 2026-12-09-kokoro-speech-pack.md, tasks D2, D3 and F3;
// #402): Settings → Sound and speaking's "Natural voice (from the server)", Server admin → Natural voice with the engine
// found, Server admin → Packs' "Available to install" with the Japanese voice installed, and Say it on the entry page
// with the natural voice's model wave, in qinqin Day and Night at phone and desktop width. Compared with
// e2e/screenshots/baselines/<theme>/natural-<screen>.<width>.png like baselines.spec.ts.
//
// Deterministic the same way (baseline.ts: learner `mei`, the clock, the seed, the theme row), on a server with the
// fake speech engine and the fake Japanese speech pack (support/speech.ts): every clip is the same 0.5 s sine, and
// the take is the stand-in recorder's fixed WAV. Each screen is shot as its own region, so the rest of the page stays
// out of the picture. The admin shots come before any clip is made (the tests of a file run in order), so Server
// admin → Natural voice always shows an empty cache and an idle engine.

import type { Locator, Page } from '@playwright/test';
import { signInPage, type Api } from '../support/api';
import { ADMIN } from '../support/build';
import { expect, seedRandom } from '../support/fixtures';
import { msg } from '../support/messages';
import type { RunningServer } from '../support/server';
import { fakeRecorder, startSpeechServer } from '../support/speech';
import { fakeVoice } from '../support/voice';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startSpeechServer(workerInfo, `speech-shots-w${workerInfo.workerIndex}`);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

/** Paints `t` for the administrator, as useTheme does for the learner. */
async function adminTheme(admin: Api, t: Theme): Promise<void> {
	await admin.call('PUT', '/api/rows/appearance', {
		version: 1,
		mode: t.scheme,
		[t.scheme]: { theme: t.id, accent: null }
	});
}

/** Waits for the theme, the network and the web font, then compares `region` with <theme>/natural-<name>.<width>.png. */
async function capture(page: Page, t: Theme, name: string, width: Width, region: Locator): Promise<void> {
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(region).toHaveScreenshot([t.id, `natural-${name}.${width}.png`]);
}

async function prepare(page: Page): Promise<void> {
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} natural settings`, async ({ page, learner }) => {
				await useTheme(learner, t);
				await prepare(page);
				await page.addInitScript(
					(id) => localStorage.setItem('qinqin.workspace', String(id)),
					learner.workspaces.ja
				);
				await page.goto('/settings?tab=sound');
				const region = page.getByRole('region', { name: msg('settings.audio.natural.title') });
				await expect(
					region.getByRole('radio', { name: msg('settings.audio.natural.female'), exact: true })
				).toBeChecked();
				await expect(region.getByRole('button', { name: msg('settings.audio.natural.sample') })).toBeEnabled();
				await capture(page, t, 'settings', width, region);
			});

			test(`${t.id} natural admin speech`, async ({ page, admin }) => {
				await adminTheme(admin, t);
				await prepare(page);
				await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
				await page.goto('/settings?tab=admin&section=speech');
				const region = page.getByRole('region', { name: msg('admin.speech.title'), exact: true });
				await expect(
					region.getByText(
						msg('admin.speech.engineFound', {
							protocol: 2,
							ort: '1.30.0',
							jpreprocess: '0.17.0',
							espeak: '1.52.0'
						})
					)
				).toBeVisible();
				await expect(
					region.getByRole('list', { name: msg('admin.speech.languages') }).getByRole('listitem')
				).toHaveCount(7);
				await capture(page, t, 'admin-speech', width, region);
			});

			test(`${t.id} natural available to install`, async ({ page, admin }) => {
				await adminTheme(admin, t);
				await prepare(page);
				await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
				await page.goto('/settings?tab=admin&section=packs');
				const region = page.getByRole('region', { name: msg('packs.available.title') });
				await expect(region.getByText(msg('packs.available.isInstalled'), { exact: true })).toBeVisible();
				await expect(
					region.getByRole('button', {
						name: msg('packs.available.installNamed', { name: 'Kokoro Chinese voice' })
					})
				).toBeVisible();
				await capture(page, t, 'available', width, region);
			});
		}
	});
}

// After every admin shot: the first Say it makes the worker's first clip.
for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(`${width} Say it`, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} natural say it`, async ({ page, learner }) => {
				await useTheme(learner, t);
				await prepare(page);
				await fakeVoice(page, false);
				await fakeRecorder(page);
				await page.addInitScript(
					(id) => localStorage.setItem('qinqin.workspace', String(id)),
					learner.workspaces.ja
				);
				await page.goto(`/entry/${await learner.entryId('ja', '水')}`);
				const head = page.locator('header.head');
				await head.getByRole('button', { name: msg('flashcards.listening.sayIt'), exact: true }).click();
				const panel = head.getByRole('group', { name: msg('study.speaking.panel') });
				await panel.getByRole('button', { name: msg('study.speaking.record'), exact: true }).click();
				await panel.getByRole('button', { name: msg('study.speaking.stop') }).click();
				await expect(panel.getByRole('img', { name: msg('study.speaking.slide.modelWave') })).toBeVisible();
				await expect(panel.getByText(msg('study.speaking.slide.modelNatural'), { exact: true })).toBeVisible();
				await expect(panel.getByTestId('speak-privacy-natural')).toBeVisible();
				await expect(panel.getByTestId('speak-advice')).not.toHaveText('');
				await capture(page, t, 'say-it', width, panel);
			});
		}
	});
}
