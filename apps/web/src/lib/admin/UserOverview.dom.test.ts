import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/user-overview/overview.json';
import type { OverviewDetail, OverviewMembersPage, OverviewUsersPage } from '#lib/api/overview.ts';

vi.mock('#lib/api/overview.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/overview.ts')>()),
	getUserOverview: vi.fn(),
	getUserOverviewDetail: vi.fn(),
	getGroupOverview: vi.fn()
}));
vi.mock('#lib/api/groups.ts', () => ({ adminGroups: vi.fn().mockResolvedValue([{ id: 1, name: 'Class 3B' }]) }));
vi.mock('#lib/native/files.ts', () => ({ saveFile: vi.fn().mockResolvedValue('saved') }));
import * as api from '#lib/api/overview.ts';
import { saveFile } from '#lib/native/files.ts';
import UserOverview from './UserOverview.svelte';
import GroupActivity from '#lib/groups/GroupActivity.svelte';

const page = structuredClone(fixture.adminPage.answer) as unknown as OverviewUsersPage;
const detail = structuredClone(fixture.adminDetail.answer) as unknown as OverviewDetail;
const members = structuredClone(fixture.groupPage.answer) as unknown as OverviewMembersPage;

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('UserOverview', () => {
	it('lists the numbers and says it shows nothing else', async () => {
		vi.mocked(api.getUserOverview).mockResolvedValue(page);
		render(UserOverview, { context: testContext().context });
		const list = await screen.findByTestId('overview-users');
		expect(list.textContent).toContain('ben');
		expect(list.textContent).toContain('Reviews: 140 in 7 days, 512 in 30 days');
		expect(list.textContent).toContain('Never studied');
		expect(list.textContent).toContain('No two-step sign-in');
		expect(list.textContent).toContain('Storage: 3.1 MB');
		expect(screen.getByText(/never anyone's decks/)).toBeTruthy();
		expect(screen.getByTestId('overview-count').textContent).toContain('2 people');
	});

	it('applies the filters and sort', async () => {
		vi.mocked(api.getUserOverview).mockResolvedValue(page);
		render(UserOverview, { context: testContext().context });
		await screen.findByTestId('overview-users');
		await fireEvent.change(screen.getByLabelText('Sort by'), { target: { value: 'reviews7' } });
		await fireEvent.change(screen.getByLabelText('Order'), { target: { value: 'desc' } });
		await fireEvent.change(screen.getByLabelText('Activity'), { target: { value: '7' } });
		await fireEvent.click(screen.getByRole('switch', { name: 'Only without two-step sign-in' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Show' }));
		await waitFor(() =>
			expect(api.getUserOverview).toHaveBeenLastCalledWith(
				expect.objectContaining({
					sort: 'reviews7',
					order: 'desc',
					inactiveDays: 7,
					noTwoStep: true,
					offset: 0,
					limit: 50
				})
			)
		);
	});

	it('exports every page as CSV', async () => {
		vi.mocked(api.getUserOverview).mockResolvedValue(page);
		render(UserOverview, { context: testContext().context });
		await screen.findByTestId('overview-users');
		await fireEvent.click(screen.getByRole('button', { name: 'Export as CSV' }));
		await waitFor(() => expect(saveFile).toHaveBeenCalled());
		const [name, mime, blob] = vi.mocked(saveFile).mock.calls[0];
		expect(name).toMatch(/^qinqin-users-\d{4}-\d{2}-\d{2}\.csv$/);
		expect(mime).toBe('text/csv');
		expect((await (blob as Blob).text()).split('\r\n')[1]).toMatch(/^3,ben,/);
		expect(api.getUserOverview).toHaveBeenLastCalledWith(expect.objectContaining({ offset: 0, limit: 200 }));
	});

	it('opens one person’s details', async () => {
		vi.mocked(api.getUserOverview).mockResolvedValue(page);
		vi.mocked(api.getUserOverviewDetail).mockResolvedValue(detail);
		render(UserOverview, { context: testContext().context });
		await fireEvent.click(await screen.findByRole('button', { name: /^ben/ }));
		expect(await screen.findByText('Overview of ben')).toBeTruthy();
		expect(screen.getByTestId('overview-chart').children).toHaveLength(3);
		expect(screen.getByText('Studied on 2 of the last 30 days')).toBeTruthy();
		expect(screen.getByText(/Firefox on Linux/)).toBeTruthy();
		expect(screen.getByText(/Read only, expires on/)).toBeTruthy();
		expect(api.getUserOverviewDetail).toHaveBeenCalledWith(3);
	});
});

describe('GroupActivity', () => {
	it('shows only the activity numbers of the members', async () => {
		vi.mocked(api.getGroupOverview).mockResolvedValue(members);
		render(GroupActivity, { props: { groupId: 5 }, context: testContext().context });
		const list = await screen.findByTestId('group-activity');
		expect(list.textContent).toContain('ben');
		expect(list.textContent).toContain('Reviews: 140 in 7 days, 512 in 30 days');
		expect(list.textContent).toContain('Group admin');
		expect(api.getGroupOverview).toHaveBeenCalledWith(
			5,
			expect.objectContaining({ sort: 'username', order: 'asc', offset: 0 })
		);
		await fireEvent.change(screen.getByLabelText('Sort by'), { target: { value: 'reviews30' } });
		await waitFor(() =>
			expect(api.getGroupOverview).toHaveBeenLastCalledWith(5, expect.objectContaining({ sort: 'reviews30' }))
		);
	});
});
