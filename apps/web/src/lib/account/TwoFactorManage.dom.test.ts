// Settings → Account → Two-step sign-in (#366, SettingsTwoStep): the ways as rows, the recovery codes left, turning a
// way off as red text that first asks for the password and the code.
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { testContext } from '#lib/testing/context.ts';
import TwoFactorManage from './TwoFactorManage.svelte';

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

const options = { totpAvailable: true, passwordReset: true, emailPolicy: 'optional' } as never;

describe('TwoFactorManage', () => {
	it('shows the ways and the codes left; turning the app off is red text behind the password and a code', async () => {
		const ctx = testContext();
		ctx.app.auth.set({
			token: 'tok',
			user: {
				id: 1,
				username: 'alice',
				admin: false,
				email: null,
				emailVerified: false,
				mustChangePassword: false,
				createdAt: 't',
				mfa: { totp: true, email: false, recoveryCodesLeft: 7, passkeys: 0 }
			} as never
		});
		render(TwoFactorManage, { props: { options }, context: ctx.context });
		expect(screen.getByText('Authenticator app').closest('.row, div, li')?.textContent).toContain('On');
		expect(screen.getByText('Codes left').parentElement?.parentElement?.textContent).toContain('7');
		const off = screen.getByRole('button', { name: 'Turn off the authenticator app' });
		expect(off.className).toContain('plain');
		expect(off.className).toContain('danger');
		await fireEvent.click(off);
		expect(screen.getByLabelText('Your password')).toBeTruthy();
		expect(screen.getByLabelText('Code from your app, or a recovery code')).toBeTruthy();
	});
});
