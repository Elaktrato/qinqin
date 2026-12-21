import { describe, expect, it } from 'vitest';
import { parseDrillData } from '../grammarData/drillData';
import ru from '../grammarData/ru.json';
import { ruBase } from '../grammarData/testing/ruBase';
import { caseItems, isRight, ASKED_CASES } from './items';

const data = parseDrillData(ru)!;

const ruka = ruBase(
	1,
	'рука́',
	{ pos: 'noun', gender: 'f', animate: false },
	{
		singular: [['рука́'], ['руки́'], ['руке́'], ['ру́ку'], ['руко́й', 'руко́ю'], ['руке́']],
		glosses: ['hand']
	}
);
const shkaf = ruBase(
	2,
	'шкаф',
	{ pos: 'noun', gender: 'm', animate: false },
	{
		singular: [['шкаф'], ['шка́фа'], ['шка́фу'], ['шкаф'], ['шка́фом'], ['шкафу́', 'шка́фе']]
	}
);
const dver = ruBase(
	3,
	'дверь',
	{ pos: 'noun', gender: 'f', animate: false },
	{
		singular: [['дверь'], ['две́ри'], ['две́ри'], ['дверь'], ['две́рью'], ['две́ри', 'двери́']]
	}
);
const kafe = ruBase(4, 'кафе́', { pos: 'noun', gender: 'n', indeclinable: true });
const dengi = ruBase(5, 'де́ньги', { pos: 'noun', number: 'plural-only' });
const pyat = ruBase(
	6,
	'пять',
	{ pos: 'noun', gender: 'f' },
	{
		singular: [['пять'], ['пяти́'], ['пяти́'], ['пять'], ['пятью́'], ['пяти́']]
	}
);
const uchitel = ruBase(
	7,
	'учи́тель',
	{ pos: 'noun', gender: 'm', animate: true },
	{
		singular: [['учи́тель'], ['учи́теля'], ['учи́телю'], ['учи́теля'], ['учи́телем'], ['учи́теле']]
	}
);
const okno = ruBase(
	8,
	'окно́',
	{ pos: 'noun', gender: 'n', animate: false },
	{
		singular: [['окно́'], ['окна́'], ['окну́'], ['окно́'], ['окно́м'], ['окне́']]
	}
);
const nos = ruBase(
	9,
	'нос',
	{ pos: 'noun', gender: 'm', animate: false },
	{
		singular: [['нос'], ['но́са', 'но́су'], ['но́су'], ['нос'], ['но́сом'], ['но́се', 'носу́']]
	}
);
// An unstressed form of two syllables (a typo in the table): the noun is not asked.
const morozhenoe = ruBase(
	10,
	'моро́женое',
	{ pos: 'noun', gender: 'n', animate: false },
	{
		singular: [['моро́женое'], ['моро́женого'], ['моро́женому'], ['моро́женое'], ['моро́женым'], ['мороженом']]
	}
);
const moskva = ruBase(
	11,
	'Москва́',
	{ pos: 'noun', gender: 'f', animate: false },
	{
		singular: [['Москва́'], ['Москвы́'], ['Москве́'], ['Москву́'], ['Москво́й'], ['Москве́']]
	}
);
const god = ruBase(
	12,
	'год',
	{ pos: 'noun', gender: 'm', animate: false },
	{
		singular: [['год'], ['го́да', 'го́ду'], ['го́ду'], ['год'], ['го́дом'], ['го́де', 'году́']]
	}
);
const stol = ruBase(
	13,
	'стол',
	{ pos: 'noun', gender: 'm', animate: false },
	{
		singular: [['стол'], ['стола́'], ['столу́'], ['стол'], ['столо́м'], ['столе́']]
	}
);
const sestra = ruBase(
	14,
	'сестра́',
	{ pos: 'noun', gender: 'f', animate: true },
	{
		singular: [['сестра́'], ['сестры́'], ['сестре́'], ['сестру́'], ['сестро́й', 'сестро́ю'], ['сестре́']]
	}
);
const bases = new Map(
	[sestra, ruka, shkaf, dver, kafe, dengi, pyat, uchitel, okno, nos, morozhenoe, moskva, god, stol].map((b) => [
		b.id,
		b
	])
);

describe('caseItems', () => {
	it('asks the five cases after the nominative of each declinable noun', () => {
		expect(ASKED_CASES).toEqual(['genitive', 'dative', 'accusative', 'instrumental', 'prepositional']);
		const keys = caseItems([14, 4, 5, 6], bases, data).map((i) => i.key);
		expect([...keys].sort()).toEqual([
			'14:accusative',
			'14:dative',
			'14:genitive',
			'14:instrumental',
			'14:prepositional'
		]);
	});

	it('spreads the cases over the nouns: each noun starts one case further on', () => {
		const keys = caseItems([14, 7], bases, data).map((i) => i.key);
		expect(keys.slice(0, 4)).toEqual(['14:genitive', '7:dative', '14:dative', '7:accusative']);
		expect(keys).toHaveLength(10);
	});

	it('offers the noun’s singular forms, each once, the right one among them', () => {
		const item = caseItems([1], bases, data).find((i) => i.key === '1:genitive')!;
		expect(item.data).toMatchObject({
			written: 'рука',
			stressed: 'рука́',
			case: 'genitive',
			answer: 'руки́',
			gloss: 'hand'
		});
		expect([...item.data!.choices].sort()).toEqual(['рука́', 'руке́', 'руки́', 'руко́й', 'ру́ку'].sort());
		expect(item.data!.frame).toEqual({ before: 'Э́то для ', after: '.' });
	});

	it('takes only the case’s first form as right (руко́й, not руко́ю)', () => {
		const item = caseItems([1], bases, data).find((i) => i.key === '1:instrumental')!;
		expect(item.data!.answer).toBe('руко́й');
		expect(isRight(item.data!, 'руко́й')).toBe(true);
		expect(isRight(item.data!, 'руко́ю')).toBe(false);
		expect(isRight(item.data!, 'руке́')).toBe(false);
	});

	it('never takes a genitive in -у as the genitive (но́са, not но́су, the dative’s button)', () => {
		const item = caseItems([9], bases, data).find((i) => i.key === '9:genitive')!;
		expect(item.data!.answer).toBe('но́са');
		expect(isRight(item.data!, 'но́су')).toBe(false);
	});

	it('leaves out a noun with an unstressed form of two syllables or more', () => {
		expect(caseItems([10], bases, data)).toEqual([]);
	});

	it('leaves out the words and cases the drill data names, and the dative of nouns not on its list', () => {
		const keys = caseItems([11, 12, 1], bases, data).map((i) => i.key);
		expect(keys).toContain('11:genitive');
		expect(keys).not.toContain('11:dative');
		expect(keys).not.toContain('12:genitive');
		expect(keys).toContain('12:accusative');
		expect(keys).not.toContain('1:dative');
	});

	it('writes со before с and a consonant', () => {
		const item = caseItems([13], bases, data).find((i) => i.key === '13:instrumental')!;
		expect(item.data!.frame).toEqual({ before: 'Что со ', after: '?' });
	});

	it('asks the prepositional after о without the locative in -у (о шка́фе, not в шкафу́)', () => {
		const item = caseItems([2], bases, data).find((i) => i.key === '2:prepositional')!;
		expect(item.data!.answer).toBe('шка́фе');
		expect(isRight(item.data!, 'шкафу́')).toBe(false);
	});

	it('asks a prepositional whose forms differ only in stress with the dative’s stress (о две́ри)', () => {
		const item = caseItems([3], bases, data).find((i) => i.key === '3:prepositional')!;
		expect(item.data!.answer).toBe('две́ри');
	});

	it('writes об before a vowel letter', () => {
		const item = caseItems([8], bases, data).find((i) => i.key === '8:prepositional')!;
		expect(item.data!.frame.before.endsWith('об ')).toBe(true);
	});

	it('takes the animate accusative from the table (учи́теля)', () => {
		const item = caseItems([7], bases, data).find((i) => i.key === '7:accusative')!;
		expect(item.data!.answer).toBe('учи́теля');
	});
});
