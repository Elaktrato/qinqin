import { describe, expect, it } from 'vitest';
import { parseDrillData } from '../grammarData/drillData';
import ru from '../grammarData/ru.json';
import { ruBase } from '../grammarData/testing/ruBase';
import { caseItems, isRight, ASKED_CASES } from './items';

const data = { ...parseDrillData(ru)!, skip: ['пять'] };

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
const bases = new Map([ruka, shkaf, dver, kafe, dengi, pyat, uchitel, okno].map((b) => [b.id, b]));

describe('caseItems', () => {
	it('asks the five cases after the nominative of each declinable noun', () => {
		expect(ASKED_CASES).toEqual(['genitive', 'dative', 'accusative', 'instrumental', 'prepositional']);
		const keys = caseItems([1, 4, 5, 6], bases, data).map((i) => i.key);
		expect([...keys].sort()).toEqual([
			'1:accusative',
			'1:dative',
			'1:genitive',
			'1:instrumental',
			'1:prepositional'
		]);
	});

	it('spreads the cases over the nouns: each noun starts one case further on', () => {
		const keys = caseItems([1, 7], bases, data).map((i) => i.key);
		expect(keys.slice(0, 4)).toEqual(['1:genitive', '7:dative', '1:dative', '7:accusative']);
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
		expect(item.data!.frame).toEqual({ before: 'У меня́ нет ', after: '.' });
	});

	it('takes every form of the case as right (руко́ю as well as руко́й)', () => {
		const item = caseItems([1], bases, data).find((i) => i.key === '1:instrumental')!;
		expect(isRight(item.data!, 'руко́й')).toBe(true);
		expect(isRight(item.data!, 'руко́ю')).toBe(true);
		expect(isRight(item.data!, 'руке́')).toBe(false);
	});

	it('asks the prepositional after о without the locative in -у (о шка́фе, not в шкафу́)', () => {
		const item = caseItems([2], bases, data).find((i) => i.key === '2:prepositional')!;
		expect(item.data!.answer).toBe('шка́фе');
		expect(isRight(item.data!, 'шкафу́')).toBe(false);
	});

	it('leaves out a prepositional with two forms it cannot tell apart (две́ри, двери́)', () => {
		const keys = caseItems([3], bases, data).map((i) => i.key);
		expect(keys).not.toContain('3:prepositional');
		expect(keys).toContain('3:instrumental');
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
