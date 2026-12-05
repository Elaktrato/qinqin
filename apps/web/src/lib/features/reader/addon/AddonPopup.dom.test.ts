import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { installCatalogue, resetCatalogue } from '#lib/i18n/index.ts';
import de from '#lib/i18n/messages/de.json';
import AddonPopup from './AddonPopup.svelte';
import type { AddonBrowser } from './browserApi';
import { HELP_URL } from './popup';
import { PopupModel } from './popupModel.svelte';

// The toolbar panel (#372) as a learner meets it: not set up, then set up with a workspace select, the big switch,
// the trigger hint and the three buttons; the token never appears.

const TOKEN = 'qq_fake_token_for_tests';
const SET_UP = { server: 'https://q.example', token: TOKEN, workspaceId: 5, trigger: 'shift' };
const ws = (id: number, language: string, name = '') => ({ id, language, name, settings: {}, updatedAt: '2026-11-01T00:00:00Z' });
const workspaces = () =>
	new Response(JSON.stringify([ws(3, 'zh'), ws(5, 'ja', 'Reading')]), { status: 200, headers: { 'content-type': 'application/json' } });

function fakeBrowser(stored: { settings?: unknown; enabled?: unknown }) {
	const state = { ...stored };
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
			onPageSettingsChange: () => () => undefined
		} satisfies AddonBrowser
	};
}

async function show(stored: { settings?: unknown; enabled?: unknown }) {
	const fake = fakeBrowser(stored);
	const model = new PopupModel({ browser: fake.browser, fetchFn: (async () => workspaces()) as unknown as typeof fetch });
	const view = render(AddonPopup, { props: { model } });
	await model.load();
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
		expect((screen.getByRole('button', { name: 'Search' }) as HTMLButtonElement).disabled).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Open settings' }));
		expect(browser.openOptions).toHaveBeenCalledOnce();
	});

	it('set up: the workspace, the switch with the trigger hint, and no token anywhere', async () => {
		const { view } = await show({ settings: SET_UP });
		const select = (await screen.findByLabelText('Workspace')) as HTMLSelectElement;
		expect(select.value).toBe('5');
		expect([...select.options].map((o) => o.textContent)).toEqual(['Chinese', 'Reading (Japanese)']);
		const toggle = screen.getByRole('switch', { name: 'Look up words' }) as HTMLInputElement;
		expect(toggle.checked).toBe(true);
		expect(view.container.textContent).toContain('On');
		expect(screen.getByText('Hold Shift and point at a word to look it up.')).toBeTruthy();
		expect(toggle.getAttribute('aria-describedby')).toBe('popup-hint');
		expect(view.container.innerHTML).not.toContain(TOKEN);
	});

	it('the switch turns lookups off and says so; the workspace select stores the choice', async () => {
		const { state, view } = await show({ settings: SET_UP });
		const toggle = (await screen.findByRole('switch')) as HTMLInputElement;
		await fireEvent.click(toggle);
		expect(state.enabled).toBe(false);
		expect(toggle.checked).toBe(false);
		expect(view.container.textContent).toContain('Off');
		expect(screen.getByText('Lookups are off on every page.')).toBeTruthy();
		await fireEvent.change(screen.getByLabelText('Workspace'), { target: { value: '3' } });
		expect(state.settings).toEqual({ ...SET_UP, workspaceId: 3 });
	});

	it('Search opens a field whose word opens on the server; Help opens the wiki', async () => {
		const { browser } = await show({ settings: { ...SET_UP, trigger: 'none' }, enabled: true });
		expect(await screen.findByText('Point at a word to look it up.')).toBeTruthy();
		const search = screen.getByRole('button', { name: 'Search' });
		await fireEvent.click(search);
		expect(search.getAttribute('aria-expanded')).toBe('true');
		const field = screen.getByLabelText('Word to look up');
		await vi.waitFor(() => expect(document.activeElement).toBe(field));
		await fireEvent.input(field, { target: { value: '水' } });
		await fireEvent.submit(field.closest('form')!);
		await fireEvent.click(screen.getByRole('button', { name: 'Help' }));
		expect(browser.openTab.mock.calls.map((c) => c[0])).toEqual(['https://q.example/search?q=%E6%B0%B4', HELP_URL]);
	});

	it('speaks the installed catalogue (German here)', async () => {
		installCatalogue('de', de);
		await show({ settings: { ...SET_UP, trigger: 'alt' }, enabled: false });
		expect(await screen.findByRole('switch', { name: 'Wörter nachschlagen' })).toBeTruthy();
		expect(screen.getByText('Das Nachschlagen ist auf allen Seiten ausgeschaltet.')).toBeTruthy();
	});
});
