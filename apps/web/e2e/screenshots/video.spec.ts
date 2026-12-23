// Screenshot baselines of the video page (#470; #402): a new video before anything is chosen, the player with the
// Japanese fixture (e2e/fixtures/video: one colour, a tone, an ASS file written for the tests) at its first line, and
// its study tools sheet (#554), and the word's page with a sentence from the video and its line's clip kept on the
// device (#554 stage 3: the play button after the source line) and the video page that line opens (#554 stage 4: the
// video asked for again, with the line's time), in qinqin Day and Night at phone and desktop width. Compared with
// e2e/screenshots/baselines/<theme>/video-<screen>.
// <width>.png like baselines.spec.ts, deterministic the same way (baseline.ts): the video is paused at one second, a
// frame of a single colour. The video text and the sentence the shots make are deleted again, so the worker's other
// shots never see them; the clip is a few bytes put into this page's IndexedDB (its sound is not on the screen).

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
	// The pointer rests where the last click was; a hover there would make the shot depend on the page's layout.
	await page.mouse.move(0, 0);
	await expect(page).toHaveScreenshot([t.id, `video-${name}.${width}.png`]);
}

/** Puts a clip of a few bytes for the line `key` (user:book:chapter:paragraph) into the page's IndexedDB. */
async function keepClip(page: Page, key: string, bookId: number): Promise<void> {
	await page.evaluate(
		({ key, bookId }) =>
			new Promise<void>((resolve, reject) => {
				const r = indexedDB.open('qinqin-video-clips', 1);
				r.onupgradeneeded = () => {
					for (const name of ['meta', 'data'])
						if (!r.result.objectStoreNames.contains(name))
							r.result.createObjectStore(name, { keyPath: 'id' });
				};
				r.onerror = () => reject(r.error);
				r.onsuccess = () => {
					const tx = r.result.transaction(['meta', 'data'], 'readwrite');
					const user = Number(key.split(':')[0]);
					tx.objectStore('meta').put({ id: key, user, bookId, at: '2026-12-01T09:30:00.000Z', size: 4 });
					tx.objectStore('data').put({ id: key, type: 'audio/webm', data: new Uint8Array(4).buffer });
					tx.oncomplete = () => {
						r.result.close();
						resolve();
					};
					tx.onerror = () => reject(tx.error);
				};
			}),
		{ key, bookId }
	);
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

					// The word's page (#554 stage 3): the sentence saved from the first line, its clip on this device.
					const entryId = await learner.entryId('ja', '学生');
					const source = { bookId: id, chapter: 0, paragraph: 0, start: 2, end: 4, time: 500 };
					const sentence = await learner.api.post<{ id: number }>(`/api/entries/${entryId}/sentences`, {
						hanzi: '私は学生です。',
						source
					});
					try {
						const me = await learner.api.get<{ id: number }>('/api/auth/me');
						await keepClip(page, `${me.id}:${id}:0:0`, id);
						await page.goto(`/entry/${entryId}`);
						const play = page.getByRole('button', { name: msg('entry.sentences.playClip') });
						await expect(play).toBeVisible();
						// On a phone the examples are below the fold: the source line is brought into view.
						await play.scrollIntoViewIfNeeded();
						await capture(page, t, 'clip', width);

						// The source line opens the video page at its line (#554 stage 4): the video is asked for
						// again, with where it will open.
						await page.getByRole('link', { name: /0:00/ }).click();
						await expect(page).toHaveURL(new RegExp(`/reader/video/${id}\\?at=0:0$`));
						await expect(page.getByLabel(msg('reader.video.chooseVideo'))).toBeAttached();
						await page.evaluate(() => window.scrollTo(0, 0));
						await capture(page, t, 'again', width);
					} finally {
						await learner.api.call('DELETE', `/api/entries/${entryId}/sentences/${sentence.id}`);
					}
				} finally {
					await learner.api.call('DELETE', `/api/library/books/${id}`);
				}
			});
		}
	});
}
