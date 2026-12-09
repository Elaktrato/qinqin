import { describe, expect, it } from 'vitest';

import {
	LEVEL_CHECK_MIN_CARDS,
	levelCheckDismissKey,
	shouldOfferLevelCheck,
	takeLegacyLevelCheckDismissal
} from './levelCheckOffer';

const ready = { cards: LEVEL_CHECK_MIN_CARDS, marks: 0, schemes: 1, dismissed: false };

describe('shouldOfferLevelCheck (#82, owner ruling 2026-11-26: also on Home)', () => {
	it('is offered to a learner who has started and whose language has a level list', () => {
		expect(shouldOfferLevelCheck(ready)).toBe(true);
		expect(shouldOfferLevelCheck({ ...ready, cards: 0, marks: 1 })).toBe(true);
	});

	it('is quiet for a brand-new workspace (that is the placement and Starter offers)', () => {
		expect(shouldOfferLevelCheck({ ...ready, cards: 0, marks: 0 })).toBe(false);
		expect(shouldOfferLevelCheck({ ...ready, cards: LEVEL_CHECK_MIN_CARDS - 1 })).toBe(false);
	});

	it('is quiet without a level list or when dismissed', () => {
		expect(shouldOfferLevelCheck({ ...ready, schemes: 0 })).toBe(false);
		expect(shouldOfferLevelCheck({ ...ready, dismissed: true })).toBe(false);
	});
});

describe('the legacy dismissal (this device, per workspace, before the synced snooze)', () => {
	it('is read once and then forgotten, per workspace, under its own key', () => {
		localStorage.clear();
		expect(takeLegacyLevelCheckDismissal(localStorage, 4)).toBe(false);
		localStorage.setItem(levelCheckDismissKey(4), '1');
		expect(takeLegacyLevelCheckDismissal(localStorage, 5)).toBe(false);
		expect(takeLegacyLevelCheckDismissal(localStorage, 4)).toBe(true);
		expect(localStorage.getItem(levelCheckDismissKey(4))).toBeNull();
		expect(takeLegacyLevelCheckDismissal(localStorage, 4)).toBe(false);
		expect(levelCheckDismissKey(4)).toBe('qinqin.levelcheck.dismissed.4');
	});

	it('survives missing storage', () => {
		expect(takeLegacyLevelCheckDismissal(null, 1)).toBe(false);
	});
});
