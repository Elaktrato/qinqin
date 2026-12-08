import { describe, expect, it } from 'vitest';

import { isStarterDismissed, setStarterDismissed, starterDismissKey } from './offer';

describe('dismissal', () => {
	it('is per workspace and remembered in storage', () => {
		localStorage.clear();
		expect(isStarterDismissed(localStorage, 4)).toBe(false);
		setStarterDismissed(localStorage, 4);
		expect(isStarterDismissed(localStorage, 4)).toBe(true);
		expect(isStarterDismissed(localStorage, 5)).toBe(false);
		expect(starterDismissKey(4)).not.toBe('qinqin.placement.dismissed.4');
	});

	it('survives missing storage', () => {
		expect(isStarterDismissed(null, 1)).toBe(false);
		expect(() => setStarterDismissed(null, 1)).not.toThrow();
	});
});
