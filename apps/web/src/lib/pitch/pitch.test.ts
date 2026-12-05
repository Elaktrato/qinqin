import { describe, expect, it } from 'vitest';
import morae from '../../../../../docs/contracts/pitch/morae.json';
import patterns from '../../../../../docs/contracts/pitch/patterns.json';
import accents from '../../../../../docs/contracts/pitch/accents.json';
import { formatAccents, parseAccents, pattern, readingKey, splitMorae } from './pitch';

// Contract 128 (docs/contracts/pitch/): the rules #281 draws pitch lines from.
describe('pitch/morae', () => {
	for (const c of morae.cases) {
		it(`splits ${c.reading}`, () => {
			expect(splitMorae(c.reading)).toEqual(c.morae);
			expect(readingKey(c.reading)).toBe(c.key);
		});
	}
	it('refuses what is not a reading', () => {
		for (const r of morae.invalid) expect(splitMorae(r), r).toBeNull();
	});
});

describe('pitch/pattern', () => {
	for (const c of patterns.cases) {
		it(`${c.morae} morae, downstep ${c.downstep}`, () => {
			expect(pattern(c.morae, c.downstep)).toEqual({ pattern: c.pattern, kind: c.kind });
		});
	}
	it('refuses a downstep outside the word', () => {
		for (const c of patterns.invalid) expect(pattern(c.morae, c.downstep)).toBeNull();
	});
});

describe('pitch/accents', () => {
	for (const c of accents.cases) {
		it(`reads ${c.text}`, () => {
			const got = parseAccents(c.text);
			expect(got).toEqual(c.accents);
			expect(formatAccents(got ?? [])).toBe(c.canonical);
		});
	}
	it('refuses a malformed column', () => {
		for (const s of accents.invalid) expect(parseAccents(s), s).toBeNull();
	});
});
