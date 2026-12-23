import { describe, expect, it } from 'vitest';
import es from './es.json';
import pt from './pt.json';
import {
	ES_SPEC,
	loadRomanceDrillData,
	parseRomanceDrillData,
	PT_SPEC,
	romanceSkipped,
	startsWithStressedA,
	takesMasculineArticle
} from './romance';
import { esBase } from './testing/esBase';

describe('parseRomanceDrillData: the Spanish file (#207)', () => {
	const data = parseRomanceDrillData(es, ES_SPEC);

	it('reads el and la, the present, preterite and imperfect, and a cue for each of the six persons of Spain', () => {
		expect(data).not.toBeNull();
		expect(data!.language).toBe('es');
		expect(data!.articles).toEqual({ m: { singular: 'el', plural: 'los' }, f: { singular: 'la', plural: 'las' } });
		expect(data!.verbTenses).toEqual(['present', 'preterite', 'imperfect']);
		expect(data!.persons).toEqual(['1s', '2s', '3s', '1p', '2p', '3p']);
		expect(data!.verbFrames.present['2p']).toBe('vosotros ___');
		expect(data!.verbFrames.imperfect['1s']).toBe('yo ___');
	});

	it('never asks a feminine noun that takes el by name either (el agua, el hacha)', () => {
		for (const w of ['agua', 'águila', 'hacha', 'aula', 'arma', 'alma', 'hambre'])
			expect(romanceSkipped(data!, 'genders', w), w).toBe(true);
	});

	it('is one language’s file: the Portuguese file is not read as Spanish, nor five persons as six', () => {
		expect(parseRomanceDrillData(pt, ES_SPEC)).toBeNull();
		expect(parseRomanceDrillData(es, PT_SPEC)).toBeNull();
		expect(parseRomanceDrillData({ ...es, language: 'pt' }, PT_SPEC)).toBeNull();
	});

	it('loads by the workspace language', async () => {
		expect((await loadRomanceDrillData('es-ES'))?.language).toBe('es');
		expect((await loadRomanceDrillData('pt'))?.language).toBe('pt');
		expect(await loadRomanceDrillData('ru')).toBeNull();
	});
});

describe('startsWithStressedA and takesMasculineArticle', () => {
	it('reads the stress from the IPA reading, the h being silent', () => {
		expect(startsWithStressedA(esBase(1, 'agua', {}, { ipa: '/ˈaɡwa/' }))).toBe(true);
		expect(startsWithStressedA(esBase(1, 'hacha', {}, { ipa: '/ˈat͡ʃa/' }))).toBe(true);
		expect(startsWithStressedA(esBase(1, 'a', {}, { ipa: '/a/' }))).toBe(true);
		expect(startsWithStressedA(esBase(1, 'arena', {}, { ipa: '/aˈɾena/' }))).toBe(false);
		expect(startsWithStressedA(esBase(1, 'casa', {}, { ipa: '/ˈkasa/' }))).toBe(false);
	});

	it('without IPA, only a written á tells', () => {
		expect(startsWithStressedA(esBase(1, 'águila', {}))).toBe(true);
		expect(startsWithStressedA(esBase(1, 'hábito', {}))).toBe(true);
		expect(startsWithStressedA(esBase(1, 'agua', {}))).toBe(false);
	});

	it('leaves out only a feminine noun, and only in Spanish', () => {
		const agua = esBase(1, 'agua', {}, { ipa: '/ˈaɡwa/' });
		const spanish = parseRomanceDrillData(es, ES_SPEC)!;
		expect(takesMasculineArticle(spanish, 'f', agua)).toBe(true);
		expect(takesMasculineArticle(spanish, 'm', esBase(2, 'hábito', {}))).toBe(false);
		expect(takesMasculineArticle(parseRomanceDrillData(pt, PT_SPEC)!, 'f', agua)).toBe(false);
	});
});
