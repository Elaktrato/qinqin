import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/languages/diacritics.json';
import { currentSpellings, formFold, stripDiacritics } from './diacritics';

// docs/contracts/languages/diacritics.json (#735): the Portuguese folding; the Go side
// (server/internal/lang/diacritics.go) reads the same cases.
describe('docs/contracts/languages/diacritics.json', () => {
	it.each(fixture.strip)('strips $in to $out', ({ in: input, out }) => {
		expect(stripDiacritics(input)).toBe(out);
	});

	it.each(fixture.formFold)('$lang: the key of $text is $fold', ({ lang, text, fold }) => {
		expect(formFold(lang, text)).toBe(fold);
	});

	it.each(fixture.currentSpellings)('$lang: $query may stand for $spellings', ({ lang, query, spellings }) => {
		expect(currentSpellings(lang, query)).toEqual(spellings);
	});
});
