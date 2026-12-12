// @vitest-environment jsdom
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { beforeEach, describe, expect, it, vi } from 'vitest';

// The first-run screen end to end in jsdom, with the Capacitor plugins faked: what a person sees and which
// native calls it makes. (The real WebView run is in the plan's manual steps.)
const { shell, http, app } = vi.hoisted(() => ({
	shell: {
		getServer: vi.fn(async () => ({ url: null as string | null, lastUrl: null as string | null })),
		setServer: vi.fn(async (_: { url: string }) => undefined),
		clearServer: vi.fn(async () => undefined),
		retry: vi.fn(async () => undefined),
		localNetwork: vi.fn(async () => ({ state: 'granted' as string })),
		requestLocalNetwork: vi.fn(async () => ({ state: 'granted' as string })),
		openAppSettings: vi.fn(async () => undefined)
	},
	http: { get: vi.fn() },
	app: {
		addListener: vi.fn(async (_: string, __: () => void) => ({ remove: async () => undefined })),
		minimizeApp: vi.fn(async () => undefined)
	}
}));

vi.mock('@capacitor/core', () => ({ CapacitorHttp: http, registerPlugin: () => shell }));
vi.mock('@capacitor/app', () => ({ App: app }));

import { readLanguage } from '../../../web/scripts/catalogue.mjs';
import { inlineMessages, pickMessages } from './generate';

// The page as build-first-run.mjs makes it: the web catalogue's first-run messages inlined (#405).
const catalogue = (lang: string) => readLanguage(lang);
const messages = pickMessages({ en: catalogue('en'), de: catalogue('de'), ja: catalogue('ja') });
const page = inlineMessages(readFileSync(join(process.cwd(), 'src/firstrun/index.html'), 'utf8'), messages);
const answer = { app: 'qinqin', version: '0.7.0', contract: 2, bridge: { level: 1, features: [] } };

async function load(search = ''): Promise<void> {
	vi.resetModules();
	document.documentElement.innerHTML = page.replace(/<!doctype html>|<\/?html[^>]*>/gi, '');
	history.replaceState(null, '', `/index.html${search}`);
	await import('./main');
	await vi.waitFor(() => expect(document.getElementById('title')!.textContent).not.toBe(''));
}

async function enter(text: string): Promise<void> {
	const input = document.getElementById('address') as HTMLInputElement;
	input.value = text;
	document.getElementById('form')!.dispatchEvent(new Event('submit', { cancelable: true, bubbles: true }));
}

const text = (id: string) => document.getElementById(id)!.textContent ?? '';
const buttons = () => [...document.querySelectorAll<HTMLButtonElement>('#actions button')].map((b) => b.textContent);

beforeEach(() => {
	vi.clearAllMocks();
	shell.getServer.mockResolvedValue({ url: null, lastUrl: null });
	shell.localNetwork.mockResolvedValue({ state: 'granted' });
	shell.requestLocalNetwork.mockResolvedValue({ state: 'granted' });
});

/** The app came back to the front (from the system settings): the 'resume' listener the page registered. */
async function resume(): Promise<void> {
	const calls = app.addListener.mock.calls.filter(([name]) => name === 'resume');
	expect(calls.length).toBeGreaterThan(0);
	calls[calls.length - 1][1]();
}

describe('first-run screen', () => {
	it('is labelled, and the field is a labelled url input', async () => {
		await load();
		expect(text('title')).toBe('Welcome to qinqin');
		expect(document.querySelector('label[for="address"]')!.textContent).toBe('Server address');
		const input = document.getElementById('address') as HTMLInputElement;
		expect(input.getAttribute('inputmode')).toBe('url');
		expect(document.getElementById('problem')!.getAttribute('role')).toBe('alert');
		expect(document.getElementById('status')!.getAttribute('aria-live')).toBe('polite');
	});

	it('a good address: checks /api/version natively, shows the version, saves only on "Open qinqin"', async () => {
		http.get.mockResolvedValue({ status: 200, url: 'https://q.example.org/api/version', data: answer });
		await load();
		await enter('q.example.org/study?x=1');
		await vi.waitFor(() => expect(buttons()).toEqual(['Open qinqin']));
		expect(http.get.mock.calls[0][0]).toMatchObject({ url: 'https://q.example.org/api/version' });
		expect(text('notes')).toContain('Found qinqin 0.7.0. Secure connection');
		expect(text('notes')).toContain('Only the server');
		// One primary: Open takes Continue's place.
		expect(document.getElementById('connect')!.hidden).toBe(true);
		expect(shell.setServer).not.toHaveBeenCalled();
		document.querySelector<HTMLButtonElement>('#actions button')!.click();
		expect(shell.setServer).toHaveBeenCalledWith({ url: 'https://q.example.org' });
	});

	it('when the shell refuses the address, the screen says it is invalid instead of staying silent', async () => {
		http.get.mockResolvedValue({ status: 200, url: 'https://q.example.org/api/version', data: answer });
		shell.setServer.mockRejectedValueOnce(new Error('not an allowed origin'));
		await load();
		await enter('q.example.org');
		await vi.waitFor(() => expect(buttons()).toEqual(['Open qinqin']));
		document.querySelector<HTMLButtonElement>('#actions button')!.click();
		await vi.waitFor(() => expect(document.getElementById('problem')!.hidden).toBe(false));
		expect(text('problem')).toBe('That is not a valid address.');
		expect(buttons()).toEqual([]);
	});

	it('a private http address is allowed with a visible warning', async () => {
		http.get.mockResolvedValue({ status: 200, url: 'http://10.0.2.2:8085/api/version', data: answer });
		await load();
		await enter('http://10.0.2.2:8085');
		await vi.waitFor(() => expect(buttons()).toEqual(['Open qinqin']));
		expect(text('notes')).toMatch(/plain HTTP/i);
		expect(text('notes')).toContain(
			'Offline use needs https: over plain http the app works only while it reaches the server.'
		);
	});

	it('a saved plain http address says on the first screen that offline use needs https (#455)', async () => {
		shell.getServer.mockResolvedValue({ url: null, lastUrl: 'http://10.0.2.2:8085' });
		await load();
		await vi.waitFor(() => expect(text('notes')).toContain('Offline use needs https'));
		shell.getServer.mockResolvedValue({ url: null, lastUrl: 'https://q.example.org' });
		await load();
		await new Promise((r) => setTimeout(r, 0));
		expect(text('notes')).not.toContain('Offline use needs https');
	});

	it('a public http address is refused before any request', async () => {
		await load();
		await enter('http://example.com');
		expect(text('problem')).toContain('must use HTTPS');
		expect(document.getElementById('problem')!.hidden).toBe(false);
		expect(document.getElementById('address')!.getAttribute('aria-invalid')).toBe('true');
		expect(http.get).not.toHaveBeenCalled();
	});

	it.each([
		[{ code: 'SocketTimeoutException', message: 'x' }, 'did not answer in time'],
		[{ code: 'SSLHandshakeException', message: 'x' }, 'certificate'],
		[{ code: 'UnknownHostException', message: 'x' }, 'No qinqin server answered at that address']
	])('names the failure %j', async (err, words) => {
		http.get.mockRejectedValue(err);
		await load();
		await enter('https://q.example.org');
		await vi.waitFor(() => expect(text('notes')).toContain(words));
		expect(buttons()).toEqual([]);
	});

	it('an address that is not qinqin', async () => {
		http.get.mockResolvedValue({ status: 200, url: 'https://example.org/api/version', data: '<html>' });
		await load();
		await enter('https://example.org');
		await vi.waitFor(() => expect(text('notes')).toContain('not a qinqin server'));
	});

	it('a redirect to another host offers to use that address', async () => {
		http.get.mockResolvedValue({ status: 200, url: 'https://other.example.net/api/version', data: answer });
		await load();
		await enter('https://q.example.org');
		await vi.waitFor(() => expect(buttons()).toEqual(['Use https://other.example.net']));
		expect(text('notes')).toContain('redirects to https://other.example.net');
	});

	it('warns when the app is older than the server expects', async () => {
		http.get.mockResolvedValue({
			status: 200,
			url: 'https://q.example.org/api/version',
			data: { ...answer, bridge: { level: 2, features: ['secure-storage'] } }
		});
		await load();
		await enter('https://q.example.org');
		await vi.waitFor(() => expect(text('notes')).toContain('older than the server expects'));
		expect(text('notes')).toContain('Missing in this app: secure-storage');
		expect(buttons()).toEqual(['Open qinqin']);
	});

	it('fills the form with the server used last', async () => {
		shell.getServer.mockResolvedValue({ url: null, lastUrl: 'https://old.example.org' });
		await load();
		await vi.waitFor(() =>
			expect((document.getElementById('address') as HTMLInputElement).value).toBe('https://old.example.org')
		);
	});

	it('Back leaves the app (nothing is behind this screen)', async () => {
		await load();
		expect(app.addListener).toHaveBeenCalledWith('backButton', expect.any(Function));
		app.addListener.mock.calls[0][1]();
		expect(app.minimizeApp).toHaveBeenCalled();
	});
});

describe('first-run screen as the error screen of a saved server', () => {
	it('names the failure and offers Try again and Change server', async () => {
		await load('?error=unreachable&server=https%3A%2F%2Fq.example.org');
		expect(text('notes')).toContain('That didn’t work');
		expect(text('notes')).toContain('Can’t reach https://q.example.org');
		expect(document.getElementById('head')!.hidden).toBe(true);
		expect(document.getElementById('connect')!.hidden).toBe(true);
		expect(buttons()).toEqual(['Try again', 'Change server']);
		expect((document.getElementById('form') as HTMLFormElement).hidden).toBe(true);
		document.querySelectorAll<HTMLButtonElement>('#actions button')[0].click();
		expect(shell.retry).toHaveBeenCalled();
	});

	it('a saved server that answers with something else, or a too-old WebView, gets its own message', async () => {
		await load('?error=notQinqin&server=https%3A%2F%2Fq.example.org');
		expect(text('notes')).toContain('not like a qinqin server');
		expect(buttons()).toEqual(['Try again', 'Change server']);
		await load('?error=webview&server=https%3A%2F%2Fq.example.org');
		expect(text('notes')).toContain('Update Android System WebView');
	});

	it('a saved plain http server that cannot be reached says offline use needs https (#455)', async () => {
		await load('?error=unreachable&server=http%3A%2F%2F10.0.2.2%3A8085');
		expect(text('notes')).toContain('Can’t reach http://10.0.2.2:8085');
		expect(text('notes')).toContain(
			'Offline use needs https: over plain http the app works only while it reaches the server.'
		);
		await load('?error=unreachable&server=https%3A%2F%2Fq.example.org');
		expect(text('notes')).not.toContain('Offline use needs https');
	});

	it('Change server shows the form again, filled with the address', async () => {
		await load('?error=tls&server=https%3A%2F%2Fq.example.org');
		expect(text('notes')).toContain('certificate');
		document.querySelectorAll<HTMLButtonElement>('#actions button')[1].click();
		expect((document.getElementById('form') as HTMLFormElement).hidden).toBe(false);
		expect((document.getElementById('address') as HTMLInputElement).value).toBe('https://q.example.org');
		expect(shell.setServer).not.toHaveBeenCalled();
	});
});

describe('first-run screen in the phone’s language (#405)', () => {
	it('speaks German on a German phone and Japanese on a Japanese one; English elsewhere', async () => {
		const languages = vi.spyOn(navigator, 'languages', 'get');
		languages.mockReturnValue(['de-DE']);
		await load();
		expect(text('title')).toBe('Willkommen bei qinqin');
		expect(document.documentElement.lang).toBe('de');
		languages.mockReturnValue(['ja-JP']);
		await load();
		expect(text('title')).toBe('qinqinへようこそ');
		languages.mockReturnValue(['fr-FR']);
		await load();
		expect(text('title')).toBe('Welcome to qinqin');
		languages.mockRestore();
	});

	it('changing a checked address brings Continue back', async () => {
		http.get.mockResolvedValue({ status: 200, url: 'https://q.example.org/api/version', data: answer });
		await load();
		await enter('q.example.org');
		await vi.waitFor(() => expect(buttons()).toEqual(['Open qinqin']));
		const input = document.getElementById('address') as HTMLInputElement;
		input.value = 'q2.example.org';
		input.dispatchEvent(new Event('input'));
		expect(buttons()).toEqual([]);
		expect(document.getElementById('connect')!.hidden).toBe(false);
	});
});

// Android 17 (#459): an app that targets API 37 reaches the local network only with ACCESS_LOCAL_NETWORK. The CI
// emulator is API 34, where the shell answers "granted" (the permission does not exist there): the tests above.
describe('first-run screen on Android 17: the local network permission', () => {
	const home = { status: 200, url: 'http://192.168.1.20:8085/api/version', data: answer };

	it('a home-network address explains first, asks on "Allow access", then checks', async () => {
		shell.localNetwork.mockResolvedValue({ state: 'prompt' });
		shell.requestLocalNetwork.mockImplementation(async () => {
			shell.localNetwork.mockResolvedValue({ state: 'granted' });
			return { state: 'granted' };
		});
		http.get.mockResolvedValue(home);
		await load();
		await enter('http://192.168.1.20:8085');
		await vi.waitFor(() => expect(buttons()).toEqual(['Allow access']));
		expect(text('notes')).toContain('This server is on your local network.');
		// The step's note alone: the plain-http warnings come with the check.
		expect(document.querySelectorAll('#notes .note')).toHaveLength(1);
		expect(document.getElementById('connect')!.hidden).toBe(true);
		expect(http.get).not.toHaveBeenCalled();
		expect(shell.requestLocalNetwork).not.toHaveBeenCalled();
		document.querySelector<HTMLButtonElement>('#actions button')!.click();
		await vi.waitFor(() => expect(buttons()).toEqual(['Open qinqin']));
		expect(shell.requestLocalNetwork).toHaveBeenCalledTimes(1);
		expect(http.get.mock.calls[0][0]).toMatchObject({ url: 'http://192.168.1.20:8085/api/version' });
		expect(text('notes')).not.toContain('local network');
		expect(text('notes')).toMatch(/plain HTTP/i);
	});

	it('refused: says what that means and how to allow it; back from the settings with it allowed, it checks', async () => {
		shell.localNetwork.mockResolvedValue({ state: 'prompt' });
		shell.requestLocalNetwork.mockResolvedValue({ state: 'denied' });
		http.get.mockResolvedValue(home);
		await load();
		await enter('http://192.168.1.20:8085');
		await vi.waitFor(() => expect(buttons()).toEqual(['Allow access']));
		document.querySelector<HTMLButtonElement>('#actions button')!.click();
		await vi.waitFor(() => expect(buttons()).toEqual(['Open settings']));
		expect(text('notes')).toContain('can’t reach a server on your local network');
		expect(text('notes')).toContain('Nearby devices');
		expect(text('notes')).toContain('Servers on the internet (HTTPS) work without it.');
		expect(http.get).not.toHaveBeenCalled();
		document.querySelector<HTMLButtonElement>('#actions button')!.click();
		expect(shell.openAppSettings).toHaveBeenCalledTimes(1);
		// Back without allowing it: nothing changes.
		shell.localNetwork.mockResolvedValue({ state: 'denied' });
		await resume();
		await new Promise((r) => setTimeout(r, 0));
		expect(buttons()).toEqual(['Open settings']);
		expect(http.get).not.toHaveBeenCalled();
		// Back with it allowed: the check runs.
		shell.localNetwork.mockResolvedValue({ state: 'granted' });
		await resume();
		await vi.waitFor(() => expect(buttons()).toEqual(['Open qinqin']));
	});

	it('refused for good before: straight to the explanation and the settings, no dialog', async () => {
		shell.localNetwork.mockResolvedValue({ state: 'denied' });
		await load();
		await enter('http://nas.local');
		await vi.waitFor(() => expect(buttons()).toEqual(['Open settings']));
		expect(shell.requestLocalNetwork).not.toHaveBeenCalled();
		expect(http.get).not.toHaveBeenCalled();
	});

	it('changing the address brings Continue back', async () => {
		shell.localNetwork.mockResolvedValue({ state: 'denied' });
		await load();
		await enter('http://nas.local');
		await vi.waitFor(() => expect(buttons()).toEqual(['Open settings']));
		const input = document.getElementById('address') as HTMLInputElement;
		input.value = 'q.example.org';
		input.dispatchEvent(new Event('input'));
		expect(buttons()).toEqual([]);
		expect(document.getElementById('connect')!.hidden).toBe(false);
		// A return from the settings no longer runs the old check.
		shell.localNetwork.mockResolvedValue({ state: 'granted' });
		await resume();
		await new Promise((r) => setTimeout(r, 0));
		expect(http.get).not.toHaveBeenCalled();
	});

	it('a public https server never asks, also with the permission refused', async () => {
		shell.localNetwork.mockResolvedValue({ state: 'denied' });
		http.get.mockResolvedValue({ status: 200, url: 'https://q.example.org/api/version', data: answer });
		await load();
		await enter('q.example.org');
		await vi.waitFor(() => expect(buttons()).toEqual(['Open qinqin']));
		expect(text('notes')).not.toContain('local network');
		expect(shell.requestLocalNetwork).not.toHaveBeenCalled();
	});

	it('a public name that timed out may be a home server: offers the permission, then checks again', async () => {
		shell.localNetwork.mockResolvedValue({ state: 'prompt' });
		http.get.mockRejectedValueOnce({ code: 'SocketTimeoutException', message: 'x' });
		await load();
		await enter('q.home.example.org');
		await vi.waitFor(() => expect(buttons()).toEqual(['Allow access']));
		expect(text('notes')).toContain('did not answer in time');
		expect(text('notes')).toContain('If this server is on your local network');
		http.get.mockResolvedValue({ status: 200, url: 'https://q.home.example.org/api/version', data: answer });
		document.querySelector<HTMLButtonElement>('#actions button')!.click();
		await vi.waitFor(() => expect(buttons()).toEqual(['Open qinqin']));
		expect(http.get).toHaveBeenCalledTimes(2);
	});

	it('a typo (unknown host) is not offered the permission', async () => {
		shell.localNetwork.mockResolvedValue({ state: 'prompt' });
		http.get.mockRejectedValue({ code: 'UnknownHostException', message: 'x' });
		await load();
		await enter('q.exmaple.org');
		await vi.waitFor(() => expect(text('notes')).toContain('No qinqin server answered'));
		expect(text('notes')).not.toContain('local network');
		expect(buttons()).toEqual([]);
	});

	it('a shell that cannot say (a browser, no plugin method) counts as allowed', async () => {
		shell.localNetwork.mockRejectedValue(new Error('not implemented'));
		http.get.mockResolvedValue(home);
		await load();
		await enter('http://192.168.1.20:8085');
		await vi.waitFor(() => expect(buttons()).toEqual(['Open qinqin']));
	});
});

describe('first-run screen on Android 17: a saved server on the local network without the permission', () => {
	const saved = '?error=localNetwork&server=http%3A%2F%2F192.168.1.20%3A8085';

	it('says why and asks; allowed, it opens the saved server again', async () => {
		shell.localNetwork.mockResolvedValue({ state: 'prompt' });
		await load(saved);
		await vi.waitFor(() => expect(buttons()).toEqual(['Allow access', 'Change server']));
		expect(text('notes')).toContain('Access to your local network');
		expect(text('notes')).toContain('http://192.168.1.20:8085 is on your local network.');
		expect(text('notes')).not.toContain('That didn’t work');
		document.querySelectorAll<HTMLButtonElement>('#actions button')[0].click();
		await vi.waitFor(() => expect(shell.retry).toHaveBeenCalled());
	});

	it('refused: the explanation and Open settings; back with it allowed, it opens the server', async () => {
		shell.localNetwork.mockResolvedValue({ state: 'prompt' });
		shell.requestLocalNetwork.mockResolvedValue({ state: 'denied' });
		await load(saved);
		await vi.waitFor(() => expect(buttons()).toEqual(['Allow access', 'Change server']));
		document.querySelectorAll<HTMLButtonElement>('#actions button')[0].click();
		await vi.waitFor(() => expect(buttons()).toEqual(['Open settings', 'Change server']));
		expect(text('notes')).toContain('Nearby devices');
		expect(document.querySelectorAll('#notes .note')).toHaveLength(1);
		expect(shell.retry).not.toHaveBeenCalled();
		document.querySelectorAll<HTMLButtonElement>('#actions button')[0].click();
		expect(shell.openAppSettings).toHaveBeenCalled();
		shell.localNetwork.mockResolvedValue({ state: 'granted' });
		await resume();
		await vi.waitFor(() => expect(shell.retry).toHaveBeenCalled());
	});

	it('revoked later (refused for good): straight to Open settings; Change server still shows the form', async () => {
		shell.localNetwork.mockResolvedValue({ state: 'denied' });
		await load(saved);
		await vi.waitFor(() => expect(buttons()).toEqual(['Open settings', 'Change server']));
		expect(shell.requestLocalNetwork).not.toHaveBeenCalled();
		document.querySelectorAll<HTMLButtonElement>('#actions button')[1].click();
		expect((document.getElementById('form') as HTMLFormElement).hidden).toBe(false);
		expect((document.getElementById('address') as HTMLInputElement).value).toBe('http://192.168.1.20:8085');
		// After Change server a return from the settings does not open the old server.
		shell.localNetwork.mockResolvedValue({ state: 'granted' });
		await resume();
		await new Promise((r) => setTimeout(r, 0));
		expect(shell.retry).not.toHaveBeenCalled();
	});
});
