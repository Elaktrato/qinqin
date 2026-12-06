import { describe, expect, it } from 'vitest';
import { markSetupNext, takeSetupNext } from './setupNext';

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
