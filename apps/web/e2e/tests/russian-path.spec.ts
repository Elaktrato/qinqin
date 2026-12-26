// The whole Russian path in one go (#729, Russian plan R20): a learner who has never seen Cyrillic makes a Russian
// workspace in Settings, opens the course, whose first letters unit sends them to the Cyrillic trainer for a round of
// letters, finishes the first word lesson of the first unit (its word becomes a card in the course's deck), reads a
// Russian sentence in the Reader, where an inflected word opens its lemma with its stress and is added to that deck,
// and studies the deck in a session. This spec's server holds small fixture packs only (no remote data pack): the words
// and form index of the Russian Reader spec (fixtures/russian-reader), the words and level list of the Russian course
// spec (fixtures/russian-course), and the bundled ru-course and ru-grammar(-de), the course filled from the fixture's
// level list as in the course's screenshot spec.

import { cpSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { ulid } from '../support/api';
import { expect, seedRandom, test as base } from '../support/fixtures';
import { fixtureRussianCourse, fixtureRussianReader, repoRoot, scratchDir } from '../support/build';
import { msg } from '../support/messages';
import { pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';

const COURSE = 'ru-course';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-russian-path-'), 'packs');
			mkdirSync(packs, { recursive: true });
			for (const p of ['ru-grammar', 'ru-grammar-de', COURSE])
				cpSync(join(repoRoot, 'plugins/data', p), join(packs, p), { recursive: true });
			cpSync(fixtureRussianCourse, packs, { recursive: true });
			cpSync(fixtureRussianReader, packs, { recursive: true });
			// The course as shipped, filled from the fixture's level list instead of ru-levels (a remote pack).
			const file = join(packs, COURSE, 'course.json');
			const course = JSON.parse(readFileSync(file, 'utf8')) as { levels: { scheme: string } };
			course.levels.scheme = 'e2e-ru-levels';
			writeFileSync(file, JSON.stringify(course));
			const server = await startServer(workerInfo.project.outputDir, `russian-path-w${workerInfo.workerIndex}`, {
				seed: packs
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

interface CyrillicItem {
	glyph: string;
	lower?: string;
	roman: string;
}

/** The trainer's Cyrillic chart: what a recognise question shows (`А а`) and the sound it asks for. */
const SOUNDS = new Map(
	(
		JSON.parse(readFileSync(join(repoRoot, 'apps/web/src/lib/features/scripts/data/cyrillic.json'), 'utf8')) as {
			systems: { items: CyrillicItem[] }[];
		}
	).systems[0].items.map((i) => [i.lower === undefined ? i.glyph : `${i.glyph} ${i.lower}`, i.roman])
);

/** The course's first-unit words and their English meanings (fixtures/russian-course). */
const GLOSS: Record<string, string> = {
	я: 'I',
	не: 'not',
	привет: 'hi',
	спасибо: 'thank you',
	здравствуйте: 'hello',
	пока: 'bye',
	извините: 'excuse me'
};

/** The right answers of the course's note checks, in English (a word question is answered from GLOSS). */
const RIGHT = new Set<string>([
	...(
		JSON.parse(readFileSync(join(repoRoot, 'plugins/data', COURSE, 'course.json'), 'utf8')) as {
			sections: { units: { notes?: { checks?: { answer: { en: string } }[] }[] }[] }[];
		}
	).sections.flatMap((s) =>
		s.units.flatMap((u) => (u.notes ?? []).flatMap((n) => (n.checks ?? []).map((c) => c.answer.en)))
	)
]);

test('a new learner goes from a new Russian workspace through the trainer, the course and the Reader to a study session', async ({
	page,
	learner
}) => {
	// The fixture's first read made one workspace per installed language: remove the Russian one, then create it.
	await learner.api.call('DELETE', `/api/workspaces/${learner.workspaces.ru}`);
	await seedRandom(page, 729);

	// 1. A new Russian workspace, made in Settings → Workspaces.
	await page.goto('/settings?tab=workspaces');
	const form = page.getByRole('form', { name: 'New workspace' });
	await form.getByRole('combobox', { name: 'Language' }).selectOption('ru');
	await form.getByRole('button', { name: 'Create workspace' }).click();
	let ws = 0;
	await expect
		.poll(async () => {
			const list = await learner.api.get<{ id: number; language: string }[]>('/api/workspaces');
			ws = list.find((w) => w.language === 'ru')?.id ?? 0;
			return ws;
		})
		.toBeGreaterThan(0);
	learner.workspaces.ru = ws;
	await page.goto('/courses');
	const picker = page.getByRole('button', { name: /^Workspace: / }).first();
	await picker.click();
	await page.getByRole('menuitemradio', { name: 'Russian' }).click();
	await expect(page.getByRole('button', { name: 'Workspace: Russian' })).toBeVisible();
	// The overview lists the workspace language's courses: open the course's roadmap from its card.
	await page.locator(`[data-testid="course-card"][href="/courses/${COURSE}"]`).click();
	await expect(page).toHaveURL(new RegExp(`/courses/${COURSE}$`));

	// 2. The course starts before the words, with a note on the alphabet and its checks.
	await page.getByRole('link', { name: 'Continue: The Cyrillic alphabet' }).click();
	await playLesson(page);
	await page.getByRole('link', { name: msg('courses.player.backToCourse') }).click();

	// 3. The first letters unit opens with a script lesson: a round of the Cyrillic trainer inside the lesson
	// (playLesson answers it), whose answers count in the trainer too. The trainer stays one link away.
	await page.getByRole('link', { name: /^Continue: .+ · Script$/ }).click();
	await playLesson(page, () =>
		expect(page.getByRole('link', { name: 'Cyrillic', exact: true })).toHaveAttribute('href', /\/scripts\/cyrillic/)
	);
	await expect
		.poll(async () => {
			const answers = (await learner.api.events(ws))
				.filter((e) => e.type === 'script')
				.map((e) => (e.payload as { item: string; ok: boolean }).ok);
			return answers.length > 0 && answers.every(Boolean);
		})
		.toBe(true);
	await expect(page.getByRole('link', { name: 'Continue: Five familiar letters' })).toBeVisible();

	// 4. The rest of the start section is more of the same: the learner is placed into ≈ A1, as the placement exam
	// does (courses.spec.ts goes through it), and takes the first unit's word lesson. Its word becomes a card.
	await learner.api.post('/api/events/batch', {
		events: [
			{
				id: ulid(Date.now()),
				workspaceId: ws,
				device: 'web',
				ts: new Date().toISOString(),
				type: 'course',
				payload: { kind: 'placement', course: COURSE, section: 'a1' }
			}
		]
	});
	await page.goto(`/courses/${COURSE}`);
	await page.getByRole('link', { name: 'Continue: New words 1' }).click();
	await expect(page).toHaveURL(new RegExp(`/courses/play/${COURSE}/a1-hello/words-1$`));
	await playLesson(page);
	await expect(page.getByText(msg('courses.summary.cards', { count: 1 }))).toBeVisible();

	// 5. A Russian sentence in the Reader: an inflected word opens its lemma, stressed, and goes into a deck.
	const sentence = 'Она пошла с детьми за книгами.';
	const bookId = await addBook(learner, 'ru', 'Книги', [sentence]);
	await page.goto(`/reader/book/${bookId}/0`);
	const paragraph = page.getByText(sentence);
	await expect(paragraph).toBeVisible();
	// The new workspace draws the stress over each word (кни́гами).
	await expect(paragraph.locator('.stress-mark')).toHaveCount(4);
	await pointAt(page, paragraph, 'книгами');
	const popup = page.getByRole('dialog', { name: 'Dictionary: книгами' });
	await expect(popup.getByRole('link', { name: 'Open the entry for книга' })).toBeVisible();
	await expect(popup).toContainText('book');
	await expect(popup).toContainText('instrumental plural');
	// The lemma is drawn with its stress over the vowel (кни́га).
	await expect(popup.locator('.stress-mark').first()).toHaveText('и');
	// Once the workspace's decks are read, the Deck action is a menu of them (before, it would add to the general deck).
	const add = popup.getByRole('button', { name: msg('reader.study.addNamed', { term: 'книга' }) });
	await expect(add).toHaveAttribute('aria-haspopup', 'menu');
	await add.click();
	await popup.getByRole('menu').getByRole('menuitem', { name: 'Russian from the alphabet to ≈ B1' }).click();
	await expect(
		popup.getByRole('button', { name: msg('reader.study.inStudyNamed', { term: 'книга' }) })
	).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(popup).toBeHidden();
	// The card reaches the server before the next page load reads the deck: a pull round ships rows stamped before
	// its `until`, a whole second (docs/contracts/sync).
	await expect
		.poll(
			async () =>
				(
					await learner.api.get<{ collections: { cards: { id: string }[] } }>(
						`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${ws}`
					)
				).collections.cards.length
		)
		.toBe(2);

	// 6. The course's deck now holds the lesson's word and the Reader's; a session of that deck asks the new one (the
	// lesson's word had its first review in the lesson and is not due yet).
	const before = (await learner.api.reviews(ws)).length;
	await page.goto('/flashcards/deck/d-course-ru-course');
	await expect(page.getByRole('heading', { level: 1, name: 'Russian from the alphabet to ≈ B1' })).toBeVisible();
	await expect(page.getByRole('button', { name: msg('flashcards.deck.studyThis') })).toBeVisible();
	await expect(page.getByText(msg('flashcards.deck.count', { shown: 2, total: 2 }))).toBeVisible();
	await page.getByRole('button', { name: msg('flashcards.deck.studyThis') }).click();
	await expect(page).toHaveURL(/\/study\/session$/);
	await expect(page.getByText(/^1 \/ 1$/)).toBeVisible();
	const card = page.getByRole('article', { name: /card$/ });
	await expect(card).toContainText('книга');
	await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
	await expect(page.getByRole('region', { name: 'Answer' })).toContainText('book');
	await page.getByRole('button', { name: /^Good\b/ }).click();
	await expect(page.getByText(msg('study.done.title'))).toBeVisible();
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(1);
});

/** Plays the lesson open on its start page to its end, answering each check right. */
async function playLesson(page: Page, inRound?: () => Promise<void>): Promise<void> {
	await page.getByRole('button', { name: msg('courses.start.begin') }).click();
	const done = page.getByRole('heading', { level: 1, name: msg('courses.summary.done') });
	const question = page.locator('.question');
	const next = page.getByRole('button', { name: msg('courses.player.continue'), disabled: false });
	// A script lesson's trainer round: its letter, answered by its sound, then Next (Finish on the last).
	const round = page.locator('.scripts-step');
	const letter = round.locator('.shown');
	for (let i = 0; i < 50; i++) {
		// The step on screen: the summary, a question (its Continue waits for an answer) or a page to go on from.
		await expect(done.or(question).or(letter).or(next).first()).toBeVisible();
		if (await done.isVisible()) break;
		if ((await letter.count()) > 0 && !(await next.isVisible())) {
			if (inRound !== undefined) await inRound();
			const shown = ((await letter.textContent()) ?? '').trim();
			const sound = SOUNDS.get(shown);
			expect(sound, `the sound of ${shown}`).toBeDefined();
			await round.getByRole('button', { name: sound, exact: true }).click();
			await expect(round.getByText(msg('scripts.run.right'))).toBeVisible();
			await round
				.getByRole('button', {
					name: new RegExp(`^(${msg('scripts.run.next')}|${msg('scripts.run.finish')})$`)
				})
				.click();
			continue;
		}
		const asked = (await question.count()) > 0 ? await question.getAttribute('aria-labelledby') : null;
		if (asked !== null) {
			const choices = question.locator('.choice');
			const texts = (await choices.allTextContents()).map((t) => t.trim());
			// A word question shows its word or meaning as the prompt; a note's check asks in words only.
			const shownPrompt = question.locator('.prompt');
			const prompt = (await shownPrompt.count()) > 0 ? ((await shownPrompt.textContent()) ?? '').trim() : '';
			const word = Object.entries(GLOSS).find(([w, g]) => w === prompt || g === prompt);
			const want = word === undefined ? undefined : word[0] === prompt ? word[1] : word[0];
			const at = want === undefined ? texts.findIndex((t) => RIGHT.has(t)) : texts.indexOf(want);
			expect(at, `the right answer to ${prompt} among ${texts.join(', ')}`).toBeGreaterThanOrEqual(0);
			await choices.nth(at).click();
		}
		await next.click();
		// Answered right, a question never comes back: the next step has replaced it.
		if (asked !== null) await expect(page.locator(`.question[aria-labelledby="${asked}"]`)).toHaveCount(0);
	}
	await expect(done).toBeVisible();
}
