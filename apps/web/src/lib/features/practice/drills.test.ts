import { describe, expect, it } from 'vitest';
import { DRILL_IDS, validDrillId } from '#lib/studycore/drills.ts';
import { memoryStorage } from '#lib/testing/context.ts';
import { DEV_DRILLS_KEY, DRILL_LANGUAGES, availableDrillIds } from './applies';
import { DRILLS, availableDrills, devDrills } from './drills';
import { sampleDrill } from './sample/sampleDrill';

describe('the drill registry', () => {
	it('offers exactly the registered drills, each a valid id with its own words', () => {
		expect(DRILLS.map((d) => d.id)).toEqual([...DRILL_IDS]);
		for (const d of DRILLS) {
			expect(validDrillId(d.id)).toBe(true);
			expect(d.title).not.toBe('');
			expect(d.description).not.toBe('');
		}
	});

	it('adds the sample drill only behind the developer flag', () => {
		const store = memoryStorage();
		expect(devDrills(store)).toEqual([]);
		store.setItem(DEV_DRILLS_KEY, 'sample');
		expect(devDrills(store).map((d) => d.id)).toEqual(['sample']);
		store.setItem(DEV_DRILLS_KEY, 'something-else');
		expect(devDrills(store)).toEqual([]);
		expect(devDrills(null)).toEqual([]);
		const throwing = {
			getItem: () => {
				throw new Error('denied');
			}
		} as unknown as Storage;
		expect(devDrills(throwing)).toEqual([]);
	});

	it('keeps the drills that apply to the language', () => {
		const store = memoryStorage();
		store.setItem(DEV_DRILLS_KEY, 'sample');
		expect(availableDrills('ja', store).map((d) => d.id)).toEqual([
			...DRILLS.filter((d) => d.appliesTo('ja')).map((d) => d.id),
			'sample'
		]);
		expect(availableDrills('ja', memoryStorage()).map((d) => d.id)).toEqual(
			DRILLS.filter((d) => d.appliesTo('ja')).map((d) => d.id)
		);
	});

	it('takes every drill language rule from the light table the navigation reads (applies.ts)', () => {
		expect(Object.keys(DRILL_LANGUAGES)).toEqual([...DRILL_IDS, sampleDrill.id]);
		for (const d of [...DRILLS, sampleDrill]) expect(d.appliesTo, d.id).toBe(DRILL_LANGUAGES[d.id]);
		const store = memoryStorage();
		store.setItem(DEV_DRILLS_KEY, 'sample');
		for (const language of ['ja', 'zh', 'zh-TW', 'yue', 'ko', 'de', 'ar']) {
			for (const storage of [store, memoryStorage(), null]) {
				expect(availableDrillIds(language, storage)).toEqual(
					availableDrills(language, storage).map((d) => d.id)
				);
			}
		}
	});

	it('offers hear-the-tones in Chinese and hear-the-pitch in Japanese only (contract 211)', () => {
		expect(DRILL_LANGUAGES['hear-tones']('zh')).toBe(true);
		expect(DRILL_LANGUAGES['hear-tones']('ja')).toBe(false);
		expect(DRILL_LANGUAGES['hear-pitch']('ja')).toBe(true);
		expect(DRILL_LANGUAGES['hear-pitch']('zh')).toBe(false);
	});

	it('offers the conjugation drill in Japanese, Korean and the languages with conjugation tables', () => {
		for (const language of ['ja', 'ko', 'de', 'es', 'pt', 'ru', 'lt', 'it', 'fr', 'ru-RU', 'ko-KR']) {
			expect(DRILL_LANGUAGES.conjugation(language)).toBe(true);
		}
		for (const language of ['zh', 'ms', 'nl']) expect(DRILL_LANGUAGES.conjugation(language)).toBe(false);
	});

	it('offers German its sentence dictation and translation exercises (its own profile)', () => {
		expect(availableDrillIds('de', null)).toEqual([
			'conjugation',
			'translation',
			'sentence-dictation',
			'sound-pairs',
			'similar-words',
			'articles',
			'plurals',
			'cases',
			'adjective-endings',
			'separable-verbs',
			'word-order',
			'collocations'
		]);
		expect(availableDrillIds('de-AT', null)).toContain('sentence-dictation');
		expect(availableDrillIds('nl', null)).toEqual([]);
	});

	it('offers Russian its gender, aspect-pair and case-ending drills by its profile (#722), translation (#728), and German none of them', () => {
		expect(availableDrillIds('ru', null)).toEqual([
			'conjugation',
			'translation',
			'sentence-dictation',
			'sound-pairs',
			'similar-words',
			'genders',
			'aspect-pairs',
			'case-endings',
			'collocations'
		]);
		expect(availableDrillIds('ru-RU', null)).toContain('case-endings');
		for (const id of ['genders', 'aspect-pairs', 'case-endings']) expect(DRILL_LANGUAGES[id]('de')).toBe(false);
		for (const id of ['aspect-pairs', 'case-endings']) expect(DRILL_LANGUAGES[id]('pt')).toBe(false);
		expect(DRILL_LANGUAGES.articles('ru')).toBe(false);
	});

	it('offers Portuguese its gender, plural and verb-form drills by its profile (#746), and Russian none of the last two, German its plurals', () => {
		expect(availableDrillIds('pt', null)).toEqual([
			'conjugation',
			'translation',
			'sentence-dictation',
			'sound-pairs',
			'similar-words',
			'genders',
			'plurals',
			'verb-forms',
			'collocations'
		]);
		expect(availableDrillIds('pt-BR', null)).toContain('verb-forms');
		for (const id of ['plurals', 'verb-forms']) expect(DRILL_LANGUAGES[id]('ru')).toBe(false);
		expect(DRILL_LANGUAGES.plurals('de')).toBe(true);
		expect(DRILL_LANGUAGES['verb-forms']('de')).toBe(false);
		expect(DRILL_LANGUAGES.articles('pt')).toBe(false);
	});

	it('offers Malay its prefix and counting-word drills by its profile, and no other language', () => {
		expect(availableDrillIds('ms', null)).toEqual([
			'translation',
			'sentence-dictation',
			'similar-words',
			'affixes',
			'classifiers'
		]);
		expect(availableDrillIds('ms-MY', null)).toContain('classifiers');
		for (const id of ['affixes', 'classifiers']) {
			for (const language of ['ru', 'pt', 'zh', 'ja', 'id']) expect(DRILL_LANGUAGES[id](language)).toBe(false);
		}
	});

	it('offers Korean its particle, polite-form and number drills by its profile (#209), and no other language them', () => {
		expect(availableDrillIds('ko', null)).toEqual([
			'conjugation',
			'translation',
			'sentence-dictation',
			'sound-pairs',
			'similar-words',
			'particles',
			'polite-forms',
			'number-readings',
			'collocations'
		]);
		expect(availableDrillIds('ko-KR', null)).toContain('particles');
		for (const id of ['particles', 'polite-forms', 'number-readings']) {
			for (const language of ['ja', 'ru', 'es', 'zh']) expect(DRILL_LANGUAGES[id](language)).toBe(false);
		}
		expect(DRILL_LANGUAGES['verb-forms']('ko')).toBe(false);
	});

	it('offers the sound-pair drill to the languages with sound pairs, after the listening drills', () => {
		expect(availableDrillIds('ja', null)).toContain('sound-pairs');
		expect(availableDrillIds('es', null)).toContain('sound-pairs');
		expect(availableDrillIds('zh', null)).not.toContain('sound-pairs');
		expect(availableDrillIds('lt', null)).not.toContain('sound-pairs');
	});

	it('offers the similar-words drill to the languages with similar-word groups, after the listening drills', () => {
		for (const language of ['zh', 'zh-Hant', 'ja', 'de', 'en', 'lt', 'ms']) {
			expect(availableDrillIds(language, null)).toContain('similar-words');
		}
		expect(availableDrillIds('fr', null)).not.toContain('similar-words');
	});
});
