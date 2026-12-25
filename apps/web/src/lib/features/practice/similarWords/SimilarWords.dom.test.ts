// The similar-words drill in the Practice area: listed for a German workspace with no cards (its items are the data's
// groups), a sentence with a gap and its translation, a tap answers, then the sentence is filled in and the group is
// compared side by side; the drill.similar-words event goes through the outbox.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));

import type { StudyEventBody, Workspace } from '#lib/api/types.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { drillAnswersOf } from '#lib/studycore/drills.ts';
import PracticePage from '../PracticePage.svelte';
import { loadSimilarWords } from './data';

const NOW = Date.parse('2026-12-25T12:00:00Z');
let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	ctx = testContext({ routes: { 'GET /api/sentences/saved': { sentences: [] } } });
	recorded = [];
	const ws = { id: 1, language: 'de', name: 'Deutsch', settings: {}, updatedAt: 't' } as Workspace;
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

describe('the similar-words drill', () => {
	it('is on the Practice list of a German workspace with no cards, one item per group', async () => {
		const groups = (await loadSimilarWords('de'))!.groups.length;
		show('');
		const link = await screen.findByRole('link', { name: /^Similar words/ });
		expect(within(link).getByText(`${groups} new`)).toBeTruthy();
	});

	it('asks a sentence with a gap, a tap answers, then shows the filled sentence and the comparison', async () => {
		show('similar-words');
		await screen.findByText('Which word fits?');
		expect(screen.getByText("I don't know where he lives.")).toBeTruthy();
		const list = screen.getByRole('list', { name: 'Words' });
		expect(within(list).getAllByRole('button')).toHaveLength(2);
		expect(screen.queryByText('In a sentence:')).toBeNull();
		await fireEvent.click(within(list).getByRole('button', { name: 'kennen' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0]).toMatchObject({
			workspaceId: 1,
			type: 'drill.similar-words',
			payload: { mode: 'choose', grade: 1, asked: 'wissen', given: 'kennen' }
		});
		expect(screen.getByRole('status').textContent).toMatch('Not quite.');
		expect(screen.getByText('In a sentence:')).toBeTruthy();
		expect(screen.getAllByText('weiß').length).toBeGreaterThan(0);
		expect(screen.getByText(/always takes a direct object/)).toBeTruthy();
		for (const b of within(list).getAllByRole('button')) expect((b as HTMLButtonElement).disabled).toBe(true);
	});
});
