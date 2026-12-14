import { testContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// The passkey autofill (conditional UI) of the sign-in page: a browser that announces it but cannot run it says
// nothing, since nobody asked for a passkey (v1.0 checks, #425: headless Chromium showed the error on every visit).
const flow = vi.hoisted(() => ({ passkeySignIn: vi.fn() }));
vi.mock('#lib/api/account.ts', () => ({ getAuthOptions: vi.fn() }));
vi.mock('#lib/api/mfa.ts', () => ({ mfaSendEmail: vi.fn(), emailLoginStart: vi.fn() }));
vi.mock('#lib/account/webauthn.ts', () => ({
	passkeysSupported: () => true,
	conditionalSupported: async () => true
}));
vi.mock('#lib/account/passkeyFlow.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/account/passkeyFlow.ts')>()),
	browserPasskeys: () => ({ credentials: {} }),
	passkeySignIn: flow.passkeySignIn
}));

import { getAuthOptions } from '#lib/api/account.ts';
import Page from './+page.svelte';

const failed = 'Signing in with a passkey did not work. Try again or use your password.';

beforeEach(() => {
	vi.mocked(getAuthOptions).mockResolvedValue({
		registration: 'closed',
		emailPolicy: 'off',
		passwordReset: false,
		emailCodeLogin: false,
		passkeys: true,
		passwordMinLength: 10
	} as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('the passkey autofill on the sign-in page', () => {
	it('stays quiet when the browser cannot run it (NotSupportedError)', async () => {
		flow.passkeySignIn.mockRejectedValue(new DOMException('no authenticator', 'NotSupportedError'));
		render(Page, { context: testContext({ user: null }).context });
		await waitFor(() => expect(flow.passkeySignIn).toHaveBeenCalled());
		await screen.findByRole('button', { name: 'Use a passkey' });
		expect(screen.queryByText(failed)).toBeNull();
	});

	it('still says when the sign-in itself failed', async () => {
		flow.passkeySignIn.mockRejectedValue(new Error('server said no'));
		render(Page, { context: testContext({ user: null }).context });
		expect(await screen.findByText(failed)).toBeTruthy();
	});
});
