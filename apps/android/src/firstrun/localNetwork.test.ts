import { describe, expect, it } from 'vitest';
import { afterFailure, beforeCheck, needsLocalNetwork, readLocalNetworkState } from './localNetwork';

// Android 17's local network permission (#459): when the first-run screen asks for it, and what it shows.
describe('needsLocalNetwork', () => {
	it('is the plain-http rule: a private host needs the permission', () => {
		for (const url of [
			'http://192.168.1.20:8085',
			'https://10.0.0.5',
			'http://172.16.0.1',
			'https://nas.local',
			'http://nas',
			'http://[fd12::1]:8085',
			'http://[fe80::1]',
			'http://10.0.2.2:8085'
		]) {
			expect(needsLocalNetwork(url), url).toBe(true);
		}
	});

	it('a public host does not', () => {
		for (const url of [
			'https://qinqin.example.org',
			'https://8.8.8.8',
			'https://100.64.0.1',
			'https://[2001:db8::1]'
		]) {
			expect(needsLocalNetwork(url), url).toBe(false);
		}
	});

	it('not an address: no', () => {
		expect(needsLocalNetwork('')).toBe(false);
		expect(needsLocalNetwork('not a url')).toBe(false);
	});
});

describe('beforeCheck: before the address is asked who it is', () => {
	it('a private address asks first, or sends to the settings after a refusal', () => {
		expect(beforeCheck('http://192.168.1.20:8085', 'prompt')).toBe('ask');
		expect(beforeCheck('http://192.168.1.20:8085', 'denied')).toBe('settings');
		expect(beforeCheck('http://192.168.1.20:8085', 'granted')).toBe('none');
	});

	it('a public https address never needs it, whatever the state', () => {
		for (const state of ['granted', 'prompt', 'denied'] as const) {
			expect(beforeCheck('https://qinqin.example.org', state)).toBe('none');
		}
	});
});

describe('afterFailure: a public name that did not answer may be a home server (split DNS)', () => {
	it('only a timeout, and only while the permission is missing', () => {
		expect(afterFailure('timeout', 'prompt')).toBe('ask');
		expect(afterFailure('timeout', 'denied')).toBe('settings');
		expect(afterFailure('timeout', 'granted')).toBe('none');
	});

	it('other failures are not the permission (a typo is unreachable, a bad certificate is tls)', () => {
		for (const kind of ['unreachable', 'tls', 'notQinqin', 'redirect'] as const) {
			expect(afterFailure(kind, 'prompt'), kind).toBe('none');
			expect(afterFailure(kind, 'denied'), kind).toBe('none');
		}
	});
});

describe('readLocalNetworkState: what the shell answered', () => {
	it('passes the three states through', () => {
		expect(readLocalNetworkState({ state: 'granted' })).toBe('granted');
		expect(readLocalNetworkState({ state: 'prompt' })).toBe('prompt');
		expect(readLocalNetworkState({ state: 'denied' })).toBe('denied');
	});

	it('anything else counts as granted: below Android 17 there is no such permission, and in a browser no shell', () => {
		expect(readLocalNetworkState(undefined)).toBe('granted');
		expect(readLocalNetworkState({})).toBe('granted');
		expect(readLocalNetworkState({ state: 'later' })).toBe('granted');
	});
});
