// Grammar practice to the end (#490) on a 360 px phone: a lesson whose run ends on word-order exercises (the clozes
// first, then the order exercises, as every lesson of the bundled packs), answered with Show answer, reaches its
// result screen, and the Study place, Home and the grammar list open after it. Any uncaught error in the page (a
// load or a component that threw) fails the test: on a phone it showed SvelteKit's bare "500 Internal Error". The
// suite installs no grammar pack: the two grammar answers are a planted pack (page.route), the events are real.

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { PHONE } from '../support/layout';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const PACK = {
	packId: 'e2e-grammar',
	name: 'E2E grammar',
	version: '1',
	language: 'ja',
	license: 'CC BY 4.0',
	attribution: 'qinqin tests',
	notice: '',
	levels: [{ id: 'n5', name: 'N5', schemeLevels: [] }]
};
const EXAMPLES = [
	{
		id: 'e1',
		text: '私は学生です。',
		reading: '',
		translation: 'I am a student.',
		focus: '学生',
		distractors: ['先生', '学校']
	},
	{
		id: 'e2',
		text: '田中さんは先生です。',
		reading: '',
		translation: 'Mr Tanaka is a teacher.',
		focus: '先生',
		distractors: ['学生', '医者']
	}
];
const LESSON = {
	id: 'wa',
	level: 'n5',
	title: 'The topic particle は',
	summary: 'X は Y です',
	pattern: ['X は Y です'],
	body: ['は marks the topic.'],
	examples: EXAMPLES
};

async function plantPack(page: Page): Promise<void> {
	await page.route(/\/api\/grammar(\?.*)?$/, (route) =>
		route.fulfill({
			json: [
				{
					...PACK,
					lessons: [
						{
							id: LESSON.id,
							level: 'n5',
							title: LESSON.title,
							summary: LESSON.summary,
							examples: EXAMPLES.length
						}
					]
				}
			]
		})
	);
	await page.route(/\/api\/grammar\/e2e-grammar\/wa$/, (route) =>
		route.fulfill({ json: { pack: PACK, lesson: LESSON, prev: '', next: '' } })
	);
}

test('a grammar practice that ends on word order reaches its result, and the app goes on working', async ({ page }) => {
	const errors: string[] = [];
	page.on('pageerror', (e) => errors.push(`${e.name}: ${e.message}`));
	await plantPack(page);

	await page.goto('/grammar/e2e-grammar/wa/practice');
	await expect(page.getByRole('heading', { level: 1, name: /The topic particle は/ })).toBeVisible();
	// Two clozes, then two word-order exercises.
	for (const [i, focus] of ['学生', '先生'].entries()) {
		await expect(page.getByText(`Exercise ${i + 1} of 4`, { exact: true })).toBeVisible();
		await page.getByRole('button', { name: focus, exact: true }).tap();
		await page.getByRole('button', { name: 'Next' }).tap();
	}
	for (const i of [3, 4]) {
		await expect(page.getByText(`Exercise ${i} of 4`, { exact: true })).toBeVisible();
		await page.getByRole('button', { name: 'Show answer' }).tap();
		await page.getByRole('button', { name: i === 4 ? 'Finish' : 'Next' }).tap();
	}
	await expect(page.getByRole('heading', { level: 2, name: 'Practice done' })).toBeVisible();
	await expect(page.getByText('Something went wrong on this page')).toHaveCount(0);

	// Elsewhere after it: the Study place, Home, back to the grammar list.
	await page.getByRole('navigation').getByRole('link', { name: 'Study' }).first().tap();
	await expect(page).toHaveURL(/\/study$/);
	await page.getByRole('banner').getByRole('link', { name: 'qinqin, home' }).tap();
	await expect(page).toHaveURL(/\/$/);
	await page.goBack();
	await page.goto('/grammar');
	await expect(page.getByRole('link', { name: new RegExp(LESSON.title) })).toBeVisible();
	await expect(page.getByText('Something went wrong on this page')).toHaveCount(0);
	expect(errors).toEqual([]);
});
