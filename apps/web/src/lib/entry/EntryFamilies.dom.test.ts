import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { WordFamily } from './families';

const { getEntryFamilies } = vi.hoisted(() => ({ getEntryFamilies: vi.fn() }));
vi.mock('#lib/api/families.ts', async (original) => ({
	...(await original<typeof import('#lib/api/families.ts')>()),
	getEntryFamilies
}));

import EntryFamilies from './EntryFamilies.svelte';

const word = (w: string, id: number | null, gloss = '') => ({ word: w, entryId: id, gloss });

const fahren: WordFamily = {
	root: word('fahren', 1, 'to drive'),
	words: Array.from({ length: 10 }, (_, i) => word(`Fahr${i}`, 10 + i, `gloss ${i}`)),
	total: 324,
	source: 'German word families (Wiktionary)',
	license: 'CC BY-SA 4.0'
};

function open(options: { user?: null } = {}) {
	const ctx = testContext(options);
	return render(EntryFamilies, { props: { entryId: 7, language: 'de' }, context: ctx.context });
}

beforeEach(() => getEntryFamilies.mockReset());
afterEach(cleanup);

describe('EntryFamilies', () => {
	it('shows the root, the first words with their meanings as links, the size, the rest behind a button and the credit', async () => {
		getEntryFamilies.mockResolvedValue([fahren]);
		const view = open();
		const section = await view.findByTestId('families');
		expect(view.getByRole('heading', { name: 'Word family' })).toBeTruthy();
		expect(view.getByRole('link', { name: 'fahren' }).getAttribute('href')).toBe('/entry/1');
		expect(section.textContent).toContain('to drive');
		expect(view.getAllByRole('listitem')).toHaveLength(8);
		expect(view.getByRole('link', { name: 'Fahr0' }).getAttribute('href')).toBe('/entry/10');
		expect(view.getByRole('link', { name: 'Fahr0' }).getAttribute('lang')).toBe('de');
		expect(section.textContent).toContain('324 words in this family');
		expect(section.textContent).toContain('Links from German word families (Wiktionary) (CC BY-SA 4.0)');
		await fireEvent.click(view.getByRole('button', { name: 'Show 2 more' }));
		expect(view.getAllByRole('listitem')).toHaveLength(10);
		await fireEvent.click(view.getByRole('button', { name: 'Show fewer' }));
		expect(view.getAllByRole('listitem')).toHaveLength(8);
	});

	it('draws a root without an entry as text and no button when every word is shown', async () => {
		getEntryFamilies.mockResolvedValue([
			{ ...fahren, root: word('Garten', null), words: [word('Gärtner', 3)], total: 2 }
		]);
		const view = open();
		const section = await view.findByTestId('families');
		expect(view.queryByRole('link', { name: 'Garten' })).toBeNull();
		expect(section.textContent).toContain('From Garten');
		expect(view.queryByRole('button')).toBeNull();
	});

	it('draws nothing without a family, on a failed request or signed out', async () => {
		getEntryFamilies.mockResolvedValue([]);
		let view = open();
		await waitFor(() => expect(getEntryFamilies).toHaveBeenCalledWith(7));
		expect(view.queryByTestId('families')).toBeNull();
		cleanup();
		getEntryFamilies.mockRejectedValueOnce(new Error('offline'));
		view = open();
		await waitFor(() => expect(getEntryFamilies).toHaveBeenCalledTimes(2));
		expect(view.queryByTestId('families')).toBeNull();
		cleanup();
		view = open({ user: null });
		expect(getEntryFamilies).toHaveBeenCalledTimes(2);
		expect(view.queryByTestId('families')).toBeNull();
	});
});
