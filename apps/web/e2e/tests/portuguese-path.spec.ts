// The whole European Portuguese path in one go (#753, Portuguese plan P20): a learner with no Portuguese makes a
// Portuguese workspace in Settings, opens the course, whose start section "Sounds and spelling" begins with a note on
// the Portuguese of Portugal and the lessons on reading IPA and on stress, finishes the first word lesson of the first
// unit (its word becomes a card in the course's deck), reads Portuguese in the Reader, where chama-se and dar-lhe-ei
// open the verb with its attached pronoun, adds dar to that deck, and studies the deck in a session. This spec's server
// holds small fixture packs only (no remote data pack): the words and form index of the Portuguese Reader spec
// (fixtures/portuguese-reader), six words and a level list for the course (fixtures/portuguese-course), the bundled
// clitic rules (pt-lemma), and the bundled pt-course and pt-grammar(-de), the course filled from the fixture's level
// list.

import { cpSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { ulid } from '../support/api';
import { expect, seedRandom, test as base } from '../support/fixtures';
import { fixturePortugueseCourse, fixturePortugueseReader, repoRoot, scratchDir } from '../support/build';
import { msg } from '../support/messages';
import { pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';

const COURSE = 'pt-course';
const DECK = 'European Portuguese from the first sounds to ≈ B1';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-portuguese-path-'), 'packs');
			mkdirSync(packs, { recursive: true });
			for (const p of ['pt-grammar', 'pt-grammar-de', 'pt-lemma', COURSE])
				cpSync(join(repoRoot, 'plugins/data', p), join(packs, p), { recursive: true });
			cpSync(fixturePortugueseCourse, packs, { recursive: true });
			cpSync(fixturePortugueseReader, packs, { recursive: true });
			// The course as shipped, filled from the fixture's level list instead of pt-levels (a remote pack).
			const file = join(packs, COURSE, 'course.json');
			const course = JSON.parse(readFileSync(file, 'utf8')) as { levels: { scheme: string } };
			course.levels.scheme = 'e2e-pt-levels';
			writeFileSync(file, JSON.stringify(course));
			const server = await startServer(
				workerInfo.project.outputDir,
				`portuguese-path-w${workerInfo.workerIndex}`,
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

/** The course's first-unit words and their English meanings (fixtures/portuguese-course). */
const GLOSS: Record<string, string> = {
	olá: 'hello',
	obrigado: 'thank you',
	sim: 'yes',
	não: 'no',
	adeus: 'goodbye',
	desculpe: 'sorry'
};

/** The right answers of the course's note checks, in English (a word question is answered from GLOSS). */
const RIGHT = new Set<string>(
	(
		JSON.parse(readFileSync(join(repoRoot, 'plugins/data', COURSE, 'course.json'), 'utf8')) as {
			sections: { units: { notes?: { checks?: { answer: { en: string } }[] }[] }[] }[];
		}
	).sections.flatMap((s) =>
		s.units.flatMap((u) => (u.notes ?? []).flatMap((n) => (n.checks ?? []).map((c) => c.answer.en)))
	)
);

/** The gap of each sounds lesson's fill-the-gap question, by the translation it shows (pt-grammar). */
const GAP = new Map<string, string>(
	(
		JSON.parse(readFileSync(join(repoRoot, 'plugins/data/pt-grammar/lessons.json'), 'utf8')) as {
			lessons: { level: string; examples: { focus: string; translation: string }[] }[];
		}
	).lessons
		.filter((l) => l.level === 'sounds')
		.flatMap((l) => l.examples.map((e) => [e.translation, e.focus] as [string, string]))
);

test('a new learner goes from a new Portuguese workspace through the sounds, the course and the Reader to a study session', async ({
	page,
	learner
}) => {
	// The fixture's first read made one workspace per installed language: remove the Portuguese one, then create it.
	await learner.api.call('DELETE', `/api/workspaces/${learner.workspaces.pt}`);
	await seedRandom(page, 753);

	// 1. A new Portuguese workspace, made in Settings → Workspaces.
	await page.goto('/settings?tab=workspaces');
	const form = page.getByRole('form', { name: 'New workspace' });
	await form.getByRole('combobox', { name: 'Language' }).selectOption('pt');
	await form.getByRole('button', { name: 'Create workspace' }).click();
	let ws = 0;
	await expect
		.poll(async () => {
			const list = await learner.api.get<{ id: number; language: string }[]>('/api/workspaces');
			ws = list.find((w) => w.language === 'pt')?.id ?? 0;
			return ws;
		})
		.toBeGreaterThan(0);
	learner.workspaces.pt = ws;
	await page.goto('/courses');
	const picker = page.getByRole('button', { name: /^Workspace: / }).first();
	await picker.click();
	await page.getByRole('menuitemradio', { name: 'Portuguese' }).click();
	await expect(page.getByRole('button', { name: 'Workspace: Portuguese' })).toBeVisible();
	// The overview lists the workspace language's courses: open the course's roadmap from its card.
	await page.locator(`[data-testid="course-card"][href="/courses/${COURSE}"]`).click();
	await expect(page).toHaveURL(new RegExp(`/courses/${COURSE}$`));

	// 2. The course starts with the sounds: a note on the Portuguese of Portugal and its checks, then how to read IPA.
	await page.getByRole('link', { name: 'Continue: The Portuguese of Portugal' }).click();
	await playLesson(page);
	await page.getByRole('link', { name: msg('courses.player.backToCourse') }).click();
	const grammar = page.getByRole('link', { name: /^Continue: .+ · Grammar$/ });
	await grammar.click();
	await expect(page).toHaveURL(new RegExp(`/courses/play/${COURSE}/pt-start-welcome/grammar-sounds-ipa$`));
	await playLesson(page, 'Reading the IPA: the symbols you will meet');
	await page.getByRole('link', { name: msg('courses.player.backToCourse') }).click();

	// 3. The first sounds unit: where the stress falls, written in IPA (café /u kɐˈfɛ/), with its fill-the-gap questions.
	await grammar.click();
	await expect(page).toHaveURL(new RegExp(`/courses/play/${COURSE}/pt-start-stress/grammar-sounds-stress$`));
	await playLesson(page, 'Where the stress falls, and the written accents', '/u kɐˈfɛ/');
	// Both lessons are recorded as grammar runs, every question right.
	await expect
		.poll(async () =>
			(await learner.api.events(ws))
				.filter((e) => e.type === 'grammar')
				.map((e) => e.payload as { point: string; score: number; total: number })
				.map((p) => `${p.point} ${p.score}/${p.total}`)
				.sort()
		)
		.toEqual(['pt-grammar:sounds-ipa 8/8', 'pt-grammar:sounds-stress 7/7']);
	await page.getByRole('link', { name: msg('courses.player.backToCourse') }).click();
	// Next come the weak vowels.
	await expect(grammar).toHaveAttribute('href', new RegExp(`/pt-start-weak-vowels/grammar-sounds-weak-a$`));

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
	// The course's deck and that card reach the server before the Reader's page load reads the workspace's decks.
	await expect
		.poll(async () => {
			const { collections } = await learner.api.get<{
				collections: { decks: { id: string }[]; cards: { id: string }[] };
			}>(`/api/sync/pull?v=2&collections=decks,cards&limit=2000&workspace=${ws}`);
			return [collections.decks.map((d) => d.id), collections.cards.length];
		})
		.toEqual([[`d-course-${COURSE}`], 1]);

	// 5. Portuguese in the Reader: a verb with its pronoun after it (chama-se) or inside it (dar-lhe-ei) opens the verb
	// and the pronoun, and the verb goes into the course's deck.
	const first = 'A minha irmã chama-se como a avó.';
	const second = 'Amanhã dar-lhe-ei o livro do pai.';
	const bookId = await addBook(learner, 'pt', 'Livros', [first, second]);
	await page.goto(`/reader/book/${bookId}/0`);
	const one = page.getByText(first);
	await expect(one).toBeVisible();
	await pointAt(page, one, 'chama-se');
	let popup = page.getByRole('dialog', { name: 'Dictionary: chama-se' });
	await expect(popup.getByRole('link', { name: 'Open the entry for chamar' }).first()).toBeVisible();
	await expect(popup).toContainText('to call');
	await expect(popup).toContainText('pronoun se');
	await expect(popup).not.toContainText('flame');
	await page.keyboard.press('Escape');
	await expect(popup).toBeHidden();

	const two = page.getByText(second);
	await pointAt(page, two, 'dar-lhe-ei');
	popup = page.getByRole('dialog', { name: 'Dictionary: dar-lhe-ei' });
	await expect(popup.getByRole('link', { name: 'Open the entry for dar' }).first()).toBeVisible();
	await expect(popup).toContainText('to give');
	await expect(popup).toContainText('future 1st person singular');
	await expect(popup).toContainText('to him, to her');
	// Once the workspace's decks are read, the Deck action is a menu of them (before, it would add to the general deck).
	const add = popup.getByRole('button', { name: msg('reader.study.addNamed', { term: 'dar' }) });
	await expect(add).toHaveAttribute('aria-haspopup', 'menu');
	await add.click();
	await popup.getByRole('menu').getByRole('menuitem', { name: DECK }).click();
	await expect(popup.getByRole('button', { name: msg('reader.study.inStudyNamed', { term: 'dar' }) })).toBeVisible();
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
	await expect(card).toContainText('dar');
	await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
	await expect(page.getByRole('region', { name: 'Answer' })).toContainText('to give');
	await page.getByRole('button', { name: /^Good\b/ }).click();
	await expect(page.getByText(msg('study.done.title'))).toBeVisible();
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(1);
});

/**
 * Plays the lesson open on its start page to its end, answering each question right. A grammar lesson shows its
 * explanation first: `title` and, if given, an IPA reading of its examples are checked there.
 */
async function playLesson(page: Page, title?: string, reading?: string): Promise<void> {
	await page.getByRole('button', { name: msg('courses.start.begin') }).click();
	if (title !== undefined) {
		const lesson = page.getByRole('region', { name: title });
		await expect(lesson).toBeVisible();
		if (reading !== undefined) await expect(lesson.getByText(reading, { exact: true })).toBeVisible();
		await lesson.getByRole('button', { name: msg('courses.grammar.practise') }).click();
	}
	const done = page.getByRole('heading', { level: 1, name: msg('courses.summary.done') });
	const question = page.locator('.question');
	const cloze = page.locator('.cloze');
	const next = page.getByRole('button', { name: msg('courses.player.continue'), disabled: false });
	for (let i = 0; i < 30; i++) {
		// The step on screen: the summary, a question (its Continue waits for an answer) or a page to go on from.
		await expect(done.or(question).or(cloze).or(next).first()).toBeVisible();
		if (await done.isVisible()) break;
		if ((await cloze.count()) > 0) {
			// A fill-the-gap question of a grammar lesson: its translation names the example, whose gap is the answer.
			const shown = page.locator('.instruction + .translation');
			const instruction = ((await page.locator('.instruction').textContent()) ?? '').trim();
			const gap = GAP.get(((await shown.textContent()) ?? '').trim());
			expect(gap, `the gap of ${instruction}`).toBeDefined();
			await cloze.getByRole('button', { name: gap, exact: true }).click();
			await expect(cloze.locator('.gap.right')).toBeVisible();
			await next.click();
			// The next question (a new instruction) or the end of the lesson has replaced it.
			await expect(page.locator('.instruction').filter({ hasText: instruction })).toHaveCount(0);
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
