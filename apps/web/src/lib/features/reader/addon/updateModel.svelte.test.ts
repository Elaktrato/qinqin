import { describe, expect, it, vi } from 'vitest';
import type { AddonBrowser } from './browserApi';
import { UpdateModel } from './updateModel.svelte';

// The update notice's state on the toolbar panel and the options page (#754): what the background stored, the
// switch, Later and the release page. It never sends a request itself (the background does).

const CHROMIUM = { version: '0.14.0' };
const FIREFOX = {
	version: '0.14.0',
	browser_specific_settings: { gecko: { id: 'lookup-addon@qinqin', update_url: 'https://x.example/updates.json' } }
};
const NEWER = { checkedAt: 1, latest: '0.15.0' };

type Stored = { updateCheck?: unknown; updateStatus?: unknown; updateDismissed?: unknown };

function fakeUpdates(stored: Stored = {}, manifest: unknown = CHROMIUM) {
	const state: Stored = { ...stored };
	let listeners: (() => void)[] = [];
	const fire = () => listeners.forEach((fn) => fn());
	const browser = {
		loadUpdate: async () => ({
			check: state.updateCheck,
			status: state.updateStatus,
			dismissed: state.updateDismissed
		}),
		saveUpdateCheck: vi.fn(async (on: boolean) => {
			state.updateCheck = on;
			fire();
		}),
		saveUpdateDismissed: vi.fn(async (version: string) => {
			state.updateDismissed = version;
			fire();
		}),
		onUpdateChange: (fn: () => void) => {
			listeners.push(fn);
			return () => (listeners = listeners.filter((f) => f !== fn));
		},
		manifest: () => manifest,
		openTab: vi.fn(async (_url: string) => undefined)
	} satisfies Pick<
		AddonBrowser,
		'loadUpdate' | 'saveUpdateCheck' | 'saveUpdateDismissed' | 'onUpdateChange' | 'manifest' | 'openTab'
	>;
	return { state, browser, fire };
}

describe('UpdateModel', () => {
	it('shows a newer release the background found, and opens its page', async () => {
		const { browser } = fakeUpdates({ updateStatus: NEWER });
		const model = new UpdateModel({ browser });
		await model.load();
		expect(model.shown).toBe(true);
		expect(model.checking).toBe(true);
		expect(model.notice).toEqual({
			version: '0.15.0',
			page: 'https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0'
		});
		await model.openRelease();
		expect(browser.openTab).toHaveBeenCalledWith('https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0');
	});

	it('Later stores the version and hides the notice until a newer one', async () => {
		const { browser, state } = fakeUpdates({ updateStatus: NEWER });
		const model = new UpdateModel({ browser });
		const stop = model.start();
		await vi.waitFor(() => expect(model.notice).not.toBeNull());
		await model.later();
		expect(state.updateDismissed).toBe('0.15.0');
		await vi.waitFor(() => expect(model.notice).toBeNull());
		state.updateStatus = { checkedAt: 2, latest: '0.16.0' };
		await model.load();
		expect(model.notice?.version).toBe('0.16.0');
		stop();
	});

	it('the switch: on by default; off is stored and hides the notice', async () => {
		const { browser, state } = fakeUpdates({ updateStatus: NEWER });
		const model = new UpdateModel({ browser });
		model.start();
		await vi.waitFor(() => expect(model.notice).not.toBeNull());
		await model.setChecking(false);
		expect(state.updateCheck).toBe(false);
		await vi.waitFor(() => expect(model.notice).toBeNull());
		expect(model.checking).toBe(false);
	});

	it('Firefox updates the add-on itself: no switch and no notice', async () => {
		const { browser } = fakeUpdates({ updateStatus: NEWER }, FIREFOX);
		const model = new UpdateModel({ browser });
		await model.load();
		expect(model.shown).toBe(false);
		expect(model.notice).toBeNull();
	});
});
