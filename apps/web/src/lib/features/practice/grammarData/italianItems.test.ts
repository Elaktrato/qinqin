import { describe, expect, it as test } from 'vitest';
import { genderItems, type GenderOptions } from '../genders/items';
import { itInvariable, itPluralCandidates, pluralItems } from '../plurals/items';
import { verbFormItems } from '../verbForms/items';
import itData from './it.json';
import { IT_SPEC, parseRomanceDrillData, ROMANCE_GENDERS, romanceSkipped } from './romance';
import { itBase } from './testing/itBase';

const data = parseRomanceDrillData(itData, IT_SPEC)!;

describe('the Italian gender drill (Italian plan I6)', () => {
	const opts: GenderOptions = {
		language: 'it',
		genders: ROMANCE_GENDERS,
		articles: { m: 'il', f: 'la' },
		articlesOf: data.genderArticlesOf,
		skipped: (w, gender) => romanceSkipped(data, 'genders', w, gender) || data.articleUnsure?.(w) === true
	};
	const bases = new Map([
		[1, itBase(1, 'libro', { pos: 'noun', gender: 'm', plural: ['libri'] }, { glosses: ['book'] })],
		[2, itBase(2, 'studente', { pos: 'noun', gender: 'm', plural: ['studenti'] })],
		[3, itBase(3, 'acqua', { pos: 'noun', gender: 'f' })],
		[4, itBase(4, 'hotel', { pos: 'noun', gender: 'm' })],
		[5, itBase(5, 'fine', { pos: 'noun', gender: 'f' })],
		[6, itBase(6, 'cantante', { pos: 'noun', gender: 'common' })]
	]);

	test('asks il or la, lo or la, un or un’ by the noun; leaves out loanwords, skipped and common-gender nouns', () => {
		const items = genderItems([1, 2, 3, 4, 5, 6], bases, opts);
		expect(items.map((i) => [i.data!.written, i.data!.articles])).toEqual([
			['libro', { m: 'il', f: 'la' }],
			['studente', { m: 'lo', f: 'la' }],
			['acqua', { m: 'un', f: "un'" }]
		]);
	});
});

describe('the Italian plural drill', () => {
	test('the wrong choices keep the gender and the ending’s other spelling (teachers’ round 1)', () => {
		expect(itPluralCandidates('amico', 'm', 'amici')).toEqual({ errors: ['amici', 'amichi'], fillers: ['amico'] });
		expect(itPluralCandidates('amica', 'f', 'amiche')).toEqual({
			errors: ['amiche', 'amice'],
			fillers: ['amica', 'amichie']
		});
		expect(itPluralCandidates('camicia', 'f', 'camicie')!.errors).toEqual(['camicie', 'camice']);
		expect(itPluralCandidates('zio', 'm', 'zii')!.errors).toEqual(['zi', 'zii']);
		expect(itPluralCandidates('problema', 'm', 'problemi')!.errors).toEqual(['problemi', 'probleme']);
		expect(itPluralCandidates('uomo', 'm', 'uomini')!.errors).toEqual(['uomi', 'uomo']);
		expect(itPluralCandidates('duca', 'm', 'duchi')).toEqual({ errors: ['duchi', 'duci'], fillers: ['duca'] });
		expect(itPluralCandidates('film', 'm', 'film')!.errors).toEqual(['film', 'films', 'filmi']);
		// A loanword's English plural, an abbreviation and a shortened form are not asked.
		expect(itPluralCandidates('manager', 'm', 'managers')).toBeNull();
		expect(itPluralCandidates('nov.', 'm', 'nov.')).toBeNull();
		expect(itPluralCandidates("po'", 'm', "po'")).toBeNull();
		expect(itPluralCandidates('libro', 'm', 'libri')).toBeNull();
		expect(itPluralCandidates('casa', 'f', 'case')).toBeNull();
	});

	test('a noun listed without a plural whose ending does not change is its own plural', () => {
		expect(itInvariable('città')).toBe(true);
		expect(itInvariable('film')).toBe(true);
		expect(itInvariable('foto')).toBe(false);
		expect(itInvariable('112')).toBe(false);
		const bases = new Map([
			[1, itBase(1, 'città', { pos: 'noun', gender: 'f' })],
			[2, itBase(2, 'amico', { pos: 'noun', gender: 'm', plural: ['amici'], feminine: ['amica'] })],
			[3, itBase(3, 'uovo', { pos: 'noun', gender: 'm', plural: ['uova'] })],
			[4, itBase(4, 'studio', { pos: 'noun', gender: 'm', plural: ['studi'] })],
			[5, itBase(5, 'dio', { pos: 'noun', gender: 'm', plural: ['dei'] })],
			[6, itBase(6, 'capolinea', { pos: 'noun', gender: 'm', plural: ['capilinea'] })],
			[7, itBase(7, 'nord', { pos: 'noun', gender: 'm' })],
			[8, itBase(8, 'playoff', { pos: 'noun', gender: 'm', number: 'plural-only' })]
		]);
		const items = pluralItems([1, 2, 3, 4, 5, 6, 7, 8], bases, data);
		const show = items.map(
			(i) => `${i.data!.article} ${i.data!.written} → ${i.data!.pluralArticle} ${i.data!.answer}`
		);
		expect(show).toEqual([
			'la città → le città',
			"l' amico → gli amici",
			"l' uovo → le uova",
			'lo studio → gli studi',
			'il capolinea → i capilinea'
		]);
		expect(items[1].data!.choices.slice().sort()).toEqual(['amichi', 'amici', 'amico']);
	});
});

describe('the Italian verb drill', () => {
	const row = (s: string) =>
		Object.fromEntries(['1s', '2s', '3s', '1p', '2p', '3p'].map((p, i) => [p, [s.split(' ')[i]]]));
	const conjugation = {
		present: row('parlo parli parla parliamo parlate parlano'),
		imperfect: row('parlavo parlavi parlava parlavamo parlavate parlavano'),
		future: row('parlerò parlerai parlerà parleremo parlerete parleranno')
	};
	test('asks the present, imperfetto and futuro; leaves out pronominal verbs (any infinitive not in -re) and skipped verbs', () => {
		const bases = new Map([
			[1, itBase(1, 'parlare', { pos: 'verb' }, { conjugation })],
			[2, itBase(2, 'chiamarsi', { pos: 'verb' }, { conjugation })],
			[3, itBase(3, 'piovere', { pos: 'verb' }, { conjugation })],
			[4, itBase(4, 'esservi', { pos: 'verb' }, { conjugation })]
		]);
		const items = verbFormItems([1, 2, 3, 4], bases, data);
		expect(new Set(items.map((i) => i.data!.written))).toEqual(new Set(['parlare']));
		expect(new Set(items.map((i) => i.data!.tense))).toEqual(new Set(['present', 'imperfect', 'future']));
		const lei = items.find((i) => i.data!.tense === 'future' && i.data!.person === '3s')!;
		expect(lei.data!.answer).toBe('parlerà');
		expect(lei.data!.frame.before).toBe('lui/lei ');
	});
});
