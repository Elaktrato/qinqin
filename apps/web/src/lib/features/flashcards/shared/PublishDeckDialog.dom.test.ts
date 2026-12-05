import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/sharedDecks.ts', () => ({ publishDeck: vi.fn() }));
vi.mock('#lib/api/groups.ts', () => ({ myGroups: vi.fn() }));

import { myGroups } from '#lib/api/groups.ts';
import { publishDeck } from '#lib/api/sharedDecks.ts';
import PublishDeckDialog from './PublishDeckDialog.svelte';

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext({ user: { username: 'ada' } });
	vi.mocked(myGroups).mockResolvedValue([
		{ id: 4, name: 'Class 2b', status: 'active' } as never,
		{ id: 5, name: 'Asked to join', status: 'pending' } as never
	]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const props = { open: true, workspaceId: 1, deckId: 'd1', deckName: 'Animals' };

describe('PublishDeckDialog', () => {
	it('prefills name and author, needs a licence, offers only active groups', async () => {
		render(PublishDeckDialog, { props, context: ctx.context });
		expect((screen.getByLabelText('Name') as HTMLInputElement).value).toBe('Animals');
		expect((screen.getByLabelText('Author name shown') as HTMLInputElement).value).toBe('ada');
		expect((screen.getByRole('button', { name: 'Share' }) as HTMLButtonElement).disabled).toBe(true);
		await waitFor(() => expect(screen.getByRole('option', { name: 'Class 2b' })).toBeTruthy());
		expect(screen.queryByRole('option', { name: 'Asked to join' })).toBeNull();
		expect(screen.getByText(/Your progress, notes and edits stay private/)).toBeTruthy();
	});

	it('publishes to a group and says when the deck waits for approval', async () => {
		vi.mocked(publishDeck).mockResolvedValue({ id: 3, version: 1, status: 'pending' } as never);
		render(PublishDeckDialog, { props, context: ctx.context });
		await waitFor(() => expect(screen.getByRole('option', { name: 'Class 2b' })).toBeTruthy());
		await fireEvent.change(screen.getByLabelText(/^Licence/), { target: { value: 'CC0-1.0' } });
		await fireEvent.change(screen.getByLabelText('Who can see it'), { target: { value: '4' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Share' }));
		await screen.findByText('Sent. The deck appears for others once the server admin approves it.');
		expect(publishDeck).toHaveBeenCalledWith({
			workspaceId: 1,
			deckId: 'd1',
			name: 'Animals',
			description: '',
			level: '',
			licence: 'CC0-1.0',
			author: 'ada',
			groupId: 4
		});
		expect(screen.getByRole('link', { name: 'View the shared deck' }).getAttribute('href')).toBe('/flashcards/shared/3');
	});
});
