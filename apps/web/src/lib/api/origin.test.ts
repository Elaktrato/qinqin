import { afterEach, describe, expect, it } from 'vitest';
import { apiOrigin, apiUrl, exactOrigin, isBundled, serverHost, serverOrigin, setApiOrigin } from './origin';

describe('the API origin (#456)', () => {
	afterEach(() => setApiOrigin(null));

	it('is the page itself by default: paths stay as they are', () => {
		expect(isBundled()).toBe(false);
		expect(apiOrigin()).toBe('');
		expect(apiUrl('/api/auth/me')).toBe('/api/auth/me');
		expect(serverOrigin()).toBe('');
	});

	it('prefixes server paths for a bundled web app', () => {
		setApiOrigin('http://192.168.1.20:8080');
		expect(isBundled()).toBe(true);
		expect(apiUrl('/api/auth/me')).toBe('http://192.168.1.20:8080/api/auth/me');
		expect(apiUrl('/hanzi/U4E00.json?lang=ja')).toBe('http://192.168.1.20:8080/hanzi/U4E00.json?lang=ja');
		expect(serverOrigin()).toBe('http://192.168.1.20:8080');
		expect(serverHost()).toBe('192.168.1.20:8080');
	});

	it('never prefixes what is not a root-relative path', () => {
		setApiOrigin('http://192.168.1.20:8080');
		for (const url of ['https://example.org/x', '//example.org/x', 'blob:http://localhost/1', 'api/x']) {
			expect(apiUrl(url)).toBe(url);
		}
	});

	it('takes only an exact http(s) origin', () => {
		expect(exactOrigin('http://192.168.1.20:8080')).toBe('http://192.168.1.20:8080');
		expect(exactOrigin('https://qinqin.example')).toBe('https://qinqin.example');
		for (const bad of [
			'',
			null,
			42,
			'http://192.168.1.20:8080/',
			'http://host/path',
			'http://user@host',
			'http://HOST',
			'ftp://host',
			'javascript:alert(1)',
			'host'
		]) {
			expect(exactOrigin(bad)).toBeNull();
		}
		setApiOrigin('http://host/path');
		expect(isBundled()).toBe(false);
	});
});
