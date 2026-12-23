// Flow: Starter mode in a Korean workspace (#209). This spec's server holds two keyed words of the Korean Starter set
// and a small images pack that maps them (fixtures/korean-starter; no other spec sees them). Settings → Study adds the
// Starter words (only the ones the installed dictionary has) and turns the mode on; a new word's front is its picture
// and the word in Hangul, with its standard pronunciation in brackets below where the sound differs from the spelling
// (학교 [학꾜]; 고양이 alone), never romanisation; the answer shows the meaning.

import { test as base, expect } from '../support/fixtures';
import { fixtureKoreanStarter } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { startServer, type RunningServer } from '../support/server';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `ko-starter-w${workerInfo.workerIndex}`, {
				seed: fixtureKoreanStarter
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('a Korean Starter word shows its picture and its pronunciation, then its meaning', async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ko);
	await page.goto('/settings?tab=studymore');
	const add = page.getByTestId('starter-add');
	await expect(add.getByTestId('starter-set-note')).toHaveText(
		/^153 everyday words with pictures\. Reviewed by agents acting as native-speaker teachers, not yet by a person\.$/
	);
	await add.getByRole('button', { name: 'Add the Starter words to my decks' }).click();
	await expect(add.getByRole('status')).toContainText('Added 2 Starter words. Starter mode is on.');

	await add.getByRole('link', { name: 'Open my copy' }).click();
	await page.getByRole('button', { name: 'Study this deck' }).click();
	await expect(page).toHaveURL(/\/study\/session$/);
	// 고양이 sounds as written and stands alone; 학교 has its pronunciation below it. Both cards come, in either order.
	const cards: Record<string, { placement: string; pron: number; meaning: string }> = {
		고양이: { placement: 'none', pron: 0, meaning: 'cat' },
		학교: { placement: 'below', pron: 1, meaning: 'school' }
	};
	const front = page.getByTestId('starter-front');
	const seen: string[] = [];
	for (let i = 0; i < 2; i++) {
		// The second card is the other word: wait until the first has gone before reading it.
		for (const done of seen) await expect(front).not.toHaveText(done);
		await expect(front).toHaveText(/^(고양이|학교)$/);
		const word = ((await front.textContent()) ?? '').trim();
		const card = cards[word];
		await expect(front).toHaveAttribute('data-placement', card.placement);
		await expect(page.getByText('[학꾜]', { exact: true })).toHaveCount(card.pron);
		await expect(page.getByTestId('entry-picture')).toBeVisible();
		await expectNoSidewaysScroll(page, 'a Korean Starter card');
		await page.getByRole('button', { name: 'Show answer' }).click();
		await expect(page.getByRole('region', { name: 'Answer' })).toContainText(card.meaning);
		seen.push(word);
		if (i === 0) await page.getByRole('button', { name: 'Good' }).click();
	}
	expect(seen.sort()).toEqual(['고양이', '학교']);
});
