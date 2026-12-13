// Screenshot baselines of the video page (#470; #402): a new video before anything is chosen, the player with the
// Japanese fixture (e2e/fixtures/video: one colour, a tone, an ASS file written for the tests) at its first line, and
// its study tools sheet (#554), in qinqin Day and Night at phone and desktop width. Compared with e2e/screenshots/baselines/<theme>/video-<screen>.
// <width>.png like baselines.spec.ts, deterministic the same way (baseline.ts): the video is paused at one second, a
// frame of a single colour. The video text the shot makes is deleted again, so the worker's other shots never see it.

import type { Page } from '@playwright/test';
import { fileURLToPath } from 'node:url';
import { expect, seedRandom } from '../support/fixtures';
import { msg } from '../support/messages';
import { MAIN, NOW, SEED, WIDTHS, test, useTheme, type Theme, type Width } from './baseline';

const fixture = (name: string): string => fileURLToPath(new URL(`../fixtures/video/${name}`, import.meta.url));

async function capture(page: Page, t: Theme, name: string, width: Width): Promise<void> {
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, `video-${name}.${width}.png`]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} video`, async ({ page, learner }) => {
				await useTheme(learner, t);
				await page.clock.setSystemTime(NOW);
				await seedRandom(page, SEED);
				await page.addInitScript(
					(id) => localStorage.setItem('qinqin.workspace', String(id)),
					learner.workspaces.ja
				);
				await page.goto('/reader/video');
				await expect(page.getByRole('heading', { level: 1, name: msg('reader.video.title') })).toBeVisible();
				await capture(page, t, 'pick', width);

				await page.getByLabel(msg('reader.video.chooseVideo')).setInputFiles(fixture('ep.webm'));
				await expect(
					page.getByText(msg('reader.video.chosenVideo', { name: 'ep.webm', length: '0:08' }))
				).toBeVisible();
				await page.getByLabel(msg('reader.video.chooseSubtitles')).setInputFiles(fixture('ep.ja.ass'));
				await page.getByRole('button', { name: msg('reader.video.start') }).click();
				await expect(page).toHaveURL(/\/reader\/video\/\d+$/);
				const id = Number(new URL(page.url()).pathname.split('/').pop());
				try {
					const bar = page.getByRole('group', { name: msg('reader.video.subtitles') });
					await page.locator('video').evaluate(
						(v: HTMLVideoElement) =>
							new Promise<void>((resolve) => {
								v.addEventListener('seeked', () => resolve(), { once: true });
								v.currentTime = 1;
							})
					);
					await expect(bar.getByRole('button')).toHaveText(['私', '学生']);
					await page.evaluate(() => window.scrollTo(0, 0));
					await capture(page, t, 'player', width);

					// The study tools (#554): one sheet behind the player's tools button.
					await page.getByRole('button', { name: msg('reader.video.tools') }).click();
					await expect(page.getByRole('dialog', { name: msg('reader.video.tools') })).toBeVisible();
					await capture(page, t, 'tools', width);
				} finally {
					await learner.api.call('DELETE', `/api/library/books/${id}`);
				}
			});
		}
	});
}
