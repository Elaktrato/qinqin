// The sentence dictation drill in the Practice area: a round over the saved sentences, the check that marks each
// word, the grade it records, and the missed words' cards brought forward (docs/contracts/dictation/).
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('#lib/studycore/commands/sooner.ts', () => ({ soonerCards: vi.fn(async () => 2) }));
vi.mock('./api', () => ({ listDictationSentences: vi.fn() }));
vi.mock('#lib/api/segment.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/segment.ts')>()),
	segmentWithReadings: vi.fn()
}));

import type { StudyEventBody } from '#lib/api/types.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { soonerCards } from '#lib/studycore/commands/sooner.ts';
import { segmentWithReadings } from '#lib/api/segment.ts';
import type { SegmentMatch } from '#lib/api/types.ts';
import { listDictationSentences } from './api';
import PracticePage from '../PracticePage.svelte';

const NOW = Date.parse('2026-12-17T06:00:00Z');
let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

const match = (surface: string, start: number, id: number) => ({
	surface,
	start,
	end: start + Array.from(surface).length,
	lemma: surface,
	reason: '',
	entries: [{ id, kind: 'word' }]
});

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	ctx = testContext({
		routes: {
			'POST /api/drills/measure-words/words': { words: [], pools: {} },
			'POST /api/drills/collocations/words': { words: [] }
		}
	});
	vi.mocked(listDictationSentences).mockResolvedValue([
		{
			id: 41,
			entryIds: [2],
			text: '我喜欢猫。',
			translation: 'I like cats.',
			source: { kind: 'book', bookId: 7, title: 'Cats', chapter: 0, paragraph: 0, start: 0, end: 2 }
		}
	]);
	vi.mocked(segmentWithReadings).mockResolvedValue([
		match('我', 0, 1),
		match('喜欢', 1, 2),
		match('猫', 3, 3)
	] as SegmentMatch[]);
	vi.mocked(soonerCards).mockClear();
	recorded = [];
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh', settings: {} } as never });
	vi.mocked(loadStudyHistory).mockResolvedValue({
		decks: [],
		cards: [],
		reviews: [],
		merged: 0,
		grammarRuns: [],
		courseEvents: [],
		drillAnswers: []
	} as never);
	// The server's natural voice speaks Chinese; the player is a stub that makes no sound.
	vi.spyOn(ctx.session.naturalVoice, 'usable').mockReturnValue(true);
	vi.spyOn(ctx.session.player, 'speak').mockReturnValue(false);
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
const field = () => screen.getByLabelText('What you heard') as HTMLInputElement;

describe('sentence dictation', () => {
	it('is on the Practice list with its saved sentences', async () => {
		show('');
		expect(await screen.findByRole('link', { name: /^Sentence dictation/ })).toBeTruthy();
	});

	it('marks a missed word, records Again and brings its cards forward', async () => {
		show('sentence-dictation');
		expect(await screen.findByText('Question 1 of 1')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Slower' })).toBeTruthy();
		await fireEvent.input(field(), { target: { value: '我喜猫' } });
		await fireEvent.keyDown(field(), { key: 'Enter' });
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0]).toMatchObject({
			workspaceId: 1,
			type: 'drill.sentence-dictation',
			payload: { item: '41', mode: 'type', grade: 1 }
		});
		const missed = document.querySelector('[data-heard="false"]');
		expect(missed?.textContent).toBe('喜欢 (missed)');
		expect(screen.getByText('Also typed: 喜')).toBeTruthy();
		expect(screen.getByText('I like cats.')).toBeTruthy();
		expect(screen.getByText('From Cats')).toBeTruthy();
		expect(vi.mocked(soonerCards)).toHaveBeenCalledWith(
			ctx.session.study,
			ctx.session.zone,
			1,
			[2],
			new Date(NOW).toISOString()
		);
		await waitFor(() =>
			expect(screen.getByRole('status').textContent).toContain(
				'2 of 3 words right. 2 cards come up sooner in your reviews.'
			)
		);
		expect(field().readOnly).toBe(true);
	});

	it('records Good when every word is typed, whatever the punctuation', async () => {
		show('sentence-dictation');
		await screen.findByText('Question 1 of 1');
		await fireEvent.input(field(), { target: { value: '我 喜欢 猫！' } });
		await fireEvent.keyDown(field(), { key: 'Enter' });
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0]).toMatchObject({ payload: { item: '41', mode: 'type', grade: 3 } });
		expect(screen.getByRole('status').textContent).toContain('Every word right.');
		expect(vi.mocked(soonerCards)).not.toHaveBeenCalled();
	});

	it('asks for an answer before checking an empty field, and records nothing', async () => {
		show('sentence-dictation');
		await screen.findByText('Question 1 of 1');
		await fireEvent.keyDown(field(), { key: 'Enter' });
		expect(await screen.findByText('Type what you hear first.')).toBeTruthy();
		expect(recorded).toHaveLength(0);
		expect(vi.mocked(soonerCards)).not.toHaveBeenCalled();
	});

	it('without any voice says so and asks nothing', async () => {
		vi.spyOn(ctx.session.naturalVoice, 'usable').mockReturnValue(false);
		show('sentence-dictation');
		await screen.findByText('Question 1 of 1');
		expect(screen.getByText(/No voice can read this sentence here/)).toBeTruthy();
		expect(screen.queryByLabelText('What you heard')).toBeNull();
		expect(screen.queryByRole('button', { name: 'Check' })).toBeNull();
	});
});
