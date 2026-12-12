import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/addon/messages.json';
import {
	AddonWorker,
	FRAME_KEY_TTL_MS,
	parsePageSettingsMessage,
	parseWorkerMessage,
	type KeyStore,
	type Sender
} from './worker';

// The add-on's background (#58): a frame key counts only when the add-on's own content script registered it, and
// the frame page claims it once, in time, in the same tab. A page that embeds frame.html with a key it chose has no
// way to register one (runtime messaging is extension-only), so its frame gets nothing.

const ID = 'keaehilnhkohflebpfgbkgehngcoecpg';
const KEY = '0123456789abcdef0123456789abcdef';
const CONTENT: Sender = { id: ID, url: 'https://site.example/page', tab: { id: 7 } };
const FRAME: Sender = { id: ID, url: `chrome-extension://${ID}/frame.html#${KEY}`, tab: { id: 7 } };
const SETTINGS = { server: 'https://qinqin.example', token: 'qq_fake_token_for_tests', workspaceId: 3, trigger: 'alt' };

function memoryStore(): KeyStore & { data: Record<string, unknown> } {
	const data: Record<string, unknown> = {};
	return {
		data,
		get: async (key) => (key === null ? { ...data } : key in data ? { [key]: data[key] } : {}),
		set: async (items) => void Object.assign(data, items),
		remove: async (keys) => {
			for (const k of Array.isArray(keys) ? keys : [keys]) delete data[k];
		}
	};
}

function worker(now = { t: 1000 }, enabled: unknown = undefined) {
	const store = memoryStore();
	const w = new AddonWorker({
		extensionId: ID,
		store,
		loadSettings: async () => SETTINGS,
		loadEnabled: async () => enabled,
		now: () => now.t
	});
	return { w, store, now };
}

const register = (key = KEY) => ({ qinqin: 1, type: 'registerFrame', key });
const claim = (key = KEY) => ({ qinqin: 1, type: 'claimFrame', key });

describe('AddonWorker frame keys', () => {
	it('a key the content script registered is claimed once by the frame page in its tab', async () => {
		const { w } = worker();
		expect(await w.handle(register(), CONTENT)).toBe(true);
		expect(await w.handle(claim(), FRAME)).toBe(true);
		expect(await w.handle(claim(), FRAME), 'once only').toBe(false);
	});

	it('a key nobody registered (a page embedding frame.html with its own key) is refused', async () => {
		const { w } = worker();
		expect(await w.handle(claim(), FRAME)).toBe(false);
	});

	it('refuses a claim from another tab, from a page other than frame.html, or after the time limit', async () => {
		const { w, now } = worker();
		await w.handle(register(), CONTENT);
		expect(await w.handle(claim(), { ...FRAME, url: `chrome-extension://${ID}/options.html` })).toBe(false);
		expect(await w.handle(claim(), { ...FRAME, url: 'https://site.example/frame.html' })).toBe(false);
		expect(await w.handle(claim(), { ...FRAME, tab: { id: 8 } }), 'another tab spends the key').toBe(false);
		expect(await w.handle(claim(), FRAME)).toBe(false);
		await w.handle(register(), CONTENT);
		now.t += FRAME_KEY_TTL_MS + 1;
		expect(await w.handle(claim(), FRAME)).toBe(false);
	});

	it('the frame in Firefox and behind Chromium’s dynamic URL claims too', async () => {
		const { w } = worker();
		await w.handle(register(), CONTENT);
		expect(
			await w.handle(claim(), {
				...FRAME,
				url: 'moz-extension://8a3c7f0e-1d2b-4c5d-9e6f-0a1b2c3d4e5f/frame.html'
			})
		).toBe(true);
	});

	it('only a content script in a tab on a web page registers, and only the add-on itself is heard', async () => {
		const { w, store } = worker();
		expect(await w.handle(register(), { ...CONTENT, tab: undefined })).toBe(false);
		expect(await w.handle(register(), { ...CONTENT, url: `chrome-extension://${ID}/frame.html` })).toBe(false);
		expect(w.handle(register(), { ...CONTENT, id: 'otheraddon' })).toBeNull();
		expect(Object.keys(store.data)).toEqual([]);
	});

	it('ignores what is not its message: junk, a bad key', () => {
		const { w } = worker();
		expect(w.handle(null, CONTENT)).toBeNull();
		expect(w.handle({ qinqin: 1, type: 'registerFrame', key: 'short' }, CONTENT)).toBeNull();
		expect(w.handle({ qinqin: 1, type: 'point' }, CONTENT)).toBeNull();
		expect(parseWorkerMessage({ qinqin: 1, type: 'claimFrame', key: KEY.toUpperCase() })).toBeNull();
	});

	it('drops keys that were never claimed once their time is up', async () => {
		const { w, store, now } = worker();
		await w.handle(register(), CONTENT);
		now.t += FRAME_KEY_TTL_MS + 1;
		await w.handle(register('f'.repeat(32)), CONTENT);
		expect(Object.keys(store.data)).toEqual([`frameKey:${'f'.repeat(32)}`]);
	});
});

describe('AddonWorker page settings', () => {
	it('tells the content script whether the add-on is set up and the trigger, never the token or the server', async () => {
		const { w } = worker();
		const answer = await w.handle({ qinqin: 1, type: 'pageSettings' }, CONTENT);
		expect(answer).toEqual({ qinqin: 1, type: 'pageSettings', configured: true, enabled: true, trigger: 'alt' });
		expect(JSON.stringify(answer)).not.toContain('qq_fake');
		expect(JSON.stringify(answer)).not.toContain('qinqin.example');
		expect(parsePageSettingsMessage(answer)).toEqual({ configured: true, enabled: true, trigger: 'alt' });
		expect(parsePageSettingsMessage({ qinqin: 1, type: 'pageSettings', configured: 'yes' })).toBeNull();
		expect(
			parsePageSettingsMessage({ qinqin: 1, type: 'pageSettings', configured: false, trigger: 'meta' })
		).toEqual({ configured: false, enabled: true, trigger: 'shift' });
	});

	it('says whether lookups are switched off (#372); only a stored false is off', async () => {
		expect(await worker({ t: 1000 }, false).w.handle({ qinqin: 1, type: 'pageSettings' }, CONTENT)).toEqual({
			qinqin: 1,
			type: 'pageSettings',
			configured: true,
			enabled: false,
			trigger: 'alt'
		});
		expect(await worker({ t: 1000 }, 'junk').w.pageSettings()).toMatchObject({ enabled: true });
	});
});

describe('addon/messages.json toBackground and pageSettings', () => {
	it.each(fixture.toBackground.valid.map((c) => [c.name, c] as const))('%s decodes', (_n, c) => {
		expect(parseWorkerMessage(c.message)).toEqual(c.parsed);
	});
	it.each(fixture.toBackground.invalid.map((c) => [c.name, c] as const))('%s is ignored', (_n, c) => {
		expect(parseWorkerMessage(c.message)).toBeNull();
	});
	it.each(fixture.pageSettings.valid.map((c) => [c.name, c] as const))('%s decodes', (_n, c) => {
		expect(parsePageSettingsMessage(c.message)).toEqual(c.parsed);
	});
	it.each(fixture.pageSettings.invalid.map((c) => [c.name, c] as const))('%s is ignored', (_n, c) => {
		expect(parsePageSettingsMessage(c.message)).toBeNull();
	});
});
