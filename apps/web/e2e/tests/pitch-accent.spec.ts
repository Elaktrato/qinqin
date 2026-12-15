// Flow: Japanese pitch-accent lines (#281). This spec's server also holds a small pitch pack (fixtures/pitch; no
// other spec sees it). The entry page and the answer of a Recognise card draw a line over the kana, named for screen
// readers and credited; the Visual aids switch takes it away. At phone width.

import { test as base, expect } from '../support/fixtures';
import { fixturePitch } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `pitch-w${workerInfo.workerIndex}`, {
				seed: fixturePitch
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test("the entry page draws the word's pitch line, named and credited", async ({ page, learner }) => {
	const id = await learner.entryId('ja', '学校');
	await page.goto(`/entry/${id}`);
	const lines = page.getByTestId('pitch-lines');
	await expect(lines.getByRole('img', { name: 'Pitch of がっこう: heiban, no drop' })).toBeVisible();
	await expect(lines).toContainText('Pitch accent from End-to-end test pitch accents (CC0-1.0)');
	await expectNoSidewaysScroll(page, `/entry/${id} with a pitch line`);
});

test('the answer of a card draws the line; the switch off takes it away', async ({ page, learner }) => {
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '本' }]);
	await page.goto('/study');
	await page
		.getByRole('dialog', { name: 'Study' })
		.getByRole('button', { name: /^Start · / })
		.click();
	await expect(page).toHaveURL(/\/study\/session$/);
	await page.getByRole('button', { name: 'Show answer' }).click();
	await expect(page.getByRole('img', { name: 'Pitch of ほん: atamadaka, drops after mora 1' })).toBeVisible();

	const ws = learner.workspaces.ja;
	await learner.api.call('PUT', `/api/workspaces/${ws}`, { settings: { visualAids: { pitchAccent: false } } });
	const id = await learner.entryId('ja', '本');
	await page.goto(`/entry/${id}`);
	await expect(page.getByRole('heading', { name: '本' })).toBeVisible();
	await expect(page.getByTestId('pitch-lines')).toHaveCount(0);
});
