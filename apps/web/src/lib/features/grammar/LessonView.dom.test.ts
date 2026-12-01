import { testContext, type TestContext } from '$lib/testing/context';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('$lib/testing/appState.svelte'));
vi.mock('./lessonData', () => ({ loadDisplayLesson: vi.fn() }));
vi.mock('$lib/features/reader/useLookup.svelte', () => ({
	LookupController: class {
		attach(): () => void {
			return () => {};
		}
		close(): void {}
		listen(): () => void {
			return () => {};
		}
	}
}));
vi.mock('$lib/features/reader/PopupStackView.svelte', async () => ({
	default: (await import('./EmptyStub.test.svelte')).default
}));

import { loadDisplayLesson } from './lessonData';
import { primaryActions } from '$lib/ui/testing/primary';
import LessonView from './LessonView.svelte';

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
			pattern: ['A は B'],
			body: ['Text'],
			examples: [
				{
					id: 'e1',
					text: '私は学生です。',
					focus: '学生',
					reading: '',
					translation: 'I am a student.',
					distractors: [],
					diagram: [
						{ text: '私', role: 'topic' },
						{ text: 'は', role: 'particle' },
						{ text: '学生', role: 'complement' },
						{ text: 'です', role: 'predicate' }
					]
				}
			]
		}
	} as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	ctx.session.workspaces.set({ list: [], current: null });
});

describe('a grammar lesson in the lighter look (#106)', () => {
	it('shows the target in the reading accent and Practice as the one primary', async () => {
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'The は particle' })).toBeTruthy();
		expect(document.querySelector('.target')?.textContent).toBe('学生');
		const practice = screen.getByRole('link', { name: 'Practice' });
		expect(primaryActions(document.body)).toEqual([practice]);
		expect(practice.className).toContain('primary');
	});
});

describe('the same point in other packs (OpenJLPT plan, Task B)', () => {
	it('links each related lesson with its pack, and shows nothing without one', async () => {
		const base = await vi.mocked(loadDisplayLesson).getMockImplementation()!('basics', 'l1');
		vi.mocked(loadDisplayLesson).mockResolvedValue({
			...base!,
			view: {
				...base!.view,
				related: [{ pack: 'ja-grammar-openjlpt', packName: 'Japanese grammar points (OpenJLPT)', lesson: 'wa', level: 'n5', title: '〜は' }]
			}
		});
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'The same point in other lessons' })).toBeTruthy();
		expect(screen.getByRole('link', { name: '〜は' }).getAttribute('href')).toBe('/grammar/ja-grammar-openjlpt/wa');
		expect(screen.getByText('Japanese grammar points (OpenJLPT)')).toBeTruthy();
	});
	it('has no related section for a lesson without one', async () => {
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		await screen.findByRole('heading', { name: 'The は particle' });
		expect(screen.queryByRole('heading', { name: 'The same point in other lessons' })).toBeNull();
	});
});

describe('grammar diagrams on a lesson (#276)', () => {
	it('draws an annotated example as labelled blocks', async () => {
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		const list = await screen.findByRole('list', { name: 'Sentence parts' });
		expect([...list.querySelectorAll('li')].map((li) => li.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'私 topic',
			'は particle',
			'学生 complement',
			'です predicate'
		]);
	});
});

describe('the topics of a lesson (#373)', () => {
	it('shows the point\'s topics as chips, by label', async () => {
		const base = await vi.mocked(loadDisplayLesson).getMockImplementation()!('basics', 'l1');
		vi.mocked(loadDisplayLesson).mockResolvedValue({ ...base!, view: { ...base!.view, tags: ['topic', 'giving-receiving'] } });
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		expect(await screen.findByText('Topics')).toBeTruthy();
		expect(screen.getByText('Topic (は)')).toBeTruthy();
		expect(screen.getByText('Giving and receiving')).toBeTruthy();
	});

	it('shows no topics line without tags', async () => {
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		await screen.findByRole('heading', { name: 'The は particle' });
		expect(screen.queryByText('Topics')).toBeNull();
	});
});
