// The Russian grammar drills (#722, Russian plan R9) on a 360 px phone, against the Russian packs of
// fixtures/russian-words (no other spec but the word page's sees them): the learner studies кни́га and говори́ть, so
// Practice lists Noun gender, Aspect pairs and Case endings; a question of each is answered (the noun's gender, the
// verb's partner among four perfective verbs, the noun's genitive in Э́то для ___.) and each answer reaches the
// server as its drill.* event with the choice given.

import { expect, test as base } from '../support/fixtures';
import { fixtureRussianWords } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(
				workerInfo.project.outputDir,
				`russian-drills-w${workerInfo.workerIndex}`,
				{
					seed: fixtureRussianWords
				}
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('the Russian drills: a noun’s gender, a verb’s partner and a noun’s case, each answer on the server', async ({
	page,
	learner
}) => {
	const ws = learner.workspaces.ru;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await addCards(learner, 'ru', [
		{ kind: 'vocab', written: 'книга', reviewedDaysAgo: 2 },
		{ kind: 'vocab', written: 'говорить', reviewedDaysAgo: 2 }
	]);
	const kniga = String(await learner.entryId('ru', 'книга'));
	const govorit = String(await learner.entryId('ru', 'говорить'));
	const drillEvents = async (type: string) =>
		(await learner.api.events(ws)).filter((e) => e.type === type).map((e) => e.payload);

	await page.goto('/practice');
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.genders.title')}`) })).toContainText(
		'1 new'
	);
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.aspectPairs.title')}`) })).toContainText(
		'1 new'
	);
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.caseEndings.title')}`) })).toContainText(
		'4 new'
	);
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.articles.title')}`) })).toHaveCount(0);
	await expectNoSidewaysScroll(page, '/practice with the Russian drills');

	// Gender: кни́га is feminine; the answer draws it in die's colour.
	await page.goto('/practice/genders');
	await expect(page.getByText(msg('practice.genders.ask'))).toBeVisible();
	await expect(page.locator('.prompt .stress-mark')).toHaveText('и');
	await page.getByRole('button', { name: msg('practice.genders.feminine') }).click();
	await expect(page.locator('.prompt .gender.die')).toBeVisible();
	await expectNoSidewaysScroll(page, '/practice/genders (answer)');
	await expect
		.poll(() => drillEvents('drill.genders'))
		.toEqual([{ item: kniga, mode: 'choose', grade: 3, given: 'f' }]);

	// Aspect pairs: говори́ть's perfective partner is сказа́ть, among four perfective verbs.
	await page.goto('/practice/aspect-pairs');
	const verbs = page.getByRole('list', { name: msg('practice.aspectPairs.choicesLabel') }).getByRole('button');
	await expect(verbs).toHaveCount(4);
	await expect(page.getByText(msg('practice.aspectPairs.askPerfective'))).toBeVisible();
	await page
		.getByRole('list', { name: msg('practice.aspectPairs.choicesLabel') })
		.getByRole('button', { name: 'сказать', exact: true })
		.click();
	await expect(page.getByRole('button', { name: msg('common.choice.right', { choice: 'сказать' }) })).toBeVisible();
	await expectNoSidewaysScroll(page, '/practice/aspect-pairs (answer)');
	await expect
		.poll(() => drillEvents('drill.aspect-pairs'))
		.toEqual([{ item: govorit, mode: 'choose', grade: 3, given: 'сказа́ть' }]);

	// Case endings: the genitive first, in its frame; the answer fills the gap.
	await page.goto('/practice/case-endings');
	const frame = page.getByTestId('case-frame');
	await expect(page.getByText(msg('entry.inflection.case.genitiveRu'), { exact: true })).toBeVisible();
	await expect(frame).toHaveText(/^\s*Это для\s*___\s*\.\s*$/);
	await page
		.getByRole('list', { name: msg('practice.caseEndings.choicesLabel') })
		.getByRole('button', { name: 'книги' })
		.click();
	await expect(frame).toHaveText(/^\s*Это для\s*книги\s*\.\s*$/);
	await expectNoSidewaysScroll(page, '/practice/case-endings (answer)');
	await expect
		.poll(() => drillEvents('drill.case-endings'))
		.toEqual([{ item: `${kniga}:genitive`, mode: 'choose', grade: 3, given: 'кни́ги' }]);
});
