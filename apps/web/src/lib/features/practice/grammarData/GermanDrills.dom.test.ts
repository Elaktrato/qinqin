// The German drills of the project's own data in the Practice area: the adjective-ending, separable-verb and
// word-order drills listed for a German workspace with no cards at all, a question of each, the answer shown after the
// pick, and the drill.* events through the outbox. (Cases and plurals read the learner's nouns: items.test.ts.)
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));

import type { StudyEventBody, Workspace } from '#lib/api/types.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { drillAnswersOf } from '#lib/studycore/drills.ts';
import PracticePage from '../PracticePage.svelte';

const NOW = Date.parse('2026-12-23T12:00:00Z');

let ctx: TestContext = testContext();
let recorded: StudyEventBody[] = [];

function open() {
	ctx = testContext({ routes: { 'GET /api/sentences/saved': { sentences: [] } } });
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
}

const show = (rest: string) => render(PracticePage, { props: { rest }, context: ctx.context });
const text = (el: Element | null) => el?.textContent?.replace(/\s+/gu, ' ').trim();

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['Date'] });
	vi.setSystemTime(NOW);
	recorded = [];
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
	vi.useRealTimers();
});

describe('the German drills', () => {
	it('are listed for German without any card', async () => {
		open();
		show('');
		expect((await screen.findByRole('link', { name: /^Adjective endings/ })).textContent).toContain('-em');
		expect(screen.getByRole('link', { name: /^Separable verbs/ }).textContent).toContain('verstehen');
		expect(screen.getByRole('link', { name: /^Word order/ }).textContent).toContain('weil');
		expect(screen.queryByRole('link', { name: /^Particles/ })).toBeNull();
	});

	it('adjective endings: the noun and adjective, the sentence with a gap, five forms', async () => {
		open();
		show('adjective-endings');
		const choices = await screen.findByRole('list', { name: 'Choose the form' });
		const frame = screen.getByTestId('adjective-frame');
		expect(frame.getAttribute('lang')).toBe('de');
		expect(text(frame)).toMatch(/^Das ist der ___ \S+\.$/u);
		const buttons = [...choices.querySelectorAll('button')].map((b) => b.textContent?.trim() ?? '');
		expect(buttons).toHaveLength(5);
		const right = buttons.find((b) => b.endsWith('e') && !b.endsWith('ee'))!;
		await fireEvent.click(screen.getByRole('button', { name: right }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.adjective-endings');
		expect(recorded[0].payload).toEqual({ item: 'definite:nominative:m', mode: 'choose', grade: 3, given: right });
		expect(text(frame)).toContain(`der ${right} `);
	});

	it('separable verbs: the verb with its meaning and three sentences', async () => {
		open();
		show('separable-verbs');
		const choices = await screen.findByRole('list', { name: 'Choose the right sentence' });
		expect(document.querySelector('.prompt')?.textContent?.trim()).toBe('anrufen');
		expect(screen.getByText('to call (on the phone)')).toBeTruthy();
		expect(choices.querySelectorAll('button')).toHaveLength(3);
		await fireEvent.click(screen.getByRole('button', { name: 'Ich anrufe dich morgen.' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.separable-verbs');
		expect(recorded[0].payload).toEqual({
			item: 'anrufen:present',
			mode: 'choose',
			grade: 1,
			given: 'Ich anrufe dich morgen.'
		});
	});

	it('word order: the translation, the first block in place, the blocks tapped in order', async () => {
		open();
		show('word-order');
		const pool = await screen.findByRole('group', { name: 'Blocks to place' });
		expect(screen.getByText("Today I'm going to the cinema.")).toBeTruthy();
		const sentence = screen.getByRole('group', { name: 'Your sentence' });
		expect(text(sentence)).toBe('Heute');
		for (const block of ['gehe', 'ich', 'ins Kino']) {
			const button = [...pool.querySelectorAll('button')].find((b) => b.textContent?.trim() === block)!;
			await fireEvent.click(button);
		}
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.word-order');
		expect(recorded[0].payload).toEqual({
			item: 'heute-kino',
			mode: 'order',
			grade: 3,
			given: 'gehe ich ins Kino'
		});
		expect(screen.getByRole('status').textContent).toBe('Right');
		expect(screen.getByText('Heute gehe ich ins Kino.')).toBeTruthy();
	});
});
