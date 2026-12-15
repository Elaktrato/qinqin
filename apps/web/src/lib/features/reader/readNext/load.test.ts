import { describe, expect, it } from 'vitest';
import suggest from '../../../../../../../docs/contracts/readnext/suggest.json';
import type { CourseState } from '#lib/studycore/courseProgress.ts';
import { decodeReadNext } from './api';
import { keepCourseTexts, knownIds, openReadingUnits } from './load';

describe('read next loading', () => {
	it('knownIds: marks and cards at the threshold, ascending, once each', () => {
		const index = {
			scores: new Map([
				[5, 90],
				[3, 79],
				[9, 80]
			]),
			carded: new Set([3, 5, 9, 11]),
			marks: new Set([3, 2])
		};
		expect(knownIds(index, 80)).toEqual([2, 3, 5, 9]);
		expect(knownIds(index, 95)).toEqual([2, 3]);
	});

	it('openReadingUnits: the units whose reading lesson is next or unlocked', () => {
		const unit = (id: string, status: 'done' | 'next' | 'unlocked' | 'locked' | null) => ({
			id,
			status: 'unlocked' as const,
			skipped: false,
			testPassed: false,
			next: null,
			catchUp: [],
			lessons: [
				{ id: 'words-1', status: 'done' as const, started: false },
				...(status ? [{ id: 'reading', status, started: false }] : [])
			]
		});
		const state: CourseState = {
			current: null,
			met: [],
			known: [],
			sections: [
				{
					id: 's',
					status: 'unlocked',
					examPassed: false,
					units: [
						unit('a', 'done'),
						unit('b', 'next'),
						unit('c', 'unlocked'),
						unit('d', 'locked'),
						unit('e', null)
					]
				}
			]
		};
		expect([...openReadingUnits(state)]).toEqual(['b', 'c']);
	});

	it("keepCourseTexts: only the workspace course's open units; none without a course", () => {
		const answer = decodeReadNext(suggest.answer);
		const kinds = (a: typeof answer) => a.candidates.map((c) => c.key);
		expect(kinds(keepCourseTexts(answer, 'ja-course', new Set(['u-market'])))).toContain(
			'course:ja-course:u-market'
		);
		expect(kinds(keepCourseTexts(answer, 'ja-course', new Set()))).not.toContain('course:ja-course:u-market');
		expect(kinds(keepCourseTexts(answer, 'other', new Set(['u-market'])))).not.toContain(
			'course:ja-course:u-market'
		);
		expect(keepCourseTexts(answer, null, new Set()).candidates).toHaveLength(4);
	});
});
