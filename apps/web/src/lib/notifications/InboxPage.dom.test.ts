// The inbox (#365, Notifications board): groups, the unread dot, accept in place, mark all read, the bell's count.
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/notifications/items.json';
import { testContext, type TestContext } from '#lib/testing/context.ts';

vi.mock('#lib/api/notifications.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/notifications.ts')>();
	return { ...real, loadInbox: vi.fn(), markRead: vi.fn() };
});
vi.mock('#lib/api/friends.ts', async (orig) => {
	const real = await orig<typeof import('#lib/api/friends.ts')>();
	return { ...real, acceptRequest: vi.fn(), deleteRequest: vi.fn() };
});

import * as friends from '#lib/api/friends.ts';
import * as api from '#lib/api/notifications.ts';
import InboxPage from './InboxPage.svelte';

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext();
	vi.mocked(api.loadInbox).mockResolvedValue(api.decodeInbox(structuredClone(fx.list.answer)));
	vi.mocked(api.markRead).mockResolvedValue();
	vi.mocked(friends.acceptRequest).mockResolvedValue();
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('InboxPage', () => {
	it('lists the items with their lines, links and unread dots, and sets the bell', async () => {
		render(InboxPage, { context: ctx.context });
		const cheer = await screen.findByRole('link', { name: /mei cheered you on/ });
		expect(cheer.getAttribute('href')).toBe('/people/7');
		expect(screen.getAllByRole('img', { name: 'Unread' })).toHaveLength(4);
		expect(ctx.session.inbox.unread).toBe(4);
		expect(screen.getByRole('link', { name: "Choose what you're told about" }).getAttribute('href')).toBe(
			'/settings?tab=notifications'
		);
	});

	it('opening an item marks it read', async () => {
		render(InboxPage, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('link', { name: /mei cheered you on/ }));
		await waitFor(() => expect(api.markRead).toHaveBeenCalledWith([40]));
		expect(ctx.session.inbox.unread).toBe(3);
	});

	it('accepts a friend request in place', async () => {
		render(InboxPage, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: "Accept lena's request" }));
		await waitFor(() => expect(friends.acceptRequest).toHaveBeenCalledWith(31));
		expect(await screen.findByText('You and lena are friends now.')).toBeTruthy();
		expect(screen.queryByRole('button', { name: "Accept lena's request" })).toBeNull();
	});

	it('marks all read', async () => {
		render(InboxPage, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Mark all read' }));
		await waitFor(() => expect(api.markRead).toHaveBeenCalledWith('all'));
		await waitFor(() => expect(screen.queryAllByRole('img', { name: 'Unread' })).toHaveLength(0));
		expect(ctx.session.inbox.unread).toBe(0);
	});

	it('an empty inbox says so', async () => {
		vi.mocked(api.loadInbox).mockResolvedValue({ items: [], unread: 0 });
		render(InboxPage, { context: ctx.context });
		expect(await screen.findByText('Nothing new')).toBeTruthy();
	});
});
