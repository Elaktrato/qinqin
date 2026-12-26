import { setAi, testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { JournalEntry } from './types';

vi.mock('$app/navigation', () => ({ goto: vi.fn(async () => {}) }));
import { goto } from '$app/navigation';
vi.mock('$app/state', () => ({ page: { url: new URL('http://localhost/journal') } }));
vi.mock('./api', () => ({
	getCapabilities: vi.fn(async () => ({
		ai: { available: true, banner: null },
		ocr: { available: false, languageReady: false, language: '' }
	})),
	photoObjectUrl: vi.fn(async () => 'blob:x')
}));
vi.mock('./store', () => ({
	listEntries: vi.fn(),
	getReview: vi.fn(async () => null),
	getSuggestions: vi.fn(async () => null),
	getJournalSettings: vi.fn(async () => ({ guidance: '', explanationLanguage: 'de' }))
}));
vi.mock('./conversation/conversations', async (importOriginal) => ({
	...(await importOriginal<typeof import('./conversation/conversations')>()),
	listConversations: vi.fn(async () => [])
}));
vi.mock('./photoDraftStore', () => ({ loadDraft: vi.fn(() => null), clearDraft: vi.fn() }));

import JournalPage from './JournalPage.svelte';

import { listEntries } from './store';
import { listConversations } from './conversation/conversations';
import source from './JournalPage.svelte?raw';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	setAi(ctx.session);
});

const entry: JournalEntry = {
	id: 'a',
	date: '2026-11-16',
	title: '週末',
	text: 'text',
	source: 'typed',
	createdAt: '2026-11-16T10:00:00Z',
	updatedAt: '2026-11-16T10:00:00Z'
};

beforeEach(() => {
	vi.mocked(listEntries).mockResolvedValue([entry]);
	vi.mocked(goto).mockClear();
	vi.mocked(listConversations).mockResolvedValue([]);
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'zh', name: 'Chinese' } as never],
		current: { id: 1, language: 'zh', name: 'Chinese' } as never
	});
});
afterEach(cleanup);

describe('JournalPage in three columns (#103)', () => {
	it('the list view shows the entries column, the empty page and the ideas margin', async () => {
		render(JournalPage, { props: { rest: '' }, context: ctx.context });
		expect((await screen.findAllByRole('link', { name: "Write today's entry" })).length).toBeGreaterThan(0);
		expect(screen.getByText('Pick an entry or start a new one.')).toBeTruthy();
		expect(screen.getByRole('complementary', { name: 'Margin' })).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'Ideas for today' })).toBeTruthy();
		expect(document.querySelector('.journal-grid.list')?.children).toHaveLength(3);
	});

	it('without an AI key there are no ideas and no Talk it through while no conversation was started', async () => {
		setAi(ctx.session, false);
		render(JournalPage, { props: { rest: '' }, context: ctx.context });
		expect((await screen.findAllByRole('link', { name: "Write today's entry" })).length).toBeGreaterThan(0);
		expect(screen.queryByRole('heading', { name: 'Ideas for today' })).toBeNull();
		expect(screen.queryByRole('link', { name: /Talk it through/ })).toBeNull();
	});

	it('without an AI key the talk address stays and lists the conversations from before, with no start form', async () => {
		vi.mocked(listConversations).mockResolvedValue([
			{ id: 'c1', topic: '周末', level: 'beginner', messageCount: 2, createdAt: '', updatedAt: '' }
		]);
		ctx.session.features.set({ list: [{ id: 'ai', enabled: true }], status: 'ready' });
		setAi(ctx.session, false);
		render(JournalPage, { props: { rest: 'talk' }, context: ctx.context });
		expect((await screen.findByRole('link', { name: /周末/ })).getAttribute('href')).toBe('/journal/talk/c1');
		expect(screen.queryByRole('button', { name: 'Start' })).toBeNull();
		expect(goto).not.toHaveBeenCalled();
	});

	it('the grid is entries + page + margin at 1000, page + margin from 720 and one column below', () => {
		expect(source).toMatch(
			/@media \(min-width: 62\.5rem\)[\s\S]*grid-template-columns: 16rem minmax\(0, 1fr\) 16rem[\s\S]*\.journal-grid\.list \.empty-page \{\s*display: grid/
		);
		expect(source).toMatch(/@media \(min-width: 45rem\)[\s\S]*grid-template-columns: 13rem minmax\(0, 1fr\)/);
		expect(source).toMatch(/@media \(max-width: 44.99rem\)[\s\S]*\.journal-grid\.list \.empty-page/);
	});
});
