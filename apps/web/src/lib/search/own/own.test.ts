import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../docs/contracts/search/results.json';
import { ownHref, segments, groups } from './own';
import type { OwnAnswer } from '#lib/api/ownSearch.ts';

describe('docs/contracts/search/results.json', () => {
	it('names its rule', () => {
		expect(fixture.rule).toBe('search/results');
	});
	for (const [i, c] of fixture.answers.entries()) {
		it(`answer ${i}: the links of its results`, () => {
			const answer = c.answer as OwnAnswer;
			expect(answer.results.map((r) => ownHref(r.link))).toEqual(c.hrefs);
		});
	}
	for (const c of fixture.segments) {
		it(`segments: ${c.name}`, () => {
			expect(segments(c.snippet, c.highlights as [number, number][])).toEqual(c.want);
		});
	}
});

describe('groups', () => {
	it('puts consecutive results of one source under one heading, in order', () => {
		const answer = fixture.answers[0].answer as OwnAnswer;
		expect(groups(answer.results).map((g) => [g.source, g.results.length])).toEqual([
			['journal', 1],
			['book', 1],
			['note', 1],
			['sentence', 1],
			['book', 1]
		]);
	});
});
