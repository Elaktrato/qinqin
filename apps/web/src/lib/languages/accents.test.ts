import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/languages/accents.json';
import { stripAccents } from './accents';
import { foldPlain } from '#lib/offline/searchPlain.ts';
import { applyStress, stressedVowels, stressParts, stressedSpellings, stripInWord } from './stress';
import { spelledOut } from './typedSpelling';

// docs/contracts/languages/accents.json (#206): the Lithuanian accent marks; the Go side
// (server/internal/lang/accents.go) reads the same cases.
describe('docs/contracts/languages/accents.json', () => {
	it.each(fixture.strip)('strips $in to $out', ({ in: input, out }) => {
		expect(stripAccents(input)).toBe(out);
	});

	it.each(fixture.fold)('folds $in in $lang to $out', ({ lang, in: input, out }) => {
		expect(foldPlain(lang, input)).toBe(out);
	});

	it.each(fixture.apply)('writes the marks of $accented into $text', ({ text, accented, out, marks }) => {
		expect(applyStress(text, accented)).toBe(out);
		expect(stressedVowels(text, accented)).toEqual(marks);
	});
});

describe('Lithuanian accents as an in-word reading', () => {
	it('draws a grave or a tilde where the spelling writes one, the acute otherwise', () => {
		expect(stressParts('Labas rytas', 'lãbas rýtas')).toEqual([
			{ text: 'L', mark: false },
			{ text: 'a', mark: true, accent: 'tilde' },
			{ text: 'bas r', mark: false },
			{ text: 'y', mark: true },
			{ text: 'tas', mark: false }
		]);
		expect(stressParts('ranka', 'rankà')).toEqual([
			{ text: 'rank', mark: false },
			{ text: 'a', mark: true, accent: 'grave' }
		]);
	});

	it('lists the accented spelling of a word from its stress readings', () => {
		expect(stressedSpellings('vaikas', [{ type: 'stress', value: 'vaĩkas' }])).toEqual(['vaĩkas']);
		expect(stressedSpellings('jis', [{ type: 'stress', value: 'jis' }])).toEqual([]);
	});

	it('strips both scripts in a reading, keeping the letters', () => {
		expect(stripInWord('žmogùs молоко́')).toBe('žmogus молоко');
	});

	it('takes a typed answer without accents, never without the letters', () => {
		expect(spelledOut('vaĩkas', 'lt')).toBe('vaikas');
		expect(spelledOut('žmogus', 'lt')).toBe('žmogus');
		expect(spelledOut('café', 'pt')).toBe('café');
	});
});
