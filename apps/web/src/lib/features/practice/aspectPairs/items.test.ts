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

	it('offers verbs in -ся for a partner in -ся, and none for one without', () => {
		const more = new Map([
			[7, ruBase(7, 'встреча́ться', { pos: 'verb', aspect: 'imperfective' })],
			[8, ruBase(8, 'де́лать', { pos: 'verb', aspect: 'imperfective' })]
		]);
		const [vstr, delat] = aspectItems([7, 8], more, data).map((i) => i.data!);
		for (const c of vstr.choices) expect(c.endsWith('ся') || c.endsWith('сь')).toBe(true);
		for (const c of delat.choices) expect(c.endsWith('ся') || c.endsWith('сь')).toBe(false);
	});

	const listed = (stressed: string, aspect: string, id: number) => ruBase(id, stressed, { pos: 'verb', aspect });
	const all = new Map(
		data.aspectPairs.flatMap(([i, p], n) => [
			[2 * n + 100, listed(i, 'imperfective', 2 * n + 100)],
			[2 * n + 101, listed(p, 'perfective', 2 * n + 101)]
		])
	);
	const every = aspectItems([...all.keys()], all, data).map((i) => i.data!);
	const of = (stressed: string) => every.find((d) => d.stressed === stressed)!;

	it('never offers есть or проводи́ть as a wrong choice', () => {
		for (const d of every)
			for (const c of d.choices.filter((c) => c !== d.answer)) expect(['есть', 'проводи́ть']).not.toContain(c);
	});

	it('keeps the guarded look-alikes out of each other’s choices (встать for станови́ться, звать for назва́ть)', () => {
		expect(of('станови́ться').choices).not.toContain('встать');
		expect(of('встава́ть').choices).not.toContain('стать');
		expect(of('назва́ть').choices).not.toContain('звать');
		expect(of('звать').choices).not.toContain('назва́ть');
	});

	it('offers one verb with the same ending where there is one (вы́брать for брать, a verb in -йти for уходи́ть)', () => {
		expect(of('брать').choices).toContain('вы́брать');
		expect(of('уходи́ть').choices.filter((c) => plain(c).endsWith('йти')).length).toBeGreaterThanOrEqual(2);
	});

	it('asks a listed spelling only of an entry with the aspect of its side of the pair (not проводи́ть “see off”)', () => {
		const homographs = new Map([
			[20, ruBase(20, 'проводи́ть', { pos: 'verb', aspect: 'perfective', aspectPartners: ['провожа́ть'] })],
			[21, ruBase(21, 'проводи́ть', { pos: 'verb', aspect: 'imperfective', aspectPartners: ['провести́'] })],
			[22, ruBase(22, 'стать', { pos: 'noun', gender: 'f' })],
			[23, ruBase(23, 'мочь', { pos: 'verb' })]
		]);
		expect(aspectItems([20, 21, 22, 23], homographs, data).map((i) => i.key)).toEqual(['21']);
	});

	it('gives the same choices each time', () => {
		expect(aspectItems([1, 6], bases, data)).toEqual(aspectItems([1, 6], bases, data));
	});

	it('is right only for the partner', () => {
		const [govorit] = aspectItems([1], bases, data);
		for (const c of govorit.data!.choices) expect(isRight(govorit.data!, c)).toBe(c === 'сказа́ть');
	});
});
