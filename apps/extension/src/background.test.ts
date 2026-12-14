import { afterEach, describe, expect, it, vi } from 'vitest';
import { ICON_PATH } from '#lib/features/reader/addon/index.ts';
import { fakeExt, settle } from './fakeExt';

// The add-on's background (#416): it answers the content script's and the frame's runtime messages through
// AddonWorker, pushes the page's part of the settings to every tab when they or the switch change, and paints the
// toolbar button. background.ts runs at import, so each test loads it afresh against its own fake browser.

const g = globalThis as { browser?: unknown; chrome?: unknown };
afterEach(() => {
	delete g.browser;
	delete g.chrome;
});

const SETTINGS = { server: 'https://qinqin.example', token: 'qq_fake_token_for_tests', workspaceId: 3, trigger: 'alt' };
const KEY = '0123456789abcdef0123456789abcdef';

async function start(seed: Record<string, unknown> = {}) {
	const fake = fakeExt();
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
