// The Russian word page and cards (#721, Russian plan R8). This spec's server holds the packs of
// fixtures/russian-words (no other spec sees them): Russian words in the shape of ru-words (stress, grammar and tables,
// no meanings), their English and their German meanings as one meaning pack each, and an English example. A noun's
// page names its gender in its colour and its animacy, folds its declension until it is opened (six case rows, each
// form stressed); a verb's page names its aspect and links its partner, and its tables carry the notes on the past and
// the compound future. A Russian deck goes through a study session, its cards marking gender and aspect compactly.

import type { Page } from '@playwright/test';
import { expect, seedRandom, test as base } from '../support/fixtures';
import { fixtureRussianWords } from '../support/build';
import { msg } from '../support/messages';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `russian-words-w${workerInfo.workerIndex}`, {
				seed: fixtureRussianWords
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

/** The text a person reads in a locator: a drawn stress mark is not text (#719). */
const plain = async (page: Page, selector: string) =>
	((await page.locator(selector).first().textContent()) ?? '').replace(/\s+/g, ' ').trim();

test('a Russian noun page: stress, gender in its colour, animacy, meaning, example and folded forms', async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	await page.goto(`/entry/${await learner.entryId('ru', 'книга')}`);
	const heading = page.getByRole('heading', { level: 1 });
	await expect(heading).toContainText('книга');
	// The stress is drawn over its vowel; the gender colour's name is in the heading for screen readers.
	await expect(heading.locator('.stress-mark')).toHaveText('и');
	await expect(heading.locator('.gender.die')).toBeVisible();
	await expect(heading).toContainText(msg('entry.word.gender.feminine'));

	const facts = page.getByTestId('word-facts');
	await expect(facts).toHaveText(`${msg('entry.word.gender.feminine')} · ${msg('entry.word.inanimate')}`);
	// The Gender colours aid is on by default: the name is drawn in die's colour, not the muted text's.
	const named = facts.locator('[data-gender="die"]');
	await expect(named).toHaveClass(/coloured/);

	// The meanings of the workspace's meaning language (English here), and the example.
	await expect(page.getByText('book', { exact: true })).toBeVisible();
	await expect(page.getByText('This is my book.')).toBeVisible();

	// The forms are folded until opened; then the six cases, each form stressed and coloured by its case.
	await expect(page.getByRole('heading', { name: msg('entry.inflection.heading') })).toBeVisible();
	await expect(page.getByRole('table')).toHaveCount(0);
	await page.getByRole('button', { name: msg('entry.inflection.show') }).click();
	const table = page.getByRole('table', { name: msg('entry.inflection.declension') });
	await expect(table.locator('tbody tr')).toHaveCount(6);
	const instrumental = table.locator('tr[data-case="instrumental"]');
	await expect(instrumental).toContainText('книгой');
	await expect(instrumental.locator('.stress-mark').first()).toHaveText('и');
	const colours = await table.locator('tbody tr').evaluateAll((rows) => rows.map((r) => getComputedStyle(r).color));
	expect(new Set(colours).size).toBe(6);
	await page.getByRole('button', { name: msg('entry.inflection.hide') }).click();
	await expect(page.getByRole('table')).toHaveCount(0);
});

test('a Russian verb page links its aspect partner and notes the past and the future', async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	await page.goto(`/entry/${await learner.entryId('ru', 'говорить')}`);
	const facts = page.getByTestId('word-facts');
	await expect(facts).toContainText(msg('entry.word.aspect.imperfective'));
	await page.getByRole('button', { name: msg('entry.inflection.show') }).click();
	await expect(page.getByTestId('past-note')).toContainText('я говорил');
	await expect(page.getByTestId('past-note')).toContainText('я говорила');
	await expect(page.getByTestId('future-note')).toContainText('я буду говорить');

	// The partner is a link to its own entry, found by search.
	const partner = facts.getByRole('link', { name: 'сказать' });
	await expect(partner).toHaveAttribute('href', `/entry/${await learner.entryId('ru', 'сказать')}`);
	await partner.click();
	await expect(page.getByRole('heading', { level: 1 })).toContainText('сказать');
	await expect(page.getByTestId('word-facts')).toContainText(msg('entry.word.aspect.perfective'));
	await expect(page.getByTestId('word-facts').getByRole('link', { name: 'говорить' })).toBeVisible();
	// A perfective verb has no compound future: its tables give its simple one.
	await page.getByRole('button', { name: msg('entry.inflection.show') }).click();
	await expect(page.getByRole('table', { name: msg('entry.inflection.tense.future') })).toBeVisible();
	await expect(page.getByTestId('future-note')).toHaveCount(0);
});

test('a Russian deck goes through a study session, its cards marking gender and aspect', async ({ page, learner }) => {
	await addCards(
		learner,
		'ru',
		[
			{ kind: 'vocab', written: 'книга' },
			{ kind: 'vocab', written: 'говорить' },
			{ kind: 'vocab', written: 'учитель', reviewedDaysAgo: 3 },
			{ kind: 'reverse', written: 'учитель' }
		],
		['reverse']
	);
	await seedRandom(page, 721);
	const ws = learner.workspaces.ru;
	const before = (await learner.api.reviews(ws)).length;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await page.goto('/study');
	const modal = page.getByRole('dialog', { name: msg('study.start.title') });
	await expect(modal).toBeVisible();
	await modal.locator('[data-start]').click();
	await expect(page).toHaveURL(/\/study\/session$/);

	/** The mark each word's card shows, and the meaning a reverse card asks for. */
	const MARK: Record<string, string> = {
		книга: msg('entry.word.gender.feminine'),
		говорить: msg('entry.word.aspect.imperfective'),
		учитель: msg('entry.word.gender.masculine')
	};
	const seen: string[] = [];
	for (let n = 1; n <= 3; n++) {
		await expect(page.getByText(new RegExp(`^${n} / 3$`))).toBeVisible();
		const card = page.getByRole('article', { name: /card$/ });
		const box = card.getByRole('textbox', { name: msg('flashcards.card.typeWord') });
		// The counter shows before the card's word has loaded: wait for the front, a word or a field, then read it.
		await expect(box.or(card.locator('.fp-word'))).toBeVisible();
		const recall = (await box.count()) > 0;
		if (recall) {
			// A reverse card asks for учитель by its meaning; the mark comes with the answer.
			await expect(card.getByRole('region', { name: msg('flashcards.card.meaning') })).toContainText('teacher');
			await expect(card.getByTestId('card-grammar')).toHaveCount(0);
			await card.getByRole('textbox', { name: msg('flashcards.card.typeWord') }).fill('учитель');
			await page.getByRole('button', { name: msg('flashcards.card.check') }).click();
			const mark = card.getByTestId('card-grammar');
			await expect(mark).toHaveAttribute('title', MARK['учитель']);
			await expect(mark).toHaveText(new RegExp(`^${msg('flashcards.card.gender.masculine')}`));
			seen.push('учитель');
		} else {
			// A vocab card shows the word with its mark on the front.
			const front = await plain(page, '.fp-word');
			const written = Object.keys(MARK).find((w) => front.startsWith(w)) ?? '';
			expect(['книга', 'говорить']).toContain(written);
			await expect(card.getByTestId('card-grammar')).toHaveAttribute('title', MARK[written]);
			await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
			seen.push(written);
		}
		await page.getByRole('button', { name: /^Good\b/ }).click();
	}
	await expect(page.getByText(msg('study.done.title'))).toBeVisible();
	expect(seen.sort()).toEqual(['говорить', 'книга', 'учитель']);
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(3);
});
