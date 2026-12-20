import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ICON_PATH } from '#lib/features/reader/addon/index.ts';
import { fakeExt, settle } from './fakeExt';

// The add-on's background (#416): it answers the content script's and the frame's runtime messages through
// AddonWorker, pushes the page's part of the settings to every tab when they or the switch change, and paints the
// toolbar button. background.ts runs at import, so each test loads it afresh against its own fake browser.

const g = globalThis as { browser?: unknown; chrome?: unknown };
const RELEASES_LATEST = 'https://api.github.com/repos/Elaktrato/qinqin/releases/latest';
/** Every request the background sends (#754: GitHub's latest release, and nothing else here). */
let requests: string[] = [];
let latestTag = 'v0.14.0';
beforeEach(() => {
	requests = [];
	latestTag = 'v0.14.0';
	vi.stubGlobal(
		'fetch',
		vi.fn(async (url: string) => {
			requests.push(url);
			return new Response(JSON.stringify({ tag_name: latestTag, draft: false, prerelease: false }), {
				status: 200
			});
		})
	);
});
afterEach(() => {
	delete g.browser;
	delete g.chrome;
	vi.unstubAllGlobals();
});

const SETTINGS = { server: 'https://qinqin.example', token: 'qq_fake_token_for_tests', workspaceId: 3, trigger: 'alt' };
const KEY = '0123456789abcdef0123456789abcdef';

async function start(seed: Record<string, unknown> = {}, manifest?: object) {
	const fake = fakeExt(undefined, manifest);
	Object.assign(fake.api.storage.local.data, seed);
	g.chrome = fake.api;
	vi.resetModules();
	await import('./background');
	await settle();
	return fake;
}

/** ask delivers a runtime message and waits for the answer sendResponse got (or for none). */
async function ask(fake: Awaited<ReturnType<typeof start>>, message: unknown, sender: object) {
	const answers: unknown[] = [];
	const kept = fake.deliver(message, sender, (a) => answers.push(a));
	await settle();
	return { kept, answers };
}

describe('background messages', () => {
	it('answers its own messages asynchronously and leaves other messages to other listeners', async () => {
		const fake = await start({ settings: SETTINGS });
		const id = fake.api.runtime.id;

		const settings = await ask(fake, { qinqin: 1, type: 'pageSettings' }, { id, tab: { id: 4 } });
		expect(settings.kept).toEqual([true]);
		expect(settings.answers).toEqual([
			{ qinqin: 1, type: 'pageSettings', configured: true, enabled: true, trigger: 'alt' }
		]);
		expect(JSON.stringify(settings.answers), 'never the token').not.toContain('qq_fake');

		const junk = await ask(fake, { type: 'pageSettings' }, { id });
		expect(junk.kept).toEqual([undefined]);
		expect(junk.answers).toEqual([]);

		const foreign = await ask(fake, { qinqin: 1, type: 'pageSettings' }, { id: 'another-addon' });
		expect(foreign.kept).toEqual([undefined]);
	});

	it('registers a frame key for a content script in storage.session, and its frame claims it', async () => {
		const fake = await start({ settings: SETTINGS });
		const id = fake.api.runtime.id;
		const content = { id, url: 'https://site.example/page', tab: { id: 7 } };
		const frame = { id, url: `chrome-extension://${id}/frame.html#${KEY}`, tab: { id: 7 } };

		expect((await ask(fake, { qinqin: 1, type: 'registerFrame', key: KEY }, content)).answers).toEqual([true]);
		expect(Object.keys(fake.api.storage.session.data)).toEqual([`frameKey:${KEY}`]);
		expect((await ask(fake, { qinqin: 1, type: 'claimFrame', key: KEY }, frame)).answers).toEqual([true]);
		expect((await ask(fake, { qinqin: 1, type: 'claimFrame', key: KEY }, frame)).answers).toEqual([false]);
	});
});

describe('background pushes and paints', () => {
	it('sends the page settings to every tab with an id when the settings change', async () => {
		const fake = await start();
		await fake.api.storage.local.set({ settings: SETTINGS });
		await settle();
		const message = { qinqin: 1, type: 'pageSettings', configured: true, enabled: true, trigger: 'alt' };
		expect(fake.tabMessages).toEqual([
			{ tab: 1, message },
			{ tab: 2, message }
		]);
	});

	it('paints the add-on icon at start, at browser start and on install, and pushes when the switch turns on', async () => {
		const fake = await start({ settings: SETTINGS, enabled: true });
		expect(fake.icons).toEqual([{ path: ICON_PATH }]);
		for (const fn of fake.api.runtime.onStartup.listeners) fn();
		for (const fn of fake.api.runtime.onInstalled.listeners) fn();
		await settle();
		expect(fake.icons).toHaveLength(3);

		fake.tabMessages.length = 0;
		await fake.api.storage.local.set({ enabled: true });
		await settle();
		expect(fake.tabMessages.map((m) => m.tab)).toEqual([1, 2]);
		expect(fake.icons).toHaveLength(4);
	});

	it('keeps the icon when the dimmed copy cannot be drawn, and still tells the tabs the switch is off', async () => {
		const fake = await start({ settings: SETTINGS, enabled: true });
		fake.icons.length = 0;
		// Node has no createImageBitmap or OffscreenCanvas, as a browser that cannot draw the dimmed icon.
		await fake.api.storage.local.set({ enabled: false });
		await settle();
		expect(fake.icons).toEqual([]);
		expect(fake.tabMessages.map((m) => (m.message as { enabled: boolean }).enabled)).toEqual([false, false]);
	});
});

// #754: the update notice of a Chromium add-on. The background asks GitHub when it starts and when a page asks for its
// settings, at most once a day, and paints a dot on the toolbar button while a newer release is known.
describe('background update check', () => {
	const FIREFOX = {
		version: '0.14.0',
		browser_specific_settings: {
			gecko: { id: 'lookup-addon@qinqin', update_url: 'https://x.example/updates.json' }
		}
	};

	it('asks GitHub once at start and paints the dot for a newer release', async () => {
		latestTag = 'v0.15.0';
		const fake = await start({ settings: SETTINGS });
		await vi.waitFor(() => expect(fake.badges.at(-1)).toBe('•'));
		expect(requests).toEqual([RELEASES_LATEST]);
		expect(fake.api.storage.local.data.updateStatus).toMatchObject({ latest: '0.15.0' });
	});

	it('no dot for the version it runs, and no second request the same day, however many pages ask', async () => {
		const fake = await start({ settings: SETTINGS });
		await vi.waitFor(() => expect(requests).toHaveLength(1));
		for (let i = 0; i < 3; i++)
			await ask(fake, { qinqin: 1, type: 'pageSettings' }, { id: fake.api.runtime.id, tab: { id: 4 } });
		expect(requests).toHaveLength(1);
		expect(fake.badges.at(-1)).toBe('');
	});

	it('a page that asks for its settings a day later starts the next check', async () => {
		const fake = await start({
			settings: SETTINGS,
			updateStatus: { checkedAt: Date.now() - 1000, latest: '0.14.0' }
		});
		expect(requests).toEqual([]);
		fake.api.storage.local.data.updateStatus = { checkedAt: Date.now() - 25 * 60 * 60 * 1000, latest: '0.14.0' };
		await ask(fake, { qinqin: 1, type: 'pageSettings' }, { id: fake.api.runtime.id, tab: { id: 4 } });
		await vi.waitFor(() => expect(requests).toEqual([RELEASES_LATEST]));
	});

	it('sends nothing with the switch off, and clears the dot when it goes off or on Later', async () => {
		const off = await start({ settings: SETTINGS, updateCheck: false });
		await settle();
		expect(requests).toEqual([]);
		expect(off.badges.at(-1) ?? '').toBe('');

		const fake = await start({ settings: SETTINGS, updateStatus: { checkedAt: Date.now(), latest: '0.15.0' } });
		await vi.waitFor(() => expect(fake.badges.at(-1)).toBe('•'));
		await fake.api.storage.local.set({ updateDismissed: '0.15.0' });
		await vi.waitFor(() => expect(fake.badges.at(-1)).toBe(''));
		await fake.api.storage.local.set({ updateDismissed: '0.14.0', updateCheck: false });
		await settle();
		expect(fake.badges.at(-1)).toBe('');
		expect(requests).toEqual([]);
	});

	it('sends nothing while the browser is offline', async () => {
		vi.stubGlobal('navigator', { onLine: false });
		await start({ settings: SETTINGS });
		await settle();
		expect(requests).toEqual([]);
	});

	it('Firefox updates the add-on itself: no request and no dot', async () => {
		const fake = await start({ settings: SETTINGS, updateStatus: { checkedAt: 1, latest: '0.15.0' } }, FIREFOX);
		await ask(fake, { qinqin: 1, type: 'pageSettings' }, { id: fake.api.runtime.id, tab: { id: 4 } });
		await settle();
		expect(requests).toEqual([]);
		expect(fake.badges).toEqual([]);
	});
});
