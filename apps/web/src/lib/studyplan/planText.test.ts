// The study plan's words (#226).

import { describe, expect, it } from 'vitest';

import {
	leftText,
	projectedText,
	recentText,
	statusText,
	statusTone,
	targetTitle,
	weekText,
	wordsPerDayText
} from './planText';

describe('planText', () => {
	it('names the target and its status', () => {
		expect(targetTitle('HSK 4', '2027-06-30', 'en-GB')).toBe('HSK 4 by 30 Jun 2027');
		expect(statusText('on-track')).toBe('On track');
		expect(statusText('unknown')).toBe('Not enough study yet');
		expect(statusTone('ahead')).toBe('neutral');
		expect(statusTone('behind')).toBe('accent');
		expect(statusTone('unknown')).toBe('neutral');
	});

	it('says when the words are all started at the recent pace, and nothing without a pace', () => {
		expect(projectedText({ status: 'behind', projected: '2027-02-03' }, 'en-GB')).toBe(
			'At your recent pace you get there on 3 Feb 2027.'
		);
		expect(projectedText({ status: 'behind', projected: null })).toBe(
			'At your recent pace it would take more than ten years.'
		);
		expect(projectedText({ status: 'unknown', projected: null })).toBeNull();
		expect(projectedText({ status: 'reached', projected: '2026-12-10' })).toBeNull();
	});

	it('counts words or characters', () => {
		expect(wordsPerDayText(1, false)).toBe('1 new word a day');
		expect(wordsPerDayText(12, true)).toBe('12 new characters a day');
		expect(leftText(640, 1200, false)).toBe('640 of 1,200 words still to start');
		expect(recentText(8.5, false)).toBe('Your pace over the last two weeks: 8.5 new words a study day.');
		expect(recentText(null, false)).toBe('No study days in the last two weeks.');
	});

	it('gives the week line until the date has passed', () => {
		expect(weekText({ from: '2026-12-07', planned: 40, done: 15 }, false)).toBe('This week: 15 of 40 new words');
		expect(weekText({ from: '2026-12-07', planned: null, done: 3 }, false)).toBeNull();
	});
});
