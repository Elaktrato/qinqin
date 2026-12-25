// Translation exercises in the Practice area (#307): the drill on the list with the way to a new exercise, the
// exercise page (a prompt, the answer, the AI check, the drill event with the exercise's id), a past exercise with its
// corrections, translations, original and Tatoeba credit, and the drill's self-graded question.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('$app/navigation', () => ({ goto: vi.fn(async () => {}) }));
vi.mock('./api', async (importOriginal) => ({
	...(await importOriginal<typeof import('./api')>()),
	listExercises: vi.fn(),
	listPrompts: vi.fn(),
	listDrafts: vi.fn(),
	getExercise: vi.fn(),
	createExercise: vi.fn()
}));
vi.mock('#lib/api/ai.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/ai.ts')>()),
	getAiStatus: vi.fn()
}));
vi.mock('#lib/features/journal/store.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/features/journal/store.ts')>()),
	getJournalSettings: vi.fn(async () => ({ guidance: '', explanationLanguage: 'de' }))
}));
vi.mock('#lib/features/journal/followups/api.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/features/journal/followups/api.ts')>()),
	getFollowups: vi.fn(async () => null)
}));
// Russian stress on the model's sentences (#728): the server's segmentation gives each word's stressed reading.
vi.mock('#lib/api/segment.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/segment.ts')>()),
	segmentWithReadings: vi.fn(async (_lang: string, text: string) =>
		text.startsWith('Я читаю')
			? [
					{
						surface: 'читаю',
						start: 2,
						end: 7,
						lemma: 'читать',
						reason: '',
						entries: [{ id: 1, kind: 'word' }],
						reading: { type: 'stress', value: 'чита́ю' }
					}
				]
			: []
	)
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));

import { goto } from '$app/navigation';
import type { StudyEventBody, Workspace } from '#lib/api/types.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { setUrl } from '#lib/testing/appState.svelte.ts';
import { getAiStatus } from '#lib/api/ai.ts';
import PracticePage from '../PracticePage.svelte';
import { createExercise, getExercise, listDrafts, listExercises, listPrompts } from './api';
import { parseCandidate, parseExercise, type Exercise, type Prompt } from './exercise';

const NOW = Date.parse('2026-12-01T12:00:00Z');
const EX_ID = '01J0000000000000000000000A';
const EXERCISE = {
	id: EX_ID,
	promptKey: 'tatoeba:101',
	prompt: {
		source: 'tatoeba',
		text: 'I am fine.',
		language: 'en',
		original: '我很好。',
		credit: { id: 101, owner: 'ann', translationId: 201, translationOwner: 'ben' }
	},
	answer: '我是很好。',
	annotations: [
		{
			id: 'a1',
			quote: '是很',
			prefix: '我',
			suffix: '好。',
			correction: '很',
			explanation: 'No 是 before an adjective.',
			category: 'grammar',
			kind: 'mistake'
		}
	],
	summary: 'Almost right.',
	translations: ['我很好。', '我挺好的。'],
	model: 'claude-opus-5-5',
	provider: 'anthropic',
	createdAt: '2026-12-01T10:00:00Z'
};
const AI_STATUS = {
	available: true,
	reason: '',
	secret: 'ok',
	provider: 'anthropic',
	fake: false,
	key: null,
	keys: [],
	active: null,
	models: [],
	usage: {}
};

let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];
let posted: unknown[] = [];

function open(language = 'zh', exercise: typeof EXERCISE = EXERCISE) {
	ctx = testContext({
		routes: {
			'GET /api/drills/counters': { counters: [] },
			'POST /api/drills/measure-words/words': { words: [], pools: {} },
			'POST /api/drills/collocations/words': { words: [] }
		}
	});
	const ex = parseExercise(exercise) as Exercise;
	vi.mocked(listExercises).mockResolvedValue([ex]);
	vi.mocked(getExercise).mockResolvedValue(ex);
	vi.mocked(listDrafts).mockResolvedValue([]);
	vi.mocked(listPrompts).mockResolvedValue([
		parseCandidate({
			key: 'tatoeba:102',
			source: 'tatoeba',
			text: 'How are you?',
			language: 'en',
			credit: { id: 102, owner: 'cat', translationId: 202, translationOwner: 'dan' }
		}) as Prompt
	]);
	vi.mocked(createExercise).mockImplementation(async (_ws, body) => {
		posted.push(body);
		return { ...ex, id: body.id, promptKey: body.promptKey, answer: body.answer };
	});
	vi.mocked(getAiStatus).mockResolvedValue(AI_STATUS as never);
	const ws = { id: 1, language, name: language, settings: {}, updatedAt: 't' } as Workspace;
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.mocked(loadStudyHistory).mockResolvedValue({
		decks: [],
		cards: [],
		reviews: [],
		merged: 0,
		grammarRuns: [],
		courseEvents: [],
		drillAnswers: []
	} as never);
	vi.spyOn(ctx.session.outbox, 'recordEvent').mockImplementation(async (event) => {
		recorded.push(event);
		return event;
	});
}

const show = (rest: string) => render(PracticePage, { props: { rest }, context: ctx.context });

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	recorded = [];
	posted = [];
	setUrl('/practice');
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
	vi.useRealTimers();
});

describe('translation exercises', () => {
	it('lists the drill with the prompt it struggled with and a way to a new exercise', async () => {
		open();
		show('');
		// The drill's row opens the exercise page (#360 Practice board); its count is the prompts to try again.
		const row = await screen.findByRole('link', { name: /^Translation/ });
		expect(row.getAttribute('href')).toBe('/practice/translation/new');
		expect(row.textContent).toContain('1 new');
	});

	it('sends a translation of a chosen prompt, records the drill answer with the exercise id and opens the exercise', async () => {
		open();
		setUrl('/practice/translation/new');
		show('translation/new');
		await fireEvent.click(await screen.findByRole('radio', { name: 'How are you?' }));
		const field = (await screen.findByLabelText('Your translation')) as HTMLInputElement;
		expect(screen.getByRole('link', { name: /Tatoeba · cat/ })).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Check my translation' }));
		expect(await screen.findByText('Write your translation first.')).toBeTruthy();
		expect(posted).toHaveLength(0);
		await fireEvent.input(field, { target: { value: ' 你好吗？\n' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Check my translation' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		const body = posted[0] as { id: string; promptKey: string; answer: string };
		expect(body.promptKey).toBe('tatoeba:102');
		expect(body.answer).toBe('你好吗？');
		expect(recorded[0].id).toBe(body.id);
		expect(recorded[0].type).toBe('drill.translation');
		expect(recorded[0].payload).toEqual({ item: 'tatoeba:102', mode: 'exercise', grade: 1, exercise: body.id });
		await waitFor(() => expect(goto).toHaveBeenCalledWith(`/practice/translation/${body.id}`));
	});

	it('shows a past exercise: the corrections, the translations, the original and its credit', async () => {
		open();
		show(`translation/${EX_ID}`);
		expect(await screen.findByText('No 是 before an adjective.')).toBeTruthy();
		expect(screen.getByText('1 mistake')).toBeTruthy();
		expect(screen.getByText('我挺好的。')).toBeTruthy();
		expect(screen.getByText('The original sentence:')).toBeTruthy();
		const credit = screen.getByRole('link', { name: /Tatoeba · ann/ });
		expect(credit.getAttribute('href')).toBe('https://tatoeba.org/en/sentences/show/101');
		expect(screen.getByText('Almost right.').getAttribute('lang')).toBe('de');
	});

	it('Russian: the model translations show their stress from the dictionaries, the answer stays as typed (#728)', async () => {
		open('ru', {
			...EXERCISE,
			prompt: { ...EXERCISE.prompt, original: 'Я читаю книгу.' },
			answer: 'Я читаю книга.',
			annotations: [
				{ ...EXERCISE.annotations[0], quote: 'книга', prefix: 'Я читаю ', suffix: '.', correction: 'книгу' }
			],
			translations: ['Я читаю книгу.']
		});
		show(`translation/${EX_ID}`);
		await waitFor(() => {
			const marks = [...document.querySelectorAll('ul.translations .stress-mark')].map((el) => el.textContent);
			expect(marks).toEqual(['а']);
		});
		expect(document.querySelector('p.answer .stress-mark')).toBeNull();
	});

	it("the drill's question is self-graded against the model translations", async () => {
		open();
		show('translation');
		expect(await screen.findByText('I am fine.')).toBeTruthy();
		expect(screen.queryByText('我挺好的。')).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Show translations' }));
		expect(screen.getByText('我挺好的。')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'I had it' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.translation');
		expect(recorded[0].payload).toEqual({ item: 'tatoeba:101', mode: 'recall', grade: 3 });
	});
});
