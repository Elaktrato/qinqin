import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/groups.ts', () => ({
	getGroup: vi.fn(),
	groupMembers: vi.fn(),
	acceptGroup: vi.fn(),
	leaveGroup: vi.fn(),
	editGroup: vi.fn(),
	askToJoin: vi.fn(),
	removeGroupMember: vi.fn(),
	groupInvites: vi.fn(),
	createGroupInvite: vi.fn(),
	revokeGroupInvite: vi.fn()
}));

vi.mock('#lib/api/announcements.ts', () => ({
	managedAnnouncements: vi.fn(async () => ({ announcements: [], mail: false })),
	createAnnouncement: vi.fn(),
	updateAnnouncement: vi.fn(),
	deleteAnnouncement: vi.fn()
}));

vi.mock('#lib/api/classes.ts', () => ({
	groupAssignments: vi.fn(async () => []),
	assignmentProgress: vi.fn(async () => []),
	createAssignment: vi.fn(),
	editAssignment: vi.fn(),
	deleteAssignment: vi.fn(),
	markAssignment: vi.fn()
}));

vi.mock('#lib/classes/targets.ts', () => ({ loadTargets: vi.fn(async () => []) }));
vi.mock('#lib/api/activityFeed.ts', () => ({
	groupFeed: vi.fn(async () => []),
	feedPreview: vi.fn(async () => []),
	loadFeedSharing: vi.fn(async () => ({ kinds: { streak: false, unit: false, section: false, level: false, deck: false }, groups: [] })),
	saveFeedSharing: vi.fn(),
	reactToItem: vi.fn()
}));

import * as api from '#lib/api/groups.ts';
import { ApiError } from '#lib/api/client.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import GroupPage from './GroupPage.svelte';

let ctx: TestContext = testContext();
const view = (o: object = {}) => ({
	id: 3,
	name: 'Class 3B',
	description: 'Thursdays',
	locked: false,
	memberCount: 2,
	admins: [{ id: 1, name: 'ann' }],
	role: 'member',
	status: 'active',
	joinedAt: '2026-12-01T09:00:00Z',
	...o
});

beforeEach(() => {
	ctx = testContext();
	ctx.app.auth.set({ token: 't', user: { id: 1, username: 'ann', admin: false } as never });
	vi.mocked(api.groupInvites).mockResolvedValue([]);
	vi.mocked(api.groupMembers).mockResolvedValue([
		{ id: 1, username: 'ann', role: 'groupAdmin', status: 'active', joinedAt: 't' },
		{ id: 2, username: 'ben', role: 'member', status: 'active', joinedAt: 't' },
		{ id: 3, username: 'cat', role: 'member', status: 'pending', joinedAt: null }
	]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const open = () => render(GroupPage, { props: { id: 3 }, context: ctx.context });

describe('GroupPage', () => {
	it('a member sees the group and its group admins, never the members', async () => {
		vi.mocked(api.getGroup).mockResolvedValue({ group: view() as never });
		open();
		await screen.findByRole('heading', { level: 1, name: 'Class 3B' });
		expect(screen.getByText('Group admins: ann')).toBeTruthy();
		expect(screen.queryByRole('heading', { name: 'Members' })).toBeNull();
		expect(api.groupMembers).not.toHaveBeenCalled();
		expect(screen.getByRole('button', { name: 'Leave the group' })).toBeTruthy();
	});

	it('a member of a locked group gets no leave button, only the reason', async () => {
		vi.mocked(api.getGroup).mockResolvedValue({ group: view({ locked: true }) as never });
		open();
		await screen.findByRole('heading', { level: 1, name: 'Class 3B' });
		expect(screen.queryByRole('button', { name: 'Leave the group' })).toBeNull();
		expect(screen.getByText(/This group is locked/)).toBeTruthy();
	});

	it('a group admin manages members: removes plain members and requests, never a group admin or themselves', async () => {
		vi.mocked(api.getGroup).mockResolvedValue({ group: view({ role: 'groupAdmin' }) as never });
		vi.mocked(api.removeGroupMember).mockResolvedValue();
		open();
		await screen.findByRole('heading', { name: 'Members' });
		await screen.findByText('ben');
		expect(screen.queryByRole('button', { name: 'Remove ann from the group' })).toBeNull();
		expect(screen.getByRole('button', { name: 'Remove ben from the group' })).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove cat from the group' }));
		await waitFor(() => expect(api.removeGroupMember).toHaveBeenCalledWith(3, 3));
		expect(await screen.findByText('The invitation to cat was withdrawn.')).toBeTruthy();
		expect(primaryActions(document.body)).toHaveLength(1);
	});

	it('invites by username', async () => {
		vi.mocked(api.getGroup).mockResolvedValue({ group: view({ role: 'groupAdmin' }) as never });
		vi.mocked(api.askToJoin).mockResolvedValue({ member: { id: 9, username: 'tom', role: 'member', status: 'pending', joinedAt: null } });
		open();
		await screen.findByRole('heading', { name: 'Members' });
		await fireEvent.input(screen.getByLabelText('Username'), { target: { value: ' tom ' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Invite' }));
		await waitFor(() => expect(api.askToJoin).toHaveBeenCalledWith(3, 'tom'));
		expect(await screen.findByText('tom has been invited.')).toBeTruthy();
	});

	it('a person asked to join can accept', async () => {
		vi.mocked(api.getGroup).mockResolvedValue({ group: view({ status: 'pending' }) as never });
		vi.mocked(api.acceptGroup).mockResolvedValue({ group: view() as never });
		open();
		await fireEvent.click(await screen.findByRole('button', { name: 'Accept' }));
		await waitFor(() => expect(api.acceptGroup).toHaveBeenCalledWith(3));
		expect(await screen.findByText('You are now a member of Class 3B.')).toBeTruthy();
	});

	it('a group the caller is not in reads as gone', async () => {
		vi.mocked(api.getGroup).mockRejectedValue(new ApiError(404, JSON.stringify({ error: 'not_found', message: 'x' })));
		open();
		expect(await screen.findByText('This group does not exist, or you are not in it.')).toBeTruthy();
	});
});
