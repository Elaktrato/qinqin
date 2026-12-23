// The Spanish grammar drills (#207, Spanish plan S8) on a 360 px phone, against the packs of fixtures/spanish-words:
// the learner studies agua, luz and hablar, so Practice lists Noun gender, Plurals and Verb forms. The gender drill
// asks luz by el or la and never agua (el agua: its IPA begins with a stressed a, so "la agua" is never shown); the
// plural drill asks la luz, las ___ among luces and the plurals a learner makes; the verb drill asks hablar's six
// persons, vosotros among them. Each answer reaches the server as its drill.* event with the choice given.

import { expect, test as base } from '../support/fixtures';
import { fixtureSpanishWords } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(
				workerInfo.project.outputDir,
				`spanish-drills-w${workerInfo.workerIndex}`,
				{
					seed: fixtureSpanishWords
				}
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('the Spanish drills: el or la (never la agua), a plural and a verb form, each answer on the server', async ({
	page,
	learner
}) => {
	const ws = learner.workspaces.es;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await addCards(learner, 'es', [
		{ kind: 'vocab', written: 'agua', reviewedDaysAgo: 2 },
		{ kind: 'vocab', written: 'luz', reviewedDaysAgo: 2 },
		{ kind: 'vocab', written: 'hablar', reviewedDaysAgo: 2 }
	]);
	const luz = String(await learner.entryId('es', 'luz'));
	const hablar = String(await learner.entryId('es', 'hablar'));
	const drillEvents = async (type: string) =>
		(await learner.api.events(ws)).filter((e) => e.type === type).map((e) => e.payload);

	await page.goto('/practice');
	// agua is feminine but takes el: only luz is asked.
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.genders.title')}`) })).toContainText(
		'1 new'
	);
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.plurals.title')}`) })).toContainText(
		'1 new'
	);
	// Six persons, vosotros among them, in three tenses.
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.verbForms.title')}`) })).toContainText(
		'18 new'
	);
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('practice.caseEndings.title')}`) })).toHaveCount(0);
	await expectNoSidewaysScroll(page, '/practice with the Spanish drills');

	// Gender: luz takes la; the answer shows the noun with its article.
	await page.goto('/practice/genders');
	await expect(page.getByText(msg('practice.genders.askArticle'))).toBeVisible();
	const articles = page.getByRole('list', { name: msg('practice.genders.choicesLabel') }).getByRole('button');
	await expect(articles).toHaveText(['el', 'la']);
	await expect(page.locator('.prompt')).toHaveText(/^\s*luz\s*$/);
	await articles.last().click();
	await expect(page.locator('.prompt')).toHaveText(/^\s*la\s+luz\b/);
	await expect(page.locator('.prompt .gender.die')).toBeVisible();
	await expect(page.getByText('agua')).toHaveCount(0);
	await expectNoSidewaysScroll(page, '/practice/genders (answer)');
	await expect
		.poll(() => drillEvents('drill.genders'))
		.toEqual([{ item: luz, mode: 'choose', grade: 3, given: 'f' }]);

	// Plurals: la luz, las ___, among luces, luzes and luzs.
	await page.goto('/practice/plurals');
	const frame = page.getByTestId('plural-frame');
	await expect(frame).toHaveText(/^\s*las\s*___\s*$/);
	const plurals = page.getByRole('list', { name: msg('practice.plurals.choicesLabel') });
	await expect(plurals.getByRole('button')).toHaveCount(3);
	await plurals.getByRole('button', { name: 'luzes', exact: true }).click();
	await expect(frame).toHaveText(/^\s*las\s*luces\s*$/);
	await expect(page.getByRole('button', { name: msg('common.choice.right', { choice: 'luces' }) })).toBeVisible();
	await expectNoSidewaysScroll(page, '/practice/plurals (answer)');
	await expect
		.poll(() => drillEvents('drill.plurals'))
		.toEqual([{ item: luz, mode: 'choose', grade: 1, given: 'luzes' }]);

	// Verb forms: the present's yo first, six forms to choose from; the answer fills the gap.
	await page.goto('/practice/verb-forms');
	const cue = page.getByTestId('verb-frame');
	await expect(page.getByText(msg('practice.verbForms.tenseEs.present'), { exact: true })).toBeVisible();
	await expect(cue).toHaveText(/^\s*yo\s*___\s*$/);
	const forms = page.getByRole('list', { name: msg('practice.verbForms.choicesLabel') });
	await expect(forms.getByRole('button')).toHaveCount(6);
	await expect(forms.getByRole('button', { name: 'habláis', exact: true })).toBeVisible();
	await forms.getByRole('button', { name: 'hablo', exact: true }).click();
	await expect(cue).toHaveText(/^\s*yo\s*hablo\s*$/);
	await expectNoSidewaysScroll(page, '/practice/verb-forms (answer)');
	await expect
		.poll(() => drillEvents('drill.verb-forms'))
		.toEqual([{ item: `${hablar}:present:1s`, mode: 'choose', grade: 3, given: 'hablo' }]);
});
