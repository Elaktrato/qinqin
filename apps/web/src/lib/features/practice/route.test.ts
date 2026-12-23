import { describe, expect, it } from 'vitest';
import { parsePracticeRoute, practiceHref, type PracticeRoute } from './route';

describe('parsePracticeRoute', () => {
	it('is the list by default', () => {
		expect(parsePracticeRoute('', ['tone-pairs'])).toEqual({ view: 'list' });
		expect(parsePracticeRoute('/', ['tone-pairs'])).toEqual({ view: 'list' });
	});

	it('is a drill round for a drill that applies, and the weakest round', () => {
		expect(parsePracticeRoute('tone-pairs', ['tone-pairs'])).toEqual({ view: 'drill', drill: 'tone-pairs' });
		expect(parsePracticeRoute('/tone-pairs/', ['tone-pairs'])).toEqual({ view: 'drill', drill: 'tone-pairs' });
		expect(parsePracticeRoute('weakest', [])).toEqual({ view: 'weakest' });
	});

	it("is a drill's own weakest round", () => {
		expect(parsePracticeRoute('tone-pairs/weakest', ['tone-pairs'])).toEqual({
			view: 'drillWeakest',
			drill: 'tone-pairs'
		});
		expect(parsePracticeRoute('/tone-pairs/weakest/', ['tone-pairs'])).toEqual({
			view: 'drillWeakest',
			drill: 'tone-pairs'
		});
	});

	it('falls back to the list for a drill that does not apply or a longer path', () => {
		expect(parsePracticeRoute('counters', ['tone-pairs'])).toEqual({ view: 'list' });
		expect(parsePracticeRoute('counters/weakest', ['tone-pairs'])).toEqual({ view: 'list' });
		expect(parsePracticeRoute('tone-pairs/extra', ['tone-pairs'])).toEqual({ view: 'list' });
		expect(parsePracticeRoute('tone-pairs/weakest/x', ['tone-pairs'])).toEqual({ view: 'list' });
		expect(parsePracticeRoute('weakest/x', [])).toEqual({ view: 'list' });
	});

	it('is the translation exercise page and a past exercise (#307) while the translation drill applies', () => {
		const id = '01J0000000000000000000000A';
		expect(parsePracticeRoute('translation/new', ['translation'])).toEqual({ view: 'translate' });
		expect(parsePracticeRoute(`/translation/${id}/`, ['translation'])).toEqual({ view: 'exercise', id });
		expect(parsePracticeRoute('translation/new', ['tone-pairs'])).toEqual({ view: 'list' });
		expect(parsePracticeRoute('translation/01j0000000000000000000000a', ['translation'])).toEqual({ view: 'list' });
		expect(parsePracticeRoute('translation/weakest', ['translation'])).toEqual({
			view: 'drillWeakest',
			drill: 'translation'
		});
		expect(practiceHref({ view: 'translate' })).toBe('/practice/translation/new');
		expect(practiceHref({ view: 'exercise', id })).toBe(`/practice/translation/${id}`);
	});

	it('builds the hrefs it parses', () => {
		expect(practiceHref({ view: 'list' })).toBe('/practice');
		expect(practiceHref({ view: 'weakest' })).toBe('/practice/weakest');
		expect(practiceHref({ view: 'drill', drill: 'sample' })).toBe('/practice/sample');
		expect(practiceHref({ view: 'drillWeakest', drill: 'sample' })).toBe('/practice/sample/weakest');
		expect(
			parsePracticeRoute(practiceHref({ view: 'drillWeakest', drill: 'sample' }).slice('/practice/'.length), [
				'sample'
			])
		).toEqual({ view: 'drillWeakest', drill: 'sample' });
		expect(
			parsePracticeRoute(practiceHref({ view: 'drill', drill: 'sample' }).slice('/practice/'.length), ['sample'])
		).toEqual({ view: 'drill', drill: 'sample' });
	});
});

describe('practice exam routes (#659)', () => {
	const id = '01KQ0000000000000000000000';
	const cases: [string, PracticeRoute][] = [
		['exam', { view: 'exam' }],
		['exam/start/ja-exam-n1/full', { view: 'examStart', pack: 'ja-exam-n1', plan: 'full' }],
		['exam/start/ja-exam-n1/short', { view: 'examStart', pack: 'ja-exam-n1', plan: 'short' }],
		['exam/start/ja-exam-n1/reading', { view: 'examStart', pack: 'ja-exam-n1', plan: 'reading' }],
		['exam/run', { view: 'examRun' }],
		['exam/reports', { view: 'examReports' }],
		[`exam/${id}`, { view: 'examReport', id }],
		[`exam/${id}/print`, { view: 'examPrint', id }]
	];

	it('reads each exam address and writes it back', () => {
		for (const [path, route] of cases) {
			expect(parsePracticeRoute(path, [])).toEqual(route);
			expect(practiceHref(route)).toBe(`/practice/${path}`);
		}
	});

	it('falls back to the exam home for an unknown exam address', () => {
		expect(parsePracticeRoute('exam/start/ja-exam-n1/listening', [])).toEqual({ view: 'exam' });
		expect(parsePracticeRoute('exam/nope', [])).toEqual({ view: 'exam' });
		expect(parsePracticeRoute('exam/not-a-ulid/print', [])).toEqual({ view: 'exam' });
	});
});
