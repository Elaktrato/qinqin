import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(async () => []) }));
vi.mock('./review/review', () => ({ loadReview: vi.fn() }));
vi.mock('./browse', async (orig) => ({ ...(await orig<typeof import('./browse')>()), browseView: vi.fn() }));

import { browseView } from './browse';
import { loadReview } from './review/review';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import GrammarBrowse from './GrammarBrowse.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const ws = { id: 1, language: 'ja', name: '', settings: {}, updatedAt: '' } as never;

const nothingLearned = { packs: [], progress: new Map(), states: new Map(), titles: new Map(), round: { items: [], due: 0, new: 0, newToday: 0 } };

// A browse view of one level of one pack (browse.ts).
function view(lessons: Record<string, unknown>[], badges: string[] = []) {
	return {
		levels: [
			{
				id: 'n5',
				name: 'N5',
				badges,
				groups: [{ packId: 'basics', packName: 'Basic grammar', lessons: lessons.map((l) => ({ also: [], samePoint: null, review: null, ...l })) }]
			}
		],
		credits: [{ packId: 'basics', packName: 'Basic grammar', license: 'CC BY-SA 4.0', attribution: 'Someone', version: '1' }]
	};
}

function learnedPoint(due: string) {
	return { point: 'basics:l1', learnedAt: '2026-11-20T08:00:00Z', reviews: 1, lastReviewed: '2026-11-22T08:00:00Z', firstReviewAt: 0, due, stability: 1, difficulty: 5, state: 2 };
}

beforeEach(() => {
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.mocked(loadReview).mockResolvedValue(nothingLearned as never);
	vi.mocked(browseView).mockReturnValue(view([{ id: 'l1', title: 'The は particle', summary: 'Topic marker', progress: { best: 8, total: 10 } }], ['HSK 2']) as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	ctx.session.workspaces.set({ list: [], current: null });
});

describe('grammar browse in the lighter look (#106)', () => {
	it('levels are Sections with Chips, points are rows, and there is no primary action', async () => {
		render(GrammarBrowse, { context: ctx.context });
		expect(await screen.findByRole('heading', { name: /^N5/ })).toBeTruthy();
		expect(screen.getByText('Basic grammar: CC BY-SA 4.0 · Someone')).toBeTruthy();
		expect(screen.getByText('HSK 2')).toBeTruthy();
		expect(screen.getByRole('link', { name: /The は particle/ })).toBeTruthy();
		expect(screen.getByText('8/10')).toBeTruthy();
		expect(primaryActions(document.body)).toHaveLength(0);
	});

	it('shows no review section before a point is learned (#181)', async () => {
		render(GrammarBrowse, { context: ctx.context });
		await screen.findByRole('heading', { name: /^N5/ });
		expect(screen.queryByRole('heading', { name: 'Grammar review' })).toBeNull();
	});

	it('shows how many points are due with Review now as the one primary (#181)', async () => {
		vi.mocked(loadReview).mockResolvedValue({
			...nothingLearned,
			states: new Map([['basics:l1', learnedPoint('2026-11-23T08:00:00Z')]]),
			titles: new Map([['basics:l1', 'The は particle']]),
			round: { items: [{ point: 'basics:l1', why: 'due' }], due: 1, new: 2, newToday: 0 }
		} as never);
		render(GrammarBrowse, { context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'Grammar review' })).toBeTruthy();
		expect(screen.getByText('3 grammar points to review')).toBeTruthy();
		const start = screen.getByRole('link', { name: 'Review now' });
		expect(start.getAttribute('href')).toBe('/grammar/review');
		expect(primaryActions(document.body)).toEqual([start]);
	});

	it('says when the next review is when nothing is due, and shows each lesson row its status (#181)', async () => {
		vi.mocked(loadReview).mockResolvedValue({
			...nothingLearned,
			states: new Map([['basics:l1', learnedPoint('2099-01-05T08:00:00Z')]]),
			titles: new Map([['basics:l1', 'The は particle']])
		} as never);
		vi.mocked(browseView).mockReturnValue(
			view([
				{
					id: 'l1',
					title: 'The は particle',
					summary: 'Topic marker',
					progress: { best: 8, total: 10 },
					review: { due: true, dueAt: '2026-11-23T08:00:00Z', lastReviewed: '2026-11-22T08:00:00Z', learnedAt: '2026-11-20T08:00:00Z' }
				}
			]) as never
		);
		render(GrammarBrowse, { context: ctx.context });
		expect(await screen.findByText(/^Next review: /)).toBeTruthy();
		expect(screen.queryByRole('link', { name: 'Review now' })).toBeNull();
		expect(screen.getByText(/Due for review · last reviewed/)).toBeTruthy();
	});
});

describe('two packs as one list per level (OpenJLPT plan, Task B)', () => {
	const two = {
		levels: [
			{
				id: 'n5',
				name: 'Level N5 · First sentences',
				badges: [],
				groups: [
					{
						packId: 'ja-grammar',
						packName: 'Own lessons',
						lessons: [
							{
								id: 'n5-mashou',
								title: 'ましょう',
								summary: 'inviting',
								progress: null,
								review: null,
								samePoint: null,
								also: [
									{ id: 'mashou', packId: 'more', packName: 'More points', title: '〜ましょう', progress: null },
									{ id: 'masen-ka', packId: 'more', packName: 'More points', title: '〜ませんか', progress: { best: 2, total: 3 } }
								]
							}
						]
					},
					{
						packId: 'more',
						packName: 'More points',
						lessons: [{ id: 'deshou', title: '〜でしょう', summary: 'probably', progress: null, review: null, also: [], samePoint: { title: 'でしょう', level: 'Level N4 · Everyday' } }]
					}
				]
			},
			{ id: 'n4', name: 'Level N4 · Everyday', badges: [], groups: [{ packId: 'more', packName: 'More points', lessons: [{ id: 'x', title: '〜x', summary: '', progress: null, review: null, also: [], samePoint: null }] }] }
		],
		credits: [
			{ packId: 'ja-grammar', packName: 'Own lessons', license: 'CC-BY-4.0', attribution: 'qinqin', version: '1' },
			{ packId: 'more', packName: 'More points', license: 'CC-BY-SA-4.0', attribution: 'OpenJLPT', version: '1' }
		]
	};

	it('names the packs of a mixed level, links the shared points in the row and jumps to each level', async () => {
		vi.mocked(browseView).mockReturnValue(two as never);
		render(GrammarBrowse, { context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'Own lessons' })).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'More points' })).toBeTruthy();
		expect(screen.getByText('Also in More points:')).toBeTruthy();
		expect(screen.getByRole('link', { name: '〜ましょう' }).getAttribute('href')).toBe('/grammar/more/mashou');
		expect(screen.getByRole('link', { name: /Practised:.*〜ませんか/ })).toBeTruthy();
		expect(screen.getByText('Same point as でしょう (Level N4 · Everyday)')).toBeTruthy();
		const jump = screen.getByRole('navigation', { name: 'Levels' });
		expect([...jump.querySelectorAll('a')].map((a) => [a.textContent, a.getAttribute('href')])).toEqual([
			['Level N5', '#grammar-level-n5'],
			['Level N4', '#grammar-level-n4']
		]);
		expect(document.getElementById('grammar-level-n4')).toBeTruthy();
		// A level with one pack names none.
		expect(screen.getAllByRole('heading', { name: 'More points' })).toHaveLength(1);
		expect(screen.getByText('More points: CC-BY-SA-4.0 · OpenJLPT')).toBeTruthy();
	});
});

describe('the topic filter (#373)', () => {
	const packs = [
		{ packId: 'p', name: 'P', levels: [], lessons: [{ id: 'a', level: 'n5', title: 'A', summary: '', examples: 1, tags: ['time', 'particle'] }] }
	];

	it('lists the topics by label and passes the chosen one to the list', async () => {
		vi.mocked(loadReview).mockResolvedValue({ ...nothingLearned, packs } as never);
		render(GrammarBrowse, { context: ctx.context });
		const select = (await screen.findByRole('combobox', { name: 'Topic' })) as HTMLSelectElement;
		expect([...select.options].map((o) => [o.value, o.textContent])).toEqual([
			['', 'All topics'],
			['particle', 'Particles'],
			['time', 'Time']
		]);
		expect(vi.mocked(browseView).mock.lastCall?.[5]).toBe('');
		select.value = 'time';
		select.dispatchEvent(new Event('change'));
		await vi.waitFor(() => expect(vi.mocked(browseView).mock.lastCall?.[5]).toBe('time'));
	});

	it('shows no filter when no lesson has a topic', async () => {
		render(GrammarBrowse, { context: ctx.context });
		await screen.findByRole('heading', { name: /^N5/ });
		expect(screen.queryByRole('combobox', { name: 'Topic' })).toBeNull();
	});
});
