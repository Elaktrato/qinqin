import { testContext, type TestContext, workspacesState } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/api/client.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/client.ts')>()),
	api: vi.fn()
}));

import { goto } from '$app/navigation';
import { api } from '#lib/api/client.ts';
import { page, setUrl } from '#lib/testing/appState.svelte.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import Page from './+page.svelte';
import { load } from './+page.ts';

// What SvelteKit does on a navigation: the route's load (the open screen's chunk), then the page with its data.
async function renderPage(): Promise<ReturnType<typeof render>> {
	const data = await load({ url: page.url } as Parameters<typeof load>[0]);
	return render(Page, { context: ctx.context, props: { data: data as never, params: {} } });
}

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const journal = { id: 'journal', enabled: true, updatedAt: null };

beforeEach(() => {
	setUrl('/settings');
	ctx.session.workspaces.set({ list: [], current: null });
	ctx.session.workspaces.set(workspacesState(ctx.session.workspaces), false);
	ctx.session.workspaces.loadError = '';
	vi.mocked(api).mockImplementation((async (url: string) => {
		if (url === '/api/features') return [journal];
		if (url === '/api/account/oidc')
			return { available: false, providers: [], links: [], hasPassword: true, passkeys: 0 };
		if (url.startsWith('/api/ai/providers'))
			return { providers: [], canManageCustom: false, privateAllowed: false };
		if (url.startsWith('/api/ai'))
			return {
				key: null,
				keys: [],
				active: null,
				fake: false,
				models: [],
				available: false,
				reason: '',
				usage: { callsLastHour: 0, limitPerHour: 10, inputTokens: 0, outputTokens: 0 }
			};
		return [];
	}) as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('the Settings list (#366)', () => {
	afterEach(() => ctx.app.auth.set({ token: null, user: null }));

	it('is the account row, three sections of rows and Sign out; no tab row', async () => {
		ctx.app.auth.set({ token: 't', user: { id: 1, username: 'mei', admin: false } as never });
		const ws = { id: 1, language: 'zh', name: '', settings: {}, updatedAt: '' } as never;
		ctx.session.workspaces.set({ list: [ws], current: ws });
		await renderPage();
		expect(screen.queryByRole('tablist')).toBeNull();
		expect(screen.getByRole('heading', { level: 1, name: 'Settings' })).toBeTruthy();
		expect(screen.getByRole('link', { name: /mei/ }).getAttribute('href')).toBe('/settings?tab=account');
		expect(screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent)).toEqual([
			'Learning',
			'Your app',
			'Workspaces and content',
			'Account',
			'Help'
		]);
		expect(screen.getByRole('link', { name: /^Reading aids/ }).getAttribute('href')).toBe('/settings?tab=display');
		expect(screen.getByRole('link', { name: /^Workspaces/ }).textContent).toContain('1');
		expect(screen.queryByRole('link', { name: /Server admin/ })).toBeNull();
		expect(screen.getByRole('button', { name: 'Sign out' })).toBeTruthy();
	});

	it('an admin also has Server admin', async () => {
		ctx.app.auth.set({ token: 't', user: { id: 1, username: 'root', admin: true } as never });
		await renderPage();
		expect(screen.getByRole('link', { name: /Server admin/ }).getAttribute('href')).toBe('/settings?tab=admin');
	});

	it('a sub-screen has its head with a back link to its parent; the list stays beside it, marking it', async () => {
		setUrl('/settings?tab=password');
		await renderPage();
		expect(screen.getByRole('heading', { level: 1, name: 'Password' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back' }).getAttribute('href')).toBe('/settings?tab=account');
		const list = screen.getByRole('navigation', { name: 'Settings' });
		expect(within(list).getByRole('heading', { level: 2, name: 'Settings' })).toBeTruthy();
	});

	it('Home and navigation’s old links open Home in edit mode, #bottom-bar at the bottom bar (#493)', async () => {
		for (const [url, to] of [
			['/settings?tab=layout', '/?edit'],
			['/settings?tab=home', '/?edit'],
			['/settings?tab=layout#bottom-bar', '/?edit=bar'],
			['/settings?tab=home#bottom-bar', '/?edit=bar']
		] as const) {
			vi.mocked(goto).mockClear();
			setUrl(url);
			const { unmount } = await renderPage();
			await waitFor(() => expect(goto).toHaveBeenCalledWith(to, { replace: true }));
			unmount();
		}
	});

	it('Server admin is not opened for a member: the list', async () => {
		setUrl('/settings?tab=admin');
		await renderPage();
		expect(screen.getByRole('heading', { level: 1, name: 'Settings' })).toBeTruthy();
	});
});

describe('Settings → Workspaces (#366 WorkspaceManage, #398)', () => {
	beforeEach(() => setUrl('/settings?tab=workspaces'));

	it('lists the workspaces in the person’s order with Move up / Move down; one primary (Create)', async () => {
		const zh = { id: 1, language: 'zh', name: '', settings: {}, updatedAt: '' } as never;
		const ja = { id: 2, language: 'ja', name: '', settings: {}, updatedAt: '' } as never;
		ctx.session.workspaces.set({ list: [zh, ja], current: zh });
		ctx.session.workspaces.set(workspacesState(ctx.session.workspaces), true);
		await renderPage();
		const list = screen.getByRole('list', { name: 'Workspaces' });
		expect(within(list).getByRole('button', { name: 'Move Japanese up' })).toBeTruthy();
		expect((within(list).getByRole('button', { name: 'Move Chinese up' }) as HTMLButtonElement).disabled).toBe(
			true
		);
		expect(primaryActions(document.body)).toHaveLength(1);
		expect(screen.getByRole('button', { name: 'Create workspace' }).className).toContain('primary');
		expect(screen.getByRole('button', { name: 'Delete workspace' })).toBeTruthy();
	});

	it('a move saves the order (the switcher follows it)', async () => {
		const zh = { id: 1, language: 'zh', name: '', settings: {}, updatedAt: '' } as never;
		const ja = { id: 2, language: 'ja', name: '', settings: {}, updatedAt: '' } as never;
		ctx.session.workspaces.set({ list: [zh, ja], current: zh });
		ctx.session.workspaces.set(workspacesState(ctx.session.workspaces), true);
		const moveTo = vi.spyOn(ctx.session.workspaces, 'moveTo').mockResolvedValue();
		await renderPage();
		await fireEvent.click(screen.getByRole('button', { name: 'Move Japanese up' }));
		expect(moveTo).toHaveBeenCalledWith(2, 0);
	});

	it('shows a loading note, not "No workspaces yet.", until the list has arrived', async () => {
		await renderPage();
		expect(screen.getByText('Loading workspaces…')).toBeTruthy();
		expect(screen.queryByText('No workspaces yet.')).toBeNull();
		ctx.session.workspaces.set(workspacesState(ctx.session.workspaces), true);
		await waitFor(() => expect(screen.getByText('No workspaces yet.')).toBeTruthy());
		expect(screen.queryByText('Loading workspaces…')).toBeNull();
	});

	it("the drawer's + lands on the New workspace heading (#new-workspace, focusable by script)", async () => {
		// The route's load brought the screen: it is in the page when SvelteKit moves to the fragment.
		await renderPage();
		const heading = document.getElementById('new-workspace');
		expect(heading?.textContent).toBe('New workspace');
		expect(heading?.getAttribute('tabindex')).toBe('-1');
	});

	it('after a failed shell load: the error with Try again, and it recovers', async () => {
		ctx.session.workspaces.loadError = 'Could not load workspaces.';
		await renderPage();
		expect(screen.getByText('Could not load workspaces.')).toBeTruthy();
		vi.mocked(api).mockImplementation((async (url: string) =>
			url === '/api/workspaces'
				? [{ id: 1, language: 'zh', name: '', settings: {}, updatedAt: '' }]
				: url === '/api/features'
					? []
					: []) as never);
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		await waitFor(() => expect(screen.queryByText('Could not load workspaces.')).toBeNull());
	});
});

describe('settings page titles', () => {
	afterEach(() => {
		ctx.app.auth.set({ token: null, user: null });
		document.title = '';
	});

	it('names the Admin section in the document title', async () => {
		ctx.app.auth.set({ token: 't', user: { id: 1, username: 'root', admin: true } as never });
		setUrl('/settings?tab=admin&section=email');
		await renderPage();
		await waitFor(() => expect(document.title).toBe('Email · Server admin · Settings · qinqin'));
	});
});

describe('the AI voice on the Sound screen', () => {
	afterEach(() => ctx.app.auth.set({ token: null, user: null }));

	async function openSound(aiVoice: Record<string, unknown> | undefined): Promise<void> {
		ctx.app.auth.set({ token: 't', user: { id: 1, username: 'mei', admin: false } as never });
		const ws = { id: 1, language: 'zh', name: '', settings: aiVoice ? { aiVoice } : {}, updatedAt: '' } as never;
		ctx.session.workspaces.set({ list: [ws], current: ws });
		setUrl('/settings?tab=sound');
		await renderPage();
		await waitFor(() => expect(ctx.session.ai.knownNoKey).toBe(true));
	}

	it('is left out without an AI key while it is off', async () => {
		await openSound(undefined);
		await Promise.resolve();
		expect(screen.queryByRole('heading', { name: 'AI voice' })).toBeNull();
	});

	it('stays shown without an AI key while it is on, so it can be switched off', async () => {
		await openSound({ enabled: true, provider: 'openai' });
		expect(await screen.findByRole('heading', { name: 'AI voice' })).toBeTruthy();
		expect(
			(screen.getByRole('checkbox', { name: 'Use an AI voice where there is no recording' }) as HTMLInputElement)
				.checked
		).toBe(true);
	});

	it('is left out with the AI switch off, even while it is on', async () => {
		ctx.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		await openSound({ enabled: true, provider: 'openai' });
		await screen.findByRole('heading', { name: 'Speaking' });
		expect(screen.queryByRole('heading', { name: 'AI voice' })).toBeNull();
	});
});
