// The Practice area without a drill for the workspace language, on a 360 px phone. Every language with a profile
// (Chinese, Japanese, Korean, Spanish, Russian, French...) has a drill (sentence dictation at least), so this spec's server
// also holds a one-word Dutch pack (fixtures/no-drill; no other spec sees it): in the Dutch workspace /practice still
// answers, says no drill applies, and Practice is not in the navigation.

import { test as base, expect } from '../support/fixtures';
import { fixtureNoDrill } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { startServer, type RunningServer } from '../support/server';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `no-drill-w${workerInfo.workerIndex}`, {
				seed: fixtureNoDrill
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('without a drill for the language, /practice answers and Practice stays out of the navigation', async ({
	page,
	learner
}) => {
	expect(learner.workspaces.nl, 'a Dutch workspace from the seeded pack').toBeDefined();
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.nl);
	await page.goto('/practice');
	await expect(page.getByText('No drills for this language yet.')).toBeVisible();
	await expectNoSidewaysScroll(page, '/practice (no drill)');
	// The Study place lists the Study members: Grammar, not Practice (#356).
	await page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'Study' }).click();
	const tools = page.getByRole('list', { name: 'Ways to study' });
	await expect(tools.getByRole('link', { name: 'Grammar' })).toBeVisible();
	await expect(tools.getByRole('link', { name: 'Practice' })).toHaveCount(0);
});
