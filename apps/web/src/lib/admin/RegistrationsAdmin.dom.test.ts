import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/registrations.ts', () => ({
	listRegistrations: vi.fn(),
	approveRegistration: vi.fn(),
	denyRegistration: vi.fn()
}));
vi.mock('#lib/api/adminSettings.ts', () => ({ getAuthSettings: vi.fn() }));
vi.mock('#lib/api/groups.ts', () => ({ adminGroups: vi.fn() }));

import * as api from '#lib/api/registrations.ts';
import { getAuthSettings } from '#lib/api/adminSettings.ts';
import { adminGroups } from '#lib/api/groups.ts';
import RegistrationsAdmin from './RegistrationsAdmin.svelte';

const req = (o: object = {}) => ({
	id: 1,
	username: 'newbie',
	email: 'newbie@example.org',
	createdAt: '2026-12-02T12:00:00Z',
	expiresAt: '2027-01-01T12:00:00Z',
	group: null,
	...o
});
const group = (id: number, name: string) => ({
	id,
	name,
	description: '',
	locked: false,
	allowNewAccounts: false,
	memberCount: 1,
	adminCount: 1,
	pendingCount: 0,
	createdAt: 't',
	updatedAt: 't'
});

beforeEach(() => {
	vi.mocked(api.listRegistrations).mockResolvedValue({
		requests: [req(), req({ id: 2, username: 'pupil', email: null, group: { id: 3, name: 'Class 3B' } })],
		max: 200
	});
	vi.mocked(getAuthSettings).mockResolvedValue({ registration: 'approval', mail: { configured: true } } as never);
	vi.mocked(adminGroups).mockResolvedValue([group(3, 'Class 3B'), group(4, 'Book club')] as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('RegistrationsAdmin (#321)', () => {
	it('lists the waiting sign-ups and reports their number', async () => {
		const oncount = vi.fn();
		render(RegistrationsAdmin, { oncount });
		const list = await screen.findByRole('list', { name: 'Sign-ups waiting for approval' });
		expect(within(list).getByText('newbie')).toBeTruthy();
		expect(within(list).getByText(/No address/)).toBeTruthy();
		expect(within(list).getByText(/Invited to Class 3B/)).toBeTruthy();
		expect(oncount).toHaveBeenCalledWith(2);
		expect(screen.queryByRole('note')).toBeNull();
	});

	it('approves into the pre-selected group with a message', async () => {
		vi.mocked(api.approveRegistration).mockResolvedValue({ user: {} as never, notified: false });
		render(RegistrationsAdmin);
		await fireEvent.click(await screen.findByRole('button', { name: 'Approve pupil' }));
		const dialog = await screen.findByRole('dialog', { name: 'Approve pupil?' });
		expect(
			within(dialog)
				.getByRole('switch', { name: /^Class 3B/ })
				.getAttribute('aria-checked')
		).toBe('true');
		expect(within(dialog).getByRole('switch', { name: 'Book club' }).getAttribute('aria-checked')).toBe('false');
		// no address: no message field, and it says why
		expect(within(dialog).queryByLabelText(/Message/)).toBeNull();
		expect(within(dialog).getByText(/gave no email address/)).toBeTruthy();
		await fireEvent.click(within(dialog).getByRole('switch', { name: 'Book club' }));
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Approve' }));
		await waitFor(() => expect(api.approveRegistration).toHaveBeenCalledWith(2, { groupIds: [3, 4], message: '' }));
		expect((await screen.findByRole('status')).textContent).toBe('pupil can sign in now.');
	});

	it('denies with a message and says an email was sent', async () => {
		vi.mocked(api.denyRegistration).mockResolvedValue({ notified: true });
		render(RegistrationsAdmin);
		await fireEvent.click(await screen.findByRole('button', { name: 'Deny newbie' }));
		const dialog = await screen.findByRole('dialog', { name: 'Deny newbie?' });
		await fireEvent.input(within(dialog).getByLabelText(/Message/), {
			target: { value: '  Class members only.  ' }
		});
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Deny' }));
		await waitFor(() => expect(api.denyRegistration).toHaveBeenCalledWith(1, 'Class members only.'));
		expect((await screen.findByRole('status')).textContent).toMatch(/denied and deleted\. An email was sent\./);
	});

	it('says when registration is in another mode, and when nothing waits', async () => {
		vi.mocked(getAuthSettings).mockResolvedValue({ registration: 'invite', mail: { configured: false } } as never);
		vi.mocked(api.listRegistrations).mockResolvedValue({ requests: [], max: 200 });
		render(RegistrationsAdmin);
		expect((await screen.findByRole('note')).textContent).toMatch(/With approval/);
		expect(screen.getByText('No sign-ups are waiting.')).toBeTruthy();
	});
});
