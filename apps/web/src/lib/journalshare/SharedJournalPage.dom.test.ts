import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/journal-sharing/api.json';

vi.mock('#lib/api/journalShare.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/journalShare.ts')>();
	return { ...real, sharedJournal: vi.fn(), shareNotices: vi.fn(), seeShareNotices: vi.fn() };
});

import * as api from '#lib/api/journalShare.ts';
import SharedJournalPage from './SharedJournalPage.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	vi.mocked(api.sharedJournal).mockResolvedValue(structuredClone(fx.list.answer));
	vi.mocked(api.shareNotices).mockResolvedValue(structuredClone(fx.notices.answer.notices) as api.ShareNotice[]);
	vi.mocked(api.seeShareNotices).mockResolvedValue();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('SharedJournalPage', () => {
	it('lists the notices and both lists, each linking to its entry', async () => {
		render(SharedJournalPage, { context: ctx.context });
		const notices = await screen.findByRole('list', { name: 'New on shared journal entries' });
		expect(notices.textContent).toContain('ana suggested a correction to “Kino”.');
		const withMe = screen.getByRole('list', { name: 'Shared with you' });
		expect(withMe.querySelector('a')?.getAttribute('href')).toBe('/shared-journal/14');
		expect(withMe.textContent).toContain('2 comments');
		await fireEvent.click(screen.getByRole('tab', { name: 'You share' }));
		expect(screen.getByRole('list', { name: 'You share' }).textContent).toContain('Mein Wochenende');
		await fireEvent.click(screen.getByRole('button', { name: 'Mark all as seen' }));
		await waitFor(() => expect(api.seeShareNotices).toHaveBeenCalledWith());
		await waitFor(() => expect(screen.queryByRole('list', { name: 'New on shared journal entries' })).toBeNull());
	});
});
