// The ripples on Home's week play only on the first Home open of the learner's day (#357, plan §3); later opens
// that day show them still. An injected clock through the study-day rule, no timers.
import { describe, expect, it } from 'vitest';
import { studyDay } from '#lib/time/studyDay.ts';
import { claimRipples, rippleDayKey } from './rippleDay';

function memoryStorage(): Storage {
	const data = new Map<string, string>();
	return {
		get length() {
			return data.size;
		},
		clear: () => data.clear(),
		getItem: (k: string) => data.get(k) ?? null,
		key: (i: number) => [...data.keys()][i] ?? null,
		removeItem: (k: string) => void data.delete(k),
		setItem: (k: string, v: string) => void data.set(k, String(v))
	};
}

/** A clock the test moves by hand. */
function clock(start: string) {
	let now = Date.parse(start);
	return { now: () => now, set: (iso: string) => void (now = Date.parse(iso)) };
}

describe('claimRipples (the once-a-day rule)', () => {
	it('the first Home open of the day plays the ripples, later opens that day are still', () => {
		const storage = memoryStorage();
		const memory = new Map<string, string>();
		const time = clock('2026-12-04T08:00:00Z');
		const day = studyDay([]);
		expect(claimRipples(storage, 5, day.today(time.now()), memory)).toBe(true);
		time.set('2026-12-04T12:30:00Z');
		expect(claimRipples(storage, 5, day.today(time.now()), memory)).toBe(false);
		time.set('2026-12-04T23:59:59Z');
		expect(claimRipples(storage, 5, day.today(time.now()), memory)).toBe(false);
	});

	it('plays again once the learner’s day has changed, by their zone', () => {
		const storage = memoryStorage();
		const memory = new Map<string, string>();
		const time = clock('2026-12-04T14:00:00Z');
		const tokyo = studyDay([{ zone: 'Asia/Tokyo', from: null }]);
		expect(claimRipples(storage, 5, tokyo.today(time.now()), memory)).toBe(true); // 23:00 in Tokyo
		time.set('2026-12-04T14:59:00Z');
		expect(claimRipples(storage, 5, tokyo.today(time.now()), memory)).toBe(false); // 23:59
		time.set('2026-12-04T15:01:00Z');
		expect(claimRipples(storage, 5, tokyo.today(time.now()), memory)).toBe(true); // 00:01, the next day
		expect(claimRipples(storage, 5, tokyo.today(time.now()), memory)).toBe(false);
	});

	it('is kept per user on this device (a second account plays its own first open)', () => {
		const storage = memoryStorage();
		const memory = new Map<string, string>();
		expect(claimRipples(storage, 5, '2026-12-04', memory)).toBe(true);
		expect(claimRipples(storage, 6, '2026-12-04', memory)).toBe(true);
		expect(claimRipples(storage, 5, '2026-12-04', memory)).toBe(false);
		expect(storage.getItem(rippleDayKey(5))).toBe('2026-12-04');
		expect(rippleDayKey(5)).not.toBe(rippleDayKey(6));
	});

	it('survives a reload on this device (the stored day), not only the tab', () => {
		const storage = memoryStorage();
		expect(claimRipples(storage, 5, '2026-12-04', new Map())).toBe(true);
		expect(claimRipples(storage, 5, '2026-12-04', new Map())).toBe(false);
	});

	it('without storage (private mode, blocked site data) a memory the caller holds keeps the rule; none: still', () => {
		const memory = new Map<string, string>();
		const throwing = {
			getItem: () => {
				throw new Error('denied');
			},
			setItem: () => {
				throw new Error('denied');
			}
		} as unknown as Storage;
		expect(claimRipples(throwing, 5, '2026-12-04', memory)).toBe(true);
		expect(claimRipples(throwing, 5, '2026-12-04', memory)).toBe(false);
		expect(claimRipples(null, 5, '2026-12-05', memory)).toBe(true);
		expect(claimRipples(null, 5, '2026-12-05', memory)).toBe(false);
		// With neither storage nor a memory: still (the calmer guess).
		expect(claimRipples(null, 5, '2026-12-06')).toBe(false);
	});

	it('an unknown user (offline boot) keeps its own key', () => {
		const storage = memoryStorage();
		const memory = new Map<string, string>();
		expect(claimRipples(storage, null, '2026-12-04', memory)).toBe(true);
		expect(claimRipples(storage, null, '2026-12-04', memory)).toBe(false);
	});
});
