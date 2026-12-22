import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('./lessonData', () => ({ loadDisplayLesson: vi.fn() }));
vi.mock('./progress', () => ({
	recordRun: vi.fn(async () => ({ best: 1, total: 1, completedAt: '2026-11-27T10:00:00Z', runs: 2 })),
	loadProgress: vi.fn(
		async () => new Map([['basics:l1', { best: 0, total: 1, completedAt: '2026-11-26T10:00:00Z', runs: 1 }]])
	),
	progressKey: (pack: string, lesson: string) => `${pack}:${lesson}`
}));
const plan = vi.hoisted(() => ({ withOrder: false }));
vi.mock('#lib/api/segment.ts', () => ({ segmentBatch: vi.fn(async () => []) }));
vi.mock('./exercises', async (importOriginal) => ({
	...(await importOriginal<typeof import('./exercises')>()),
	buildExercises: () => [
		{
			kind: 'cloze',
			example: {
				id: 'e1',
				text: '私は学生です。',
				focus: '学生',
				reading: '',
				translation: 'I am a student.',
				distractors: ['先生', '学校']
			},
			choices: ['学生', '先生', '学校']
		},
		// As in every lesson: the clozes, then the word-order exercises (exercises.ts buildExercises).
		...(plan.withOrder
			? ['これは本です。', '田中さんは先生です。'].map((text, i) => ({
					kind: 'order',
					example: {
						id: `o${i}`,
						text,
						focus: '',
						reading: '',
						translation: `Sentence ${i}`,
						distractors: []
					}
				}))
			: [])
	]
}));

import { loadDisplayLesson } from './lessonData';
import { recordRun } from './progress';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import PracticeRun from './PracticeRun.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const ws = { id: 1, language: 'ja', name: '', settings: {}, updatedAt: '' } as never;

beforeEach(() => {
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.mocked(loadDisplayLesson).mockResolvedValue({
		textLang: 'ja',
		view: {
			pack: { language: 'ja', name: 'Basic grammar', license: 'CC BY-SA 4.0', attribution: 'Someone' },
			prev: null,
			next: null
		},
		lesson: {
			id: 'l1',
			title: 'The は particle',
			summary: 'Topic marker',
			pattern: [],
			body: [],
			examples: []
		}
	} as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	ctx.session.workspaces.set({ list: [], current: null });
});

describe('grammar practice in the lighter look (#106)', () => {
	it('has no primary before the answer, then Next is the one primary, then Retry', async () => {
		render(PracticeRun, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		await screen.findByRole('heading', { name: /^The は particle/ });
		expect(primaryActions(document.body)).toHaveLength(0);
		await fireEvent.click(screen.getByRole('button', { name: '学生' }));
		const next = await screen.findByRole('button', { name: 'Finish' });
		expect(primaryActions(document.body)).toEqual([next]);
		await fireEvent.click(next);
		const retry = await screen.findByRole('button', { name: 'Retry' });
		expect(primaryActions(document.body)).toEqual([retry]);
		expect(screen.getByRole('status').textContent).toContain('Score: 1/1');
	});

	it('records the finished run as an event with the progress before it, and shows the best score (#277)', async () => {
		render(PracticeRun, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		await screen.findByRole('heading', { name: /^The は particle/ });
		await fireEvent.click(screen.getByRole('button', { name: '学生' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Finish' }));
		await screen.findByText('Best so far: 1/1');
		// 1/1 is at least 80 %: the point is learned and comes back for review (#181).
		expect(screen.getByText('Learned: this point comes back for review on the Grammar page.')).toBeTruthy();
		expect(recordRun).toHaveBeenCalledWith(expect.anything(), 1, 'basics', 'l1', 1, 1, {
			best: 0,
			total: 1,
			completedAt: '2026-11-26T10:00:00Z',
			runs: 1
		});
	});
});

describe('a lesson explained in another language (#766)', () => {
	it('records the run under the point of the pack it translates', async () => {
		const shown = await vi.mocked(loadDisplayLesson)('basics', 'l1');
		vi.mocked(loadDisplayLesson).mockResolvedValue({
			...shown,
			view: { ...shown!.view, pack: { ...shown!.view.pack, packId: 'basics-de', translationOf: 'basics' } }
		} as never);
		render(PracticeRun, { props: { pack: 'basics-de', lessonId: 'l1' }, context: ctx.context });
		await screen.findByRole('heading', { name: /^The は particle/ });
		await fireEvent.click(screen.getByRole('button', { name: '学生' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Finish' }));
		await screen.findByText('Best so far: 1/1');
		expect(recordRun).toHaveBeenCalledWith(expect.anything(), 1, 'basics', 'l1', 1, 1, expect.anything());
	});
});

describe('a run that ends on word-order exercises (#490)', () => {
	afterEach(() => {
		plan.withOrder = false;
	});

	// On a phone this ended on SvelteKit's bare "500 Internal Error": an effect wrote the view's state as the
	// exercise changed, and the word-order board on its way out threw inside Svelte's flush.
	it('reaches the result after Show answer, Next and Finish, with no error', async () => {
		plan.withOrder = true;
		const errors: unknown[] = [];
		const onError = (e: ErrorEvent) => void errors.push(e.error);
		window.addEventListener('error', onError);
		try {
			render(PracticeRun, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
			await screen.findByRole('heading', { name: /^The は particle/ });
			await fireEvent.click(await screen.findByRole('button', { name: '学生' }));
			await fireEvent.click(await screen.findByRole('button', { name: 'Next' }));
			await screen.findByRole('progressbar', { name: 'Exercise 2 of 3' });
			await fireEvent.click(await screen.findByRole('button', { name: 'Show answer' }));
			await fireEvent.click(await screen.findByRole('button', { name: 'Next' }));
			await screen.findByRole('progressbar', { name: 'Exercise 3 of 3' });
			await fireEvent.click(await screen.findByRole('button', { name: 'Show answer' }));
			await fireEvent.click(await screen.findByRole('button', { name: 'Finish' }));
			expect(await screen.findByRole('heading', { level: 2, name: 'Practice done' })).toBeTruthy();
			expect(screen.getByRole('status').textContent).toContain('Score: 1/3');
		} finally {
			window.removeEventListener('error', onError);
		}
		expect(errors).toEqual([]);
	});
});
