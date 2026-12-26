// docs/contracts/readnext/suggest.json "answer" and "bad": the answer of POST /api/library/read-next, read strictly;
// docs/contracts/readnext/figures.json "figures": every expect with tokens is a candidate's figures.
import { describe, expect, it } from 'vitest';
import suggest from '../../../../../../../docs/contracts/readnext/suggest.json';
import figures from '../../../../../../../docs/contracts/readnext/figures.json';
import { decodeReadNext } from './api';

const graded = (f: object) => ({
	candidates: [
		{
			key: 'graded:a',
			kind: 'graded',
			language: 'ja',
			title: 't',
			sampled: false,
			graded: { id: 'a', level: 0, levelName: '≈ N5', bookId: null, chapter: 0 },
			...f
		}
	],
	pending: 0,
	retryAfter: 0
});

describe('read next answer (contract)', () => {
	it('reads the fixture answer member for member', () => {
		const a = decodeReadNext(suggest.answer);
		expect(a).toEqual(suggest.answer);
		expect(a.candidates.map((c) => c.kind)).toEqual(['book', 'graded', 'graded', 'course', 'book']);
	});
	for (const c of suggest.bad) {
		it(`refuses: ${c.name}`, () => expect(() => decodeReadNext(c.answer)).toThrow());
	}
	for (const c of figures.figures) {
		it(`figures: ${c.name}`, () => {
			if (c.expect.percent === null) {
				expect(() => decodeReadNext(graded(c.expect))).toThrow();
				return;
			}
			expect(decodeReadNext(graded(c.expect)).candidates[0]).toMatchObject(c.expect);
		});
	}
});
