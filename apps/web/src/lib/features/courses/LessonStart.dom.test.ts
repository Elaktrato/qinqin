import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/features/grammar/api.ts', () => ({ loadLesson: vi.fn() }));

import { loadLesson } from '#lib/features/grammar/api.ts';
import type { LessonView } from '#lib/features/grammar/types.ts';
import LessonStart from './LessonStart.svelte';

afterEach(() => cleanup());

const props = (grammarPoint: { packId: string; lessonId: string } | null) => ({
	title: 'Grammar',
	kicker: 'The nasal vowels · lesson 1',
	back: '/courses/fr-course',
	language: 'fr',
	words: [],
	grammar: '/grammar/fr-grammar/sounds-nasals',
	grammarPoint,
	parts: [{ part: 'grammar' as const, count: 1 }],
	onstart: () => undefined
});

describe('LessonStart', () => {
	// Learner test 2026-12-29: a grammar lesson's start said only "Grammar" and "The grammar point".
	it("names the grammar point's row by its lesson title", async () => {
		vi.mocked(loadLesson).mockResolvedValue({
			lesson: { id: 'sounds-nasals', title: 'The nasal vowels: an, in, on, un' }
		} as unknown as LessonView);
		render(LessonStart, { props: props({ packId: 'fr-grammar', lessonId: 'sounds-nasals' }) });
		expect(await screen.findByText('The nasal vowels: an, in, on, un')).toBeTruthy();
		expect(loadLesson).toHaveBeenCalledWith('fr-grammar', 'sounds-nasals');
	});

	it('keeps the generic name while the title cannot be had', async () => {
		vi.mocked(loadLesson).mockRejectedValue(new Error('offline'));
		render(LessonStart, { props: props({ packId: 'fr-grammar', lessonId: 'sounds-nasals' }) });
		expect(await screen.findByText('The grammar point')).toBeTruthy();
	});
});
