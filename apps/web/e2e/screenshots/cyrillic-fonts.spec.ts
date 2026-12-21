// Screenshot baselines of the Cyrillic faces (#713; #402): Russian study text with stress marks in the reader, in the
// app-wide Cyrillic sans (PT Sans) and in the reader's Serif (PT Serif), and a specimen of the faces the script
// trainer uses (the true italics of PT Sans and PT Serif, and the handwriting face Marck Script, which is shown without
// stress marks because it has none), in qinqin Day and Night at phone and desktop width. Compared with
// e2e/screenshots/baselines/<theme>/cyrillic-<screen>.<width>.png like baselines.spec.ts.
//
// The server holds the three committed Cyrillic font packs and OpenDyslexic (plugins/data; a fresh server seeds them
// as a real one does) and a two-word Russian dictionary (fixtures/cyrillic; no other spec sees them). Deterministic the same way as baseline.ts: learner `mei`, the clock, the seed, the theme row.

import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Locator, Page } from '@playwright/test';
import { repoRoot, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const PACKS = ['pt-sans', 'pt-serif', 'marck-script', 'opendyslexic'];

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-cyrillic-fonts-'), 'packs');
			mkdirSync(packs, { recursive: true });
			for (const id of PACKS) cpSync(join(repoRoot, 'plugins/data', id), join(packs, id), { recursive: true });
			// A two-word Russian dictionary, so the server has the language a Russian workspace needs.
			cpSync(join(repoRoot, 'apps/web/e2e/fixtures/cyrillic/e2e-ru'), join(packs, 'e2e-ru'), { recursive: true });
			const server = await startServer(workerInfo.project.outputDir, `cyrillic-w${workerInfo.workerIndex}`, {
				seed: packs
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

/**
 * Russian with a stress mark on every word of more than one vowel, capitals included, and ё unmarked; reviewed by two
 * agents acting as native Russian teachers and an adjudicator (no blocking point; their additions applied).
 */
const TEXT = [
	'Приве́т! Меня́ зову́т А́нна. Я живу́ в Москве́ и рабо́таю в шко́ле.',
	'Э́то моя́ ко́шка Му́рка. Она́ лю́бит молоко́ и всё вре́мя спит на окне́.',
	'У́тром Ю́ля и О́льга пьют чай, а ве́чером чита́ют кни́ги.',
	'Е́ва, И́ра и Я́на ду́мают, что ру́сский язы́к краси́вый.'
];

/** The letters the trainer contrasts in print, italic and handwriting (no stress marks: Marck Script has none). */
const LETTERS = 'Аа Бб Вв Гг Дд Ее Ёё Жж Зз Ии Йй Кк Лл Мм Нн Оо Пп Рр Сс Тт Уу Фф Хх Цц Чч Шш Щщ Ъъ Ыы Ьь Ээ Юю Яя';
const WORDS = ['привет, где, дом, тигр, лиса, жить, шум', 'ёж, зуб, борщ, птица'];

async function russianWorkspace(learner: Learner): Promise<number> {
	if (learner.workspaces.ru === undefined) {
		const ws = await learner.api.post<{ id: number }>('/api/workspaces', { language: 'ru', name: 'Русский' });
		learner.workspaces.ru = ws.id;
	}
	return learner.workspaces.ru;
}

async function prepare(page: Page, learner: Learner, t: Theme): Promise<void> {
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
}

/** Waits for the theme, the network and the fonts, then compares `region` with <theme>/cyrillic-<name>.<width>.png. */
async function capture(page: Page, t: Theme, name: string, width: Width, region: Locator): Promise<void> {
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(region).toHaveScreenshot([t.id, `cyrillic-${name}.${width}.png`]);
}

/** openBook opens a Russian book with the reader font `font` and waits until its text is drawn in `family`. */
let books = 0;

async function openBook(page: Page, learner: Learner, font: 'default' | 'serif', family: string): Promise<Locator> {
	const ws = await russianWorkspace(learner);
	await learner.api.call('PUT', `/api/workspaces/${ws}`, { settings: { reader: { version: 1, font } } });
	// A new title each time: the library keeps one copy of a book.
	const bookId = await addBook(learner, 'ru', `Ру́сский текст ${++books}`, TEXT);
	await page.goto(`/reader/book/${bookId}/0`);
	const column = page.locator('.chapter-text');
	await expect(column).toContainText('Приве́т!');
	await expect
		.poll(() => column.evaluate((el) => getComputedStyle(el).fontFamily))
		.toMatch(new RegExp(`^"?${family}"?,`));
	await expect.poll(() => page.evaluate((f) => document.fonts.check(`20px "${f}"`, 'Приве́т'), family)).toBe(true);
	return column;
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} cyrillic reader sans`, async ({ page, learner }) => {
				await russianWorkspace(learner);
				await prepare(page, learner, t);
				const column = await openBook(page, learner, 'default', 'qq-sans-Cyrl');
				await capture(page, t, 'reader-sans', width, column);
			});

			test(`${t.id} cyrillic reader serif`, async ({ page, learner }) => {
				await russianWorkspace(learner);
				await prepare(page, learner, t);
				const column = await openBook(page, learner, 'serif', 'qq-serif-Cyrl');
				await capture(page, t, 'reader-serif', width, column);
			});

			test(`${t.id} cyrillic trainer faces`, async ({ page, learner }) => {
				await russianWorkspace(learner);
				await prepare(page, learner, t);
				const column = await openBook(page, learner, 'serif', 'qq-serif-Cyrl');
				// The trainer (#711) registers the handwriting face itself; here the page registers the pack's file as the
				// app's packFaces does, from GET /api/fonts.
				const list = await learner.api.get<{
					faces: {
						face: string;
						weight: string;
						style: string;
						slices: { url: string; unicodeRange: string }[];
					}[];
				}>('/api/fonts');
				await page.evaluate(
					async (faces) => {
						for (const f of faces) {
							const s = f.slices[0];
							const face = new FontFace('qq-hand-Cyrl', `url("${s.url}") format("woff2")`, {
								unicodeRange: s.unicodeRange,
								weight: f.weight,
								style: f.style
							});
							document.fonts.add(face);
							await face.load();
						}
					},
					list.faces.filter((f) => f.face === 'hand')
				);
				await column.evaluate(
					(el, { letters, words }) => {
						el.innerHTML = '';
						const line = (family: string, style: string, text: string) => {
							const p = document.createElement('p');
							p.lang = 'ru';
							p.style.fontFamily = family;
							p.style.fontStyle = style;
							p.textContent = text;
							el.append(p);
						};
						for (const [family, style] of [
							['"qq-sans-Cyrl"', 'italic'],
							['"qq-serif-Cyrl"', 'italic'],
							['"qq-hand-Cyrl"', 'normal']
						]) {
							line(family, style, letters);
							for (const w of words) line(family, style, w);
						}
						line('"qq-serif-Cyrl"', 'italic', 'Приве́т! Э́то моя́ ко́шка.');
					},
					{ letters: LETTERS, words: WORDS }
				);
				await expect
					.poll(() => page.evaluate(() => document.fonts.check('20px "qq-hand-Cyrl"', 'Жж')))
					.toBe(true);
				await capture(page, t, 'trainer-faces', width, column);
			});
		}
	});
}

test('Russian study text is never set in OpenDyslexic, which misplaces the stress mark; the interface is', async ({
	page,
	learner
}) => {
	await russianWorkspace(learner);
	await learner.api.call('PUT', '/api/rows/appearance', { version: 1, latinFont: 'dyslexic' });
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	const column = await openBook(page, learner, 'default', 'qq-sans-Cyrl');
	expect(await column.evaluate((el) => getComputedStyle(el).fontFamily)).not.toContain('dyslexic');
	await expect
		.poll(() => page.evaluate(() => getComputedStyle(document.body).fontFamily))
		.toContain('qq-dyslexic-Latn');
	await learner.api.call('PUT', '/api/rows/appearance', { version: 1, latinFont: 'default' });
});
