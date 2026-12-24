// Korean in the Reader (#209): a lookup reads a Korean word from its first syllable. This spec's server holds two
// small Korean packs (fixtures/korean-reader: e2e-ko-reader, three words with English meanings, and e2e-ko-lemma, a
// lemma-rules table with two endings; no other spec sees them). Pointing inside a word opens the word, its particle or
// ending taken off: 교 of 학교에서 opens 학교 (not the test-only word 교), 었 of 먹었습니다 opens 먹다.

import { expect, test as base } from '../support/fixtures';
import { fixtureKoreanReader } from '../support/build';
import { pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `korean-reader-w${workerInfo.workerIndex}`, {
				seed: [fixtureKoreanReader]
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

const sentence = '저는 학교에서 밥을 먹었습니다.';

test('pointing inside a Korean word looks up the whole word', async ({ page, learner }) => {
	const bookId = await addBook(learner, 'ko', '책', [sentence]);
	await page.goto(`/reader/book/${bookId}/0`);
	const paragraph = page.getByText(sentence);
	await expect(paragraph).toBeVisible();

	// [syllable pointed at, the word matched, the headword, a meaning]
	const words: [string, string, string, string][] = [
		['교', '학교에서', '학교', 'school'],
		['었', '먹었습니다', '먹다', 'eat']
	];
	for (const [syllable, matched, headword, meaning] of words) {
		await pointAt(page, paragraph, syllable);
		const popup = page.getByRole('dialog', { name: `Dictionary: ${matched}` });
		await expect(popup, `${syllable} → ${headword}`).toBeVisible();
		await expect(popup.getByRole('link', { name: `Open the entry for ${headword}` }).first()).toBeVisible();
		await expect(popup).toContainText(meaning);
		await page.keyboard.press('Escape');
		await expect(popup).toBeHidden();
	}
});
