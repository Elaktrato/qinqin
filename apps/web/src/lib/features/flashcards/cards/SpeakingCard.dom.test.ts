import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import type { FlowItem } from '../session/cardFlow';
import type { HintPlan } from '../face/hints';
import { createAnalyser } from '#lib/speaking/worker.ts';
import { fakeMicrophone, type FakeTake } from '#lib/testing/fakeMicrophone.ts';
import { concat, hz, silence, tone } from '#lib/testing/speechSignals.ts';

import SpeakingCard from './SpeakingCard.svelte';
import CardHarness from '../face/testing/CardHarness.svelte';

const RATE = 16000;
const take = concat(
	silence(RATE, 0.1),
	tone({ sampleRate: RATE, seconds: 0.3, f0: (t) => hz(200, 4 - (8 * t) / 0.3), amplitude: 0.5 }),
	silence(RATE, 0.07),
	tone({ sampleRate: RATE, seconds: 0.3, f0: () => hz(200, 4), amplitude: 0.5 }),
	silence(RATE, 0.1)
);

function entry(over: Partial<Entry> = {}): Entry {
	return {
		id: 3,
		language: 'zh',
		kind: 'word',
		written: '故乡',
		readings: [{ type: 'pinyin', value: 'gù xiāng', plain: 'guxiang', ord: 0 }],
		badges: [],
		variants: [],
		sentences: [],
		forms: [],
		senses: [
			{
				dictionaryId: 1,
				dictionaryName: 'CC-CEDICT',
				packId: 'c',
				license: 'x',
				attribution: 'x',
				gloss: 'hometown'
			}
		],
		...over
	} as Entry;
}

const card: FlowItem = {
	cardId: 'c-speaking-3',
	kind: 'speaking',
	entryId: 3,
	virtual: false,
	card: { id: 'c-speaking-3', kind: 'speaking', entryId: 3, deckIds: ['general'], createdAt: '2026-12-05T00:00:00Z' }
};
// The speaking card's default plan: the reading on the front from the start (cards/hints.json).
const HINTS: HintPlan = { always: ['reading'], onRequest: [] };

afterEach(cleanup);

function setup(over: Record<string, unknown> = {}, mic: FakeTake = { samples: take, sampleRate: RATE }) {
	const onDone = vi.fn();
	const onPlay = vi.fn();
	const onTake = vi.fn();
	render(CardHarness, {
		card: SpeakingCard,
		kindLabel: 'Say it',
		cardProps: {
			item: card,
			entry: entry(),
			revealed: false,
			onDone,
			sound: 'voice',
			onPlay,
			onTake,
			microphone: (onState: never) => fakeMicrophone(mic, onState),
			analyser: createAnalyser({ makeWorker: () => null }),
			playTake: vi.fn(),
			...over
		},
		hintPlan: HINTS
	});
	return { onDone, onPlay, onTake };
}

describe('SpeakingCard (#136, CardSpeaking)', () => {
	it('shows the word and its reading on a labelled front, and the meaning only once done', () => {
		setup();
		expect(screen.getByRole('region', { name: 'The word to say' })).toBeTruthy();
		expect(screen.getByText('故乡')).toBeTruthy();
		expect(screen.getByText('gù xiāng')).toBeTruthy();
		expect(screen.queryByText('hometown')).toBeNull();
		cleanup();
		setup({ revealed: true });
		expect(screen.getByText('hometown')).toBeTruthy();
	});

	it('a take ends the card self-graded and hands the take over', async () => {
		const { onDone, onTake } = setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		await waitFor(() => expect(onDone).toHaveBeenCalledWith({ suggested: null, meta: {} }));
		expect(onTake).toHaveBeenCalledTimes(1);
	});

	it('Grade without recording is the primary, so no microphone never blocks the card', async () => {
		const { onDone } = setup({}, { problem: 'unavailable' });
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		expect(screen.getByText('No microphone was found.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Grade without recording' }));
		expect(onDone).toHaveBeenCalledWith({ suggested: null, meta: {} });
	});

	it('plays the model with the session player; with no model it still records', async () => {
		const { onPlay } = setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Play the model' }));
		expect(onPlay).toHaveBeenCalledTimes(1);
		cleanup();
		const none = setup({ sound: 'none' });
		expect((screen.getByRole('button', { name: 'Play the model' }) as HTMLButtonElement).disabled).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		await waitFor(() => expect(none.onDone).toHaveBeenCalled());
	});

	it('with pinyin hidden, the reading is not on the front (the derived romanisation hint)', () => {
		// The plan decides (session: hintsForEntry): with no reading kind on view, no pinyin until asked.
		render(CardHarness, {
			card: SpeakingCard,
			kindLabel: 'Say it',
			cardProps: {
				item: card,
				entry: entry(),
				revealed: false,
				onDone: vi.fn(),
				sound: 'voice',
				onPlay: vi.fn()
			},
			hintPlan: { always: [], onRequest: ['romanisation'] }
		});
		expect(screen.queryByText('gù xiāng')).toBeNull();
		expect(screen.getByRole('button', { name: 'Hint' })).toBeTruthy();
	});
});
