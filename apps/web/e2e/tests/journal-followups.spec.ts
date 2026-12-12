// Follow-up questions about corrections (#298) against the server's fake AI
// provider: the learner asks about one correction of a journal review in the
// margin, marks it not a mistake, asks about the whole review, and asks about
// a conversation's correction; on a phone the question is asked in the
// correction sheet with the field keeping the focus (the keyboard stays up).

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { ulid } from '../support/api';

type Learner = Parameters<Parameters<typeof test>[2]>[0]['learner'];

/** An entry of the Japanese workspace, reviewed by the fake (one mistake per sentence). */
async function reviewedEntry(learner: Learner, text: string): Promise<string> {
	await learner.api.call('PUT', '/api/ai/keys/anthropic', { key: 'sk-fake-good-key-e2e01' });
	const id = ulid(Date.now());
	const ws = learner.workspaces.ja;
	await learner.api.call('PUT', `/api/journal/entries/${id}?workspace=${ws}`, {
		date: '2026-11-28',
		title: '',
		text,
		source: 'typed'
	});
	await learner.api.post('/api/journal/review', { workspaceId: ws, entryId: id });
	return id;
}

async function useJapanese(page: Page, learner: Learner): Promise<void> {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
}

test('a question about a correction is answered, the mistake marked not a mistake, and the review asked about', async ({
	page,
	learner
}) => {
	await useJapanese(page, learner);
	const id = await reviewedEntry(learner, '私は学校に行きました。今日は雨です。');
	await page.goto(`/journal/e/${id}`);
	const margin = page.getByRole('complementary');
	await expect(margin).toContainText('1 mistake · 1 suggestion');

	await margin.getByRole('button', { name: /^Mistake: .*私は/ }).click();
	const thread = margin.getByRole('group', { name: 'Ask about this correction' });
	await thread.getByRole('button', { name: 'Ask' }).click();
	const field = thread.getByRole('textbox', { name: 'Your question' });
	await expect(field).toBeFocused();
	await field.fill('Is mine fine too? [[fake:fine]]');
	await thread.getByRole('button', { name: 'Ask' }).click();
	await expect(thread).toContainText('A fake answer in en about 私は.');
	await expect(thread).toContainText(/Answered by .*Anthropic/);
	await expect(field).toBeFocused();
	await expect(thread).toContainText('The AI thinks what you wrote was fine.');
	await thread.getByRole('button', { name: 'Not a mistake' }).click();
	await expect(margin).toContainText('0 mistakes · 1 suggestion · 1 not a mistake');

	// The whole review.
	const review = page.getByRole('group', { name: 'Questions about the review' });
	await review.getByRole('button', { name: 'Ask' }).click();
	await review.getByRole('textbox', { name: 'Your question' }).fill('What should I practise?');
	await review.getByRole('button', { name: 'Ask' }).click();
	await expect(review).toContainText('A fake answer in en about the whole review.');

	// Stored: a reload shows both threads and the mark.
	await page.reload();
	await expect(page.getByRole('complementary')).toContainText('1 not a mistake');
	await expect(page.getByRole('group', { name: 'Questions about the review' })).toContainText(
		'What should I practise?'
	);
});

test('a conversation correction can be asked about', async ({ page, learner }) => {
	await useJapanese(page, learner);
	await learner.api.call('PUT', '/api/ai/keys/anthropic', { key: 'sk-fake-good-key-e2e01' });
	const ws = learner.workspaces.ja;
	const c = await learner.api.post<{ id: string }>(`/api/journal/conversations?workspace=${ws}`, {
		topic: '学校',
		level: 'beginner'
	});
	await learner.api.post(`/api/journal/conversations/${c.id}/turn?workspace=${ws}`, { text: '', turnId: 'open1' });
	await learner.api.post(`/api/journal/conversations/${c.id}/turn?workspace=${ws}`, {
		text: '私は学校に行きました。',
		turnId: 'turn1'
	});
	await page.goto(`/journal/talk/${c.id}`);
	const margin = page.getByRole('complementary');
	await margin.getByRole('button', { name: /^Mistake: .*私は/ }).click();
	const thread = margin.getByRole('group', { name: 'Ask about this correction' });
	await thread.getByRole('button', { name: 'Ask' }).click();
	await thread.getByRole('textbox', { name: 'Your question' }).fill('なぜ？');
	await thread.getByRole('button', { name: 'Ask' }).click();
	await expect(thread).toContainText('A fake answer in en about 私は.');
});

test.describe('on a phone', () => {
	test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

	test('the question is asked in the correction sheet, the field keeps the focus, nothing scrolls sideways', async ({
		page,
		learner
	}) => {
		await useJapanese(page, learner);
		const id = await reviewedEntry(learner, `私は${'とても'.repeat(30)}学校に行きました。今日は雨です。`);
		await page.goto(`/journal/e/${id}`);
		await page.getByRole('button', { name: /^Show \d+ corrections?$/ }).click();
		const sheet = page.getByRole('dialog', { name: /Correction 1 of/ });
		await sheet.getByRole('button', { name: 'Ask' }).click();
		const field = sheet.getByRole('textbox', { name: 'Your question' });
		await expect(field).toBeFocused();
		await field.fill(`Why? ${'x'.repeat(120)}`);
		await sheet.getByRole('button', { name: 'Ask' }).click();
		await expect(sheet).toContainText('A fake answer in en about 私は.');
		// The field never lost the focus: a phone keyboard would have stayed up.
		await expect(field).toBeFocused();
		await expectNoSidewaysScroll(page, `/journal/e/${id} (correction sheet with a thread)`);
	});
});
