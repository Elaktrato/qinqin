import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/journal-sharing/api.json';

vi.mock('#lib/api/journalShare.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/journalShare.ts')>();
	return {
		...real,
		sharedEntry: vi.fn(),
		addComment: vi.fn(),
		addCorrection: vi.fn(),
		decideCorrection: vi.fn(),
		deleteComment: vi.fn()
	};
});

import * as api from '#lib/api/journalShare.ts';
import SharedEntryPage from './SharedEntryPage.svelte';

let ctx: TestContext = testContext();
const entry = (mine: boolean) => ({ ...api.decodeSharedEntry(structuredClone(fx.entry.answer)), mine });
beforeEach(() => {
	ctx = testContext({ user: { id: 4 } });
	vi.mocked(api.sharedEntry).mockResolvedValue(entry(false));
	vi.mocked(api.addComment).mockResolvedValue({} as api.ShareComment);
	vi.mocked(api.addCorrection).mockResolvedValue({} as api.ShareComment);
	vi.mocked(api.decideCorrection).mockResolvedValue({} as api.ShareComment);
	vi.mocked(api.deleteComment).mockResolvedValue();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('SharedEntryPage', () => {
	it('shows the text with the marked correction, its status and the comments', async () => {
		render(SharedEntryPage, { props: { id: 14 }, context: ctx.context });
		expect(await screen.findByRole('heading', { name: 'Kino' })).toBeTruthy();
		expect(screen.getByRole('button', { name: /habe/ })).toBeTruthy();
		const corrections = screen.getByRole('list', { name: 'Corrections' });
		expect(corrections.textContent).toContain('ana: “habe” → “bin”');
		expect(corrections.textContent).toContain('Accepted');
		expect(screen.getByRole('list', { name: 'Comments' }).textContent).toContain('Schön geschrieben!');
		// Not the author: no decisions, but the correction form.
		expect(screen.queryByRole('button', { name: 'Dismiss' })).toBeNull();
		expect(screen.getByRole('form', { name: 'Suggest a correction' })).toBeTruthy();
	});

	it('suggests a correction by the typed words, in code points, and refuses words not in the text', async () => {
		render(SharedEntryPage, { props: { id: 14 }, context: ctx.context });
		const quote = await screen.findByRole('textbox', { name: 'Words to correct' });
		await fireEvent.input(quote, { target: { value: 'Theater' } });
		await fireEvent.input(screen.getByRole('textbox', { name: 'Correction' }), { target: { value: 'Kino' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Suggest' }));
		expect(await screen.findByText('These words are not in the text.')).toBeTruthy();
		await fireEvent.input(quote, { target: { value: 'gegangen' } });
		await fireEvent.input(screen.getByRole('textbox', { name: 'Correction' }), { target: { value: 'gegangen!' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Suggest' }));
		await waitFor(() =>
			expect(api.addCorrection).toHaveBeenCalledWith(14, {
				start: 26,
				end: 34,
				textHash: fx.entry.answer.textHash,
				correction: 'gegangen!',
				explanation: '',
				kind: 'mistake'
			})
		);
	});

	it('lets the author dismiss a correction and reply to it', async () => {
		vi.mocked(api.sharedEntry).mockResolvedValue(entry(true));
		render(SharedEntryPage, { props: { id: 14 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Dismiss' }));
		await waitFor(() => expect(api.decideCorrection).toHaveBeenCalledWith(14, 31, 'dismissed'));
		expect(screen.queryByRole('form', { name: 'Suggest a correction' })).toBeNull();
		const reply = screen.getAllByRole('form', { name: 'Reply to ana' })[0];
		const fields = reply.querySelectorAll('input');
		await fireEvent.input(fields[0], { target: { value: 'Danke' } });
		await fireEvent.submit(reply);
		await waitFor(() => expect(api.addComment).toHaveBeenCalledWith(14, 'Danke', 31));
	});

	it('a failed load says so', async () => {
		vi.mocked(api.sharedEntry).mockRejectedValue(new Error('offline'));
		render(SharedEntryPage, { props: { id: 14 }, context: ctx.context });
		expect((await screen.findByRole('alert')).textContent).toBeTruthy();
	});
});
