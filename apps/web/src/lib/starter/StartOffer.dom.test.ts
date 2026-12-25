import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { tick } from 'svelte';
import { testContext, type TestContext } from '#lib/testing/context.ts';

vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/starter.ts', () => ({ starterSets: vi.fn(), starterSet: vi.fn() }));
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn() }));
vi.mock('#lib/api/courses.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/courses.ts')>()),
	courses: vi.fn(),
	course: vi.fn()
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(),
	onStudyChange: vi.fn(() => () => undefined)
}));
vi.mock('#lib/features/flashcards/decks/starterSet.ts', () => ({
	addStarterSet: vi.fn(),
	starterSetTarget: (s: { language: string; name: string }) => ({ id: `d-starter-${s.language}`, name: s.name })
}));

import { goto } from '$app/navigation';
import { starterSets } from '#lib/api/starter.ts';
import { getSchemes } from '#lib/api/schemes.ts';
import { course, courses } from '#lib/api/courses.ts';
import { loadStudyHistory, onStudyChange } from '#lib/studycore/data.ts';
import { testCourse } from '#lib/features/courses/testing/course.ts';
import { history } from '#lib/testing/study.ts';
import * as build from '#lib/testing/study.ts';
import StartOffer from './StartOffer.svelte';

let ctx: TestContext;
const info = {
	id: 'zh-test',
	name: 'Test course',
	version: '1',
	language: 'zh',
	license: 'CC-BY-4.0',
	attribution: 'tests',
	notice: '',
	title: { en: 'Test course' },
	kind: 'base' as const,
	about: {},
	mark: ''
};

beforeEach(() => {
	vi.clearAllMocks();
	localStorage.clear();
	ctx = testContext();
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'zh', settings: {} } as never],
		current: { id: 1, language: 'zh', name: 'zh', settings: {} } as never
	});
	ctx.session.features.set({ list: [{ id: 'courses', enabled: true }], status: 'ready' });
	vi.mocked(starterSets).mockResolvedValue([
		{
			id: 'starter-zh',
			language: 'zh',
			name: 'Starter words (Chinese)',
			license: 'CC0-1.0',
			attribution: 'x',
			wordCount: 55,
			humanReviewed: false
		}
	]);
	vi.mocked(courses).mockResolvedValue([info]);
	vi.mocked(course).mockResolvedValue(testCourse());
	vi.mocked(loadStudyHistory).mockResolvedValue(history());
	vi.mocked(getSchemes).mockResolvedValue([]);
});
afterEach(() => cleanup());

describe('the start offer on Home (#225, #358 StartOffer board)', () => {
	it('stays up while it is decided again, and a switch back shows it at once (no flicker on Home)', async () => {
		const ja = { id: 2, language: 'ja', name: 'ja', settings: {} } as never;
		const zh = { id: 1, language: 'zh', name: 'zh', settings: {} } as never;
		ctx.session.workspaces.set({ list: [zh, ja], current: zh });
		render(StartOffer, { context: ctx.context });
		await screen.findByTestId('start-offer');
		// The next decisions never answer: what shows is what was there before.
		vi.mocked(loadStudyHistory).mockReturnValue(new Promise(() => {}));
		ctx.session.workspaces.select(2);
		await tick();
		// Nothing was decided for the Japanese workspace yet: no offer.
		expect(screen.queryByTestId('start-offer')).toBeNull();
		ctx.session.workspaces.select(1);
		await tick();
		// The Chinese one shows what was decided for it at once while it is decided again.
		expect(screen.getByTestId('start-offer').textContent).toContain('Chinese · new workspace');
	});

	it('Home opened again decides afresh: a decision held from an earlier visit does not flash up', async () => {
		render(StartOffer, { context: ctx.context });
		await screen.findByTestId('start-offer');
		cleanup();
		// Since then a first card was made elsewhere; the new decision is on its way.
		vi.mocked(loadStudyHistory).mockReturnValue(new Promise(() => {}));
		render(StartOffer, { context: ctx.context });
		await tick();
		expect(screen.queryByTestId('start-offer')).toBeNull();
	});

	it('asks how to start: the course, the Starter words, finding your place or the levels you know; Start goes that way', async () => {
		render(StartOffer, { context: ctx.context });
		const offer = await screen.findByTestId('start-offer');
		expect(screen.getByRole('heading', { level: 2, name: 'How would you like to start?' })).toBeTruthy();
		expect(offer.textContent).toContain('Chinese · new workspace');
		const group = await screen.findByRole('radiogroup', { name: 'How would you like to start?' });
		await waitFor(() => expect(within(group).getAllByRole('radio')).toHaveLength(4));
		expect(
			within(group)
				.getAllByRole('radio')
				.map((r) => r.textContent?.replace(/\s+/g, ' ').trim())
		).toEqual([
			'Follow the course Unit by unit, from the first sounds.',
			'Start with the most useful words A small deck to get going, in Starter mode.',
			'Find my level first A few short exams find your place in the course.',
			'I know some already Mark a level as known.'
		]);
		expect(
			within(group)
				.getByRole('radio', { name: /Follow the course/ })
				.getAttribute('aria-checked')
		).toBe('true');
		await fireEvent.click(screen.getByRole('button', { name: 'Start' }));
		// The start unit has only a listening lesson and no words: the course starts at the first lesson with something to do (#488).
		expect(goto).toHaveBeenLastCalledWith('/courses/play/zh-test/hello/script');
		await fireEvent.click(within(group).getByRole('radio', { name: /Find my level first/ }));
		await fireEvent.click(screen.getByRole('button', { name: 'Start' }));
		expect(goto).toHaveBeenLastCalledWith('/courses/play/zh-test/section/level-1/placement');
		await fireEvent.click(within(group).getByRole('radio', { name: /I know some already/ }));
		await fireEvent.click(screen.getByRole('button', { name: 'Start' }));
		expect(goto).toHaveBeenLastCalledWith('/settings?tab=known#known');
	});

	it('Not now hides it and remembers the older offers too', async () => {
		render(StartOffer, { context: ctx.context });
		const offer = await screen.findByTestId('start-offer');
		await fireEvent.click(screen.getByRole('button', { name: 'Not now' }));
		expect(offer.isConnected).toBe(false);
		expect(localStorage.getItem('qinqin.courseStart.dismissed.1')).toBe('1');
		expect(localStorage.getItem('qinqin.starter.dismissed.1')).toBe('1');
		expect(localStorage.getItem('qinqin.placement.dismissed.1')).toBe('1');
	});

	it('goes away when the study data changes and the workspace is no longer empty (levels marked known)', async () => {
		render(StartOffer, { context: ctx.context });
		await screen.findByTestId('start-offer');
		// The held (older) history said empty; a refresh or a write then brings the known marks.
		const listener = vi.mocked(onStudyChange).mock.calls.at(-1)?.[1];
		expect(listener).toBeTypeOf('function');
		vi.mocked(loadStudyHistory).mockResolvedValue(history({ known: [{ entryId: 1 } as never] }));
		listener?.(1);
		await waitFor(() => expect(screen.queryByTestId('start-offer')).toBeNull());
	});

	it('is not shown once the workspace has a card', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({ cards: [build.card({ id: 'c1', entryId: 1, createdAt: 't' })] })
		);
		render(StartOffer, { context: ctx.context });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalled());
		await Promise.resolve();
		expect(screen.queryByTestId('start-offer')).toBeNull();
	});

	it('without a course: the Starter words, and the levels where the language has a list', async () => {
		vi.mocked(courses).mockResolvedValue([]);
		vi.mocked(getSchemes).mockResolvedValue([
			{ id: 1, name: 'HSK 3.0', language: 'zh', levels: [{ name: '1', ord: 1 }] } as never
		]);
		render(StartOffer, { context: ctx.context });
		const group = await screen.findByRole('radiogroup', { name: 'How would you like to start?' });
		await waitFor(() => expect(within(group).getAllByRole('radio')).toHaveLength(2));
		expect(within(group).getByRole('radio', { name: /most useful words/ })).toBeTruthy();
		expect(within(group).getByRole('radio', { name: /I know some already/ })).toBeTruthy();
		// The Starter way adds the words itself.
		expect(await screen.findByRole('button', { name: 'Start' })).toBeTruthy();
	});

	it('nothing to offer without a course, a Starter set or a level list', async () => {
		vi.mocked(courses).mockResolvedValue([]);
		vi.mocked(starterSets).mockResolvedValue([]);
		render(StartOffer, { context: ctx.context });
		await waitFor(() => expect(getSchemes).toHaveBeenCalled());
		await Promise.resolve();
		expect(screen.queryByTestId('start-offer')).toBeNull();
	});

	it('after "I know up to HSK 2" in Setup: the next level\'s deck and the place in the course (usability run 2)', async () => {
		vi.mocked(getSchemes).mockResolvedValue([
			{
				id: 9,
				name: 'HSK',
				unit: 'word',
				language: 'zh',
				packId: 'hsk-words',
				levels: [
					{ id: 1, name: '1', ord: 1 },
					{ id: 2, name: '2', ord: 2 },
					{ id: 3, name: '3', ord: 3 }
				]
			} as never
		]);
		const batch = { id: 'b1', source: 'range' as const, scope: 'HSK · 2' };
		vi.mocked(loadStudyHistory).mockResolvedValue(
			history({ known: [1, 2], knownDeclared: [{ entryId: 1, createdAt: 't', batch }] } as never)
		);
		render(StartOffer, { context: ctx.context });
		const offer = await screen.findByTestId('start-offer');
		const group = within(offer).getByRole('radiogroup');
		expect(
			within(group)
				.getAllByRole('radio')
				.map((r) => r.textContent?.replace(/\s+/g, ' ').trim())
		).toEqual([
			'Study 3 next The HSK 3 words, the level after the ones you know.',
			'Find my level first A few short exams find your place in the course.'
		]);
		await fireEvent.click(screen.getByRole('button', { name: 'Start' }));
		expect(goto).toHaveBeenLastCalledWith('/flashcards/system/level/hsk-words/3');
	});
});
