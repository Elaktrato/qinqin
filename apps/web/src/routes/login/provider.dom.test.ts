import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';

// Sign-in providers on the sign-in page (#337): the buttons, leaving for the
// provider with the binding kept, and the return with #oidc=<handoff>.
vi.mock('#lib/api/account.ts', () => ({ getAuthOptions: vi.fn() }));
vi.mock('#lib/api/mfa.ts', () => ({ mfaSendEmail: vi.fn(), emailLoginStart: vi.fn() }));
vi.mock('#lib/api/oidc.ts', () => ({ startProviderSignIn: vi.fn(), completeProvider: vi.fn() }));
const shell = vi.hoisted(() => ({ on: false }));
vi.mock('#lib/native/shell.ts', () => ({ isShell: () => shell.on }));

import { getAuthOptions } from '#lib/api/account.ts';
import { completeProvider, startProviderSignIn } from '#lib/api/oidc.ts';
import { OIDC_FLOW_KEY } from '#lib/account/oidcFlow.ts';
import Page from './+page.svelte';

let ctx: TestContext;
const options = {
	registration: 'closed',
	emailPolicy: 'off',
	passwordReset: false,
	emailCodeLogin: false,
	passwordMinLength: 10,
	providers: [{ slug: 'kc', name: 'Keycloak' }]
};

beforeEach(() => {
	ctx = testContext({ user: null });
	ctx.app.auth.completeLogin = vi.fn().mockResolvedValue({ kind: 'session' });
	vi.mocked(getAuthOptions).mockResolvedValue(options as never);
	sessionStorage.clear();
	shell.on = false;
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	history.replaceState(null, '', '/');
});

describe('provider buttons', () => {
	it('starts the provider sign-in and keeps the binding in this tab', async () => {
		const assign = vi.fn();
		vi.spyOn(window, 'location', 'get').mockReturnValue({
			...window.location,
			assign,
			hash: '',
			pathname: '/login',
			search: ''
		} as Location);
		vi.mocked(startProviderSignIn).mockResolvedValue({
			url: 'https://id.example.org/authorize?x',
			binding: 'bind-1',
			expiresAt: ''
		});
		render(Page, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Continue with Keycloak' }));
		await waitFor(() => expect(assign).toHaveBeenCalledWith('https://id.example.org/authorize?x'));
		expect(startProviderSignIn).toHaveBeenCalledWith('kc', {});
		expect(JSON.parse(sessionStorage.getItem(OIDC_FLOW_KEY)!).binding).toBe('bind-1');
		vi.restoreAllMocks();
	});

	it('shows no provider button in the Android shell', async () => {
		shell.on = true;
		render(Page, { context: ctx.context });
		await screen.findByRole('button', { name: 'Sign in' });
		await new Promise((r) => setTimeout(r, 10));
		expect(screen.queryByRole('button', { name: 'Continue with Keycloak' })).toBeNull();
	});
});

describe('the return from the provider', () => {
	it('completes with the kept binding, signs in, and strips the fragment', async () => {
		sessionStorage.setItem(OIDC_FLOW_KEY, JSON.stringify({ binding: 'bind-1', pending: { kind: 'signIn' } }));
		history.replaceState(null, '', '/login#oidc=handoff-1');
		const body = { status: 'ok', session: 'k'.repeat(32), user: {} };
		vi.mocked(completeProvider).mockResolvedValue(body as never);
		render(Page, { context: ctx.context });
		await waitFor(() => expect(ctx.app.auth.completeLogin).toHaveBeenCalledWith(body));
		expect(completeProvider).toHaveBeenCalledWith('handoff-1', 'bind-1', false);
		expect(location.hash).toBe('');
		expect(sessionStorage.getItem(OIDC_FLOW_KEY)).toBeNull();
	});

	it('says why when the account is not linked', async () => {
		sessionStorage.setItem(OIDC_FLOW_KEY, JSON.stringify({ binding: 'bind-1' }));
		history.replaceState(null, '', '/login#oidc=handoff-1');
		vi.mocked(completeProvider).mockRejectedValue(
			new ApiError(403, JSON.stringify({ error: 'oidc_not_linked', message: 'm' }))
		);
		render(Page, { context: ctx.context });
		expect((await screen.findByRole('alert')).textContent).toContain(
			'No qinqin account is linked to this account yet'
		);
	});

	it('says why a callback failed, and why a flow from another tab cannot finish', async () => {
		history.replaceState(null, '', '/login#oidc-error=cancelled');
		render(Page, { context: ctx.context });
		expect((await screen.findByRole('alert')).textContent).toBe('The sign-in was cancelled.');
		cleanup();
		history.replaceState(null, '', '/login#oidc=handoff-2');
		render(Page, { context: ctx.context });
		expect((await screen.findByRole('alert')).textContent).toContain('same browser tab');
		expect(completeProvider).not.toHaveBeenCalled();
	});
});
