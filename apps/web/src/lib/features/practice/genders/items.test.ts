import { describe, expect, it } from 'vitest';
import { parseDrillData } from '../grammarData/drillData';
import ru from '../grammarData/ru.json';
import { ruBase } from '../grammarData/testing/ruBase';
import { genderItems, isRight } from './items';

const data = { ...parseDrillData(ru)!, skip: ['пять'] };

describe('genderItems', () => {
	const bases = new Map([
		[1, ruBase(1, 'кни́га', { pos: 'noun', gender: 'f', animate: false }, { glosses: ['book'] })],
		[2, ruBase(2, 'говори́ть', { pos: 'verb', aspect: 'imperfective' })],
		[3, ruBase(3, 'сирота́', { pos: 'noun', gender: 'common', animate: true })],
		[4, ruBase(4, 'но́жницы', { pos: 'noun', gender: 'f', number: 'plural-only' })],
		[5, ruBase(5, 'кафе́', { pos: 'noun', gender: 'n', indeclinable: true })],
		[6, ruBase(6, 'пять', { pos: 'noun', gender: 'f' })],
		[7, ruBase(7, 'сын', { pos: 'noun', animate: true })],
		[8, ruBase(8, 'па́па', { pos: 'noun', gender: 'm', animate: true })]
	]);

	it('keeps the nouns of one gender, in the order given, with their stress and first meaning', () => {
		const items = genderItems([8, 2, 1, 3, 4, 5, 6, 7, 9], bases, data);
		expect(items.map((i) => i.key)).toEqual(['8', '1', '5']);
		expect(items[1].data).toEqual({ written: 'книга', stressed: 'кни́га', gender: 'f', gloss: 'book' });
		expect(items[2].data?.gender).toBe('n');
	});

	it('is right only for the noun’s gender', () => {
		const [papa] = genderItems([8], bases, data);
		expect(['m', 'f', 'n'].map((g) => isRight(papa.data!, g))).toEqual([true, false, false]);
	});
});
