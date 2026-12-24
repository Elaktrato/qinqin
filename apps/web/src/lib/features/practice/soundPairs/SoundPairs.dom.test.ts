// The sound-pair drill in the Practice area: listed for a Korean workspace with no cards (its items are the data's
// contrasts), the word played with no text, a tap answers, then the right word is marked and every word of the set can
// be played; the drill.sound-pairs event goes through the outbox.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('#lib/api/audio.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/audio.ts')>()),
	getEntryAudio: vi.fn(async () => ({ terms: [], syllables: null }))
}));

import type { StudyEventBody, Workspace } from '#lib/api/types.ts';
import { getEntryAudio } from '#lib/api/audio.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { drillAnswersOf } from '#lib/studycore/drills.ts';
import PracticePage from '../PracticePage.svelte';
import { loadSoundPairs } from './data';
import { soundPairItems } from './items';

const NOW = Date.parse('2026-12-24T12:00:00Z');
let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	ctx = testContext({ routes: { 'GET /api/sentences/saved': { sentences: [] } } });
	recorded = [];
	const ws = { id: 1, language: 'ko', name: '한국어', settings: {}, updatedAt: 't' } as Workspace;
	ctx.session.workspaces.set({ list: [ws], current: ws });
	vi.mocked(loadStudyHistory).mockResolvedValue({
		decks: [],
		cards: [],
		reviews: [],
		merged: 0,
		grammarRuns: [],
		courseEvents: [],
		drillAnswers: drillAnswersOf(1, [])
	} as never);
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

describe('the sound-pair drill', () => {
	it('is on the Practice list of a Korean workspace with no cards, one item per contrast', async () => {
		const contrasts = (await loadSoundPairs('ko'))!.contrasts.length;
		show('');
		const link = await screen.findByRole('link', { name: /^Sound pairs/ });
		expect(within(link).getByText(`${contrasts} new`)).toBeTruthy();
	});

	it('plays a word with no text, a tap answers, then the words can be played side by side', async () => {
		const first = soundPairItems((await loadSoundPairs('ko'))!, [])[0].data!;
		const wrong = first.choices.find((w) => w.text !== first.target.text)!;
		show('sound-pairs');
		await screen.findByText('Which word did you hear?');
		const list = screen.getByRole('list', { name: 'Words' });
		expect(within(list).getAllByRole('button')).toHaveLength(first.choices.length);
		// The words are not entries: no recording is asked for.
		expect(getEntryAudio).not.toHaveBeenCalled();
		expect(screen.queryByText('Listen to them side by side:')).toBeNull();
		await fireEvent.click(within(list).getByRole('button', { name: wrong.text }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0]).toMatchObject({
			workspaceId: 1,
			type: 'drill.sound-pairs',
			payload: { mode: 'hear', grade: 1, asked: first.target.text, given: wrong.text }
		});
		expect(screen.getByText(`Not quite: you heard ${first.target.text}.`)).toBeTruthy();
		expect(screen.getByText('Listen to them side by side:')).toBeTruthy();
		// A second tap records nothing.
		const rightButton = within(list)
			.getAllByRole('button')
			.find((b) => b.textContent?.includes(first.target.text));
		expect(rightButton?.getAttribute('aria-label')).toMatch(first.target.text);
		await fireEvent.click(rightButton!);
		expect(recorded).toHaveLength(1);
	});
});
