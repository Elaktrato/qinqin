import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/languages/stress.json';
import {
	applyStress,
	foldStressYo,
	markStress,
	stressedSpellings,
	stressedVowels,
	stressParts,
	stressPartsAt,
	stripStress,
	wordStress
} from './stress';

// docs/contracts/languages/stress.json (#709): the Russian stress marks; the Go side (server/internal/lang/stress.go)
// reads the same cases.
describe('docs/contracts/languages/stress.json', () => {
	it.each(fixture.mark)('marks $in as $out, and leaves that as it is', ({ in: input, out }) => {
		expect(markStress(input)).toBe(out);
		expect(markStress(out)).toBe(out);
	});

	it.each(fixture.strip)('strips $in to $out', ({ in: input, out }) => {
		expect(stripStress(input)).toBe(out);
	});

	it.each(fixture.fold)('folds $in to $out', ({ in: input, out }) => {
		expect(foldStressYo(input)).toBe(out);
	});

	it.each(fixture.apply)('writes the marks of $stressed into $text', ({ text, stressed, out, vowels }) => {
		expect(applyStress(text, stressed)).toBe(out);
		expect(stressedVowels(text, stressed)).toEqual(vowels);
	});
});

describe('stressParts (#719)', () => {
	it('cuts the marked letters out, the parts joining to the text', () => {
		expect(stressParts('Стали', 'ста\u0301ли')).toEqual([
			{ text: 'Ст', mark: false },
			{ text: 'а', mark: true },
			{ text: 'ли', mark: false }
		]);
		expect(stressParts('творог', 'тво\u0301ро\u0301г').map((p) => p.text)).toEqual(['тв', 'о', 'р', 'о', 'г']);
	});

	it('is the plain text when nothing fits', () => {
		expect(stressParts('еще', 'ещё')).toEqual([{ text: 'еще', mark: false }]);
		expect(stressParts('дом', null)).toEqual([{ text: 'дом', mark: false }]);
		expect(stressParts('ещё', 'ещё')).toEqual([{ text: 'ещё', mark: false }]);
	});
});

describe('stressedSpellings and wordStress (#719)', () => {
	const r = (...values: string[]) => values.map((value) => ({ type: 'stress', value }));

	it('gives the one stressed spelling of a word', () => {
		expect(wordStress('книга', r('кни\u0301га'))).toBe('кни\u0301га');
		expect(stressedSpellings('Книга', [{ type: 'pinyin', value: 'x' }, ...r('кни\u0301га')])).toEqual([
			'Кни\u0301га'
		]);
	});

	it('lists variants and homographs, and draws none of them', () => {
		expect(stressedSpellings('замок', r('за\u0301мок', 'замо\u0301к', 'за\u0301мок'))).toEqual([
			'за\u0301мок',
			'замо\u0301к'
		]);
		expect(wordStress('замок', r('за\u0301мок', 'замо\u0301к'))).toBeNull();
	});

	it('ignores a spelling with no mark or of another word', () => {
		expect(wordStress('дом', r('дом'))).toBeNull();
		expect(wordStress('еще', r('ещё'))).toBeNull();
		expect(stressedSpellings('книга', r('кни\u0301ги'))).toEqual([]);
	});
});

describe('stressPartsAt (#719)', () => {
	it('cuts at the given letters, leaving out what is not a letter of the text', () => {
		expect(stressPartsAt('Она пошла', [8, 2, 3, 40, -1])).toEqual([
			{ text: 'Он', mark: false },
			{ text: 'а', mark: true },
			{ text: ' пошл', mark: false },
			{ text: 'а', mark: true }
		]);
		expect(stressPartsAt('дом', [])).toEqual([{ text: 'дом', mark: false }]);
	});
});
