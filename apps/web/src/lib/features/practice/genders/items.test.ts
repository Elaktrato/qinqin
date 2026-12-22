import { describe, expect, it } from 'vitest';
import { NO_SKIPS, parseDrillData } from '../grammarData/drillData';
import { parsePtDrillData } from '../grammarData/ptData';
import pt from '../grammarData/pt.json';
import ru from '../grammarData/ru.json';
import { ptBase } from '../grammarData/testing/ptBase';
import { ruBase } from '../grammarData/testing/ruBase';
import { genderItems, isRight, portugueseGenderRules, russianGenderRules } from './items';

const data = russianGenderRules(parseDrillData(ru)!);

describe('genderItems', () => {
	const bases = new Map([
		[1, ruBase(1, 'кни́га', { pos: 'noun', gender: 'f', animate: false }, { glosses: ['book'] })],
		[2, ruBase(2, 'говори́ть', { pos: 'verb', aspect: 'imperfective' })],
		[3, ruBase(3, 'сирота́', { pos: 'noun', gender: 'common', animate: true })],
		[4, ruBase(4, 'но́жницы', { pos: 'noun', gender: 'f', number: 'plural-only' })],
		[5, ruBase(5, 'кафе́', { pos: 'noun', gender: 'n', indeclinable: true })],
		[6, ruBase(6, 'пять', { pos: 'noun', gender: 'f' })],
		[7, ruBase(7, 'сын', { pos: 'noun', animate: true })],
		[8, ruBase(8, 'па́па', { pos: 'noun', gender: 'm', animate: true })],
		[10, ruBase(10, 'глава́', { pos: 'noun', gender: 'f', animate: true })],
		[11, ruBase(11, 'приве́т', { pos: 'noun', gender: 'm', animate: false })],
		[12, ruBase(12, 'раз', { pos: 'noun', gender: 'm', animate: false })]
	]);

	it('leaves out the words the drill data names for all drills or for this one, not those of the case drill', () => {
		expect(genderItems([10, 11, 12], bases, data).map((i) => i.key)).toEqual(['12']);
	});

	it('keeps the nouns of one gender, in the order given, with their stress and first meaning', () => {
		const items = genderItems([8, 2, 1, 3, 4, 5, 6, 7, 9], bases, data);
		expect(items.map((i) => i.key)).toEqual(['8', '1', '5']);
		expect(items[1].data).toEqual({
			language: 'ru',
			written: 'книга',
			stressed: 'кни́га',
			gender: 'f',
			gloss: 'book',
			genders: ['m', 'f', 'n'],
			articles: {}
		});
		expect(items[2].data?.gender).toBe('n');
	});

	it('leaves nothing out without drill data', () => {
		expect(genderItems([6, 10], bases, russianGenderRules(NO_SKIPS)).map((i) => i.key)).toEqual(['6', '10']);
	});

	it('is right only for the noun’s gender', () => {
		const [papa] = genderItems([8], bases, data);
		expect(['m', 'f', 'n'].map((g) => isRight(papa.data!, g))).toEqual([true, false, false]);
	});
});

describe('genderItems for Portuguese (#746)', () => {
	const rules = portugueseGenderRules(parsePtDrillData(pt)!);
	const noun = (id: number, written: string, gender: string | undefined, attrs: Record<string, string> = {}) =>
		ptBase(id, written, { pos: 'noun', gender, plural: [written + 's'] }, { attrs, glosses: ['g' + id] });
	const bases = new Map([
		[1, noun(1, 'casa', 'f')],
		[2, noun(2, 'dia', 'm')],
		[3, noun(3, 'estudante', 'common')],
		[4, noun(4, 'capital', 'f')],
		[5, noun(5, 'não', 'm')],
		[6, noun(6, 'ônibus', 'm', { variety: 'BR' })],
		[7, noun(7, 'acção', 'f', { variety: 'pre1990' })],
		[8, noun(8, 'contato', 'm', { spelling: 'contacto' })],
		[9, noun(9, 'Lisboa', 'f')],
		[10, noun(10, 'problema', 'm')],
		[11, noun(11, 'óculos', 'm')],
		[12, ptBase(12, 'livre', { pos: 'adjective', uniform: true })]
	]);
	bases.set(11, ptBase(11, 'óculos', { pos: 'noun', gender: 'm', number: 'plural-only' }));

	it('asks o or a of a noun of one gender of Portugal, not a skipped word, a name or another spelling', () => {
		const items = genderItems([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12], bases, rules);
		expect(items.map((i) => i.key)).toEqual(['1', '2', '10']);
		expect(items[0].data).toEqual({
			language: 'pt',
			written: 'casa',
			stressed: '',
			gender: 'f',
			gloss: 'g1',
			genders: ['m', 'f'],
			articles: { m: 'o', f: 'a' }
		});
		expect(isRight(items[1].data!, 'm')).toBe(true);
		expect(isRight(items[1].data!, 'f')).toBe(false);
	});
});
