import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/languages/hangul.json';
import {
	composeSyllable,
	decomposeSyllable,
	hangulInitialQuery,
	hangulInitials,
	hangulJamo,
	hangulQueryKey,
	hangulSearchKey,
	hasBatchim,
	matchesInitialQuery,
	normalizeHangul,
	romanizeHangul
} from './hangul';

// docs/contracts/languages/hangul.json (#209, Korean plan K1); the Go side is server/internal/lang/hangul_test.go.
describe('docs/contracts/languages/hangul.json', () => {
	it('decomposes and composes syllable blocks', () => {
		for (const c of fixture.decompose) {
			expect(decomposeSyllable(c.syllable), c.syllable).toEqual({
				initial: c.initial,
				medial: c.medial,
				final: c.final
			});
			expect(composeSyllable(c.initial, c.medial, c.final)).toBe(c.syllable);
		}
		for (const c of fixture.composeRefused) expect(composeSyllable(c.initial, c.medial, c.final)).toBeNull();
	});
	it('reads initials, batchim and NFC', () => {
		for (const c of fixture.initials) expect(hangulInitials(c.text), c.text).toBe(c.initials);
		for (const c of fixture.batchim) expect(hasBatchim(c.word), c.word).toBe(c.batchim);
		for (const c of fixture.normalize) expect(normalizeHangul(c.input)).toBe(c.output);
	});
	it('romanizes the notice examples and the extra words', () => {
		for (const c of [...fixture.romanize, ...fixture.extra]) expect(romanizeHangul(c.hangul), c.hangul).toBe(c.rr);
		for (const c of fixture.unsupported) expect(romanizeHangul(c.hangul), c.hangul).not.toBe(c.rr);
	});
	it('gives the search keys', () => {
		for (const c of fixture.searchKey) expect(hangulSearchKey(c.text), c.text).toBe(c.key);
		for (const c of fixture.queryKey) expect(hangulQueryKey(c.query), c.query).toBe(c.key);
	});
	it('reads initial-consonant queries', () => {
		for (const c of fixture.initialQuery) {
			const q = hangulInitialQuery(c.query);
			if ('isQuery' in c && c.isQuery === false) {
				expect(q, c.query).toBeNull();
				continue;
			}
			expect(q, c.query).not.toBeNull();
			for (const m of c.matches ?? []) expect(matchesInitialQuery(q!, m), `${c.query} ${m}`).toBe(true);
			for (const m of c.misses ?? []) expect(matchesInitialQuery(q!, m), `${c.query} ${m}`).toBe(false);
		}
	});
});

describe('hangulJamo', () => {
	it('writes the letters of each block', () => {
		expect(hangulJamo('한국 TV')).toBe('ㅎㅏㄴㄱㅜㄱ TV');
	});
});
