// The hear-the-pitch drill (contract 211) in the Practice area of a Japanese workspace: words sorted by pitch kind
// (deck words first), the word played with no text, a tap on a pattern answers, heiban and odaka count for each other,
// then the word with its pitch line and the pack's credit.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(), getSchemeEntries: vi.fn() }));
vi.mock('#lib/api/pitch.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/pitch.ts')>()),
	getEntriesPitch: vi.fn(),
	getPitchPacks: vi.fn()
}));
vi.mock('#lib/api/audio.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/audio.ts')>()),
	getEntryAudio: vi.fn(async () => ({ terms: [], syllables: null }))
}));

import type { EntryBase, StudyEventBody } from '#lib/api/types.ts';
import { getEntriesPitch, getPitchPacks, type EntryWithPitch } from '#lib/api/pitch.ts';
import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { drillAnswersOf } from '#lib/studycore/drills.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { pattern, type PitchKind } from '#lib/pitch/pitch.ts';
import PracticePage from '../PracticePage.svelte';

const NOW = Date.parse('2026-11-28T12:00:00Z');
let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

function row(id: number, written: string, reading: string, morae: string[], downstep: number): EntryWithPitch {
	const p = pattern(morae.length, downstep)!;
	const base: EntryBase = {
		id,
		language: 'ja',
		kind: 'word',
		written,
		readings: [{ type: 'kana', value: reading, plain: reading, ord: 0 }],
		attrs: {},
		radicalId: null
	};
	return {
		base,
		pitch: [
			{
				reading,
				morae,
				accents: [{ downstep, kind: p.kind as PitchKind, pattern: p.pattern }],
				source: { packId: 'kanjium', name: 'Kanjium', license: 'CC BY-SA 4.0' }
			}
		]
	};
}

// The deck: 橋 (odaka). The level list: 桜 (heiban), 箸 (atamadaka), 橋 again.
const HASHI = row(1, '橋', 'はし', ['は', 'し'], 2);
const LEVEL = [row(2, '桜', 'さくら', ['さ', 'く', 'ら'], 0), row(3, '箸', 'はし', ['は', 'し'], 1), HASHI];

function history() {
	return {
		decks: [],
		cards: [{ entryId: 1, createdAt: '2026-11-01T00:00:00Z' } as StudyCard],
		reviews: [],
		merged: 0,
		grammarRuns: [],
		courseEvents: [],
		drillAnswers: drillAnswersOf(1, [])
	};
}

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	ctx = testContext({
		routes: {
			'POST /api/drills/measure-words/words': { words: [], pools: {} },
			'POST /api/drills/collocations/words': { words: [] },
			'GET /api/drills/counters': { counters: [] },
			'POST /api/drills/conjugation/words': { words: [] }
		}
	});
	recorded = [];
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'ja', name: 'ja', settings: {} } as never });
	vi.mocked(loadStudyHistory).mockResolvedValue(history());
	vi.mocked(getSchemes).mockResolvedValue([
		{
			id: 9,
			name: 'JLPT words',
			unit: 'word',
			language: 'ja',
			packId: 'jlpt-words',
			levels: [{ id: 91, ord: 1, name: 'N5' }]
		}
	]);
	vi.mocked(getSchemeEntries).mockResolvedValue(LEVEL.map((r) => r.base));
	vi.mocked(getPitchPacks).mockResolvedValue([
		{
			packId: 'kanjium',
			name: 'Kanjium',
			version: '1',
			language: 'ja',
			license: 'CC BY-SA 4.0',
			attribution: 'x',
			notice: ''
		}
	]);
	vi.mocked(getEntriesPitch).mockImplementation(async (ids) =>
		[HASHI, ...LEVEL].filter((r, i, all) => ids.includes(r.base.id) && all.indexOf(r) === i)
	);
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

describe('the hear-the-pitch drill', () => {
	it('is on the Practice list of a Japanese workspace with one item per kind that has words', async () => {
		show('');
		const link = await screen.findByRole('link', { name: /^Hear the pitch/ });
		expect(within(link).getByText('3 new')).toBeTruthy();
	});

	it('asks with no text; a tap answers, then the word and its pitch line show', async () => {
		show('hear-pitch');
		expect(await screen.findByText('Question 1 of 3')).toBeTruthy();
		// Kind order: heiban (桜) first, three morae: four patterns; nothing of the word shows.
		expect(document.body.textContent).not.toMatch(/桜|さくら/);
		expect(screen.getByText('Which pitch pattern did you hear? The word has 3 morae.')).toBeTruthy();
		const choices = within(screen.getByRole('list', { name: 'Pitch patterns' })).getAllByRole('button');
		expect(choices).toHaveLength(4);
		await fireEvent.click(screen.getByRole('button', { name: 'atamadaka, drops after mora 1' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0]).toMatchObject({
			workspaceId: 1,
			type: 'drill.hear-pitch',
			payload: { item: 'heiban', mode: 'hear', grade: 1 }
		});
		expect(screen.getByText('Not quite: the word is heiban, no drop.')).toBeTruthy();
		expect(screen.getByText('桜', { selector: '.written' })).toBeTruthy();
		expect(screen.getByTestId('pitch-lines')).toBeTruthy();
		expect(screen.getByText('Pitch accent from Kanjium (CC BY-SA 4.0)')).toBeTruthy();
		expect(document.querySelector('[data-right="true"]')?.getAttribute('data-downstep')).toBe('0');
		// A second tap records nothing.
		await fireEvent.click(screen.getByRole('button', { name: 'heiban, no drop' }));
		expect(recorded).toHaveLength(1);
	});

	it('counts heiban for an odaka word, and says why', async () => {
		show('hear-pitch');
		await screen.findByText('Question 1 of 3');
		await fireEvent.click(screen.getByRole('button', { name: 'heiban, no drop' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		await screen.findByText('Question 2 of 3');
		await fireEvent.click(screen.getByRole('button', { name: 'atamadaka, drops after mora 1' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		await screen.findByText('Question 3 of 3');
		// 橋 (odaka), from the deck.
		await fireEvent.click(screen.getByRole('button', { name: 'heiban, no drop' }));
		await waitFor(() => expect(recorded).toHaveLength(3));
		expect(recorded.map((e) => e.payload)).toMatchObject([
			{ item: 'heiban', grade: 3 },
			{ item: 'atamadaka', grade: 3 },
			{ item: 'odaka', grade: 3 }
		]);
		expect(screen.getByText(/^Counts as right: alone, heiban and odaka sound the same/)).toBeTruthy();
		expect(screen.getByText('橋', { selector: '.written' })).toBeTruthy();
	});

	it('has no items and asks about no word without a Japanese pitch pack', async () => {
		vi.mocked(getPitchPacks).mockResolvedValue([]);
		show('');
		const link = await screen.findByRole('link', { name: /^Hear the pitch/ });
		expect(within(link).queryByText('3 new')).toBeNull();
		expect(getEntriesPitch).not.toHaveBeenCalled();
	});
});
