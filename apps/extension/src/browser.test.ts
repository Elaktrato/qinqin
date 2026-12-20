import { afterEach, describe, expect, it } from 'vitest';
import { ext, webExtension } from './browser';
import { fakeExt, settle } from './fakeExt';

// The add-on's adapter over the WebExtension API (#416): the settings and the switch in `storage.local`, the frame
// keys and page settings asked of the background, and which runtime messages count as the background's.

const g = globalThis as { browser?: unknown; chrome?: unknown };
afterEach(() => {
	delete g.browser;
	delete g.chrome;
});

function install() {
	const fake = fakeExt();
	g.chrome = fake.api;
	return { fake, browser: webExtension() };
}

describe('ext', () => {
	it('takes `browser` (Firefox) over `chrome` (Chromium)', () => {
		const firefox = fakeExt('firefox').api;
		const chromium = fakeExt('chromium').api;
		g.chrome = chromium;
		expect(ext()).toBe(chromium);
		g.browser = firefox;
		expect(ext()).toBe(firefox);
	});
});

describe('webExtension update keys (#754)', () => {
	it('keeps the switch, the status and Later under their own keys, and tells their changes once per write', async () => {
		const { fake, browser } = install();
		const seen: number[] = [];
		const off = browser.onUpdateChange(() => seen.push(1));
		await browser.saveUpdateCheck(false);
		await browser.saveUpdateDismissed('0.15.0');
		await fake.api.storage.local.set({ updateStatus: { checkedAt: 1, latest: '0.15.0' }, updateCheck: true });
		await browser.saveEnabled(true);
		expect(seen).toHaveLength(3);
		expect(await browser.loadUpdate()).toEqual({
			check: true,
			status: { checkedAt: 1, latest: '0.15.0' },
			dismissed: '0.15.0'
		});
		off();
		await browser.saveUpdateCheck(false);
		expect(seen).toHaveLength(3);
		expect(browser.manifest()).toEqual({ version: '0.14.0' });
	});
});

describe('webExtension storage', () => {
	it('keeps the settings and the switch under their own keys in storage.local', async () => {
		const { fake, browser } = install();
		expect(await browser.loadSettings()).toBeUndefined();
		expect(await browser.loadEnabled()).toBeUndefined();
		await browser.saveSettings({ server: 'https://qinqin.example' });
		await browser.saveEnabled(false);
		expect(fake.api.storage.local.data).toEqual({
			settings: { server: 'https://qinqin.example' },
			enabled: false
		});
		expect(await browser.loadSettings()).toEqual({ server: 'https://qinqin.example' });
		expect(await browser.loadEnabled()).toBe(false);
	});

	it('tells a change of the settings and of the switch apart, only in storage.local, until unsubscribed', async () => {
		const { fake, browser } = install();
		const seen: string[] = [];
		const offSettings = browser.onSettingsChange(() => seen.push('settings'));
		browser.onEnabledChange(() => seen.push('enabled'));
		await browser.saveEnabled(true);
		await browser.saveSettings({});
		await fake.api.storage.session.set({ settings: {} });
		expect(seen).toEqual(['enabled', 'settings']);
		offSettings();
		await browser.saveSettings({});
		expect(seen).toEqual(['enabled', 'settings']);
	});
});

describe('webExtension pages and tabs', () => {
	it('opens the options page, a tab, and makes the add-on URLs', async () => {
		const { fake, browser } = install();
		await browser.openOptions();
		await browser.openTab('https://qinqin.example/words/1');
		expect(fake.opened).toEqual(['options', 'https://qinqin.example/words/1']);
		expect(browser.url('frame.html')).toBe('chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg/frame.html');
	});
});

describe('webExtension messages to the background', () => {
	const KEY = '0123456789abcdef0123456789abcdef';

	it('registers and claims a frame key with a qinqin message; only a literal true counts', async () => {
		const { fake, browser } = install();
		fake.answerWith(async () => true);
		expect(await browser.registerFrame(KEY)).toBe(true);
		expect(await browser.claimFrame(KEY)).toBe(true);
		expect(fake.sent).toEqual([
			{ qinqin: 1, type: 'registerFrame', key: KEY },
			{ qinqin: 1, type: 'claimFrame', key: KEY }
		]);
		fake.answerWith(async () => 'true');
		expect(await browser.claimFrame(KEY)).toBe(false);
	});

	it('treats a background that is gone (a rejected message) as no', async () => {
		const { fake, browser } = install();
		fake.answerWith(async () => {
			throw new Error('Could not establish connection. Receiving end does not exist.');
		});
		expect(await browser.registerFrame(KEY)).toBe(false);
		expect(await browser.pageSettings()).toBeUndefined();
	});

	it('treats a send that throws at once (the add-on was updated under the page) as no, without rejecting', async () => {
		const { fake, browser } = install();
		fake.answerWith(() => {
			throw new Error('Extension context invalidated.');
		});
		expect(await browser.registerFrame(KEY)).toBe(false);
		expect(await browser.claimFrame(KEY)).toBe(false);
		expect(await browser.pageSettings()).toBeUndefined();
	});

	it('asks for the page settings', async () => {
		const { fake, browser } = install();
		const answer = { qinqin: 1, type: 'pageSettings', configured: true, enabled: true, trigger: 'alt' };
		fake.answerWith(async () => answer);
		expect(await browser.pageSettings()).toEqual(answer);
		expect(fake.sent).toEqual([{ qinqin: 1, type: 'pageSettings' }]);
	});
});

describe('webExtension page settings pushed by the background', () => {
	it('takes them only from the add-on itself outside a tab, until unsubscribed', async () => {
		const { fake, browser } = install();
		const got: unknown[] = [];
		const off = browser.onPageSettingsChange((m) => got.push(m));
		const id = fake.api.runtime.id;
		const answers = [
			...fake.deliver('from the background', { id }),
			...fake.deliver('from a content script', { id, tab: { id: 3 } }),
			...fake.deliver('from another add-on', { id: 'someone-else' })
		];
		await settle();
		expect(got).toEqual(['from the background']);
		expect(answers, 'the listener never holds the channel open').toEqual([undefined, undefined, undefined]);
		off();
		fake.deliver('after unsubscribing', { id });
		expect(got).toEqual(['from the background']);
	});
});
