import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/shared-decks/ratings.json';
import { COMMENT_MAX, SORTS, STARS, cleanComment } from './feedback';

describe('shared-decks/ratings', () => {
	it('has the contract stars, comment limit and sorts', () => {
		expect(fixture.rule).toBe('shared-decks/ratings');
		expect(fixture.stars).toEqual({ min: STARS[0], max: STARS[STARS.length - 1] });
		expect(STARS).toEqual([1, 2, 3, 4, 5]);
		expect(fixture.commentRunes).toBe(COMMENT_MAX);
		expect(fixture.sorts).toEqual([...SORTS]);
	});
	it('cleans a comment like the server', () => {
		expect(cleanComment('  Nice\ndeck ')).toBe('Nice\ndeck');
		expect(cleanComment('   ')).toBeNull();
		expect(cleanComment('a\u0000b')).toBeNull();
		expect(cleanComment('a\r\nb')).toBe('a\nb');
		expect(cleanComment('あ'.repeat(COMMENT_MAX))).not.toBeNull();
		expect(cleanComment('😀'.repeat(COMMENT_MAX + 1))).toBeNull();
	});
});
