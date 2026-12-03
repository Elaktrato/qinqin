// Translation exercises (#307) against the server's fake AI provider, on a 360 px phone: the learner lets the AI
// write sentences, translates one, the fake marks a mistake; the exercise shows the correction, the model
// translations and the AI mark; a follow-up question about the correction is answered; the exercise's drill answer
// reaches the server with the exercise's id; the prompt comes back in the translation drill, self-graded.

import { test, expect } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('an AI sentence translated and checked, asked about, and practised again in the drill', async ({ page, learner }) => {
	const ws = learner.workspaces.zh;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await learner.api.call('PUT', '/api/ai/keys/anthropic', { key: 'sk-fake-good-key-e2e01' });

	await page.goto('/practice');
	const drill = page.getByRole('listitem').filter({ has: page.getByRole('heading', { level: 2, name: 'Translation' }) });
	await drill.getByRole('link', { name: 'Translate a sentence' }).click();
	await expect(page).toHaveURL(/\/practice\/translation\/new$/);
	await expect(page.getByRole('heading', { level: 1, name: 'Translate a sentence' })).toBeVisible();
	await expectNoSidewaysScroll(page, '/practice/translation/new');

	await page.getByRole('button', { name: 'AI sentences' }).click();
	await page.getByRole('button', { name: 'Write new sentences' }).click();
	await page.getByRole('button', { name: 'Fake prompt 1 at beginner level.' }).click();
	await expect(page.getByText('Written by AI (claude-opus-5-5)').first()).toBeVisible();
	const field = page.getByRole('textbox', { name: 'Your translation' });
	await expect(field).toBeFocused();
	await field.fill('我是很好。');
	await expectNoSidewaysScroll(page, '/practice/translation/new (answer)');
	await page.getByRole('button', { name: 'Check my translation' }).click();

	await expect(page).toHaveURL(/\/practice\/translation\/[0-9A-HJKMNP-TV-Z]{26}$/);
	const id = page.url().split('/').pop() ?? '';
	await expect(page.getByText('1 mistake', { exact: true })).toBeVisible();
	await expect(page.getByText('这也是假的。')).toBeVisible();
	await expectNoSidewaysScroll(page, '/practice/translation/<id>');

	// A follow-up question about the correction.
	const thread = page.getByTestId('followups-a1');
	await thread.getByRole('button', { name: 'Ask' }).click();
	await thread.getByRole('textbox', { name: 'Your question' }).fill('Why?');
	await thread.getByRole('button', { name: 'Ask' }).click();
	await expect(thread).toContainText('A fake answer in en about 我是.');

	// The drill answer: the exercise's id, Again (a mistake).
	await expect
		.poll(async () => (await learner.api.events(ws)).filter((e) => e.type === 'drill.translation').map((e) => [e.id, e.payload]))
		.toEqual([[id, expect.objectContaining({ mode: 'exercise', grade: 1, exercise: id })]]);

	// The prompt is in the translation drill: self-graded against the model translations.
	await page.goto('/practice/translation');
	await expect(page.getByText('Fake prompt 1 at beginner level.')).toBeVisible();
	await page.getByRole('button', { name: 'Show translations' }).click();
	await expect(page.getByText('这也是假的。')).toBeVisible();
	await expectNoSidewaysScroll(page, '/practice/translation (drill)');
	await page.getByRole('button', { name: 'I had it' }).click();
	await expect
		.poll(async () => (await learner.api.events(ws)).filter((e) => e.type === 'drill.translation').map((e) => (e.payload as { mode: string }).mode))
		.toEqual(['exercise', 'recall']);
});
