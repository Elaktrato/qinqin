// The confirm sheet (v0.11.0 design §5, §9; #355): a plain confirmation with the destructive action as text, or a
// re-authentication with the ways the route and the person allow (lib/account/reauthOffer).
import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import type { ReauthOffer } from '#lib/ui/reauth.ts';
import ConfirmSheet from './ConfirmSheet.svelte';
import ConfirmSheetHarness from './testing/ConfirmSheetHarness.svelte';

const offer = (o: Partial<ReauthOffer>): ReauthOffer => ({
	password: true,
	code: 'none',
	passkey: false,
	providers: [],
	available: true,
	...o
});

describe('ConfirmSheet', () => {
	it('plain: a named dialog, Cancel muted and the destructive action as red text, no primary', async () => {
		const onconfirm = vi.fn();
		render(ConfirmSheet, {
			open: true,
			title: 'Delete this note?',
			text: 'It’s gone everywhere.',
			confirmLabel: 'Delete',
			onconfirm
		});
		expect(screen.getByRole('dialog', { name: 'Delete this note?' })).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'Delete this note?' })).toBeTruthy();
		const del = screen.getByRole('button', { name: 'Delete' });
		expect(del.className).toContain('danger');
		expect(document.querySelector('.button.primary')).toBeNull();
		await fireEvent.click(del);
		expect(onconfirm).toHaveBeenCalledWith(null);
	});

	it('content of its own keeps the action off until it is complete (#367)', async () => {
		const onconfirm = vi.fn();
		render(ConfirmSheetHarness, { offer: offer({}), onconfirm });
		expect(screen.getByText('3 workspaces go.')).toBeTruthy();
		await fireEvent.input(screen.getByLabelText('Your own password, to confirm'), { target: { value: 'pw' } });
		const del = screen.getByRole('button', { name: 'Delete' }) as HTMLButtonElement;
		expect(del.disabled).toBe(true);
		await fireEvent.input(screen.getByLabelText('Type jonas to confirm'), { target: { value: 'jonas' } });
		expect(del.disabled).toBe(false);
		await fireEvent.click(del);
		expect(onconfirm).toHaveBeenCalledWith({ kind: 'password', password: 'pw', code: undefined });
	});

	it('a plain confirmation with content waits too', async () => {
		const onconfirm = vi.fn();
		render(ConfirmSheetHarness, { onconfirm });
		const del = screen.getByRole('button', { name: 'Delete' }) as HTMLButtonElement;
		expect(del.disabled).toBe(true);
		await fireEvent.input(screen.getByLabelText('Type jonas to confirm'), { target: { value: 'jonas' } });
		expect(del.disabled).toBe(false);
	});

	it('password and code: Confirm waits for both, then hands one proof', async () => {
		const onconfirm = vi.fn();
		render(ConfirmSheet, {
			open: true,
			title: 'Make Jonas choose a new password?',
			confirmLabel: 'Confirm',
			offer: offer({ code: 'code' }),
			onconfirm
		});
		const confirm = screen.getByRole('button', { name: 'Confirm' }) as HTMLButtonElement;
		expect(confirm.className).toContain('primary');
		expect(confirm.disabled).toBe(true);
		await fireEvent.input(screen.getByLabelText('Your own password, to confirm'), { target: { value: 'pw' } });
		expect(confirm.disabled).toBe(true);
		await fireEvent.input(screen.getByLabelText('Authenticator or recovery code'), {
			target: { value: ' 123456 ' }
		});
		expect(confirm.disabled).toBe(false);
		await fireEvent.click(confirm);
		expect(onconfirm).toHaveBeenCalledWith({ kind: 'password', password: 'pw', code: ' 123456 ' });
	});

	it('a recovery code when the second step is passkeys; the passkey button confirms on its own', async () => {
		const onconfirm = vi.fn();
		const confirmPasskey = vi.fn(async () => 'pk-token');
		render(ConfirmSheet, {
			open: true,
			title: 'Remove?',
			confirmLabel: 'Remove',
			offer: offer({ code: 'recovery', passkey: true }),
			onconfirm,
			confirmPasskey
		});
		expect(screen.getByLabelText('A recovery code')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm with a passkey instead' }));
		await vi.waitFor(() => expect(onconfirm).toHaveBeenCalledWith({ kind: 'passkey', confirmation: 'pk-token' }));
	});

	it('says so when the passkey is cancelled or fails, and offers none without a ceremony', async () => {
		const onconfirm = vi.fn();
		const cancelled = render(ConfirmSheet, {
			open: true,
			title: 'Remove?',
			confirmLabel: 'Remove',
			offer: offer({ passkey: true }),
			onconfirm,
			confirmPasskey: async () => null
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm with a passkey instead' }));
		await vi.waitFor(() => expect(screen.getByRole('alert').textContent).toBeTruthy());
		const cancelText = screen.getByRole('alert').textContent;
		cancelled.unmount();
		const failed = render(ConfirmSheet, {
			open: true,
			title: 'Remove?',
			confirmLabel: 'Remove',
			offer: offer({ passkey: true }),
			onconfirm,
			confirmPasskey: async () => {
				throw new Error('no');
			}
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm with a passkey instead' }));
		await vi.waitFor(() => expect(screen.getByRole('alert').textContent).not.toBe(cancelText));
		failed.unmount();
		render(ConfirmSheet, {
			open: true,
			title: 'Remove?',
			confirmLabel: 'Remove',
			offer: offer({ passkey: true }),
			onconfirm
		});
		expect(screen.queryByRole('button', { name: 'Confirm with a passkey instead' })).toBeNull();
		expect(onconfirm).not.toHaveBeenCalled();
	});

	it('a linked account starts the provider flow; back from it, no password is asked', async () => {
		const onprovider = vi.fn();
		const onconfirm = vi.fn();
		const providers = [{ slug: 'google', name: 'Google' }];
		const first = render(ConfirmSheet, {
			open: true,
			title: 'Unlink?',
			confirmLabel: 'Unlink',
			offer: offer({ password: false, providers }),
			onconfirm,
			onprovider
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Confirm with Google' }));
		expect(onprovider).toHaveBeenCalledWith('google');
		first.unmount();
		render(ConfirmSheet, {
			open: true,
			title: 'Unlink?',
			confirmLabel: 'Unlink',
			offer: offer({ password: false, providers }),
			providerConfirmed: { name: 'Google', confirmation: 'pc' },
			onconfirm
		});
		expect(screen.queryByLabelText('Your own password, to confirm')).toBeNull();
		expect(screen.getByRole('status').textContent).toContain('Confirmed with your linked account.');
		await fireEvent.click(screen.getByRole('button', { name: 'Unlink' }));
		expect(onconfirm).toHaveBeenCalledWith({ kind: 'provider', confirmation: 'pc', code: undefined });
	});

	it('no way to confirm: says how to set one up; the server’s refusal shows as an alert', () => {
		render(ConfirmSheet, {
			open: true,
			title: 'Reset?',
			confirmLabel: 'Reset',
			offer: offer({ password: false, available: false }),
			error: 'That password is not right.',
			onconfirm: vi.fn()
		});
		const alerts = screen.getAllByRole('alert').map((a) => a.textContent);
		expect(alerts.some((a) => a!.includes('Settings → Account'))).toBe(true);
		expect(alerts).toContain('That password is not right.');
		expect((screen.getByRole('button', { name: 'Reset' }) as HTMLButtonElement).disabled).toBe(true);
	});
});
