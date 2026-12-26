import { describe, expect, it } from 'vitest';

import fillFixture from '../../../../../docs/contracts/courses/fill.json';
import { decodeCourse, decodeCourseList } from './courses';

interface FillCase {
	name: string;
	expect: Record<string, unknown>;
}
const fixture = fillFixture as unknown as { rule: string; cases: FillCase[] };

const META = {
	id: 'zh-test',
	name: 'Test course',
	version: '1',
	license: 'CC-BY-4.0',
	attribution: 'Testers',
	notice: '',
	fill: '0123456789abcdef'
};

describe('docs/contracts/courses/fill.json', () => {
	it('is the fill rule', () => {
		expect(fixture.rule).toBe('courses/fill');
		expect(fixture.cases.length).toBeGreaterThanOrEqual(4);
	});

	for (const c of fixture.cases) {
		it(`decodes: ${c.name}`, () => {
			const body = { ...META, ...c.expect };
			const course = decodeCourse(body);
			expect(course).not.toBeNull();
			// The decoder keeps every member the server sends, unchanged.
			expect(course).toEqual(body);
		});
	}
});

describe('decodeCourse', () => {
	const good = (): Record<string, unknown> => structuredClone({ ...META, ...fixture.cases[0]!.expect });
	const sectionsOf = (b: Record<string, unknown>) => b.sections as Record<string, unknown>[];
	// Case 1's first section is level one (its start section has nothing to practise and is not served, #488).
	const unitsOf = (b: Record<string, unknown>) => sectionsOf(b)[0]!.units as Record<string, unknown>[];

	it('refuses a body that is not a course', () => {
		expect(decodeCourse(null)).toBeNull();
		expect(decodeCourse([])).toBeNull();
		expect(decodeCourse({ ...good(), sections: 'none' })).toBeNull();
		expect(decodeCourse({ ...good(), fill: 7 })).toBeNull();
	});

	it('refuses a unit with a malformed word or lesson', () => {
		const b = good();
		(unitsOf(b)[0]!.words as Record<string, unknown>[])[0]!.entryId = 'x';
		expect(decodeCourse(b)).toBeNull();
		const c = good();
		(unitsOf(c)[0]!.lessons as Record<string, unknown>[])[1]!.words = 'a';
		expect(decodeCourse(c)).toBeNull();
	});

	it('refuses a word whose own meaning is malformed (contract 295)', () => {
		for (const meaning of [{ de: 'Arznei' }, { en: '' }, { en: 'medicine', de: 3 }, null, 'medicine']) {
			const b = good();
			(unitsOf(b)[0]!.words as Record<string, unknown>[])[0]!.meaning = meaning;
			expect(decodeCourse(b)).toBeNull();
		}
		const ok = good();
		(unitsOf(ok)[0]!.words as Record<string, unknown>[])[0]!.meaning = { en: 'medicine', de: 'Arznei' };
		expect(decodeCourse(ok)).not.toBeNull();
	});

	it('reads a missing Taiwan reading or bopomofo as empty (a server before contract 178)', () => {
		// Case 7 has Taiwan readings on a word, a note example and a build item.
		const b = structuredClone({ ...META, ...fixture.cases[6]!.expect }) as Record<string, unknown>;
		const start = sectionsOf(b)[0]!.units as Record<string, unknown>[];
		const lessons = start[0]!.lessons as Record<string, unknown>[];
		const example = (lessons[0]!.pages as Record<string, unknown>[])[0]!.examples as Record<string, unknown>[];
		const item = (lessons[1]!.items as Record<string, unknown>[])[0]!;
		const word = (
			(sectionsOf(b)[1]!.units as Record<string, unknown>[])[0]!.words as Record<string, unknown>[]
		)[0]!;
		delete example[0]!.taiwan;
		delete item.taiwan;
		delete word.taiwan;
		delete word.bopomofo;
		const course = decodeCourse(b);
		expect(course).not.toBeNull();
		const lessonsOut = course!.sections[0]!.units[0]!.lessons;
		const pageOut = lessonsOut[0] as unknown as { pages: { examples: { taiwan: string }[] }[] };
		const buildOut = lessonsOut[1] as unknown as { items: { taiwan: string }[] };
		expect(pageOut.pages[0]!.examples[0]!.taiwan).toBe('');
		expect(buildOut.items[0]!.taiwan).toBe('');
		const wordOut = course!.sections[1]!.units[0]!.words[0]!;
		expect(wordOut.taiwan).toBe('');
		expect(wordOut.bopomofo).toBe('');
	});

	it('refuses a Taiwan reading that is not a string', () => {
		const b = structuredClone({ ...META, ...fixture.cases[6]!.expect }) as Record<string, unknown>;
		const word = (
			(sectionsOf(b)[1]!.units as Record<string, unknown>[])[0]!.words as Record<string, unknown>[]
		)[0]!;
		word.taiwan = 7;
		expect(decodeCourse(b)).toBeNull();
	});

	it('skips a lesson of a kind it does not know, keeping the rest', () => {
		const b = good();
		const lessons = unitsOf(b)[0]!.lessons as Record<string, unknown>[];
		lessons.splice(1, 0, { id: 'drill', kind: 'drill' });
		const course = decodeCourse(b);
		expect(course?.sections[0]!.units[0]!.lessons.map((l) => l.id)).toEqual([
			'script',
			'words-1',
			'grammar-a',
			'practice',
			'reading'
		]);
	});

	it('decodes the course list', () => {
		const list = {
			courses: [
				{
					id: 'zh-test',
					name: 'N',
					version: '1',
					language: 'zh',
					license: 'CC-BY-4.0',
					attribution: 'A',
					notice: '',
					title: { en: 'T' },
					kind: 'special',
					about: { en: 'For work' },
					mark: '敬語'
				}
			]
		};
		expect(decodeCourseList(list)).toEqual(list.courses);
		// An older server's list: a base course with no line and no mark; a kind this client does not know is special.
		const [{ kind: _k, about: _a, mark: _m, ...old }] = list.courses;
		expect(decodeCourseList({ courses: [old] })).toEqual([{ ...old, kind: 'base', about: {}, mark: '' }]);
		expect(decodeCourseList({ courses: [{ ...old, kind: 'workshop' }] })[0]!.kind).toBe('special');
		expect(decodeCourseList({ courses: [{ id: 3 }] })).toEqual([]);
		expect(decodeCourseList(null)).toEqual([]);
	});
});
