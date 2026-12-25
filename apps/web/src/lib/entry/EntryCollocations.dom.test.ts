import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Collocations } from './collocations';

const { getEntryCollocations } = vi.hoisted(() => ({ getEntryCollocations: vi.fn() }));
vi.mock('#lib/api/collocations.ts', async (original) => ({
	...(await original<typeof import('#lib/api/collocations.ts')>()),
	getEntryCollocations
}));

import EntryCollocations from './EntryCollocations.svelte';

const phrase = (p: string, partner: string, meaning = '') => ({ phrase: p, partner, reading: '', meaning });

const entscheidung: Collocations = {
	collocations: Array.from({ length: 14 }, (_, i) => phrase(`eine Entscheidung treffen${i}`, `treffen${i}`, `m${i}`)),
	total: 30,
	source: { packId: 'de-collocations', name: 'German words that go together (Wiktionary)', license: 'CC BY-SA 4.0' }
};

function open(options: { user?: null } = {}) {
	const ctx = testContext(options);
	return render(EntryCollocations, { props: { entryId: 7, language: 'de' }, context: ctx.context });
}

beforeEach(() => getEntryCollocations.mockReset());
afterEach(cleanup);

describe('EntryCollocations', () => {
	it('shows the first phrases with the partner in bold, the meaning, the total, the rest behind a button and the credit', async () => {
		getEntryCollocations.mockResolvedValue(entscheidung);
		const view = open();
		const section = await view.findByTestId('collocations');
		expect(view.getByRole('heading', { name: 'Words that go together' })).toBeTruthy();
		expect(view.getAllByRole('listitem')).toHaveLength(12);
		const first = view.getAllByRole('listitem')[0]!;
		expect(first.querySelector('strong')?.textContent).toBe('treffen0');
		expect(first.querySelector('[lang]')?.getAttribute('lang')).toBe('de');
		expect(first.querySelector('.meaning')?.getAttribute('lang')).toBe('en');
		expect(first.textContent).toContain('m0');
		expect(section.textContent).toContain('30');
		expect(section.textContent).toContain('German words that go together (Wiktionary)');
		await fireEvent.click(view.getByRole('button', { name: 'Show 2 more' }));
		expect(view.getAllByRole('listitem')).toHaveLength(14);
		await fireEvent.click(view.getByRole('button', { name: 'Show fewer' }));
		expect(view.getAllByRole('listitem')).toHaveLength(12);
	});

	it('draws nothing without phrases, on a failed request or signed out', async () => {
		getEntryCollocations.mockResolvedValue({ collocations: [], total: 0, source: null });
		let view = open();
		await waitFor(() => expect(getEntryCollocations).toHaveBeenCalledWith(7));
		expect(view.queryByTestId('collocations')).toBeNull();
		cleanup();
		getEntryCollocations.mockRejectedValueOnce(new Error('offline'));
		view = open();
		await waitFor(() => expect(getEntryCollocations).toHaveBeenCalledTimes(2));
		expect(view.queryByTestId('collocations')).toBeNull();
		cleanup();
		view = open({ user: null });
		expect(getEntryCollocations).toHaveBeenCalledTimes(2);
		expect(view.queryByTestId('collocations')).toBeNull();
	});
});
