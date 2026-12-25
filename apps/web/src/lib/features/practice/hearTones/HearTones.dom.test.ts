// The hear-the-tones drill (contract 211) in the Practice area of a Chinese workspace: the word is played with no
// characters until it is answered; its answers are its own events (mode hear), its words the tone pairs'.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(), getSchemeEntries: vi.fn() }));
vi.mock('#lib/api/entryBases.ts', () => ({ loadEntryBases: vi.fn() }));
vi.mock('#lib/api/audio.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/audio.ts')>()),
	getEntryAudio: vi.fn(async () => ({ terms: [], syllables: null }))
}));

import type { EntryBase, StudyEventBody } from '#lib/api/types.ts';
import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import { loadEntryBases } from '#lib/api/entryBases.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { drillAnswersOf } from '#lib/studycore/drills.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import PracticePage from '../PracticePage.svelte';

const NOW = Date.parse('2026-11-28T12:00:00Z');
let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

const base = (id: number, written: string, pinyin: string): EntryBase => ({
	id,
	language: 'zh',
	kind: 'word',
	written,
	readings: [{ type: 'pinyin', value: pinyin, plain: '', ord: 0 }],
	attrs: {},
	radicalId: null
});
// Level 1 of the word list: 你好 (3-3), 学习 (2-2), 中国 (1-2), 不是 (4-4).
const LEVEL = [
	base(1, '你好', 'nǐ hǎo'),
	base(2, '学习', 'xué xí'),
	base(3, '中国', 'zhōng guó'),
	base(4, '不是', 'bù shì')
];

function answer(n: number, item: string, grade: number, minutesAgo: number): StudyEvent {
	return {
		id: `01KB0000000000000000000${String(n).padStart(3, '0')}`,
		workspaceId: 1,
		device: 'web',
		ts: new Date(NOW - minutesAgo * 60_000).toISOString(),
		type: 'drill.tone-pairs',
		payload: { item, mode: 'mark', grade }
	};
}

function history(events: StudyEvent[] = []) {
	return {
		decks: [],
		cards: [],
		reviews: [],
		merged: 0,
		grammarRuns: [],
		courseEvents: [],
		drillAnswers: drillAnswersOf(1, events)
	};
}

function workspace(settings: Record<string, unknown> = {}): void {
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh', settings } as never });
}

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	// The measure-word drill (#179) applies to Chinese, the counter drills to Japanese: nothing to count here.
	ctx = testContext({
		routes: {
			'POST /api/drills/measure-words/words': { words: [], pools: {} },
			'POST /api/drills/collocations/words': { words: [] },
			'GET /api/drills/counters': { counters: [] },
			'POST /api/drills/conjugation/words': { words: [] }
		}
	});
	recorded = [];
	workspace();
	vi.mocked(loadStudyHistory).mockResolvedValue(history());
	vi.mocked(loadEntryBases).mockResolvedValue(new Map());
	vi.mocked(getSchemes).mockResolvedValue([
		{
			id: 9,
			name: 'HSK words',
			unit: 'word',
			language: 'zh',
			packId: 'hsk-words',
			levels: [{ id: 91, ord: 1, name: 'HSK 1' }]
		}
	]);
	vi.mocked(getSchemeEntries).mockResolvedValue(LEVEL);
	vi.spyOn(ctx.session.outbox, 'recordEvent').mockImplementation(async (event) => {
		recorded.push(event);
		return event;
	});
});

afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
	vi.useRealTimers();
});

const show = (rest: string) => render(PracticePage, { props: { rest }, context: ctx.context });
const field = () => screen.getByLabelText('Tones') as HTMLInputElement;

describe('a hear-the-tones round', () => {
	it('is on the Practice list beside the tone pairs', async () => {
		show('');
		const link = await screen.findByRole('link', { name: /^Hear the tones/ });
		expect(within(link).getByText('4 new')).toBeTruthy();
	});

	it('hides the word until the answer is in, then records a hear answer and shows it', async () => {
		show('hear-tones');
		expect(await screen.findByText('Question 1 of 4')).toBeTruthy();
		// Grid order: 1-2 中国 first, but nothing of it shows.
		expect(document.body.textContent).not.toMatch(/中国|zhōng/);
		expect(screen.getByText('Syllable 1')).toBeTruthy();
		expect(
			screen.getByText(
				'Which tones did you hear? Type them (1 to 4, and 0 or 5 for the neutral tone), or choose them below.'
			)
		).toBeTruthy();
		await fireEvent.input(field(), { target: { value: '1 2' } });
		await fireEvent.keyDown(field(), { key: 'Enter' });
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0]).toMatchObject({
			workspaceId: 1,
			type: 'drill.hear-tones',
			payload: { item: '1-2', mode: 'hear', grade: 3 }
		});
		expect(screen.getByText('中国', { selector: '.written' })).toBeTruthy();
		expect(screen.queryByText('Syllable 1')).toBeNull();

		await fireEvent.keyDown(field(), { key: 'Enter' });
		expect(await screen.findByText('Question 2 of 4')).toBeTruthy();
		expect(document.body.textContent).not.toMatch(/学习/);
	});

	it('counts its answers apart from the tone pairs: a tone-pair answer does not move its word', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history([answer(1, '1-2', 3, 60)]));
		show('hear-tones');
		await screen.findByText('Question 1 of 4');
		await fireEvent.input(field(), { target: { value: '4 4' } });
		await fireEvent.keyDown(field(), { key: 'Enter' });
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].payload).toMatchObject({ item: '1-2', mode: 'hear', grade: 1 });
		expect(screen.getByText('Not quite: the tones are 1-2.')).toBeTruthy();
	});
});
