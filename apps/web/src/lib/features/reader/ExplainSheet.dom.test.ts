// The Explain this sentence sheet: the translation, the words with their readings and roles, a grammar point's link
// to its lesson (none when no lesson teaches it), the saved note, Ask again and closing.
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { SentenceExplanation } from '#lib/api/explain.ts';
import ExplainSheet from './ExplainSheet.svelte';
import { SentenceExplainer } from './sentenceExplainer.svelte';

afterEach(cleanup);

const answer = (saved: boolean): SentenceExplanation => ({
	translation: 'I am learning Chinese.',
	words: [
		{ text: '我', reading: 'wǒ', meaning: 'I', role: 'subject' },
		{ text: '在', reading: 'zài', meaning: '(in progress)', role: 'progressive marker' }
	],
	grammar: [
		{
			point: '在 + verb',
			note: 'An action going on now.',
			pack: 'zh-grammar',
			lesson: 'zai',
			title: '在 for actions in progress'
		},
		{ point: 'Word order', note: 'Subject, verb, object.', pack: '', lesson: '', title: '' }
	],
	provider: 'anthropic',
	model: 'claude-x',
	createdAt: '2026-12-25T10:00:00Z',
	saved
});

async function open(saved = false) {
	const ask = vi.fn(async (_l: string, _s: string, _e?: string, again?: boolean) => answer(again ? false : saved));
	const ex = new SentenceExplainer({ language: () => 'zh', textLang: () => 'zh-Hans', workspaceId: () => null, ask });
	ex.open('我在学习中文。');
	render(ExplainSheet, { props: { explainer: ex } });
	await screen.findByText('I am learning Chinese.');
	return { ex, ask };
}

describe('ExplainSheet', () => {
	it('shows the translation, the words and the grammar with its lesson link', async () => {
		await open();
		expect(screen.getByRole('dialog', { name: 'Explain this sentence' })).toBeTruthy();
		expect(screen.getByText('我在学习中文。').getAttribute('lang')).toBe('zh-Hans');
		const words = screen.getAllByRole('listitem').filter((li) => li.closest('ol'));
		expect(words.map((li) => li.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'我 wǒ I subject',
			'在 zài (in progress) progressive marker'
		]);
		const link = screen.getByRole('link', { name: 'Lesson: 在 for actions in progress' });
		expect(link.getAttribute('href')).toBe('/grammar/zh-grammar/zai');
		expect(screen.getAllByRole('link')).toHaveLength(1);
		expect(screen.getByText('Written by claude-x and saved.')).toBeTruthy();
	});

	it('says when the answer was saved before, and Ask again asks anew', async () => {
		const { ask } = await open(true);
		expect(screen.getByText('Saved earlier (claude-x). Opening it again costs nothing.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Ask again' }));
		await screen.findByText('Written by claude-x and saved.');
		expect(ask).toHaveBeenLastCalledWith('zh', '我在学习中文。', 'en', true);
	});

	it('closing it closes the explanation', async () => {
		const { ex } = await open();
		await fireEvent.click(screen.getByRole('button', { name: 'Close' }));
		expect(ex.sentence).toBeNull();
	});
});
