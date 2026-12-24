// The Korean drills in the Practice area (#209, Korean plan K19): the particle, polite-form and number drills listed for
// a Korean workspace with no cards at all (their items are the drill data's), a question of each (the frame with its
// blank, the verb and tense, the number with its counter), the answer shown after the pick, and the drill.* events
// through the outbox.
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

describe('the Korean drills', () => {
	it('are listed for Korean without any card, and no Romance or Russian drill', async () => {
		open();
		show('');
		const particles = await screen.findByRole('link', { name: /^Particles/ });
		expect(particles.textContent).toContain('이/가, 은/는 or 을/를');
		expect(screen.getByRole('link', { name: /^Polite forms/ }).textContent).toContain('-아요/-어요');
		expect(screen.getByRole('link', { name: /^Korean numbers/ }).textContent).toContain('Sino-Korean');
		expect(screen.queryByRole('link', { name: /^Verb forms/ })).toBeNull();
		expect(screen.queryByRole('link', { name: /^Case endings/ })).toBeNull();
	});

	it('particles: the frame with the noun and a blank, four particles on the noun, the answer in the blank', async () => {
		open();
		show('particles');
		const choices = await screen.findByRole('list', { name: 'Choose the particle' });
		const frame = screen.getByTestId('particle-frame');
		expect(text(frame)).toBe('누가 왔어요? — 친구___ 왔어요.');
		expect(frame.getAttribute('lang')).toBe('ko');
		const buttons = [...choices.querySelectorAll('button')].map((b) => b.textContent?.trim());
		expect([...buttons].sort()).toEqual(['친구가', '친구는', '친구를', '친구이']);
		await fireEvent.click(screen.getByRole('button', { name: '친구이' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.particles');
		expect(recorded[0].payload).toEqual({ item: 'who-came:친구', mode: 'choose', grade: 1, given: '이' });
		expect(text(frame)).toBe('누가 왔어요? — 친구가 왔어요.');
	});

	it('polite forms: the verb, the tense, the forms to choose from', async () => {
		open();
		show('polite-forms');
		const choices = await screen.findByRole('list', { name: 'Choose the form' });
		expect(document.querySelector('.prompt')?.textContent?.trim()).toBe('먹다');
		expect(screen.getByText('Polite present (-아요/-어요)')).toBeTruthy();
		expect(choices.querySelectorAll('button')).toHaveLength(4);
		await fireEvent.click(screen.getByRole('button', { name: '먹어요' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.polite-forms');
		expect(recorded[0].payload).toEqual({ item: '먹다:present', mode: 'choose', grade: 3, given: '먹어요' });
	});

	it('numbers: the number with its counter and its readings', async () => {
		open();
		show('number-readings');
		const choices = await screen.findByRole('list', { name: 'Choose the reading' });
		expect(screen.getByTestId('number-shown').textContent?.trim()).toBe('사과 1개');
		const buttons = [...choices.querySelectorAll('button')].map((b) => b.textContent?.trim());
		expect([...buttons].sort()).toEqual(['일 개', '하나 개', '한 개'].sort());
		await fireEvent.click(screen.getByRole('button', { name: '한 개' }));
		await waitFor(() => expect(recorded).toHaveLength(1));
		expect(recorded[0].type).toBe('drill.number-readings');
		expect(recorded[0].payload).toEqual({ item: '개:1', mode: 'choose', grade: 3, given: '한 개' });
	});
});
