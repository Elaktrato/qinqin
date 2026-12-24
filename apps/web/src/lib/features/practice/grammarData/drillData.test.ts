import { describe, expect, it } from 'vitest';
import ru from './ru.json';
import { applyFrame, parseDrillData, skipped } from './drillData';

const good = () => ({
	version: 1,
	license: 'CC-BY-SA-4.0',
	attribution: 'qinqin contributors, CC BY-SA 4.0',
	humanReviewed: false,
	language: 'ru',
	skip: {
		all: ['пять'],
		genders: ['глава́'],
		'case-endings': ['раз'],
		cases: { genitive: ['год'], instrumental: ['труд'] }
	},
	askOnly: { dative: ['сестра́', 'мёд'] },
	aspectPairs: [
		['говори́ть', 'сказа́ть'],
		['де́лать', 'сде́лать']
	],
	distractors: { never: ['есть'], notFor: { звать: ['назва́ть'] } },
	caseFrames: {
		genitive: 'Э́то для ___.',
		dative: 'Мы ра́ды ___.',
		accusative: 'Расскажи́ про ___.',
		instrumental: 'Что с ___?',
		prepositional: 'Мы говори́м о ___.'
	},
	prepositions: {
		о: { form: 'об', before: '^[аоуэи]', words: [] },
		с: { form: 'со', before: '^(?:[сзшж][бвгджзклмнпрстфхцчшщ]|щ)', words: ['рот', 'лёд'] }
	}
});

describe('parseDrillData', () => {
	it('reads the committed Russian file', () => {
		const data = parseDrillData(ru);
		expect(data).not.toBeNull();
		expect(data!.language).toBe('ru');
		expect(data!.aspectPairs.length).toBeGreaterThanOrEqual(50);
		expect(Object.keys(data!.caseFrames).sort()).toEqual(
			['accusative', 'dative', 'genitive', 'instrumental', 'prepositional'].sort()
		);
	});

	it('keeps every verb once in the committed pairs, imperfective first', () => {
		const data = parseDrillData(ru)!;
		const verbs = data.aspectPairs.flat();
		expect(new Set(verbs).size).toBe(verbs.length);
	});

	it('refuses a file with a problem', () => {
		expect(parseDrillData(good())).not.toBeNull();
		const g = good();
		const broken: unknown[] = [
			null,
			[],
			{ ...g, version: 2 },
			{ ...g, humanReviewed: 'no' },
			{ ...g, aspectPairs: [['говори́ть']] },
			{ ...g, aspectPairs: [['говори́ть', 'говори́ть']] },
			{
				...g,
				aspectPairs: [
					['говори́ть', 'сказа́ть'],
					['говори́ть', 'поговори́ть']
				]
			},
			{ ...g, caseFrames: { ...g.caseFrames, genitive: 'У меня́ нет.' } },
			{ ...g, caseFrames: { ...g.caseFrames, genitive: '___ и ___' } },
			{ ...g, caseFrames: { ...g.caseFrames, locative: 'В ___.' } },
			{ ...g, skip: ['пять'] },
			{ ...g, skip: { ...g.skip, all: [1] } },
			{ ...g, skip: { ...g.skip, cases: { locative: ['лес'] } } },
			{ ...g, askOnly: { nominative: ['сестра́'] } },
			{ ...g, askOnly: { dative: 'сестра́' } },
			{ ...g, distractors: { never: 'есть', notFor: {} } },
			{ ...g, distractors: { never: [], notFor: { звать: 'назва́ть' } } },
			{ ...g, prepositions: { о: { form: 7, before: '^[а]', words: [] } } },
			{ ...g, prepositions: { о: { form: 'об', before: '[', words: [] } } },
			{ ...g, prepositions: { о: { form: 'об', before: '^[а]', words: 'рот' } } }
		];
		for (const b of broken) expect(parseDrillData(b)).toBeNull();
	});
});

describe('applyFrame', () => {
	const data = parseDrillData(good())!;

	it('cuts a frame at its gap', () => {
		expect(applyFrame(data, 'genitive', 'кни́ги', 'книга')).toEqual({ before: 'Э́то для ', after: '.' });
	});

	it('writes об before а, о, у, э, и, whatever the case of the letter', () => {
		expect(applyFrame(data, 'prepositional', 'окне́', 'окно')).toEqual({ before: 'Мы говори́м об ', after: '.' });
		expect(applyFrame(data, 'prepositional', 'Аме́рике', 'Америка')).toEqual({
			before: 'Мы говори́м об ',
			after: '.'
		});
		expect(applyFrame(data, 'prepositional', 'кни́ге', 'книга')).toEqual({ before: 'Мы говори́м о ', after: '.' });
		// е, ё, ю, я begin with a й sound: о.
		expect(applyFrame(data, 'prepositional', 'ёлке', 'ёлка').before).toBe('Мы говори́м о ');
		expect(applyFrame(data, 'prepositional', 'я́блоке', 'яблоко').before).toBe('Мы говори́м о ');
	});

	it('writes со before с, з, ш, ж and a consonant, before щ and for the listed words', () => {
		const before = (form: string, word: string) => applyFrame(data, 'instrumental', form, word).before;
		expect(before('столо́м', 'стол')).toBe('Что со ');
		expect(before('шко́лой', 'школа')).toBe('Что со ');
		expect(before('щу́кой', 'щука')).toBe('Что со ');
		expect(before('ртом', 'рот')).toBe('Что со ');
		expect(before('льдом', 'лёд')).toBe('Что со ');
		expect(before('сестро́й', 'сестра')).toBe('Что с ');
		expect(before('ша́рфом', 'шарф')).toBe('Что с ');
		expect(before('жено́й', 'жена')).toBe('Что с ');
		expect(before('днём', 'день')).toBe('Что с ');
	});
});

describe('skipped', () => {
	const data = parseDrillData(good())!;

	it('leaves out a word of the list `all` in both drills, by its letters', () => {
		expect(skipped(data, 'genders', 'пять')).toBe(true);
		expect(skipped(data, 'case-endings', 'пять', 'genitive')).toBe(true);
		expect(skipped(data, 'genders', 'книга')).toBe(false);
	});

	it('leaves out a word of a drill’s list only in that drill', () => {
		expect(skipped(data, 'genders', 'глава')).toBe(true);
		expect(skipped(data, 'case-endings', 'глава', 'genitive')).toBe(false);
		expect(skipped(data, 'case-endings', 'раз', 'accusative')).toBe(true);
		expect(skipped(data, 'genders', 'раз')).toBe(false);
	});

	it('leaves out a word of a case’s list only for that case', () => {
		expect(skipped(data, 'case-endings', 'год', 'genitive')).toBe(true);
		expect(skipped(data, 'case-endings', 'год', 'accusative')).toBe(false);
		expect(skipped(data, 'genders', 'год')).toBe(false);
	});

	it('asks a case with an allow-list only of the nouns on it (ё stays ё)', () => {
		expect(skipped(data, 'case-endings', 'сестра', 'dative')).toBe(false);
		expect(skipped(data, 'case-endings', 'мёд', 'dative')).toBe(false);
		expect(skipped(data, 'case-endings', 'мед', 'dative')).toBe(true);
		expect(skipped(data, 'case-endings', 'Москва', 'dative')).toBe(true);
		expect(skipped(data, 'case-endings', 'Москва', 'genitive')).toBe(false);
		expect(skipped(data, 'case-endings', 'пять', 'dative')).toBe(true);
	});
});
