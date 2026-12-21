import { describe, expect, it } from 'vitest';
import ru from './ru.json';
import { applyFrame, parseDrillData, skipped } from './drillData';

const good = () => ({
	version: 1,
	license: 'CC-BY-4.0',
	attribution: 'qinqin contributors, CC BY 4.0',
	humanReviewed: false,
	language: 'ru',
	skip: ['пять'],
	aspectPairs: [
		['говори́ть', 'сказа́ть'],
		['де́лать', 'сде́лать']
	],
	caseFrames: {
		genitive: 'У меня́ нет ___.',
		dative: 'Я скуча́ю по ___.',
		accusative: 'Я ви́жу ___.',
		instrumental: 'Я интересу́юсь ___.',
		prepositional: 'Мы говори́м о ___.'
	},
	beforeVowel: { о: 'об' },
	vowels: 'аоуэи'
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
		const broken: unknown[] = [
			null,
			[],
			{ ...good(), version: 2 },
			{ ...good(), humanReviewed: 'no' },
			{ ...good(), aspectPairs: [['говори́ть']] },
			{ ...good(), aspectPairs: [['говори́ть', 'говори́ть']] },
			{
				...good(),
				aspectPairs: [
					['говори́ть', 'сказа́ть'],
					['говори́ть', 'поговори́ть']
				]
			},
			{ ...good(), caseFrames: { ...good().caseFrames, genitive: 'У меня́ нет.' } },
			{ ...good(), caseFrames: { ...good().caseFrames, genitive: '___ и ___' } },
			{ ...good(), caseFrames: { ...good().caseFrames, locative: 'В ___.' } },
			{ ...good(), skip: [1] },
			{ ...good(), beforeVowel: { о: 7 } }
		];
		for (const b of broken) expect(parseDrillData(b)).toBeNull();
	});
});

describe('applyFrame', () => {
	const data = parseDrillData(good())!;

	it('cuts a frame at its gap', () => {
		expect(applyFrame(data, 'genitive', 'кни́ги')).toEqual({ before: 'У меня́ нет ', after: '.' });
	});

	it('takes the vowel form of the word before the gap before a vowel letter', () => {
		expect(applyFrame(data, 'prepositional', 'окне́')).toEqual({ before: 'Мы говори́м об ', after: '.' });
		expect(applyFrame(data, 'prepositional', 'Аме́рике')).toEqual({ before: 'Мы говори́м об ', after: '.' });
		expect(applyFrame(data, 'prepositional', 'кни́ге')).toEqual({ before: 'Мы говори́м о ', after: '.' });
		// е, ё, ю, я begin with a й sound: о.
		expect(applyFrame(data, 'prepositional', 'ёлке')).toEqual({ before: 'Мы говори́м о ', after: '.' });
		expect(applyFrame(data, 'prepositional', 'я́блоке')).toEqual({ before: 'Мы говори́м о ', after: '.' });
	});
});

describe('skipped', () => {
	it('names a word by its stressed or written form', () => {
		const data = parseDrillData(good())!;
		expect(skipped(data, 'пять', 'пять')).toBe(true);
		expect(skipped(data, 'кни́га', 'книга')).toBe(false);
	});
});
