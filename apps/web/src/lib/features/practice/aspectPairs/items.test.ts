import { describe, expect, it } from 'vitest';
import { parseDrillData } from '../grammarData/drillData';
import ru from '../grammarData/ru.json';
import { ruBase } from '../grammarData/testing/ruBase';
import { aspectItems, isRight } from './items';

const data = parseDrillData(ru)!;
const plain = (s: string) =>
	s
		.normalize('NFD')
		.replace(/\u0301/gu, '')
		.normalize('NFC');

describe('aspectItems', () => {
	const bases = new Map([
		[
			1,
			ruBase(
				1,
				'говори́ть',
				{ pos: 'verb', aspect: 'imperfective', aspectPartners: ['сказа́ть', 'поговори́ть'] },
				{
					glosses: ['to speak']
				}
			)
		],
		[2, ruBase(2, 'сказа́ть', { pos: 'verb', aspect: 'perfective', aspectPartners: ['говори́ть'] })],
		[3, ruBase(3, 'поговори́ть', { pos: 'verb', aspect: 'perfective' })],
		[4, ruBase(4, 'кни́га', { pos: 'noun', gender: 'f' })],
		// A homograph of a listed verb with another stress is not the listed verb.
		[5, ruBase(5, 'пи́сать', { pos: 'verb', aspect: 'imperfective' })],
		[
			6,
			ruBase(6, 'учи́ть', {
				pos: 'verb',
				aspect: 'imperfective',
				aspectPartners: ['вы́учить', 'научи́ть', 'обучи́ть']
			})
		]
	]);

	it('asks the listed verbs the learner studies, each for its partner, in the order given', () => {
		const items = aspectItems([2, 3, 4, 5, 1, 9], bases, data);
		expect(items.map((i) => i.key)).toEqual(['2', '1']);
		const [skazat, govorit] = items.map((i) => i.data!);
		expect(skazat).toMatchObject({
			written: 'сказать',
			stressed: 'сказа́ть',
			aspect: 'perfective',
			answer: 'говори́ть'
		});
		expect(govorit).toMatchObject({ aspect: 'imperfective', answer: 'сказа́ть', gloss: 'to speak' });
	});

	it('offers the partner and three other verbs of its aspect, none a partner the dictionary names', () => {
		for (const item of aspectItems([1, 2, 6], bases, data)) {
			const d = item.data!;
			expect(d.choices).toHaveLength(4);
			expect(new Set(d.choices).size).toBe(4);
			expect(d.choices).toContain(d.answer);
			const pool = new Set(data.aspectPairs.map((p) => (d.aspect === 'imperfective' ? p[1] : p[0])));
			for (const c of d.choices) expect(pool.has(c)).toBe(true);
			const own = JSON.parse(bases.get(Number(item.key))!.attrs.grammar).aspectPartners ?? [];
			for (const c of d.choices.filter((c) => c !== d.answer)) expect(own.map(plain)).not.toContain(plain(c));
		}
	});

	it('gives the same choices each time', () => {
		expect(aspectItems([1, 6], bases, data)).toEqual(aspectItems([1, 6], bases, data));
	});

	it('is right only for the partner', () => {
		const [govorit] = aspectItems([1], bases, data);
		for (const c of govorit.data!.choices) expect(isRight(govorit.data!, c)).toBe(c === 'сказа́ть');
	});
});
