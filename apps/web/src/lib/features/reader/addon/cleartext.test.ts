// #330 review webclient-1: the add-on sends its personal access token on every request, so it uses the Android
// shell's rule for the server address (apps/android/src/firstrun/address.ts): https always, plain http only for a
// private host. A stored public http server is dropped, and the options page says why.
import { describe, expect, it, vi } from 'vitest';
import { isPrivateHost as shellIsPrivateHost } from '../../../../../../android/src/firstrun/address';
import { checkServer } from './options';
import { isPrivateHost, normalizeServer, readSettings, serverProblem } from './settings';
import { addonFetch } from './transport';

describe('add-on server over plain http', () => {
	it.each([
		'http://qinqin.example.com',
		'http://203.0.113.7',
		'http://100.64.0.1',
		'http://[2001:db8::1]',
		'http://1249767432'
	])('refuses %s (a public host)', (input) => {
		expect(normalizeServer(input)).toBeNull();
		expect(serverProblem(input)).toBe('insecure');
	});
	it.each([
		['http://192.168.1.20:8080', 'http://192.168.1.20:8080'],
		['http://localhost:5173', 'http://localhost:5173'],
		['http://nas', 'http://nas'],
		['http://qinqin.local', 'http://qinqin.local'],
		['http://10.0.2.2', 'http://10.0.2.2'],
		['http://[fd00::1]', 'http://[fd00::1]'],
		['https://qinqin.example.com', 'https://qinqin.example.com']
	])('keeps %s', (input, want) => {
		expect(normalizeServer(input)).toBe(want);
		expect(serverProblem(input)).toBeNull();
	});
	it('says what is wrong with an address that is not one', () => {
		expect(serverProblem('ftp://x')).toBe('server');
		expect(serverProblem('')).toBe('server');
	});
	it('drops a stored public http server, so no token goes to it', async () => {
		const settings = readSettings({ server: 'http://qinqin.example.com', token: 'qq_pat_secret' });
		expect(settings.server).toBe('');
		const base = vi.fn().mockResolvedValue(new Response('{}'));
		const f = addonFetch(base as unknown as typeof fetch, () => ({
			server: settings.server,
			token: settings.token
		}));
		await f('/api/workspaces').catch(() => undefined);
		for (const [url] of base.mock.calls as [string][]) expect(url.startsWith('http://')).toBe(false);
	});
	it('the check refuses it before sending the token', async () => {
		const base = vi.fn().mockResolvedValue(new Response('[]'));
		expect(
			await checkServer(base as unknown as typeof fetch, 'http://qinqin.example.com', 'qq_pat_secret')
		).toEqual({ ok: false, problem: 'insecure' });
		expect(base).not.toHaveBeenCalled();
	});
	it('decides private hosts exactly as the Android shell does', () => {
		for (const h of [
			'localhost',
			'a.localhost',
			'nas',
			'x.local',
			'127.0.0.1',
			'10.1.2.3',
			'172.16.0.1',
			'172.32.0.1',
			'192.168.0.1',
			'169.254.1.1',
			'100.64.0.1',
			'8.8.8.8',
			'example.com',
			'[::1]',
			'[fd12::1]',
			'[fe80::1]',
			'[2001:db8::1]',
			'nas.'
		]) {
			expect(isPrivateHost(h), h).toBe(shellIsPrivateHost(h));
		}
	});
});
