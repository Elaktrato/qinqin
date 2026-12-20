import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { installCatalogue, resetCatalogue } from '#lib/i18n/index.ts';
import de from '#lib/i18n/messages/de/index.ts';
import AddonPopup from './AddonPopup.svelte';
import type { AddonBrowser } from './browserApi';
import { HELP_URL } from './popup';
import { PopupModel } from './popupModel.svelte';

// The toolbar panel (#372) as a learner meets it: not set up, then set up with a workspace select, the big switch,
// the trigger hint and the three buttons; the token never appears.

const TOKEN = 'qq_fake_token_for_tests';
const SET_UP = { server: 'https://q.example', token: TOKEN, workspaceId: 5, trigger: 'shift' };
const ws = (id: number, language: string, name = '') => ({
	id,
	language,
	name,
	settings: {},
	updatedAt: '2026-11-01T00:00:00Z'
});
const workspaces = () =>
	new Response(JSON.stringify([ws(3, 'zh'), ws(5, 'ja', 'Reading')]), {
		status: 200,
		headers: { 'content-type': 'application/json' }
	});

type Stored = { settings?: unknown; enabled?: unknown; updateStatus?: unknown; manifest?: unknown };

function fakeBrowser(stored: Stored) {
	const state = { ...stored };
	let updateListeners: (() => void)[] = [];
	return {
		state,
		browser: {
			loadSettings: async () => state.settings,
			saveSettings: vi.fn(async (s: object) => void (state.settings = s)),
			onSettingsChange: () => () => undefined,
			loadEnabled: async () => state.enabled,
			saveEnabled: vi.fn(async (on: boolean) => void (state.enabled = on)),
			onEnabledChange: () => () => undefined,
			openOptions: vi.fn(async () => undefined),
			openTab: vi.fn(async (_url: string) => undefined),
			url: (p: string) => `chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg/${p}`,
			registerFrame: async () => false,
			claimFrame: async () => false,
			pageSettings: async () => undefined,
			onPageSettingsChange: () => () => undefined,
			loadUpdate: async () => ({ check: undefined, status: state.updateStatus, dismissed: undefined }),
			saveUpdateCheck: vi.fn(async () => undefined),
			saveUpdateDismissed: vi.fn(async (_version: string) => {
				state.updateStatus = undefined;
				updateListeners.forEach((fn) => fn());
			}),
			onUpdateChange: (fn: () => void) => {
				updateListeners.push(fn);
				return () => (updateListeners = updateListeners.filter((f) => f !== fn));
			},
			manifest: () => state.manifest ?? { version: '0.14.0' }
		} satisfies AddonBrowser
	};
}

async function show(stored: Stored) {
	const fake = fakeBrowser(stored);
	const model = new PopupModel({
		browser: fake.browser,
		fetchFn: (async () => workspaces()) as unknown as typeof fetch
	});
	const view = render(AddonPopup, { props: { model } });
	await model.load();
	await model.update.load();
	return { ...fake, model, view };
}

afterEach(() => {
	cleanup();
	resetCatalogue();
});

describe('AddonPopup', () => {
	it('not set up: says so and offers the settings; the switch and search wait', async () => {
		const { browser } = await show({});
		expect(screen.getByRole('heading', { name: 'Not set up yet' })).toBeTruthy();
		expect(screen.queryByRole('switch')).toBeNull();
		expect(screen.queryByRole('searchbox')).toBeNull();
		expect(screen.queryByRole('button', { name: 'Open qinqin' })).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Open settings' }));
		expect(browser.openOptions).toHaveBeenCalledOnce();
	});

	it('set up: the workspace, the switch with the trigger hint, and no token anywhere', async () => {
		const { view } = await show({ settings: SET_UP });
		const group = await screen.findByRole('radiogroup', { name: 'Workspace' });
		expect(
			within(group)
				.getAllByRole('radio')
				.map((o) => o.textContent)
		).toEqual(['Chinese', 'Reading (Japanese)']);
		expect(within(group).getByRole('radio', { name: 'Reading (Japanese)' }).getAttribute('aria-checked')).toBe(
			'true'
		);
		const toggle = screen.getByRole('switch', { name: 'Look up words' });
		expect(toggle.getAttribute('aria-checked')).toBe('true');
		expect(screen.getByText('Hold Shift and point at a word to look it up.')).toBeTruthy();
		expect(screen.getByText('q.example · signed in')).toBeTruthy();
		expect(view.container.innerHTML).not.toContain(TOKEN);
	});

	it('the switch turns lookups off and says so; the workspace select stores the choice', async () => {
		const { state } = await show({ settings: SET_UP });
		const toggle = (await screen.findByRole('switch')) as HTMLInputElement;
		await fireEvent.click(toggle);
		expect(state.enabled).toBe(false);
		expect(toggle.getAttribute('aria-checked')).toBe('false');
		expect(screen.getByText('Lookups are off on every page.')).toBeTruthy();
		await fireEvent.click(screen.getByRole('radio', { name: 'Chinese' }));
		expect(state.settings).toEqual({ ...SET_UP, workspaceId: 3 });
	});

	it('the search field opens its word on the server; Open qinqin opens the server; Help opens the wiki', async () => {
		const { browser } = await show({ settings: { ...SET_UP, trigger: 'none' }, enabled: true });
		expect(await screen.findByText('Point at a word to look it up.')).toBeTruthy();
		const field = screen.getByRole('searchbox', { name: 'Word to look up' });
		await fireEvent.input(field, { target: { value: '水' } });
		await fireEvent.submit(field.closest('form')!);
		await fireEvent.click(screen.getByRole('button', { name: 'Open qinqin' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Help' }));
		expect(browser.openTab.mock.calls.map((c) => c[0])).toEqual([
			'https://q.example/search?q=%E6%B0%B4',
			'https://q.example/',
			HELP_URL
		]);
	});

	it('speaks the installed catalogue (German here)', async () => {
		installCatalogue('de', de);
		await show({ settings: { ...SET_UP, trigger: 'alt' }, enabled: false });
		expect(await screen.findByRole('switch', { name: 'Wörter nachschlagen' })).toBeTruthy();
		expect(screen.getByText('Das Nachschlagen ist auf allen Seiten ausgeschaltet.')).toBeTruthy();
	});

	// #754: the update notice, a calm line under the head, in a Chromium browser.
	it('a newer release: one line, the two steps, the release page and Later', async () => {
		const { browser } = await show({ settings: SET_UP, updateStatus: { checkedAt: 1, latest: '0.15.0' } });
		const notice = await screen.findByRole('region', { name: 'Version 0.15.0 is available.' });
		expect(within(notice).getByText(/unzip it into the add-on's folder over the old files/)).toBeTruthy();
		await fireEvent.click(within(notice).getByRole('button', { name: 'Release page' }));
		expect(browser.openTab).toHaveBeenCalledWith('https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0');
		await fireEvent.click(within(notice).getByRole('button', { name: 'Later' }));
		expect(browser.saveUpdateDismissed).toHaveBeenCalledWith('0.15.0');
	});

	it('shows the notice before the add-on is set up too, and never in Firefox', async () => {
		await show({ updateStatus: { checkedAt: 1, latest: '0.15.0' } });
		expect(await screen.findByText('Version 0.15.0 is available.')).toBeTruthy();
		cleanup();
		await show({
			settings: SET_UP,
			updateStatus: { checkedAt: 1, latest: '0.15.0' },
			manifest: {
				version: '0.14.0',
				browser_specific_settings: { gecko: { update_url: 'https://x.example/u.json' } }
			}
		});
		await screen.findByRole('switch', { name: 'Look up words' });
		expect(screen.queryByText(/is available/)).toBeNull();
	});
});
