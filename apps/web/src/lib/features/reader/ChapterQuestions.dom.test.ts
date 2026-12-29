// The English meanings of a graded chapter's questions: shown on tap, and not offered for an English text.
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import ChapterQuestions from './ChapterQuestions.svelte';

const question = (text: string, meaning: string) => ({
	question: text,
	meaning,
	options: [
		{ text: 'A', meaning: 'a' },
		{ text: 'B', meaning: 'b' },
		{ text: 'C', meaning: 'c' }
	],
	answer: 0
});

afterEach(cleanup);

describe('ChapterQuestions', () => {
	it('shows a question’s English meaning on tap', async () => {
		render(ChapterQuestions, { props: { questions: [question('Qui est-ce ?', 'Who is it?')], textLang: 'fr' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Show in English' }));
		expect(screen.getByText('Who is it?')).toBeTruthy();
	});

	it('offers no English meaning for an English text', () => {
		render(ChapterQuestions, { props: { questions: [question('Who is it?', 'Who is it?')], textLang: 'en-GB' } });
		expect(screen.getByText('Who is it?')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Show in English' })).toBeNull();
	});
});
