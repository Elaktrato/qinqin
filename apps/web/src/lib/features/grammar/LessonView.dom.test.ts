import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('./lessonData', () => ({ loadDisplayLesson: vi.fn() }));
vi.mock('./watchOut', () => ({ loadWatchOut: vi.fn() }));
vi.mock('#lib/features/reader/useLookup.svelte.ts', () => ({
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
vi.mock('#lib/features/reader/PopupStackView.svelte', async () => ({
	default: (await import('./EmptyStub.test.svelte')).default
}));

import { loadDisplayLesson } from './lessonData';
import { loadWatchOut } from './watchOut';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import LessonView from './LessonView.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const ws = { id: 1, language: 'ja', name: '', settings: {}, updatedAt: '' } as never;

beforeEach(() => {
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.mocked(loadWatchOut).mockResolvedValue({ point: 'basics:l1', items: [], more: 0 });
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
				related: [
					{
						pack: 'ja-grammar-openjlpt',
						packName: 'Japanese grammar points (OpenJLPT)',
						lesson: 'wa',
						level: 'n5',
						title: '〜は'
					}
				]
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

describe('the key words of a lesson', () => {
	it('links each key word a dictionary has to its entry, and shows the others as text', async () => {
		const base = await vi.mocked(loadDisplayLesson).getMockImplementation()!('basics', 'l1');
		vi.mocked(loadDisplayLesson).mockResolvedValue({
			...base!,
			lesson: { ...base!.lesson, words: ['は', 'では'] },
			view: { ...base!.view, wordEntries: [{ word: 'は', entryId: 42 }] }
		});
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'Key words' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'は' }).getAttribute('href')).toBe('/entry/42');
		expect(screen.queryByRole('link', { name: 'では' })).toBeNull();
		expect(screen.getByText('では')).toBeTruthy();
	});
	it('has no key words section for a lesson without words', async () => {
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		await screen.findByRole('heading', { name: 'The は particle' });
		expect(screen.queryByRole('heading', { name: 'Key words' })).toBeNull();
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
	it("shows the point's topics as chips, by label", async () => {
		const base = await vi.mocked(loadDisplayLesson).getMockImplementation()!('basics', 'l1');
		vi.mocked(loadDisplayLesson).mockResolvedValue({
			...base!,
			view: { ...base!.view, tags: ['topic', 'giving-receiving'] }
		});
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		const list = await screen.findByRole('list', { name: 'Topics' });
		expect(list.textContent).toContain('Topic (は)');
		expect(screen.getByText('Giving and receiving')).toBeTruthy();
	});

	it('shows no topics line without tags', async () => {
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		await screen.findByRole('heading', { name: 'The は particle' });
		expect(screen.queryByRole('list', { name: 'Topics' })).toBeNull();
	});
});

describe('the watch-out line from your own journal corrections (#375)', () => {
	const item = (entryId: string, title: string) => ({
		entryId,
		date: '2026-11-30',
		title,
		annotationId: 'a1',
		quote: '私が学生',
		correction: '私は学生'
	});
	beforeEach(() => {
		ctx.session.features.set({ list: [], status: 'ready' });
	});

	it('shows the matching corrections, each linked to its entry, and how many more', async () => {
		vi.mocked(loadWatchOut).mockResolvedValue({
			point: 'basics:l1',
			items: [item('E1', 'Ferien'), item('E2', '')],
			more: 2
		});
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		const box = await screen.findByRole('region', { name: 'Watch out' });
		expect(vi.mocked(loadWatchOut)).toHaveBeenCalledWith(1, 'basics', 'l1');
		expect(box.querySelector('.quote')?.textContent).toBe('私が学生');
		expect(box.querySelector('.quote')?.getAttribute('lang')).toBe('ja');
		expect(box.querySelector('.correction')?.textContent).toBe('私は学生');
		expect(box.querySelector('.fix')?.textContent?.replace(/\s+/g, ' ').trim()).toMatch(
			/^You wrote 私が学生, corrected to 私は学生 · Ferien, /
		);
		const links = [...box.querySelectorAll('a')];
		expect(links.map((a) => a.getAttribute('href'))).toEqual(['/journal/e/E1', '/journal/e/E2']);
		expect(links[0].textContent).toMatch(/^Ferien, /);
		expect(links[1].textContent).toMatch(/^Untitled entry, /);
		expect(box.textContent).toContain('And 2 more corrections in your journal.');
	});

	it('shows nothing when no correction matches', async () => {
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		await screen.findByRole('heading', { name: 'The は particle' });
		await vi.waitFor(() => expect(vi.mocked(loadWatchOut)).toHaveBeenCalled());
		expect(screen.queryByRole('region', { name: 'Watch out' })).toBeNull();
	});

	it('does not ask in a workspace of another language, nor with the journal switched off', async () => {
		vi.mocked(loadWatchOut).mockResolvedValue({ point: 'basics:l1', items: [item('E1', 'Ferien')], more: 0 });
		const zh = { id: 2, language: 'zh', name: '', settings: {}, updatedAt: '' } as never;
		ctx.session.workspaces.set({ list: [zh], current: zh });
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		await screen.findByRole('heading', { name: 'The は particle' });
		cleanup();
		ctx.session.workspaces.set({ list: [ws], current: ws });
		ctx.session.features.set({
			list: [{ id: 'journal', enabled: false, updatedAt: null }],
			status: 'ready'
		} as never);
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		await screen.findByRole('heading', { name: 'The は particle' });
		expect(vi.mocked(loadWatchOut)).not.toHaveBeenCalled();
		expect(screen.queryByRole('region', { name: 'Watch out' })).toBeNull();
	});

	it('shows the lesson without the line when the request fails', async () => {
		vi.mocked(loadWatchOut).mockRejectedValue(new Error('offline'));
		render(LessonView, { props: { pack: 'basics', lessonId: 'l1' }, context: ctx.context });
		await screen.findByRole('heading', { name: 'The は particle' });
		await vi.waitFor(() => expect(vi.mocked(loadWatchOut)).toHaveBeenCalled());
		expect(screen.queryByRole('region', { name: 'Watch out' })).toBeNull();
		expect(screen.queryByRole('alert')).toBeNull();
	});
});

describe('an IPA reading line (#739)', () => {
	it('carries the language with fonipa, so it is set in the IPA face; other readings carry no lang', async () => {
		const base = (await vi.mocked(loadDisplayLesson).getMockImplementation()!('basics', 'l1'))!;
		const example = (id: string, text: string, reading: string) => ({
			...base.lesson.examples[0],
			id,
			text,
			focus: '',
			reading,
			diagram: []
		});
		vi.mocked(loadDisplayLesson).mockResolvedValue({
			...base,
			textLang: 'pt-PT',
			view: { ...base.view, pack: { ...base.view.pack, language: 'pt' } },
			lesson: {
				...base.lesson,
				examples: [
					example('e1', 'As crianças têm fome.', '/ɐʃ kɾiˈɐ̃sɐʃ ˈtɐ̃j̃ɐ̃j̃ ˈfɔmɨ/'),
					example('e2', 'Olá.', 'olá')
				]
			}
		} as never);
		render(LessonView, { props: { pack: 'pt-grammar', lessonId: 'l1' }, context: ctx.context });
		await screen.findByText('As crianças têm fome.');
		const lines = [...document.querySelectorAll('p.reading')];
		expect(lines.map((p) => [p.textContent?.trim(), p.getAttribute('lang')])).toEqual([
			['/ɐʃ kɾiˈɐ̃sɐʃ ˈtɐ̃j̃ɐ̃j̃ ˈfɔmɨ/', 'pt-PT-fonipa'],
			['olá', null]
		]);
	});
});
