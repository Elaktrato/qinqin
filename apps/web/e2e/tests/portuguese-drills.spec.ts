// The Portuguese grammar drills (#746, Portuguese plan P9) on a 360 px phone, against the packs of
// fixtures/portuguese-words: the learner studies cão and falar, so Practice lists Noun gender, Plurals and Verb forms;
// a question of each is answered (the noun's article o, its plural cães among the -ão plurals, falar's present for eu)
// and each answer reaches the server as its drill.* event with the choice given.

import { expect, test as base } from '../support/fixtures';
import { fixturePortugueseWords } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(
				workerInfo.project.outputDir,
				`portuguese-drills-w${workerInfo.workerIndex}`,
				{
					seed: fixturePortugueseWords
				}
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('the Portuguese drills: a noun’s article, its plural and a verb’s form, each answer on the server', async ({
	page,
	learner
}) => {
	const ws = learner.workspaces.pt;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await addCards(learner, 'pt', [
		{ kind: 'vocab', written: 'cão', reviewedDaysAgo: 2 },
		{ kind: 'vocab', written: 'falar', reviewedDaysAgo: 2 }
	]);
	const cao = String(await learner.entryId('pt', 'cão'));
	const falar = String(await learner.entryId('pt', 'falar'));
	const drillEvents = async (type: string) =>
		(await learner.api.events(ws)).filter((e) => e.type === type).map((e) => e.payload);

	await page.goto('/practice');
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.genders.title')}`) })).toContainText(
		'1 new'
	);
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.plurals.title')}`) })).toContainText(
		'1 new'
	);
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.verbForms.title')}`) })).toContainText(
		'15 new'
	);
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.caseEndings.title')}`) })).toHaveCount(0);
	await expectNoSidewaysScroll(page, '/practice with the Portuguese drills');

	// Gender: cão takes o; the answer shows the noun with its article.
	await page.goto('/practice/genders');
	await expect(page.getByText(msg('practice.genders.askArticle'))).toBeVisible();
	const articles = page.getByRole('list', { name: msg('practice.genders.choicesLabel') }).getByRole('button');
	await expect(articles).toHaveText(['o', 'a']);
	await articles.first().click();
	await expect(page.locator('.prompt')).toHaveText(/^\s*o\s+cão\b/);
	await expect(page.locator('.prompt .gender.der')).toBeVisible();
	await expectNoSidewaysScroll(page, '/practice/genders (answer)');
	await expect
		.poll(() => drillEvents('drill.genders'))
		.toEqual([{ item: cao, mode: 'choose', grade: 3, given: 'm' }]);

	// Plurals: o cão, os ___, among cães, cões and cãos.
	await page.goto('/practice/plurals');
	const frame = page.getByTestId('plural-frame');
	await expect(frame).toHaveText(/^\s*os\s*___\s*$/);
	const plurals = page.getByRole('list', { name: msg('practice.plurals.choicesLabel') }).getByRole('button');
	await expect(plurals).toHaveCount(3);
	await page
		.getByRole('list', { name: msg('practice.plurals.choicesLabel') })
		.getByRole('button', { name: 'cões', exact: true })
		.click();
	await expect(frame).toHaveText(/^\s*os\s*cães\s*$/);
	await expect(page.getByRole('button', { name: msg('common.choice.right', { choice: 'cães' }) })).toBeVisible();
	await expectNoSidewaysScroll(page, '/practice/plurals (answer)');
	await expect
		.poll(() => drillEvents('drill.plurals'))
		.toEqual([{ item: cao, mode: 'choose', grade: 1, given: 'cões' }]);

	// Verb forms: the present's eu first; the answer fills the gap.
	await page.goto('/practice/verb-forms');
	const cue = page.getByTestId('verb-frame');
	await expect(page.getByText(msg('practice.verbForms.tense.present'), { exact: true })).toBeVisible();
	await expect(cue).toHaveText(/^\s*eu\s*___\s*$/);
	const forms = page.getByRole('list', { name: msg('practice.verbForms.choicesLabel') });
	await expect(forms.getByRole('button')).toHaveCount(5);
	await forms.getByRole('button', { name: 'falo', exact: true }).click();
	await expect(cue).toHaveText(/^\s*eu\s*falo\s*$/);
	await expectNoSidewaysScroll(page, '/practice/verb-forms (answer)');
	await expect
		.poll(() => drillEvents('drill.verb-forms'))
		.toEqual([{ item: `${falar}:present:1s`, mode: 'choose', grade: 3, given: 'falo' }]);
});
