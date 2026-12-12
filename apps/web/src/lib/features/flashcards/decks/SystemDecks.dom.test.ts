import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(), getSchemeEntries: vi.fn() }));

import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import type { EntryBase, Scheme } from '#lib/api/types.ts';

import SystemDecks from './SystemDecks.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const SCHEMES: Scheme[] = [
	{
		id: 1,
		name: 'HSK words',
		unit: 'word',
		language: 'zh',
		packId: 'hsk-words',
		levels: [
			{ id: 11, ord: 1, name: 'HSK 1' },
			{ id: 12, ord: 2, name: 'HSK 2' },
			{ id: 13, ord: 3, name: 'HSK 3' }
		]
	},
	{
		id: 2,
		name: 'JLPT kanji',
		unit: 'character',
		language: 'ja',
		packId: 'jlpt-kanji',
		levels: [{ id: 21, ord: 1, name: 'N5' }]
	}
];

function entry(id: number): EntryBase {
	return { id, language: 'zh', kind: 'word', written: `w${id}`, readings: [], attrs: {}, radicalId: null };
}

let active = 0;
let maxActive = 0;

beforeEach(() => {
	active = 0;
	maxActive = 0;
	vi.mocked(getSchemes).mockResolvedValue(SCHEMES);
	vi.mocked(getSchemeEntries).mockImplementation(async (_id, level) => {
		active += 1;
		maxActive = Math.max(maxActive, active);
		await new Promise((r) => setTimeout(r, 5));
		active -= 1;
		return level === 'HSK 1'
			? [entry(1), entry(2)]
			: level === 'HSK 2'
				? [entry(3)]
				: [entry(4), entry(5), entry(6)];
	});
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('SystemDecks', () => {
	it('a section per scheme of the workspace language, a row per level counting what is already yours (#360 LevelDecks)', async () => {
		render(SystemDecks, { props: { language: 'zh', ownedEntryIds: new Set([1, 3, 4]) }, context: ctx.context });
		expect(await screen.findByRole('heading', { level: 2, name: 'Levels · HSK words' })).toBeTruthy();
		expect(screen.queryByRole('heading', { name: /JLPT/ })).toBeNull();
		const level1 = await screen.findByRole('link', { name: /^HSK 1/ });
		await waitFor(() => expect(level1.textContent).toContain('2 words · 1 in your decks'));
		await waitFor(() => expect(level1.textContent).toContain('50%'));
		const level2 = screen.getByRole('link', { name: /^HSK 2/ });
		await waitFor(() => expect(level2.textContent).toContain('1 in your decks'));
		expect(level2.querySelector('.value.good')).not.toBeNull();
		const level3 = screen.getByRole('link', { name: /^HSK 3/ });
		await waitFor(() => expect(level3.textContent).toContain('3 words · 1 in your decks'));
		expect(getSchemeEntries).toHaveBeenCalledTimes(3);
		expect(maxActive).toBeLessThanOrEqual(2);
		expect(level1.getAttribute('href')).toBe('/flashcards/system/level/hsk-words/HSK%201');
	});

	it('shows an error for a level that could not load', async () => {
		vi.mocked(getSchemeEntries).mockRejectedValue(new Error('offline'));
		render(SystemDecks, { props: { language: 'zh', ownedEntryIds: new Set<number>() }, context: ctx.context });
		expect((await screen.findAllByText('Could not load')).length).toBeGreaterThan(0);
	});

	it('says so when no level pack is installed for the language', async () => {
		render(SystemDecks, { props: { language: 'ko', ownedEntryIds: new Set<number>() }, context: ctx.context });
		expect(await screen.findByText(/No level decks/)).toBeTruthy();
	});

	it('has no edit controls: the level page adds and studies', async () => {
		render(SystemDecks, { props: { language: 'zh', ownedEntryIds: new Set<number>() }, context: ctx.context });
		await screen.findByRole('link', { name: /^HSK 1/ });
		expect(screen.queryByRole('textbox')).toBeNull();
		expect(screen.queryByRole('button')).toBeNull();
	});
});
