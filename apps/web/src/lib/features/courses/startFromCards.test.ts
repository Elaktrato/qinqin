// docs/contracts/courses/start.json: where a learner who already studies with cards could start a course.

import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../docs/contracts/courses/start.json';
import { START_SHARE, suggestedStart, type StartCourse, type StartSuggestion } from './startFromCards';

interface Fixture {
	rule: string;
	share: number;
	course: StartCourse;
	cases: { name: string; known: number[]; expect: StartSuggestion | null }[];
}
const f = fixture as unknown as Fixture;

describe('courses/start.json', () => {
	it('is the start rule with its share', () => {
		expect(f.rule).toBe('courses/start');
		expect(f.share).toBe(START_SHARE);
	});

	it.each(f.cases)('$name', (c) => {
		const known = new Set(c.known);
		expect(suggestedStart(f.course, (id) => known.has(id))).toEqual(c.expect);
	});
});
