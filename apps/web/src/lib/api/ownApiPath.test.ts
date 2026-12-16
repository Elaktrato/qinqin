import { describe, expect, it } from 'vitest';
import { clearToken, isOwnApiPath, sessionHeaders, setSessionKey } from './client';

// The URL parser drops tabs and newlines, so "/<tab>/host" is another host.
describe('isOwnApiPath', () => {
	it('the parser really moves such a path to another host', () => {
		expect(new URL('/\t/evil.example/api/x', 'https://qinqin.example').host).toBe('evil.example');
	});
	it.each(['/\t/evil.example/api/x', '/\n/evil.example/api/x', '/\r/evil.example', '/api/x\u0000', '/api/\u007f'])(
		'refuses %j',
		(path) => {
			expect(isOwnApiPath(path)).toBe(false);
		}
	);
	it('accepts an ordinary API path', () => {
		expect(isOwnApiPath('/api/me?x=1')).toBe(true);
	});
	it('no session header goes with a refused path', () => {
		setSessionKey('0123456789abcdef0123456789abcdef');
		try {
			expect(sessionHeaders('/\n/evil.example/api/x')).toEqual({});
		} finally {
			clearToken();
		}
	});
});
