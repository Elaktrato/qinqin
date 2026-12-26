import { describe, expect, it } from 'vitest';
import { parsePtDrillData } from '../grammarData/portuguese';
import pt from '../grammarData/pt.json';
import { ptBase } from '../grammarData/testing/ptBase';
import es from '../grammarData/es.json';
import fr from '../grammarData/fr.json';
import { ES_SPEC, FR_SPEC, parseRomanceDrillData } from '../grammarData/romance';
import { esBase } from '../grammarData/testing/esBase';
import { frBase } from '../grammarData/testing/frBase';
import { isRight, verbFormItems } from './items';

const data = parsePtDrillData(pt)!;
const tense = (f: string[]) => ({ '1s': [f[0]], '2s': [f[1]], '3s': [f[2]], '1p': [f[3]], '2p': [f[4]], '3p': [f[5]] });
const FALAR = {
	present: tense(['falo', 'falas', 'fala', 'falamos', 'falais', 'falam']),
	preterite: tense(['falei', 'falaste', 'falou', 'falámos', 'falastes', 'falaram']),
	imperfect: tense(['falava', 'falavas', 'falava', 'falávamos', 'faláveis', 'falavam']),
	future: tense(['falarei', 'falarás', 'falará', 'falaremos', 'falareis', 'falarão'])
};
const verb = (id: number, written: string, conjugation: Record<string, unknown>, glosses: string[] = []) =>
	ptBase(id, written, { pos: 'verb' }, { conjugation, glosses });

describe('verbFormItems', () => {
	const bases = new Map([
		[1, verb(1, 'falar', FALAR, ['to speak'])],
		[2, verb(2, 'chover', FALAR)],
		[7, verb(7, 'queixar', FALAR)],
		[3, ptBase(3, 'casa', { pos: 'noun', gender: 'f', plural: ['casas'] })],
		[4, verb(4, 'pôr-se', FALAR)],
		[5, verb(5, 'falar', { present: { '1s': ['falo'], '3s': ['fala'] } })]
	]);

	it('asks the drill data’s tenses for eu, tu, ele, nós and eles, never vós', () => {
		const items = verbFormItems([1], bases, data);
		expect(items.map((i) => i.key)).toEqual(
			['present', 'preterite', 'imperfect'].flatMap((t) =>
				['1s', '2s', '3s', '1p', '3p'].map((p) => `1:${t}:${p}`)
			)
		);
	});

	it('offers the tense’s forms of the five persons, each once, with the frame cut at its gap', () => {
		const items = verbFormItems([1], bases, data);
		const tu = items.find((i) => i.key === '1:preterite:2s')!.data!;
		expect(tu).toMatchObject({
			written: 'falar',
			gloss: 'to speak',
			tense: 'preterite',
			person: '2s',
			answer: 'falaste'
		});
		expect([...tu.choices].sort()).toEqual(['falaram', 'falaste', 'falei', 'falou', 'falámos'].sort());
		expect(tu.frame).toEqual({ before: 'tu ', after: '' });
		// The imperfect's eu and ele are one form: it is offered once, as the answer.
		const eu = items.find((i) => i.key === '1:imperfect:1s')!.data!;
		expect([...eu.choices].sort()).toEqual(['falava', 'falavam', 'falavas', 'falávamos'].sort());
	});

	it('leaves out skipped verbs, verbs with a hyphen, entries without a table and tenses of too few forms', () => {
		expect(verbFormItems([2, 3, 4, 5, 7], bases, data)).toEqual([]);
	});

	it('spreads the slots: each verb starts one slot further on', () => {
		const two = new Map([
			[1, verb(1, 'falar', FALAR)],
			[6, verb(6, 'cantar', FALAR)]
		]);
		expect(
			verbFormItems([1, 6], two, data)
				.slice(0, 4)
				.map((i) => i.key)
		).toEqual(['1:present:1s', '6:present:2s', '1:present:2s', '6:present:3s']);
	});

	it('is right only for the form (accents count)', () => {
		const items = verbFormItems([1], bases, data);
		const nos = items.find((i) => i.key === '1:preterite:1p')!.data!;
		expect(isRight(nos, 'falámos')).toBe(true);
		expect(isRight(nos, 'falamos')).toBe(false);
	});
});

describe('Spanish verb forms (#207)', () => {
	const spanish = parseRomanceDrillData(es, ES_SPEC)!;
	const HABLAR = {
		present: tense(['hablo', 'hablas', 'habla', 'hablamos', 'habláis', 'hablan']),
		preterite: tense(['hablé', 'hablaste', 'habló', 'hablamos', 'hablasteis', 'hablaron']),
		imperfect: tense(['hablaba', 'hablabas', 'hablaba', 'hablábamos', 'hablabais', 'hablaban'])
	};
	const bases = new Map([
		[1, esBase(1, 'hablar', { pos: 'verb' }, { conjugation: HABLAR, glosses: ['to speak'] })],
		[2, esBase(2, 'llover', { pos: 'verb' }, { conjugation: HABLAR })],
		[3, esBase(3, 'gustar', { pos: 'verb' }, { conjugation: HABLAR })]
	]);

	it('asks the six persons of Spain, vosotros among them', () => {
		const items = verbFormItems([1], bases, spanish);
		expect(items.map((i) => i.key)).toEqual(
			['present', 'preterite', 'imperfect'].flatMap((t) =>
				['1s', '2s', '3s', '1p', '2p', '3p'].map((p) => `1:${t}:${p}`)
			)
		);
		const vosotros = items.find((i) => i.key === '1:preterite:2p')!.data!;
		expect(vosotros).toMatchObject({
			language: 'es',
			answer: 'hablasteis',
			frame: { before: 'vosotros ', after: '' }
		});
		expect([...vosotros.choices].sort()).toEqual(
			['hablamos', 'hablaron', 'hablaste', 'hablasteis', 'hablé', 'habló'].sort()
		);
		expect(isRight(vosotros, 'hablasteis')).toBe(true);
		expect(isRight(vosotros, 'hablaste')).toBe(false);
	});

	it('leaves out the verbs said of no person and the verbs like gustar', () => {
		expect(verbFormItems([2, 3], bases, spanish)).toEqual([]);
	});

	it('shows the first meaning not labelled as Latin America’s (tomar), and leaves out graduar', () => {
		const tomar = new Map([
			[
				1,
				esBase(
					1,
					'tomar',
					{ pos: 'verb' },
					{ conjugation: HABLAR, glosses: ['(chiefly Latin America) to take', 'to have (a drink)'] }
				)
			],
			[2, esBase(2, 'graduar', { pos: 'verb' }, { conjugation: HABLAR, glosses: ['(reflexive) to graduate'] })]
		]);
		const items = verbFormItems([1, 2], tomar, spanish);
		expect(new Set(items.map((i) => i.data!.written))).toEqual(new Set(['tomar']));
		expect(items[0].data!.gloss).toBe('to have (a drink)');
	});
});

describe('French verb forms', () => {
	const french = parseRomanceDrillData(fr, FR_SPEC)!;
	const ALLER = {
		present: tense(['vais', 'vas', 'va', 'allons', 'allez', 'vont']),
		imperfect: tense(['allais', 'allais', 'allait', 'allions', 'alliez', 'allaient']),
		future: tense(['irai', 'iras', 'ira', 'irons', 'irez', 'iront'])
	};
	const bases = new Map([[1, frBase(1, 'aller', { pos: 'verb' }, { conjugation: ALLER, glosses: ['to go'] })]]);

	it('offers no form the je or j’ cue would rule out by its first letter (je vais: not allons, allez)', () => {
		const items = verbFormItems([1], bases, french);
		const je = items.find((i) => i.key === '1:present:1s')!.data!;
		expect(je.frame.before).toBe('je ');
		expect([...je.choices].sort()).toEqual(['va', 'vais', 'vas', 'vont']);
		const jIrai = items.find((i) => i.key === '1:future:1s')!.data!;
		expect(jIrai.frame.before).toBe("j'");
		expect(jIrai.choices).toHaveLength(6);
		const nous = items.find((i) => i.key === '1:present:1p')!.data!;
		expect(nous.choices).toHaveLength(6);
	});
});
