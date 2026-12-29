import { describe, expect, it } from 'vitest';
import { memoryStorage } from '#lib/testing/context.ts';
import { RELOAD_SCROLL_KEY, keepReloadScroll, takeReloadScroll } from './reloadScroll';

const here = { pathname: '/settings', search: '?tab=account' };

describe('the place a language reload keeps', () => {
	it('is taken once, for the same address', () => {
		const session = memoryStorage();
		keepReloadScroll(session, here, 812.4);
		expect(takeReloadScroll(session, here)).toBe(812);
		expect(takeReloadScroll(session, here)).toBeNull();
	});

	it('is dropped for another address, and nothing is kept at the top', () => {
		const session = memoryStorage();
		keepReloadScroll(session, here, 300);
		expect(takeReloadScroll(session, { pathname: '/settings', search: '' })).toBeNull();
		expect(session.getItem(RELOAD_SCROLL_KEY)).toBeNull();
		keepReloadScroll(session, here, 0);
		expect(session.getItem(RELOAD_SCROLL_KEY)).toBeNull();
	});

	it('ignores a malformed entry and blocked storage', () => {
		const session = memoryStorage();
		session.setItem(RELOAD_SCROLL_KEY, '{nope');
		expect(takeReloadScroll(session, here)).toBeNull();
		expect(takeReloadScroll(null, here)).toBeNull();
		keepReloadScroll(null, here, 10);
	});
});
