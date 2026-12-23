import { describe, expect, it } from 'vitest';
import { NO_SKIPS, parseDrillData } from '../grammarData/drillData';
import ru from '../grammarData/ru.json';
import { ruBase } from '../grammarData/testing/ruBase';
import { loadPtDrillData, PT_GENDERS, ptSkipped } from '../grammarData/portuguese';
import { ptBase } from '../grammarData/testing/ptBase';
import es from '../grammarData/es.json';
import { ES_SPEC, parseRomanceDrillData, ROMANCE_GENDERS, romanceSkipped } from '../grammarData/romance';
import { esBase } from '../grammarData/testing/esBase';
import { genderItems, isRight, russianGenders, type GenderOptions } from './items';

const data = russianGenders(parseDrillData(ru)!);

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
			written: 'книга',
			stressed: 'кни́га',
			gender: 'f',
			gloss: 'book',
			language: 'ru',
			genders: ['m', 'f', 'n'],
			articles: {}
		});
		expect(items[2].data?.gender).toBe('n');
	});

	it('leaves nothing out without drill data', () => {
		expect(genderItems([6, 10], bases, russianGenders(NO_SKIPS)).map((i) => i.key)).toEqual(['6', '10']);
	});

	it('is right only for the noun’s gender', () => {
		const [papa] = genderItems([8], bases, data);
		expect(['m', 'f', 'n'].map((g) => isRight(papa.data!, g))).toEqual([true, false, false]);
	});
});

describe('genderItems for Portuguese (#746)', async () => {
	const pt = (await loadPtDrillData('pt-PT'))!;
	const opts: GenderOptions = {
		language: 'pt',
		genders: PT_GENDERS,
		articles: { m: pt.articles.m.singular, f: pt.articles.f.singular },
		skipped: (w, g) => ptSkipped(pt, 'genders', w, g)
	};
	const bases = new Map([
		[1, ptBase(1, 'cão', { pos: 'noun', gender: 'm', plural: ['cães'] }, { glosses: ['dog'] })],
		[2, ptBase(2, 'mão', { pos: 'noun', gender: 'f', plural: ['mãos'] })],
		[3, ptBase(3, 'mapa', { pos: 'noun', gender: 'common', plural: ['mapas'] })],
		[4, ptBase(4, 'bom', { pos: 'adjective', plural: ['bons'] })],
		[5, ptBase(5, 'xxx', { pos: 'noun', gender: 'n' })]
	]);

	it('asks the nouns of one of its two genders by their articles o and a', () => {
		const items = genderItems([1, 2, 3, 4, 5], bases, opts);
		expect(items.map((i) => i.key)).toEqual(['1', '2']);
		expect(items[0].data).toEqual({
			written: 'cão',
			stressed: '',
			gender: 'm',
			gloss: 'dog',
			language: 'pt',
			genders: ['m', 'f'],
			articles: { m: 'o', f: 'a' }
		});
		expect(isRight(items[1].data!, 'f')).toBe(true);
		expect(isRight(items[1].data!, 'm')).toBe(false);
	});

	it('leaves out an entry of the word with the gender its skip list names, not the other (cor:m)', () => {
		const cor = new Map([
			[1, ptBase(1, 'cor', { pos: 'noun', gender: 'f', plural: ['cores'] }, { glosses: ['colour'] })],
			[2, ptBase(2, 'cor', { pos: 'noun', gender: 'm' }, { glosses: ['(poetic) heart'] })],
			[3, ptBase(3, 'calças', { pos: 'noun', gender: 'f' })]
		]);
		expect(genderItems([1, 2, 3], cor, opts).map((i) => i.key)).toEqual(['1']);
	});

	it('leaves out the words of its skip lists', () => {
		const skipping: GenderOptions = { ...opts, skipped: (w) => w === 'mão' };
		expect(genderItems([1, 2], bases, skipping).map((i) => i.key)).toEqual(['1']);
	});
});

describe('genderItems for Spanish: the meaning shown (teachers’ round 1)', () => {
	const spanish = parseRomanceDrillData(es, ES_SPEC)!;
	const opts: GenderOptions = {
		language: 'es',
		genders: ROMANCE_GENDERS,
		articles: { m: 'el', f: 'la' },
		skipped: (w, g) => romanceSkipped(spanish, 'genders', w, g)
	};

	it('shows the first meaning not labelled obsolete or of Latin America', () => {
		const bases = new Map([
			[1, esBase(1, 'ruta', { pos: 'noun', gender: 'f' }, { glosses: ['(Argentina) highway', 'route'] })],
			[2, esBase(2, 'casa', { pos: 'noun', gender: 'f' }, { glosses: ['house'] })],
			[3, esBase(3, 'pijama', { pos: 'noun', gender: 'f' }, { glosses: ['pyjamas'] })]
		]);
		const items = genderItems([1, 2, 3], bases, opts);
		expect(items.map((i) => [i.data!.written, i.data!.gloss])).toEqual([
			['ruta', 'route'],
			['casa', 'house']
		]);
	});
});
