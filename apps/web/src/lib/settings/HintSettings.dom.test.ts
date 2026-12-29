import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';

import HintSettings from './HintSettings.svelte';

let ctx: TestContext = testContext();

function workspace(settings: Record<string, unknown>): Workspace {
	return { id: 4, language: 'ja', name: '', settings, updatedAt: 't' };
}

function open(settings: Record<string, unknown> = {}) {
	const ws = workspace(settings);
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(HintSettings, { context: ctx.context });
}

beforeEach(() => {
	ctx = testContext();
	vi.spyOn(ctx.session.workspaces, 'setSettings').mockResolvedValue({} as never);
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

describe('Settings → Study → Hints (#215)', () => {
	it('shows the defaults: reading is a hint on Recognise, always on Write, not offered on Tones', () => {
		open();
		const recognise = screen.getByLabelText('Reading on Recognise cards') as HTMLSelectElement;
		expect(recognise.value).toBe('hint');
		expect((screen.getByLabelText('Reading on Write cards') as HTMLSelectElement).value).toBe('always');
		expect(screen.queryByLabelText('Reading on Tones cards')).toBeNull();
		expect(screen.getByText('Not offered on this card')).toBeTruthy();
		expect((screen.getByLabelText('Picture on Recall cards') as HTMLSelectElement).value).toBe('hint');
	});

	it('the written form is a hint row of listening cards only (#135)', () => {
		open();
		expect((screen.getByLabelText('Written form on Listen cards') as HTMLSelectElement).value).toBe('hint');
		expect(screen.queryByLabelText('Written form on Recognise cards')).toBeNull();
		expect((screen.getByLabelText('Picture on Listen cards') as HTMLSelectElement).value).toBe('never');
	});

	it('shows the stored choice', () => {
		open({ hints: { reading: { vocab: 'never' } } });
		expect((screen.getByLabelText('Reading on Recognise cards') as HTMLSelectElement).value).toBe('never');
	});

	it('saves one cell as a merge patch', async () => {
		open();
		await fireEvent.change(screen.getByLabelText('Reading on Recall cards'), { target: { value: 'always' } });
		await waitFor(() =>
			expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(4, {
				hints: { reading: { reverse: 'always' } }
			})
		);
	});

	it('explains that a picture shows only where an installed pack has one, and is a visual aid', () => {
		open();
		expect(screen.getByText(/only for words that have one/)).toBeTruthy();
	});

	it('one "All cards" choice per hint: says when the cards differ, and sets every card that offers it at once', async () => {
		open();
		const [reading] = screen.getAllByLabelText('All cards') as HTMLSelectElement[];
		expect(reading.value).toBe('');
		expect([...reading.options].map((o) => o.textContent)).toContain('Differs by card');
		await fireEvent.change(reading, { target: { value: 'never' } });
		await waitFor(() => expect(ctx.session.workspaces.setSettings).toHaveBeenCalled());
		const patch = vi.mocked(ctx.session.workspaces.setSettings).mock.calls[0][1] as {
			hints: { reading: Record<string, string> };
		};
		expect(Object.values(patch.hints.reading).every((m) => m === 'never')).toBe(true);
		expect(patch.hints.reading).toHaveProperty('vocab');
		expect(patch.hints.reading).not.toHaveProperty('tones');
	});

	it('keeps the cards one by one behind Choose per card type', () => {
		open();
		const details = screen.getAllByText('Choose per card type')[0].closest('details');
		expect(details?.open).toBe(false);
		expect(details?.contains(screen.getByLabelText('Reading on Recognise cards'))).toBe(true);
	});

	it('shows a failed save', async () => {
		vi.spyOn(ctx.session.workspaces, 'setSettings').mockRejectedValue(new Error('offline'));
		open();
		await fireEvent.change(screen.getByLabelText('Reading on Recall cards'), { target: { value: 'never' } });
		await waitFor(() => expect(screen.getByRole('alert')).toBeTruthy());
	});
});
