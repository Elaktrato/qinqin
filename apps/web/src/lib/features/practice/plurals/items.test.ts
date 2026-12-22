import { describe, expect, it } from 'vitest';
import { parsePtDrillData } from '../grammarData/ptData';
import pt from '../grammarData/pt.json';
import { ptBase } from '../grammarData/testing/ptBase';
import { isRight, pluralCandidates, pluralItems } from './items';

const data = parsePtDrillData(pt)!;
const noun = (id: number, written: string, plural: string[], more: Record<string, unknown> = {}, glosses = ['x']) =>
	ptBase(id, written, { pos: 'noun', gender: 'm', plural, ...more }, { glosses });

describe('pluralCandidates', () => {
	it('builds the plurals the rules of the ending give, the likely ones first', () => {
		expect(pluralCandidates('cão')).toEqual(['cões', 'cães', 'cãos']);
		expect(pluralCandidates('homem')).toEqual(['homens', 'homems']);
		expect(pluralCandidates('animal')).toEqual(['animais', 'animals', 'animales']);
		expect(pluralCandidates('papel')).toEqual(['papeis', 'papels', 'papeles']);
		expect(pluralCandidates('funil')).toEqual(['funis', 'funeis', 'funils']);
		expect(pluralCandidates('mulher')).toEqual(['mulheres', 'mulhers']);
		expect(pluralCandidates('luz')).toEqual(['luzes', 'luzs']);
		expect(pluralCandidates('mês')).toEqual(['mês', 'mêses']);
		expect(pluralCandidates('casa')).toEqual(['casas']);
	});
});

describe('pluralItems', () => {
	const bases = new Map([
		[1, noun(1, 'cão', ['cães'], {}, ['dog'])],
		[2, noun(2, 'casa', ['casas'], { gender: 'f' })],
		[3, noun(3, 'irmão', ['irmãos'])],
		[4, noun(4, 'papel', ['papéis'])],
		[5, noun(5, 'mês', ['meses'])],
		[6, noun(6, 'lápis', [])],
		[7, noun(7, 'óculos', ['óculos'], { number: 'plural-only' })],
		[8, ptBase(8, 'ótimo', { pos: 'adjective', plural: ['ótimos'] })],
		[9, noun(9, 'guarda-chuva', ['guarda-chuvas'])],
		[10, noun(10, 'ônibus', ['ônibus'], {})],
		[11, noun(11, 'não', ['nãos'])],
		[12, noun(12, 'Japão', ['Japões'])],
		[13, noun(13, 'vulcão', ['vulcões', 'vulcãos'])],
		[14, noun(14, 'homem', ['homens'])]
	]);
	bases.set(10, ptBase(10, 'ônibus', { pos: 'noun', gender: 'm', plural: ['ônibus'] }, { attrs: { variety: 'BR' } }));
	bases.set(
		15,
		ptBase(15, 'acção', { pos: 'noun', gender: 'f', plural: ['acções'] }, { attrs: { variety: 'pre1990' } })
	);
	bases.set(
		16,
		ptBase(16, 'contato', { pos: 'noun', gender: 'm', plural: ['contatos'] }, { attrs: { spelling: 'contacto' } })
	);

	it('asks a noun whose plural is not its singular and s, and every noun in -ão, in the order given', () => {
		const items = pluralItems([14, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 15, 16, 99], bases, data);
		expect(items.map((i) => i.key)).toEqual(['14', '1', '3', '4', '5']);
	});

	it('offers the right plural and the wrong plurals of the ending’s rules, none the same letters as a listed plural', () => {
		const [cao] = pluralItems([1], bases, data);
		expect(cao.data!.answer).toBe('cães');
		expect(cao.data!.written).toBe('cão');
		expect(cao.data!.gloss).toBe('dog');
		expect([...cao.data!.choices].sort()).toEqual(['cães', 'cãos', 'cões']);
		const [papel] = pluralItems([4], bases, data);
		// papeis is papéis without its accent: never a wrong choice.
		expect([...papel.data!.choices].sort()).toEqual(['papeles', 'papels', 'papéis']);
		const [vulcao] = pluralItems([13], bases, data);
		expect(vulcao.data!.answer).toBe('vulcões');
		expect([...vulcao.data!.choices].sort()).toEqual(['vulcães', 'vulcões']);
		const [mes] = pluralItems([5], bases, data);
		expect([...mes.data!.choices].sort()).toEqual(['meses', 'mês']);
	});

	it('keeps an item’s choices in one order', () => {
		const a = pluralItems([1], bases, data)[0].data!.choices;
		expect(pluralItems([1], bases, data)[0].data!.choices).toEqual(a);
	});

	it('is right only for the listed plural', () => {
		const [cao] = pluralItems([1], bases, data);
		expect(isRight(cao.data!, 'cães')).toBe(true);
		expect(isRight(cao.data!, 'cões')).toBe(false);
	});
});
