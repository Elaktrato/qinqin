import { describe, expect, it } from 'vitest';
import kinds from '../../../../../docs/contracts/challenges/kinds.json';
import type { ChallengeKind, KindSpec } from '#lib/api/challenges.ts';
import { bar, isoDate, KIND_LABELS, kindLabel, noticeText, progressLine, stateOn, validAmount } from './view';

describe('challenge view', () => {
	it('labels every kind of kinds.json, in its order', () => {
		expect(Object.keys(KIND_LABELS)).toEqual(kinds.kinds.map((k) => k.kind));
		for (const k of kinds.kinds) expect(kindLabel(k.kind as ChallengeKind)).not.toBe(k.kind);
	});
	it('words progress and caps the bar', () => {
		expect(progressLine('reviews', 120, 500)).toBe('120 of 500 reviews');
		expect(progressLine('courseUnit', 4, 6)).toBe('Unit 4 of 6');
		expect(bar(700, 500)).toEqual({ value: 500, max: 500 });
		expect(bar(3, 0)).toEqual({ value: 1, max: 1 });
	});
	it('reads amounts within a kind', () => {
		const streak = kinds.kinds.find((k) => k.kind === 'streakDays') as KindSpec;
		expect(validAmount('7', streak)).toBe(7);
		expect(validAmount('93', streak)).toBeNull();
		expect(validAmount('0', streak)).toBeNull();
		expect(validAmount('2.5', streak)).toBeNull();
		expect(validAmount('', streak)).toBeNull();
		expect(validAmount('5', undefined)).toBeNull();
	});
	it('dates and notices', () => {
		const c = { start: '2026-12-01', end: '2026-12-07' };
		expect(stateOn(c, '2026-11-30')).toBe('upcoming');
		expect(stateOn(c, '2026-12-07')).toBe('running');
		expect(stateOn(c, '2026-12-08')).toBe('ended');
		expect(isoDate(new Date(2026, 11, 30), 3)).toBe('2027-01-02');
		expect(noticeText({ name: 'Sprint', notice: 'met' })).toBe('You met your target in “Sprint”.');
		expect(noticeText({ name: 'Sprint', notice: null })).toBe('');
	});
});
