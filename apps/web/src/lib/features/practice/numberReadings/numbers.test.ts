import { describe, expect, it } from 'vitest';
import { monthName, nativeNumber, sinoNumber } from './numbers';

describe('Korean numbers', () => {
	it('reads Sino-Korean numbers without 일 before 십, 백, 천 and 만', () => {
		expect(sinoNumber(1)).toBe('일');
		expect(sinoNumber(10)).toBe('십');
		expect(sinoNumber(15)).toBe('십오');
		expect(sinoNumber(31)).toBe('삼십일');
		expect(sinoNumber(100)).toBe('백');
		expect(sinoNumber(1200)).toBe('천이백');
		expect(sinoNumber(2024)).toBe('이천이십사');
		expect(sinoNumber(10000)).toBe('만');
		expect(sinoNumber(35000)).toBe('삼만오천');
		expect(sinoNumber(0)).toBeNull();
		expect(sinoNumber(1.5)).toBeNull();
	});

	it('reads native numbers whole and before a counter', () => {
		expect(nativeNumber(1, false)).toBe('하나');
		expect(nativeNumber(1, true)).toBe('한');
		expect(nativeNumber(4, true)).toBe('네');
		expect(nativeNumber(5, true)).toBe('다섯');
		expect(nativeNumber(20, false)).toBe('스물');
		expect(nativeNumber(20, true)).toBe('스무');
		expect(nativeNumber(22, true)).toBe('스물두');
		expect(nativeNumber(13, true)).toBe('열세');
		expect(nativeNumber(45, true)).toBe('마흔다섯');
		expect(nativeNumber(99, false)).toBe('아흔아홉');
		expect(nativeNumber(100, true)).toBeNull();
		expect(nativeNumber(0, true)).toBeNull();
	});

	it('names the months, June and October without their last letter', () => {
		expect(monthName(3)).toBe('삼월');
		expect(monthName(6)).toBe('유월');
		expect(monthName(10)).toBe('시월');
		expect(monthName(12)).toBe('십이월');
		expect(monthName(13)).toBeNull();
	});
});
