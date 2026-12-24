// Screenshot baselines of the Russian course (#725, Russian plan R16): the course page with the start section "Before
// the words", a note of the start section whose examples carry their stress marks (unstressed о), a letters unit's
// script lesson with its trainer round and its link to the Cyrillic trainer (#729), and the first unit's reading text drawn with its stress,
// in qinqin Day and Night at phone and desktop width in English, and in Day at phone width with a German and a
// Japanese interface (the browser's language, which a fresh account follows). The server holds the bundled ru-course
// and ru-grammar(-de), filled from two small fixture packs (e2e/fixtures/russian-course: seven words and a level list
// the course is pointed at), and the committed Cyrillic sans (pt-sans). Compared with
// e2e/screenshots/baselines/<theme>/ru-course-<screen>[.<lang>].<width>.png. Deterministic as baselines.spec.ts.

import { cpSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { ulid } from '../support/api';
import { fixtureRussianCourse, repoRoot, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const COURSE = 'ru-course';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-russian-course-'), 'packs');
			mkdirSync(packs, { recursive: true });
			for (const p of ['pt-sans', 'ru-grammar', 'ru-grammar-de', COURSE])
				cpSync(join(repoRoot, 'plugins/data', p), join(packs, p), { recursive: true });
			cpSync(fixtureRussianCourse, packs, { recursive: true });
			// The course as shipped, filled from the fixture's level list instead of ru-levels (a remote pack).
			const file = join(packs, COURSE, 'course.json');
			const course = JSON.parse(readFileSync(file, 'utf8')) as { levels: { scheme: string } };
			course.levels.scheme = 'e2e-ru-levels';
			writeFileSync(file, JSON.stringify(course));
			const server = await startServer(
				workerInfo.project.outputDir,
				`russian-course-shots-w${workerInfo.workerIndex}`,
				{
					seed: packs
				}
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

type Lang = 'en' | 'de' | 'ja';
type Screen = 'roadmap' | 'note' | 'script' | 'reading';

let at = 0;
/** A course event a minute apart, before the page's clock. */
function courseEvent(learner: Learner, payload: Record<string, unknown>) {
	const ts = NOW.getTime() - 3_600_000 + 60_000 * at++;
	return {
		id: ulid(ts),
		workspaceId: learner.workspaces.ru,
		device: 'web',
		ts: new Date(ts).toISOString(),
		type: 'course',
		payload
	};
}

/**
 * The learner placed into ≈ A1 (the start section done) with the first unit's lessons before its text finished, so
 * every screen is open whatever the order of the shots. Posted again before each shot: the same events (new ids)
 * give the same state.
 */
async function progress(learner: Learner): Promise<void> {
	const course = await learner.api.get<{
		sections: { id: string; units: { id: string; words: { key: string }[]; lessons: { id: string }[] }[] }[];
	}>(`/api/courses/${COURSE}`);
	const unit = course.sections.find((s) => s.id === 'a1')!.units[0];
	const events = [courseEvent(learner, { kind: 'placement', course: COURSE, section: 'a1' })];
	for (const lesson of unit.lessons.filter((l) => l.id !== 'reading'))
		events.push(
			courseEvent(learner, {
				kind: 'lesson-finished',
				course: COURSE,
				unit: unit.id,
				lesson: lesson.id,
				score: 1,
				total: 1,
				words: lesson.id.startsWith('words') ? unit.words.map((w) => w.key) : []
			})
		);
	await learner.api.post('/api/events/batch', { events });
}

async function startLesson(page: Page, text: Record<string, string>): Promise<void> {
	await page.getByRole('button', { name: text['courses.start.begin'] }).click();
}

async function shoot(
	page: Page,
	learner: Learner,
	t: Theme,
	screen: Screen,
	lang: Lang,
	width: Width,
	file: string
): Promise<void> {
	const text = readLanguage(lang) as Record<string, string>;
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	// Every shot of the worker's one learner starts from the same progress, whichever shot runs first.
	await progress(learner);
	if (screen === 'roadmap') {
		await page.goto(`/courses/${COURSE}`);
		await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
		// "Continue: <unit> · Reading": a lesson known by its kind names its unit (courses.roadmap.unitLesson).
		const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
		const [before, after] = text['courses.roadmap.continue'].split('{lesson}');
		const cont = new RegExp(`^${esc(before)}.+${esc(text['courses.lesson.reading'] ?? '')}${esc(after ?? '')}$`);
		await expect(page.getByRole('link', { name: cont }).first()).toBeVisible();
	} else {
		if (screen === 'script') {
			// A letters unit's script lesson: its round of the Cyrillic trainer (the seeded first letter, once the
			// progress has loaded) and the link to the trainer (#729).
			await page.goto(`/courses/play/${COURSE}/ru-start-letters-1/script`);
			await startLesson(page, text);
			await expect(page.locator('.scripts-step .shown')).toBeVisible();
			await expect(page.locator('.links a[href^="/scripts"]')).toBeVisible();
		} else if (screen === 'note') {
			await page.goto(`/courses/play/${COURSE}/ru-start-stress/note-reduction`);
			await startLesson(page, text);
			// вода́, молоко́, хорошо́ …: each example draws its stress over the word.
			await expect(page.locator('.examples .stress-mark').first()).toBeVisible();
		} else {
			await page.goto(`/courses/play/${COURSE}/a1-hello/reading`);
			await startLesson(page, text);
			await expect(page.locator('.reading-text .body .stress-mark').first()).toBeVisible();
		}
	}
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.mouse.move(0, 0);
	await expect(page.getByRole('tooltip').filter({ visible: true })).toHaveCount(0);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, file]);
}

const SCREENS: Screen[] = ['roadmap', 'note', 'script', 'reading'];

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			for (const screen of SCREENS) {
				test(`${t.id} Russian course ${screen}`, async ({ page, learner }) =>
					shoot(page, learner, t, screen, 'en', width, `ru-course-${screen}.${width}.png`));
			}
		}
	});
}

for (const [lang, locale] of [
	['de', 'de-DE'],
	['ja', 'ja-JP']
] as const) {
	test.describe(`phone ${lang}`, () => {
		test.use({ ...WIDTHS.phone, locale });
		for (const screen of SCREENS) {
			test(`qinqin-day Russian course ${screen} ${lang}`, async ({ page, learner }) =>
				shoot(page, learner, MAIN[0], screen, lang, 'phone', `ru-course-${screen}.${lang}.phone.png`));
		}
	});
}
