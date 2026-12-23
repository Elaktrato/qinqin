import { describe, expect, it } from 'vitest';
import { looksNew, markSetupNext, markSetupOffered, setupOffered, takeSetupNext } from './setupNext';

// A new account goes on to Setup (#368, SignUp → Setup): the sign-up marks this tab, Home takes the mark once.
function memory(): Storage {
	const m = new Map<string, string>();
	return {
		getItem: (k) => m.get(k) ?? null,
		setItem: (k, v) => void m.set(k, v),
		removeItem: (k) => void m.delete(k),
		clear: () => m.clear(),
		key: () => null,
		get length() {
			return m.size;
		}
	};
}

describe('the Setup mark of a new account', () => {
	it('is taken once', () => {
		const s = memory();
		expect(takeSetupNext(s)).toBe(false);
		markSetupNext(s, true);
		expect(takeSetupNext(s)).toBe(true);
		expect(takeSetupNext(s)).toBe(false);
	});
	it('a failed sign-up clears it; no storage is no mark', () => {
		const s = memory();
		markSetupNext(s, true);
		markSetupNext(s, false);
		expect(takeSetupNext(s)).toBe(false);
		expect(takeSetupNext(null)).toBe(false);
		expect(() => markSetupNext(null, true)).not.toThrow();
	});
});

// An account made by an administrator, an invite or single sign-on has no mark: Home opens Setup once per device.
describe('Setup for an account that never saw it', () => {
	it('looks new while every workspace is an unnamed default without settings', () => {
		expect(looksNew([{ name: '' }, { name: '', settings: {} }])).toBe(true);
		expect(looksNew([])).toBe(false);
		expect(looksNew([{ name: '' }, { name: 'Travel' }])).toBe(false);
		expect(looksNew([{ name: '', settings: { setupStart: true } }])).toBe(false);
	});
	it('is opened once per account on a device; no storage counts as opened (no loop)', () => {
		const s = memory();
		expect(setupOffered(s, 7)).toBe(false);
		markSetupOffered(s, 7);
		expect(setupOffered(s, 7)).toBe(true);
		expect(setupOffered(s, 8)).toBe(false);
		expect(setupOffered(null, 7)).toBe(true);
		s.setItem('qinqin.setupOffered.*', '1');
		expect(setupOffered(s, 8)).toBe(true);
		expect(() => markSetupOffered(null, 7)).not.toThrow();
	});
});
