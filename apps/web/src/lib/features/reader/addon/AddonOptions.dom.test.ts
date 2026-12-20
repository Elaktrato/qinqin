import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { installCatalogue, resetCatalogue } from '#lib/i18n/index.ts';
import ja from '#lib/i18n/messages/ja/index.ts';
import AddonOptions from './AddonOptions.svelte';
import type { AddonBrowser } from './browserApi';
import { UpdateModel } from './updateModel.svelte';

// The options page's Updates section (#754): in a Chromium browser the switch "Check for add-on updates" (on by
// default) and, when a newer release is known, the notice; in Firefox, which updates the add-on itself, neither.

type Stored = { updateCheck?: unknown; updateStatus?: unknown; manifest?: unknown };

function fakeBrowser(stored: Stored) {
	const state = { ...stored };
	let listeners: (() => void)[] = [];
	const fire = () => listeners.forEach((fn) => fn());
	const browser = {
		loadSettings: async () => undefined,
		saveSettings: vi.fn(async () => undefined),
		onSettingsChange: () => () => undefined,
		loadEnabled: async () => undefined,
		saveEnabled: async () => undefined,
		onEnabledChange: () => () => undefined,
		openOptions: async () => undefined,
		openTab: vi.fn(async (_url: string) => undefined),
		url: (p: string) => `chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg/${p}`,
		registerFrame: async () => false,
		claimFrame: async () => false,
		pageSettings: async () => undefined,
		onPageSettingsChange: () => () => undefined,
		loadUpdate: async () => ({ check: state.updateCheck, status: state.updateStatus, dismissed: undefined }),
		saveUpdateCheck: vi.fn(async (on: boolean) => {
			state.updateCheck = on;
			fire();
		}),
		saveUpdateDismissed: vi.fn(async () => undefined),
		onUpdateChange: (fn: () => void) => {
			listeners.push(fn);
			return () => (listeners = listeners.filter((f) => f !== fn));
		},
		manifest: () => state.manifest ?? { version: '0.14.0' }
	} satisfies AddonBrowser;
	return { state, browser };
}

function show(stored: Stored) {
	const fake = fakeBrowser(stored);
	const update = new UpdateModel({ browser: fake.browser });
	render(AddonOptions, { props: { browser: fake.browser, fetchFn: vi.fn() as unknown as typeof fetch, update } });
	return fake;
}

afterEach(() => {
	cleanup();
	resetCatalogue();
});

describe('AddonOptions: updates', () => {
	it('the switch is on by default and says what it sends; off is stored', async () => {
		const { state } = show({});
		const updates = await screen.findByRole('region', { name: 'Updates' });
		const toggle = within(updates).getByRole('switch', { name: /Check for add-on updates/ });
		expect(toggle.getAttribute('aria-checked')).toBe('true');
		expect(within(updates).getByText(/Once a day the add-on asks GitHub/)).toBeTruthy();
		await fireEvent.click(toggle);
		expect(state.updateCheck).toBe(false);
		expect(toggle.getAttribute('aria-checked')).toBe('false');
	});

	it('a newer release: the notice with the release page', async () => {
		const { browser } = show({ updateStatus: { checkedAt: 1, latest: '0.15.0' } });
		const notice = await screen.findByRole('region', { name: 'Version 0.15.0 is available.' });
		await fireEvent.click(within(notice).getByRole('button', { name: 'Release page' }));
		expect(browser.openTab).toHaveBeenCalledWith('https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0');
	});

	it('Firefox: no Updates section', async () => {
		show({
			updateStatus: { checkedAt: 1, latest: '0.15.0' },
			manifest: {
				version: '0.14.0',
				browser_specific_settings: { gecko: { update_url: 'https://x.example/u.json' } }
			}
		});
		await screen.findByRole('heading', { name: 'Lookup add-on' });
		await Promise.resolve();
		expect(screen.queryByRole('region', { name: 'Updates' })).toBeNull();
		expect(screen.queryByText(/is available/)).toBeNull();
	});

	it('speaks the installed catalogue (Japanese here)', async () => {
		installCatalogue('ja', ja);
		show({ updateStatus: { checkedAt: 1, latest: '0.15.0' } });
		expect(await screen.findByText('バージョン0.15.0が公開されています。')).toBeTruthy();
	});
});
