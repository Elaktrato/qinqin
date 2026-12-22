// The Portuguese grammar drills (#746, Portuguese plan P9) on a 360 px phone, against the Portuguese packs of
// fixtures/portuguese-words: the learner studies casa, cão and falar, so Practice lists Noun gender (asking o or a),
// Plurals and Verb forms; a question of each is answered (cão's article, cão's plural among the plurals of -ão, falar's
// present for eu in Eu ___.) and each answer reaches the server as its drill.* event with the choice given.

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

test('the Portuguese drills: a noun’s article, a noun’s plural and a verb’s form, each answer on the server', async ({
	page,
	learner
}) => {
	const ws = learner.workspaces.pt;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await addCards(learner, 'pt', [
		{ kind: 'vocab', written: 'cão', reviewedDaysAgo: 2 },
		{ kind: 'vocab', written: 'casa', reviewedDaysAgo: 2 },
		{ kind: 'vocab', written: 'falar', reviewedDaysAgo: 2 }
	]);
	const cao = String(await learner.entryId('pt', 'cão'));
	const falar = String(await learner.entryId('pt', 'falar'));
	const drillEvents = async (type: string) =>
		(await learner.api.events(ws)).filter((e) => e.type === type).map((e) => e.payload);

	await page.goto('/practice');
	const genders = page.getByRole('link', { name: new RegExp(`^${msg('practice.genders.title')}`) });
	await expect(genders).toContainText('2 new');
	await expect(genders).toContainText(msg('practice.genders.descriptionPt'));
	// casa → casas only adds -s: cão alone is asked.
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.plurals.title')}`) })).toContainText(
		'1 new'
	);
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.verbForms.title')}`) })).toContainText(
		'10 new'
	);
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.articles.title')}`) })).toHaveCount(0);
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.caseEndings.title')}`) })).toHaveCount(0);
	await expectNoSidewaysScroll(page, '/practice with the Portuguese drills');

	// Gender: cão takes o; the answer draws it in der's colour.
	await page.goto('/practice/genders');
	await expect(page.getByText(msg('practice.articles.ask'))).toBeVisible();
	const articles = page.getByRole('list', { name: msg('practice.articles.choicesLabel') });
	await expect(articles.getByRole('button')).toHaveText(['o', 'a']);
	await articles.getByRole('button', { name: 'o', exact: true }).click();
	await expect(page.locator('.prompt .gender.der')).toBeVisible();
	await expectNoSidewaysScroll(page, '/practice/genders (answer)');
	await expect
		.poll(() => drillEvents('drill.genders'))
		.toEqual([{ item: cao, mode: 'choose', grade: 3, given: 'm' }]);

	// Plurals: cão → cães, among cões and cãos.
	await page.goto('/practice/plurals');
	const plurals = page.getByRole('list', { name: msg('practice.plurals.choicesLabel') });
	await expect(plurals.getByRole('button')).toHaveCount(3);
	await plurals.getByRole('button', { name: 'cães', exact: true }).click();
	await expect(page.getByRole('button', { name: msg('common.choice.right', { choice: 'cães' }) })).toBeVisible();
	await expectNoSidewaysScroll(page, '/practice/plurals (answer)');
	await expect
		.poll(() => drillEvents('drill.plurals'))
		.toEqual([{ item: cao, mode: 'choose', grade: 3, given: 'cães' }]);

	// Verb forms: the present for eu first, in its frame; the answer fills the gap.
	await page.goto('/practice/verb-forms');
	const frame = page.getByTestId('verb-frame');
	await expect(page.getByText(msg('entry.inflection.tense.presentPt'), { exact: true })).toBeVisible();
	await expect(frame).toHaveText(/^\s*Eu\s*___\s*\.\s*$/);
	const forms = page.getByRole('list', { name: msg('practice.caseEndings.choicesLabel') });
	await expect(forms.getByRole('button')).toHaveCount(6);
	await forms.getByRole('button', { name: 'falo', exact: true }).click();
	await expect(frame).toHaveText(/^\s*Eu\s*falo\s*\.\s*$/);
	await expectNoSidewaysScroll(page, '/practice/verb-forms (answer)');
	await expect
		.poll(() => drillEvents('drill.verb-forms'))
		.toEqual([{ item: `${falar}:present:1s`, mode: 'choose', grade: 3, given: 'falo' }]);
});
