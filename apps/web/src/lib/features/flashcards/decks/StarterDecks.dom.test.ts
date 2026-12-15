import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/frequency.ts', () => ({ getFrequencyPacks: vi.fn(), getStarterEntries: vi.fn() }));

import { getFrequencyPacks, getStarterEntries } from '#lib/api/frequency.ts';
import StarterDecks from './StarterDecks.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const jiten = {
	id: 3,
	packId: 'jiten-frequency',
	name: 'Jiten frequency list',
	version: '1',
	language: 'ja',
	license: 'CC BY-SA 4.0',
	attribution: 'Jiten'
};
const entry = (id: number) => ({
	id,
	language: 'ja',
	kind: 'word',
	written: `w${id}`,
	readings: [],
	attrs: {},
	radicalId: null,
	rank: id
});

beforeEach(() => {
	vi.mocked(getFrequencyPacks).mockResolvedValue([jiten]);
	vi.mocked(getStarterEntries).mockResolvedValue({
		packId: 'jiten-frequency',
		name: 'Jiten frequency list',
		size: 2000,
		entries: [1, 2, 3, 4, 5].map(entry)
	});
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('StarterDecks', () => {
	it('without a pack for the language: the hint, no section', async () => {
		render(StarterDecks, { props: { language: 'zh', ownedEntryIds: new Set<number>() }, context: ctx.context });
		await screen.findByText(
			'No frequency list is installed for Chinese. An administrator can add one in Settings, Data; see Data and licences.'
		);
		expect(screen.queryByRole('heading', { name: /Starter decks/ })).toBeNull();
	});

	it('a section per pack with its licence line, a row per size loaded once (#360 LevelDecks)', async () => {
		render(StarterDecks, { props: { language: 'ja', ownedEntryIds: new Set([2]) }, context: ctx.context });
		expect(
			await screen.findByRole('heading', { level: 2, name: 'Starter decks · Jiten frequency list' })
		).toBeTruthy();
		expect(screen.getByText('From Jiten frequency list · CC BY-SA 4.0')).toBeTruthy();
		const links = screen.getAllByRole('link', { name: /^Top / });
		expect(links.map((a) => a.querySelector('.label')?.textContent)).toEqual(['Top 500', 'Top 1000', 'Top 2000']);
		expect(links[0].getAttribute('href')).toBe('/flashcards/system/frequency/jiten-frequency/500');
		await waitFor(() => expect(screen.getAllByText('5 words · 1 in your decks')).toHaveLength(3));
		expect(getStarterEntries).toHaveBeenCalledTimes(1);
		expect(getStarterEntries).toHaveBeenCalledWith(3, 2000);
		expect(screen.queryByRole('button')).toBeNull();
	});
});
