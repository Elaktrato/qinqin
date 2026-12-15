import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { testContext } from '#lib/testing/context.ts';
import LeechSettings from './LeechSettings.svelte';
import { thresholdChoices } from './leechForm';

afterEach(cleanup);

function setup(row: unknown, opts: { failLoad?: boolean; failSave?: boolean } = {}) {
	let stored = row;
	const load = vi.fn(async () => {
		if (opts.failLoad) throw new TypeError('offline');
		return stored;
	});
	const save = vi.fn(async (next: Record<string, unknown>) => {
		if (opts.failSave) throw new Error('nope');
		stored = next;
	});
	const ctx = testContext({ user: { id: 1 } });
	render(LeechSettings, { context: ctx.context, props: { load, save } });
	return { load, save, stored: () => stored };
}

describe('Settings → Study → Leeches (#66)', () => {
	it('shows the default (8 lapses, tag) without a row and links to the leeches', async () => {
		setup(null);
		const threshold = (await screen.findByLabelText('A card is a leech after')) as HTMLSelectElement;
		expect(threshold.value).toBe('8');
		expect((screen.getByLabelText('When a card becomes a leech') as HTMLSelectElement).value).toBe('tag');
		expect(screen.getByRole('link', { name: 'Show leeches' }).getAttribute('href')).toBe(
			'/flashcards/cards?leech=1'
		);
	});

	it('saves a change on the row read fresh, keeping its other members', async () => {
		const h = setup({ version: 1, threshold: 8, action: 'tag', later: 1 });
		const action = (await screen.findByLabelText('When a card becomes a leech')) as HTMLSelectElement;
		await fireEvent.change(action, { target: { value: 'suspend' } });
		await waitFor(() => expect(h.save).toHaveBeenCalledTimes(1));
		expect(h.stored()).toEqual({ version: 1, threshold: 8, action: 'suspend', later: 1 });
		await waitFor(() => expect(screen.getByRole('status').textContent).toBe('Leech settings saved.'));
		const threshold = screen.getByLabelText('A card is a leech after') as HTMLSelectElement;
		await fireEvent.change(threshold, { target: { value: '5' } });
		await waitFor(() => expect(h.save).toHaveBeenCalledTimes(2));
		expect(h.stored()).toEqual({ version: 1, threshold: 5, action: 'suspend', later: 1 });
	});

	it('offers a stored threshold outside the list', async () => {
		setup({ version: 1, threshold: 30, action: 'off' });
		const threshold = (await screen.findByLabelText('A card is a leech after')) as HTMLSelectElement;
		expect(threshold.value).toBe('30');
		expect([...threshold.options].map((o) => o.textContent?.trim())).toContain('30 lapses');
		expect(thresholdChoices(30).at(-1)).toBe(30);
		expect(thresholdChoices(8)).toEqual([3, 4, 5, 6, 7, 8, 10, 12, 15, 20]);
	});

	it('says so when the row cannot be read, and when a save fails', async () => {
		setup(null, { failLoad: true });
		expect((await screen.findByRole('alert')).textContent).toContain('could not be loaded');
		expect(screen.queryByLabelText('A card is a leech after')).toBeNull();
		cleanup();
		setup(null, { failSave: true });
		const action = (await screen.findByLabelText('When a card becomes a leech')) as HTMLSelectElement;
		await fireEvent.change(action, { target: { value: 'off' } });
		expect((await screen.findByRole('alert')).textContent).toBe('Could not save this setting.');
	});
});
