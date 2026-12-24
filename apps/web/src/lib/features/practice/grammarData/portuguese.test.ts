import { describe, expect, it } from 'vitest';
import pt from './pt.json';
import { loadPtDrillData, parsePtDrillData, ptSkipped } from './portuguese';

const good = () => ({
	version: 1,
	license: 'CC-BY-SA-4.0',
	attribution: 'qinqin contributors, CC BY-SA 4.0',
	humanReviewed: false,
	language: 'pt',
	skip: { all: ['um'], genders: ['calças', 'cor:m'], plurals: ['cão:cãos'], 'verb-forms': ['chover'] },
	articles: { m: ['o', 'os'], f: ['a', 'as'] },
	verbTenses: ['present'],
	verbFrames: { present: { '1s': 'eu ___', '2s': 'tu ___', '3s': 'ele ___', '1p': 'nós ___', '3p': 'eles ___' } }
});

describe('parsePtDrillData', () => {
	it('reads the committed file: o and a, the present, preterite and imperfect, a cue per person', () => {
		const data = parsePtDrillData(pt);
		expect(data).not.toBeNull();
		expect(data!.articles).toEqual({ m: { singular: 'o', plural: 'os' }, f: { singular: 'a', plural: 'as' } });
		expect(data!.verbTenses).toEqual(['present', 'preterite', 'imperfect']);
		expect(data!.verbFrames.preterite['2s']).toBe('tu ___');
	});

	it('loads only for a Portuguese workspace', async () => {
		expect(await loadPtDrillData('pt-PT')).not.toBeNull();
		expect(await loadPtDrillData('ru')).toBeNull();
	});

	it('refuses a file with a problem', () => {
		expect(parsePtDrillData(good())).not.toBeNull();
		const g = good();
		const frames = g.verbFrames.present;
		const broken: unknown[] = [
			null,
			{ ...g, version: 2 },
			{ ...g, humanReviewed: true },
			{ ...g, skip: { ...g.skip, cases: [] } },
			{ ...g, skip: { ...g.skip, all: ['um:m'] } },
			{ ...g, skip: { ...g.skip, 'verb-forms': ['ser:x'] } },
			{ ...g, skip: { ...g.skip, genders: ['cor:'] } },
			{ ...g, skip: { ...g.skip, genders: [3] } },
			{ ...g, articles: { m: ['o', 'os'] } },
			{ ...g, articles: { m: ['o'], f: ['a', 'as'] } },
			{ ...g, verbTenses: [] },
			{ ...g, verbTenses: ['present', 'present'] },
			{ ...g, verbTenses: ['subjunctive-ii'], verbFrames: { 'subjunctive-ii': frames } },
			{ ...g, verbTenses: ['present', 'preterite'] },
			{ ...g, verbFrames: { present: { ...frames, '2p': 'vós ___' } } },
			{ ...g, verbFrames: { present: { ...frames, '1s': 'eu' } } },
			{ ...g, verbFrames: { present: { ...frames, '1s': 'eu ___ ___' } } }
		];
		for (const b of broken) expect(parsePtDrillData(b)).toBeNull();
	});
});

describe('ptSkipped', () => {
	const data = parsePtDrillData(good())!;
	it('leaves out a word of `all` everywhere and a drill’s word only there, by its letters and accents', () => {
		expect(ptSkipped(data, 'plurals', 'Um')).toBe(true);
		expect(ptSkipped(data, 'genders', 'calças')).toBe(true);
		expect(ptSkipped(data, 'plurals', 'calças')).toBe(false);
		expect(ptSkipped(data, 'genders', 'calcas')).toBe(false);
	});

	it('leaves out only the entry with the named detail', () => {
		expect(ptSkipped(data, 'genders', 'cor', 'm')).toBe(true);
		expect(ptSkipped(data, 'genders', 'cor', 'f')).toBe(false);
		expect(ptSkipped(data, 'plurals', 'cão', 'cãos')).toBe(true);
		expect(ptSkipped(data, 'plurals', 'cão', 'cães')).toBe(false);
	});
});
