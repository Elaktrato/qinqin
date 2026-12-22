import { describe, expect, it } from 'vitest';
import pt from './pt.json';
import { parsePtDrillData, ptSkipped, splitFrame, VERB_PERSONS, VERB_TENSES } from './ptData';

const good = () => ({
	version: 1,
	license: 'CC-BY-4.0',
	attribution: 'qinqin contributors, CC BY 4.0',
	humanReviewed: false,
	language: 'pt',
	articles: { m: 'o', f: 'a' },
	skip: { nouns: ['Não', 'ser'], genders: ['capital'], plurals: ['ás'], 'verb-forms': ['chover'] },
	verbFrames: {
		present: { '1s': 'Eu ___.', '2s': 'Tu ___.', '3s': 'Ela ___.', '1p': 'Nós ___.', '3p': 'Eles ___.' },
		preterite: {
			'1s': 'Ontem, eu ___.',
			'2s': 'Ontem, tu ___.',
			'3s': 'Ontem, ela ___.',
			'1p': 'Ontem, nós ___.',
			'3p': 'Ontem, eles ___.'
		}
	}
});

describe('parsePtDrillData', () => {
	it('reads the committed Portuguese file: o and a, a frame with one gap per tense and person', () => {
		const data = parsePtDrillData(pt);
		expect(data).not.toBeNull();
		expect(data!.language).toBe('pt');
		expect(data!.articles).toEqual({ m: 'o', f: 'a' });
		for (const t of VERB_TENSES) for (const p of VERB_PERSONS) expect(data!.verbFrames[t][p]).toMatch(/___/);
	});

	it('refuses a file with a problem', () => {
		expect(parsePtDrillData(good())).not.toBeNull();
		const g = good();
		const broken: unknown[] = [
			null,
			[],
			{ ...g, version: 2 },
			{ ...g, humanReviewed: true },
			{ ...g, license: '' },
			{ ...g, attribution: '' },
			{ ...g, articles: { m: 'o' } },
			{ ...g, articles: { m: 'o', f: 'a', n: 'lo' } },
			{ ...g, skip: { ...g.skip, plurals: 'ás' } },
			{ ...g, skip: { ...g.skip, cases: [] } },
			{ ...g, skip: { nouns: [], genders: [], plurals: [] } },
			{ ...g, skip: { all: [], genders: [], plurals: [], 'verb-forms': [] } },
			{ ...g, verbFrames: { present: g.verbFrames.present } },
			{ ...g, verbFrames: { ...g.verbFrames, present: { ...g.verbFrames.present, '1s': 'Eu falo.' } } },
			{ ...g, verbFrames: { ...g.verbFrames, present: { ...g.verbFrames.present, '1s': '___ e ___.' } } },
			{ ...g, verbFrames: { ...g.verbFrames, future: g.verbFrames.present } }
		];
		for (const b of broken) expect(parsePtDrillData(b)).toBeNull();
	});
});

describe('ptSkipped', () => {
	const data = parsePtDrillData(good())!;

	it('leaves out a word of the drill’s list or of both noun drills’, by its letters in lower case, accents kept', () => {
		expect(ptSkipped(data, 'genders', 'não')).toBe(true);
		expect(ptSkipped(data, 'plurals', 'Não')).toBe(true);
		expect(ptSkipped(data, 'genders', 'capital')).toBe(true);
		expect(ptSkipped(data, 'plurals', 'capital')).toBe(false);
		expect(ptSkipped(data, 'plurals', 'ás')).toBe(true);
		expect(ptSkipped(data, 'plurals', 'as')).toBe(false);
		expect(ptSkipped(data, 'verb-forms', 'chover')).toBe(true);
		// ser the noun is left out, ser the verb asked.
		expect(ptSkipped(data, 'genders', 'ser')).toBe(true);
		expect(ptSkipped(data, 'verb-forms', 'ser')).toBe(false);
	});
});

describe('splitFrame', () => {
	it('gives the text before and after the gap', () => {
		expect(splitFrame('Ontem, tu ___ muito.')).toEqual({ before: 'Ontem, tu ', after: ' muito.' });
	});
});
