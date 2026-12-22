import { describe, expect, it } from 'vitest';
import { parsePtDrillData } from '../grammarData/ptData';
import pt from '../grammarData/pt.json';
import { FALAR, ptBase, tense } from '../grammarData/testing/ptBase';
import { isRight, verbItems } from './items';

const data = parsePtDrillData(pt)!;
const verb = (id: number, written: string, conjugation: Record<string, unknown>, attrs: Record<string, string> = {}) =>
	ptBase(id, written, { pos: 'verb' }, { conjugation, attrs, glosses: ['to ' + written] });

describe('verbItems', () => {
	const bases = new Map([
		[1, verb(1, 'falar', FALAR)],
		[
			2,
			verb(2, 'estar', {
				present: tense('estou|tou', 'estás|tás', 'está|tá', 'estamos|tamos', 'estais', 'estão|tão'),
				preterite: tense('estive', 'estiveste', 'esteve', 'estivemos', 'estivestes', 'estiveram')
			})
		],
		[
			3,
			verb(3, 'doer', {
				present: tense('', '', 'dói', '', '', 'doem'),
				preterite: tense('', '', 'doeu', '', '', 'doeram')
			})
		],
		[
			4,
			verb(4, 'suicidar', {
				present: tense('suicido|suicido-me', 'suicidas-te', 'suicida-se', 'suicidamo-nos', '', 'suicidam-se'),
				preterite: tense('suicidei', 'suicidaste-te', 'suicidou-se', 'suicidámo-nos', '', 'suicidaram-se')
			})
		],
		[5, verb(5, 'chover', FALAR)],
		[6, ptBase(6, 'chamar-se', { pos: 'verb' })],
		[7, verb(7, 'contatar', FALAR, { spelling: 'contactar' })],
		[8, ptBase(8, 'casa', { pos: 'noun', gender: 'f' })],
		[
			9,
			verb(9, 'comer', {
				present: tense('como', 'comes', 'come', 'comemos', 'comeis', 'comem'),
				preterite: tense('comi', 'comeste', 'comeu', 'comemos', 'comestes', 'comeram')
			})
		]
	]);

	it('asks each tense and person of a verb, spread so that the first pass asks each verb another one', () => {
		const items = verbItems([1, 2, 6, 7, 8, 99], bases, data);
		expect(items.map((i) => i.key).slice(0, 4)).toEqual([
			'1:present:1s',
			'2:present:2s',
			'1:present:2s',
			'2:present:3s'
		]);
		expect(items.length).toBe(20);
		expect(new Set(items.map((i) => i.key)).size).toBe(20);
		expect(items.filter((i) => i.key.startsWith('1:')).map((i) => i.key.slice(2))).toContain('preterite:3p');
	});

	it('takes a cell’s first form without a hyphen; leaves out a missing cell, a skipped or reflexive verb', () => {
		const keys = verbItems([2, 3, 4, 5], bases, data).map((i) => i.key);
		expect(keys.filter((k) => k.startsWith('3:'))).toEqual([]);
		expect(keys.filter((k) => k.startsWith('5:'))).toEqual([]);
		// suicidar: only its present 1s and preterite 1s have a form without a pronoun, too few choices.
		expect(keys.filter((k) => k.startsWith('4:'))).toEqual([]);
		const estou = verbItems([2], bases, data).find((i) => i.key === '2:present:1s')!;
		expect(estou.data!.answer).toBe('estou');
		expect(estou.data!.choices).not.toContain('tou');
	});

	it('offers the tense’s forms of the five persons and the person’s form in the other tense, each once', () => {
		const items = verbItems([1], bases, data);
		const falamos = items.find((i) => i.key === '1:present:1p')!.data!;
		expect(falamos.answer).toBe('falamos');
		expect([...falamos.choices].sort()).toEqual(['fala', 'falam', 'falamos', 'falas', 'falo', 'falámos']);
		expect(falamos.tense).toBe('present');
		expect(falamos.person).toBe('1p');
		expect(falamos.written).toBe('falar');
		expect(falamos.gloss).toBe('to falar');
		expect(falamos.frame.before + '___' + falamos.frame.after).toBe(data.verbFrames.present['1p']);
		const comemos = verbItems([9], bases, data).find((i) => i.key === '9:preterite:1p')!.data!;
		expect([...comemos.choices].sort()).toEqual(['comemos', 'comeram', 'comeste', 'comeu', 'comi']);
	});

	it('is right only for the form of the person and tense', () => {
		const item = verbItems([1], bases, data).find((i) => i.key === '1:preterite:1p')!.data!;
		expect(isRight(item, 'falámos')).toBe(true);
		expect(isRight(item, 'falamos')).toBe(false);
	});
});
