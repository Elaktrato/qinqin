import { describe, expect, it } from 'vitest';
import es from './es.json';
import pt from './pt.json';
import {
	drillGloss,
	ES_SPEC,
	loadRomanceDrillData,
	notForSpain,
	parseRomanceDrillData,
	PT_SPEC,
	romanceSkipped,
	startsWithStressedA,
	takesBothArticles,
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

	it('leaves out what the teachers’ round 1 named (REVIEW-es.md)', () => {
		const months = 'enero febrero marzo abril mayo junio julio agosto septiembre octubre noviembre diciembre';
		for (const w of [...months.split(' '), 'cliente', 'líder', 'guardia', 'policía', 'presidente', 'vale', 'novia'])
			expect(romanceSkipped(data!, 'genders', w), w).toBe(true);
		expect(romanceSkipped(data!, 'genders', 'pijama', 'f')).toBe(true);
		expect(romanceSkipped(data!, 'genders', 'pijama', 'm')).toBe(false);
		expect(romanceSkipped(data!, 'genders', 'disco', 'f')).toBe(true);
		expect(romanceSkipped(data!, 'genders', 'disco', 'm')).toBe(false);
		for (const w of ['suéter', 'ajedrez']) expect(romanceSkipped(data!, 'plurals', w), w).toBe(true);
		for (const w of ['graduar', 'callar', 'confiar', 'fastidiar', 'latir'])
			expect(romanceSkipped(data!, 'verb-forms', w), w).toBe(true);
		for (const w of ['tomar', 'curar', 'parir']) expect(romanceSkipped(data!, 'verb-forms', w), w).toBe(false);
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

describe('takesBothArticles', () => {
	const spanish = parseRomanceDrillData(es, ES_SPEC)!;
	const noun = (written: string, gender: string, feminine?: string[]) =>
		esBase(1, written, { pos: 'noun', gender, plural: [`${written}s`], ...(feminine && { feminine }) });

	it('leaves out a masculine person noun whose feminine is the word itself (el or la cliente)', () => {
		expect(takesBothArticles(spanish, 'm', noun('cliente', 'm', ['cliente', 'clienta']))).toBe(true);
		expect(takesBothArticles(spanish, 'm', noun('líder', 'm', ['líder', 'lideresa']))).toBe(true);
	});

	it('keeps a noun with a feminine of its own, or none, and every Portuguese noun', () => {
		expect(takesBothArticles(spanish, 'm', noun('niño', 'm', ['niña']))).toBe(false);
		expect(takesBothArticles(spanish, 'm', noun('libro', 'm'))).toBe(false);
		expect(takesBothArticles(spanish, 'f', noun('clienta', 'f', ['clienta']))).toBe(false);
		const pt_ = parseRomanceDrillData(pt, PT_SPEC)!;
		expect(takesBothArticles(pt_, 'm', noun('cliente', 'm', ['cliente']))).toBe(false);
	});
});

describe('drillGloss: the meaning shown (Spanish teachers’ round 1)', () => {
	it('skips a Spanish first meaning labelled archaic, obsolete or dated', () => {
		const curar = ['(archaic, ambitransitive, also pronominal) to care, heed', '(ambitransitive) to cure, heal'];
		expect(drillGloss('es', curar)).toBe('(ambitransitive) to cure, heal');
		expect(drillGloss('es-ES', ['(obsolete) sir, master', 'a title of respect'])).toBe('a title of respect');
		expect(drillGloss('es', ['(dated) wireless', 'radio'])).toBe('radio');
	});

	it('skips a meaning of Latin America or one of its countries, not one that names Spain too', () => {
		const tomar = [
			'(chiefly Latin America unless imperative) to take',
			'(figurative, both Latin America and Spain) to draw from'
		];
		expect(drillGloss('es', tomar)).toBe('(figurative, both Latin America and Spain) to draw from');
		expect(drillGloss('es', ['(Mexico) to sound good', 'to beat'])).toBe('to beat');
		expect(drillGloss('es', ['(Panamá) T-shirt', 'sweater'])).toBe('sweater');
		expect(drillGloss('es', ['(Catalonia) slipper', 'trainer'])).toBe('(Catalonia) slipper');
		expect(drillGloss('es', ['(colloquial, Spain) girl'])).toBe('(colloquial, Spain) girl');
	});

	it('reads the labels the meaning packs write: es-words region labels, Wiktionary names, German labels', () => {
		for (const label of [
			'Mexican',
			'Americas',
			'Latin American Spanish',
			'US',
			'North America',
			'Chilean',
			'Andean',
			'Lunfardo'
		])
			expect(notForSpain(`(${label}) car`), label).toBe(true);
		for (const label of ['Lateinamerika', 'Mexiko', 'veraltet', 'Kuba'])
			expect(notForSpain(`(${label}) Auto`), label).toBe(true);
		expect(notForSpain('(Spanien, Lateinamerika) Auto')).toBe(false);
		expect(notForSpain('(usually plural) glasses')).toBe(false);
		expect(drillGloss('es', ['(Lateinamerika) Auto', 'Wagen'])).toBe('Wagen');
	});

	it('reads only the leading labels, and keeps the first meaning when every one is labelled', () => {
		expect(notForSpain('industry (the tendency to work persistently)')).toBe(false);
		expect(notForSpain('Chile pepper')).toBe(false);
		expect(notForSpain('(reflexive, or (Latin America) transitive) to confront')).toBe(false);
		expect(notForSpain('(transitive) (Mexico) to sound good')).toBe(true);
		expect(notForSpain('(Catalonia)(obsolete) slipper')).toBe(true);
		expect(drillGloss('es', ['(El Salvador) a type of sweet roll'])).toBe('(El Salvador) a type of sweet roll');
		expect(drillGloss('es', [])).toBe('');
		expect(drillGloss('es', undefined)).toBe('');
	});

	it('leaves the first meaning of another language as it is', () => {
		expect(drillGloss('pt', ['(archaic) thou', 'you'])).toBe('(archaic) thou');
		expect(drillGloss('ru', ['(Mexico) x', 'y'])).toBe('(Mexico) x');
	});
});
