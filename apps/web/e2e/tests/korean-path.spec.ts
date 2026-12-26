// The whole Korean path in one go (#209, Korean plan K20): a learner who has never seen Hangul makes a Korean workspace
// in Settings, opens the course, whose start section "Before the words" begins with a note on Hangul, then the vowels
// unit's script lesson (a round of the Hangul trainer) and its note, finishes the first word lesson of the first unit
// (its word becomes a card in the course's deck), reads Korean in the Reader, where 학교에서 opens 학교 with the particle
// taken off, adds 학교 to that deck, and studies the deck in a session. This spec's server holds small fixture packs
// only (no remote data pack): the words and lemma rules of the Korean Reader spec (fixtures/korean-reader), seven
// words and a level list for the course (fixtures/korean-course), and the bundled ko-course and ko-grammar(-de), the
// course filled from the fixture's level list instead of ko-levels.

import { cpSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { ulid } from '../support/api';
import { expect, seedRandom, test as base } from '../support/fixtures';
import { fixtureKoreanCourse, fixtureKoreanReader, repoRoot, scratchDir } from '../support/build';
import { msg } from '../support/messages';
import { pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';

const COURSE = 'ko-course';
const DECK = 'Korean from Hangul to intermediate';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-korean-path-'), 'packs');
			mkdirSync(packs, { recursive: true });
			for (const p of ['ko-grammar', 'ko-grammar-de', COURSE])
				cpSync(join(repoRoot, 'plugins/data', p), join(packs, p), { recursive: true });
			cpSync(fixtureKoreanCourse, packs, { recursive: true });
			cpSync(fixtureKoreanReader, packs, { recursive: true });
			// The course as shipped, filled from the fixture's level list instead of ko-levels (a remote pack).
			const file = join(packs, COURSE, 'course.json');
			const course = JSON.parse(readFileSync(file, 'utf8')) as { levels: { scheme: string } };
			course.levels.scheme = 'e2e-ko-levels';
			writeFileSync(file, JSON.stringify(course));
			const server = await startServer(workerInfo.project.outputDir, `korean-path-w${workerInfo.workerIndex}`, {
				seed: packs
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

/** The trainer's Hangul chart: a letter a recognise question shows and the sound it asks for. */
const SOUNDS = new Map(
	(
		JSON.parse(readFileSync(join(repoRoot, 'apps/web/src/lib/features/scripts/data/hangul.json'), 'utf8')) as {
			systems: { items: { glyph: string; roman: string }[] }[];
		}
	).systems[0].items.map((i) => [i.glyph, i.roman])
);

/** The course's first-unit words and their English meanings (fixtures/korean-course). */
const GLOSS: Record<string, string> = {
	사람: 'person',
	이름: 'name',
	친구: 'friend',
	선생님: 'teacher',
	저: 'I (humble)',
	네: 'yes',
	아니요: 'no'
};

/** The right answer of each of the course's note checks, by its question, in English. */
const CHECKS = new Map<string, string>(
	(
		JSON.parse(readFileSync(join(repoRoot, 'plugins/data', COURSE, 'course.json'), 'utf8')) as {
			sections: {
				units: { notes?: { checks?: { prompt: { en: string }; answer: { en: string } }[] }[] }[];
			}[];
		}
	).sections.flatMap((s) =>
		s.units.flatMap((u) =>
			(u.notes ?? []).flatMap((n) => (n.checks ?? []).map((c) => [c.prompt.en, c.answer.en] as [string, string]))
		)
	)
);

test('a new learner goes from a new Korean workspace through the Hangul trainer, the course and the Reader to a study session', async ({
	page,
	learner
}) => {
	// The fixture's first read made one workspace per installed language: remove the Korean one, then create it.
	await learner.api.call('DELETE', `/api/workspaces/${learner.workspaces.ko}`);
	await seedRandom(page, 209);

	// 1. A new Korean workspace, made in Settings → Workspaces.
	await page.goto('/settings?tab=workspaces');
	const form = page.getByRole('form', { name: 'New workspace' });
	await form.getByRole('combobox', { name: 'Language' }).selectOption('ko');
	await form.getByRole('button', { name: 'Create workspace' }).click();
	let ws = 0;
	await expect
		.poll(async () => {
			const list = await learner.api.get<{ id: number; language: string }[]>('/api/workspaces');
			ws = list.find((w) => w.language === 'ko')?.id ?? 0;
			return ws;
		})
		.toBeGreaterThan(0);
	learner.workspaces.ko = ws;
	await page.goto('/courses');
	const picker = page.getByRole('button', { name: /^Workspace: / }).first();
	await picker.click();
	await page.getByRole('menuitemradio', { name: 'Korean' }).click();
	await expect(page.getByRole('button', { name: 'Workspace: Korean' })).toBeVisible();
	// The overview lists the workspace language's courses: open the course's roadmap from its card.
	await page.locator(`[data-testid="course-card"][href="/courses/${COURSE}"]`).click();
	await expect(page).toHaveURL(new RegExp(`/courses/${COURSE}$`));

	// 2. The course starts before the words, with a note on Hangul and its checks.
	await page.getByRole('link', { name: 'Continue: Hangul, the Korean alphabet' }).click();
	await playLesson(page);
	await page.getByRole('link', { name: msg('courses.player.backToCourse') }).click();

	// 3. The vowels unit opens with a script lesson: a round of the Hangul trainer inside the lesson (playLesson
	// answers it), whose answers count in the trainer too. The trainer stays one link away. Its note comes after it.
	await page.getByRole('link', { name: 'Continue: The basic vowels · Script' }).click();
	await expect(page).toHaveURL(new RegExp(`/courses/play/${COURSE}/ko-start-vowels/script$`));
	await playLesson(page, () =>
		expect(page.getByRole('link', { name: 'Hangul', exact: true })).toHaveAttribute('href', /\/scripts\/hangul/)
	);
	await expect
		.poll(async () => {
			const answers = (await learner.api.events(ws))
				.filter((e) => e.type === 'script')
				.map((e) => (e.payload as { item: string; ok: boolean }).ok);
			return answers.length > 0 && answers.every(Boolean);
		})
		.toBe(true);
	await page.getByRole('link', { name: msg('courses.player.backToCourse') }).click();
	await page.getByRole('link', { name: 'Continue: Ten vowels from three strokes' }).click();
	await playLesson(page);
	await page.getByRole('link', { name: msg('courses.player.backToCourse') }).click();
	await expect(page.getByRole('link', { name: 'Continue: The basic consonants · Script' })).toBeVisible();

	// 4. The rest of the start section is more of the same: the learner is placed into the beginner section, as the
	// placement exam does (courses.spec.ts goes through it), and takes the first unit's word lesson. Its word becomes
	// a card.
	await learner.api.post('/api/events/batch', {
		events: [
			{
				id: ulid(Date.now()),
				workspaceId: ws,
				device: 'web',
				ts: new Date().toISOString(),
				type: 'course',
				payload: { kind: 'placement', course: COURSE, section: 'beginner' }
			}
		]
	});
	await page.goto(`/courses/${COURSE}`);
	await page.getByRole('link', { name: 'Continue: New words 1' }).click();
	await expect(page).toHaveURL(new RegExp(`/courses/play/${COURSE}/ko-b-hello/words-1$`));
	await playLesson(page);
	await expect(page.getByText(msg('courses.summary.cards', { count: 1 }))).toBeVisible();
	// The course's deck and that card reach the server before the Reader's page load reads the workspace's decks.
	await expect
		.poll(async () => {
			const { collections } = await learner.api.get<{
				collections: { decks: { id: string }[]; cards: { id: string }[] };
			}>(`/api/sync/pull?v=2&collections=decks,cards&limit=2000&workspace=${ws}`);
			return [collections.decks.map((d) => d.id), collections.cards.length];
		})
		.toEqual([[`d-course-${COURSE}`], 1]);

	// 5. Korean in the Reader: pointing inside 학교에서 opens 학교, its particle 에서 taken off, and 학교 goes into the
	// course's deck.
	const sentence = '저는 학교에서 밥을 먹었습니다.';
	const bookId = await addBook(learner, 'ko', '책', [sentence]);
	await page.goto(`/reader/book/${bookId}/0`);
	const paragraph = page.getByText(sentence);
	await expect(paragraph).toBeVisible();
	await pointAt(page, paragraph, '교');
	const popup = page.getByRole('dialog', { name: 'Dictionary: 학교에서' });
	await expect(popup.getByRole('link', { name: 'Open the entry for 학교' }).first()).toBeVisible();
	await expect(popup).toContainText('school');
	// Once the workspace's decks are read, the Deck action is a menu of them (before, it would add to the general deck).
	const add = popup.getByRole('button', { name: msg('reader.study.addNamed', { term: '학교' }) });
	await expect(add).toHaveAttribute('aria-haspopup', 'menu');
	await add.click();
	await popup.getByRole('menu').getByRole('menuitem', { name: DECK }).click();
	await expect(popup.getByRole('button', { name: msg('reader.study.inStudyNamed', { term: '학교' }) })).toBeVisible();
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
	await page.goto(`/flashcards/deck/d-course-${COURSE}`);
	await expect(page.getByRole('heading', { level: 1, name: DECK })).toBeVisible();
	await expect(page.getByText(msg('flashcards.deck.count', { shown: 2, total: 2 }))).toBeVisible();
	await page.getByRole('button', { name: msg('flashcards.deck.studyThis') }).click();
	await expect(page).toHaveURL(/\/study\/session$/);
	await expect(page.getByText(/^1 \/ 1$/)).toBeVisible();
	const card = page.getByRole('article', { name: /card$/ });
	await expect(card).toContainText('학교');
	await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
	await expect(page.getByRole('region', { name: 'Answer' })).toContainText('school');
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
			// A note's check asks in words (its question names the answer); a word question shows its word or meaning.
			const ask = ((await question.locator('.ask').textContent()) ?? '').trim();
			const shownPrompt = question.locator('.prompt');
			const prompt = (await shownPrompt.count()) > 0 ? ((await shownPrompt.textContent()) ?? '').trim() : '';
			const word = Object.entries(GLOSS).find(([w, g]) => w === prompt || g === prompt);
			const want = CHECKS.get(ask) ?? (word === undefined ? undefined : word[0] === prompt ? word[1] : word[0]);
			const at = want === undefined ? -1 : texts.indexOf(want);
			expect(at, `the right answer to ${ask} ${prompt} among ${texts.join(', ')}`).toBeGreaterThanOrEqual(0);
			await choices.nth(at).click();
		}
		await next.click();
		// Answered right, a question never comes back: the next step has replaced it.
		if (asked !== null) await expect(page.locator(`.question[aria-labelledby="${asked}"]`)).toHaveCount(0);
	}
	await expect(done).toBeVisible();
}
