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

// One installed pack with a lesson (browseView itself is mocked).
const installed = [
	{
		packId: 'basics',
		name: 'Basic grammar',
		levels: [],
		lessons: [{ id: 'l1', level: 'n5', title: 'The は particle', summary: '', examples: 1, tags: [] }]
	}
];
const nothingLearned = {
	packs: installed,
	progress: new Map(),
	states: new Map(),
	titles: new Map(),
	round: { items: [], due: 0, new: 0, newToday: 0 }
};

// A browse view of one level of one pack (browse.ts).
function view(lessons: Record<string, unknown>[], badges: string[] = []) {
	return {
		levels: [
			{
				id: 'n5',
				name: 'N5',
				badges,
				learned: 1,
				total: 2,
				groups: [
					{
						packId: 'basics',
						packName: 'Basic grammar',
						lessons: lessons.map((l) => ({
							also: [],
							samePoint: null,
							review: null,
							stage: 'none',
							progress: null,
							...l
						}))
					}
				]
			}
		],
		credits: [
			{
				packId: 'basics',
				packName: 'Basic grammar',
				license: 'CC BY-SA 4.0',
				attribution: 'Someone',
				version: '1'
			}
		]
	};
}

function learnedPoint(due: string) {
	return {
		point: 'basics:l1',
		learnedAt: '2026-11-20T08:00:00Z',
		reviews: 1,
		lastReviewed: '2026-11-22T08:00:00Z',
		firstReviewAt: 0,
		due,
		stability: 1,
		difficulty: 5,
		state: 2
	};
}

beforeEach(() => {
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.mocked(loadReview).mockResolvedValue(nothingLearned as never);
	vi.mocked(browseView).mockReturnValue(
		view(
			[{ id: 'l1', title: 'The は particle', summary: 'Topic marker', progress: { best: 8, total: 10 } }],
			['HSK 2']
		) as never
	);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	ctx.session.workspaces.set({ list: [], current: null });
});

describe('the grammar list (#360, Grammar board)', () => {
	it('levels are section headings with the learned count, points are rows, and there is no primary action', async () => {
		vi.mocked(browseView).mockReturnValue(
			view([{ id: 'l1', title: 'は: the topic', summary: 'Topic marker', stage: 'young' }], ['HSK 2']) as never
		);
		render(GrammarBrowse, { context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'N5' })).toBeTruthy();
		expect(screen.getByText(/1 of 2 learned/)).toBeTruthy();
		expect(screen.getByText('HSK 2')).toBeTruthy();
		const row = screen.getByRole('link', { name: /the topic/ });
		expect(row.getAttribute('href')).toBe('/grammar/basics/l1');
		expect(screen.getByText('Basic grammar: CC BY-SA 4.0 · Someone')).toBeTruthy();
		expect(primaryActions(document.body)).toHaveLength(0);
	});

	it('offers no review before a point is learned', async () => {
		render(GrammarBrowse, { context: ctx.context });
		await screen.findByRole('heading', { name: 'N5' });
		expect(screen.queryByRole('link', { name: /^Review/ })).toBeNull();
	});

	it('puts Review with the count of points to review in the head (#181)', async () => {
		vi.mocked(loadReview).mockResolvedValue({
			...nothingLearned,
			states: new Map([['basics:l1', learnedPoint('2026-11-23T08:00:00Z')]]),
			titles: new Map([['basics:l1', 'The は particle']]),
			round: { items: [{ point: 'basics:l1', why: 'due' }], due: 1, new: 2, newToday: 0 }
		} as never);
		render(GrammarBrowse, { context: ctx.context });
		const review = await screen.findByRole('link', { name: 'Review 3' });
		expect(review.getAttribute('href')).toBe('/grammar/review');
		expect(review.closest('header')).toBeTruthy();
	});

	it('marks a due point in its row', async () => {
		vi.mocked(browseView).mockReturnValue(
			view([
				{
					id: 'l1',
					title: 'The は particle',
					summary: 'Topic marker',
					stage: 'young',
					review: {
						due: true,
						dueAt: '2026-11-23T08:00:00Z',
						lastReviewed: null,
						learnedAt: '2026-11-20T08:00:00Z'
					}
				}
			]) as never
		);
		render(GrammarBrowse, { context: ctx.context });
		expect(await screen.findByRole('link', { name: /The は particle.*due/ })).toBeTruthy();
	});

	it('passes the search to the list and says when nothing matches', async () => {
		render(GrammarBrowse, { context: ctx.context });
		await screen.findByRole('heading', { name: 'N5' });
		vi.mocked(browseView).mockReturnValue({ levels: [], credits: [] } as never);
		const box = screen.getByRole('searchbox', { name: 'Search grammar' }) as HTMLInputElement;
		box.value = 'zzz';
		box.dispatchEvent(new Event('input', { bubbles: true }));
		await vi.waitFor(() => expect(vi.mocked(browseView).mock.lastCall?.[6]).toBe('zzz'));
		expect(await screen.findByText('No grammar point matches.')).toBeTruthy();
	});
});

describe('stacked rows with a check for a lesson done (#491)', () => {
	const rows = [
		{
			id: 'ta',
			title: '〜た',
			summary: 'did (plain past)',
			progress: { best: 3, total: 3, completedAt: '2026-12-07T08:00:00Z', runs: 1 },
			samePoint: { title: '〜た: the past', level: 'Level N5 · First sentences' }
		},
		{ id: 'nagara', title: '〜ながら（while）', summary: 'while doing', progress: null },
		{ id: 'ze', title: '是: A is B', summary: '', progress: null }
	];

	it('stacks the pattern (in the studied language), the meaning and the note, at one left edge', async () => {
		vi.mocked(browseView).mockReturnValue(view(rows) as never);
		render(GrammarBrowse, { context: ctx.context });
		const ta = await screen.findByRole('link', { name: /^〜た did/ });
		const lines = [...ta.querySelectorAll('.text > span')].map((el) => el.textContent);
		expect(lines).toEqual([
			'〜た',
			'did (plain past)',
			'Same point as 〜た: the past (Level N5 · First sentences)'
		]);
		expect(ta.querySelector('.pattern')!.getAttribute('lang')).toBe('ja');
		const ze = screen.getByRole('link', { name: /^是 A is B/ });
		expect([...ze.querySelectorAll('.text > span')].map((el) => el.textContent)).toEqual(['是', 'A is B']);
		// No column before the pattern: nothing in a row comes before its text.
		for (const link of screen.getAllByRole('link', { name: /〜|是/ }))
			expect(link.firstElementChild!.classList.contains('text')).toBe(true);
	});

	it('shows a named check only for a lesson done (a finished run), in the same trailing slot of every row', async () => {
		vi.mocked(browseView).mockReturnValue(view(rows) as never);
		render(GrammarBrowse, { context: ctx.context });
		const ta = await screen.findByRole('link', { name: /^〜た.*Done$/ });
		expect(ta.querySelector('.slot [role="img"]')!.getAttribute('aria-label')).toBe('Done');
		expect(screen.getAllByRole('img', { name: 'Done' })).toHaveLength(1);
		const nagara = screen.getByRole('link', { name: /〜ながら/ });
		expect(nagara.querySelector('.slot')).not.toBeNull();
		expect(nagara.querySelector('.slot svg')).toBeNull();
	});
});

describe('two packs as one list per level (OpenJLPT plan, Task B)', () => {
	const two = {
		levels: [
			{
				id: 'n5',
				name: 'Level N5 · First sentences',
				badges: [],
				learned: 0,
				total: 2,
				groups: [
					{
						packId: 'ja-grammar',
						packName: 'Own lessons',
						lessons: [
							{
								id: 'n5-mashou',
								title: 'ましょう',
								summary: 'inviting',
								stage: 'none',
								progress: null,
								review: null,
								samePoint: null,
								also: []
							}
						]
					},
					{
						packId: 'more',
						packName: 'More points',
						lessons: [
							{
								id: 'deshou',
								title: '〜でしょう',
								summary: 'probably',
								stage: 'none',
								progress: null,
								review: null,
								also: [],
								samePoint: { title: 'でしょう', level: 'Level N4 · Everyday' }
							}
						]
					}
				]
			},
			{
				id: 'n4',
				name: 'Level N4 · Everyday',
				badges: [],
				learned: 0,
				total: 1,
				groups: [
					{
						packId: 'more',
						packName: 'More points',
						lessons: [
							{
								id: 'x',
								title: '〜x',
								summary: '',
								stage: 'none',
								progress: null,
								review: null,
								also: [],
								samePoint: null
							}
						]
					}
				]
			}
		],
		credits: [
			{
				packId: 'ja-grammar',
				packName: 'Own lessons',
				license: 'CC-BY-4.0',
				attribution: 'qinqin',
				version: '1'
			},
			{ packId: 'more', packName: 'More points', license: 'CC-BY-SA-4.0', attribution: 'OpenJLPT', version: '1' }
		]
	};

	it('names the packs of a mixed level and says which point is the same as another', async () => {
		vi.mocked(browseView).mockReturnValue(two as never);
		render(GrammarBrowse, { context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'Own lessons' })).toBeTruthy();
		expect(screen.getByText('Same point as でしょう (Level N4 · Everyday)')).toBeTruthy();
		expect(document.getElementById('grammar-level-n4')).toBeTruthy();
		// A level with one pack names none.
		expect(screen.getAllByRole('heading', { name: 'More points' })).toHaveLength(1);
		expect(screen.getByText('More points: CC-BY-SA-4.0 · OpenJLPT')).toBeTruthy();
	});
});

describe('the topic filter (#373)', () => {
	const packs = [
		{
			packId: 'p',
			name: 'P',
			levels: [],
			lessons: [{ id: 'a', level: 'n5', title: 'A', summary: '', examples: 1, tags: ['time', 'particle'] }]
		}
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
		await screen.findByRole('heading', { name: 'N5' });
		expect(screen.queryByRole('combobox', { name: 'Topic' })).toBeNull();
	});
});

describe('the explanation language (#766)', () => {
	it('offers no choice when the lessons come in one explanation language', async () => {
		render(GrammarBrowse, { context: ctx.context });
		await screen.findByRole('heading', { name: 'N5' });
		expect(screen.queryByRole('combobox', { name: 'Explanations in' })).toBeNull();
	});

	it('shows the workspace choice and saves another one to the workspace', async () => {
		vi.mocked(loadReview).mockResolvedValue({
			...nothingLearned,
			languages: ['en', 'de'],
			language: 'de',
			lessons: new Map()
		} as never);
		const save = vi.spyOn(ctx.session.workspaces, 'setSettings').mockResolvedValue({} as never);
		render(GrammarBrowse, { context: ctx.context });
		const select = (await screen.findByRole('combobox', { name: 'Explanations in' })) as HTMLSelectElement;
		expect(select.value).toBe('de');
		expect([...select.options].map((o) => o.value)).toEqual(['en', 'de']);
		expect([...select.options].map((o) => o.textContent)).toEqual(['English', 'German']);
		select.value = 'en';
		select.dispatchEvent(new Event('change', { bubbles: true }));
		await vi.waitFor(() => expect(save).toHaveBeenCalledWith(1, { grammarLanguage: 'en' }));
	});
});
