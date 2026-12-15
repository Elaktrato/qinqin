import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/journal-sharing/api.json';

vi.mock('#lib/api/journalShare.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/journalShare.ts')>();
	return { ...real, getEntryShare: vi.fn(), putEntryShare: vi.fn(), stopSharing: vi.fn() };
});
vi.mock('#lib/api/friends.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/friends.ts')>();
	return { ...real, loadFriends: vi.fn() };
});
vi.mock('#lib/api/groups.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/groups.ts')>();
	return { ...real, myGroups: vi.fn() };
});

import * as api from '#lib/api/journalShare.ts';
import * as friends from '#lib/api/friends.ts';
import * as groups from '#lib/api/groups.ts';
import EntrySharePanel from './EntrySharePanel.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
	vi.mocked(friends.loadFriends).mockResolvedValue({ friends: [] } as unknown as Awaited<
		ReturnType<typeof friends.loadFriends>
	>);
	vi.mocked(api.getEntryShare).mockResolvedValue(null);
	vi.mocked(groups.myGroups).mockResolvedValue([
		{
			id: 3,
			name: 'Class 3B',
			description: '',
			locked: false,
			memberCount: 9,
			admins: [],
			role: 'member',
			status: 'active',
			joinedAt: null
		},
		{
			id: 5,
			name: 'Asked',
			description: '',
			locked: false,
			memberCount: 2,
			admins: [],
			role: 'member',
			status: 'pending',
			joinedAt: null
		}
	]);
	vi.mocked(api.putEntryShare).mockResolvedValue(structuredClone(fx.share.answer.share));
	vi.mocked(api.stopSharing).mockResolvedValue();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('EntrySharePanel', () => {
	it('shares with a chosen active group, then stops', async () => {
		render(EntrySharePanel, { props: { workspaceId: 2, entryId: 'e1' }, context: ctx.context });
		const group = await screen.findByRole('checkbox', { name: 'Class 3B' });
		expect(screen.queryByRole('checkbox', { name: 'Asked' })).toBeNull();
		await fireEvent.click(group);
		await fireEvent.click(screen.getByRole('button', { name: 'Save sharing' }));
		await waitFor(() => expect(api.putEntryShare).toHaveBeenCalledWith(2, 'e1', [], [3]));
		expect(await screen.findByText('Sharing saved.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Stop sharing' }));
		await waitFor(() => expect(api.stopSharing).toHaveBeenCalledWith(2, 'e1'));
	});
});
