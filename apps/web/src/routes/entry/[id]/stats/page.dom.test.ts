// The character stats page (#399, CharStats board): the ring, the counts, memory over time, the score per card kind
// and the words that carry the character; an empty state for a character never studied.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { CharStats } from '#lib/entry/charStats.ts';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('#lib/api/entries.ts', () => ({ getEntry: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (orig) => ({
	...(await orig<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(async () => ({ cards: [], reviews: [] }))
}));
vi.mock('#lib/studycore/readModel.ts', async (orig) => ({
	...(await orig<typeof import('#lib/studycore/readModel.ts')>()),
	activeWeights: vi.fn(() => [])
}));
vi.mock('#lib/studycore/currentContext.ts', async (orig) => ({
	...(await orig<typeof import('#lib/studycore/currentContext.ts')>()),
	contextForData: vi.fn(() => ({ clock: {} }))
}));
vi.mock('#lib/entry/charStats.ts', () => ({ charStats: vi.fn() }));

import { getEntry } from '#lib/api/entries.ts';
import { charStats } from '#lib/entry/charStats.ts';
import { page } from '#lib/testing/appState.svelte.ts';
import Page from './+page.svelte';

let ctx: TestContext = testContext();

const studied: CharStats = {
	studied: true,
	score: 86,
	stage: 'mature',
	firstSeen: '2026-03-02T10:00:00Z',
	nextDue: '2026-12-20T10:00:00Z',
	reviews: 42,
	lapses: 3,
	correct: 93,
	timeMs: 754_000,
	memory: [
		{ ts: '2026-03-02T10:00:00Z', value: 20, lapse: false },
		{ ts: '2026-04-02T10:00:00Z', value: 15, lapse: true },
		{ ts: '2026-11-02T10:00:00Z', value: 86, lapse: false }
	],
	byKind: [
		{ kind: 'vocab', value: 90, stage: 'mature' },
		{ kind: 'writing', value: 100, stage: 'mastered' }
	],
	words: [{ entryId: 9, written: '故乡', value: 88, stage: 'mature' }]
};

beforeEach(() => {
	ctx = testContext();
	(page as unknown as { params: Record<string, string> }).params = { id: '5' };
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'zh' } as never });
	vi.mocked(getEntry).mockResolvedValue({ id: 5, language: 'zh', kind: 'character', written: '故' } as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('the character stats page', () => {
	it('names the character, shows the ring and the counts, and links back to the entry', async () => {
		vi.mocked(charStats).mockReturnValue(studied);
		render(Page, { context: ctx.context });
		expect(await screen.findByRole('heading', { level: 1, name: 'Stats for 故' })).toBeTruthy();
		expect(screen.getByRole('img', { name: /Mastery 86 percent, Mature/ })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back to 故' }).getAttribute('href')).toBe('/entry/5');
		expect(screen.getByText('42')).toBeTruthy();
		expect(screen.getByText('93%')).toBeTruthy();
		expect(vi.mocked(charStats)).toHaveBeenCalledWith(
			'故',
			expect.anything(),
			expect.any(Date),
			[],
			expect.anything()
		);
	});

	it('draws memory over time as one named image, the kinds and the words as meter rows', async () => {
		vi.mocked(charStats).mockReturnValue(studied);
		render(Page, { context: ctx.context });
		expect(
			await screen.findByRole('img', { name: 'Memory over 3 reviews: from 20% to 86%; 1 lapse' })
		).toBeTruthy();
		const kinds = screen.getByRole('heading', { name: 'By card kind' }).closest('section')!;
		expect(within(kinds).getByText('Vocab')).toBeTruthy();
		expect(within(kinds).getByText('100% · Mastered')).toBeTruthy();
		const words = screen.getByRole('heading', { name: 'Words with 故' }).closest('section')!;
		expect(within(words).getByRole('link', { name: /故乡/ }).getAttribute('href')).toBe('/entry/9');
	});

	it('a character never studied says so, with a way back to the entry', async () => {
		vi.mocked(charStats).mockReturnValue({
			...studied,
			studied: false,
			reviews: 0,
			memory: [],
			byKind: [],
			words: []
		});
		render(Page, { context: ctx.context });
		expect(await screen.findByText('You have not studied 故 yet')).toBeTruthy();
		expect(screen.queryByRole('heading', { name: 'By card kind' })).toBeNull();
	});

	it('an entry that is not a character is not found', async () => {
		vi.mocked(getEntry).mockResolvedValue({ id: 5, language: 'zh', kind: 'word', written: '故乡' } as never);
		render(Page, { context: ctx.context });
		expect(await screen.findByText('No stats for this entry')).toBeTruthy();
	});
});
