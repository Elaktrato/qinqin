import { describe, expect, it } from 'vitest';

import type { Entry } from '#lib/api/types.ts';
import { entrySenses, unitsOf } from '#lib/entry/entrySenses.ts';
import { dictionaryPrefs } from '#lib/workspace/dictionaryPrefs.ts';
import { shownGlossesLang } from './cardView';
import { acceptedReverseAnswers, buildReverseFront, suggestReverseGrade } from './reverse';

function sense(gloss: string, dictionaryName = 'CC-CEDICT') {
	return { dictionaryId: 1, dictionaryName, packId: 'p', license: 'l', attribution: 'a', gloss };
}

function entry(extra: Partial<Entry> = {}): Entry {
	return {
		id: 1,
		kind: 'word',
		language: 'zh',
		written: '喜欢',
		readings: [{ type: 'pinyin', value: 'xi3 huan5' }],
		senses: [sense('to like'), sense('to be fond of')],
		variants: [],
		sentences: [],
		badges: [],
		...extra
	} as unknown as Entry;
}

describe('buildReverseFront', () => {
	it("carries the glosses' lang only when their dictionaries share one meaning language ", () => {
		const of = (dictionaryId: number, gloss: string) => ({ ...sense(gloss), dictionaryId });
		const dicts = (langs: [number, string][]) => ({
			...dictionaryPrefs(null),
			hidden: new Set<number>(),
			glossLanguages: new Map(langs)
		});
		const mixed = entry({ senses: [of(2, 'escuela'), of(1, 'school')] });
		// A Spanish gloss and an English one: the card keeps the first dictionary's language alone, so es.
		expect(
			buildReverseFront(
				mixed,
				undefined,
				dicts([
					[1, 'en'],
					[2, 'es']
				])
			)
		).toEqual({ pos: [], glosses: ['escuela'], lang: 'es' });
		// Mixed languages (a sense whose own language differs from its dictionary's): no lang of their own.
		const units = unitsOf(
			entrySenses(entry({ senses: [of(2, 'escuela'), { ...of(2, 'school'), glossLanguage: 'en' }] }))
		);
		expect(shownGlossesLang(units, 3, dicts([[2, 'es']]))).toBeUndefined();
		// Both Spanish: es.
		const spanish = entry({ senses: [of(2, 'escuela'), of(2, 'colegio')] });
		expect(buildReverseFront(spanish, undefined, dicts([[2, 'es']])).lang).toBe('es');
		// A dictionary whose language is not known: none.
		expect(buildReverseFront(spanish, undefined, dicts([])).lang).toBeUndefined();
	});

	it('uses the first sense group: its pos and at most three glosses', () => {
		const front = buildReverseFront(
			entry({
				senseGroups: [
					{ pos: ['verb'], glosses: ['a', 'b', 'c', 'd'] },
					{ pos: ['noun'], glosses: ['z'] }
				] as unknown as Entry['senseGroups']
			})
		);
		expect(front).toEqual({ pos: ['verb'], glosses: ['a', 'b', 'c'] });
	});

	it('falls back to the flat senses, capped at three', () => {
		const front = buildReverseFront(entry({ senses: [sense('1'), sense('2'), sense('3'), sense('4')] }));
		expect(front).toEqual({ pos: [], glosses: ['1', '2', '3'] });
	});

	it('never prompts with a folded slang or vulgar gloss (#345)', () => {
		const groups = [
			{ pos: ['noun'], tags: [], glosses: ['(slang) prostitute'] },
			{ pos: ['noun'], tags: [], glosses: ['fowl', 'chicken'] }
		] as unknown as Entry['senseGroups'];
		expect(buildReverseFront(entry({ senseGroups: groups }))).toEqual({
			pos: ['noun'],
			glosses: ['fowl', 'chicken']
		});
		const mixed = [
			{ pos: ['noun'], tags: [], glosses: ['yellow', 'vulgar; lewd; pornographic'] }
		] as unknown as Entry['senseGroups'];
		expect(buildReverseFront(entry({ senseGroups: mixed }))).toEqual({ pos: ['noun'], glosses: ['yellow'] });
		expect(buildReverseFront(entry({ senses: [sense('(slang) prostitute'), sense('fowl')] }))).toEqual({
			pos: [],
			glosses: ['fowl']
		});
	});

	it("prompts with the pinned reading's first meaning (#346)", () => {
		const groups = [
			{ pos: [], tags: ['reading:hē'], glosses: ['to drink'] },
			{ pos: [], tags: ['reading:hè'], glosses: ['to shout'] }
		] as unknown as Entry['senseGroups'];
		expect(buildReverseFront(entry({ senseGroups: groups }), 'hè')).toEqual({ pos: [], glosses: ['to shout'] });
	});

	it("prompts with the first dictionary of the person's order, never a hidden one (#503)", () => {
		const groups = [
			{ dictionaryId: 1, dictionaryName: 'JMdict', pos: ['n'], tags: [], glosses: ['liked'] },
			{ dictionaryId: 2, dictionaryName: 'Short', pos: [], tags: ['short'], glosses: ['likeable'] },
			{ dictionaryId: 3, dictionaryName: 'Mono', pos: [], tags: [], glosses: ['心がひかれること'] }
		] as unknown as Entry['senseGroups'];
		const view = (settings: Record<string, unknown>, hidden: number[] = []) => ({
			...dictionaryPrefs({ settings } as never),
			hidden: new Set(hidden)
		});
		expect(buildReverseFront(entry({ senseGroups: groups }))).toEqual({ pos: ['n'], glosses: ['liked'] });
		expect(buildReverseFront(entry({ senseGroups: groups }), undefined, view({ dictionaryOrder: [2, 1] }))).toEqual(
			{ pos: [], glosses: ['likeable'] }
		);
		expect(
			buildReverseFront(entry({ senseGroups: groups }), undefined, view({ dictionaryOrder: [3, 2, 1] }, [3]))
		).toEqual({ pos: [], glosses: ['likeable'] });
		expect(
			buildReverseFront(
				entry({ senseGroups: groups }),
				undefined,
				view({ dictionaryOrder: [3, 2, 1], lookupHiddenDictionaries: [3, 2] })
			)
		).toEqual({ pos: ['n'], glosses: ['liked'] });
	});

	it('never contains the written form', () => {
		const front = buildReverseFront(entry());
		expect(JSON.stringify(front)).not.toContain('喜欢');
	});
});

describe('acceptedReverseAnswers', () => {
	it('accepts the written form, forms and variants, normalised', () => {
		const accepted = acceptedReverseAnswers({
			written: '食べる',
			forms: [{ text: '食べます', flags: [] }],
			variants: [{ written: '喰べる' }] as unknown as Entry['variants']
		});
		expect([...accepted].sort()).toEqual(['喰べる', '食べます', '食べる'].sort());
		expect(accepted.has(' 食 べる '.replace(/\s/g, ''))).toBe(true);
	});
});

describe('acceptedReverseAnswers of a German noun whose meanings differ in gender (Gehalt)', () => {
	const gehalt = {
		written: 'Gehalt',
		forms: [],
		variants: [],
		language: 'de',
		readings: [
			{ type: 'article', value: 'der Gehalt, die Gehalte' },
			{ type: 'article', value: 'das Gehalt, die Gehälter' }
		]
	} as unknown as Entry;
	it("accepts each line's article, or only the pinned line's", () => {
		const right = (accepted: Set<string>, typed: string) => suggestReverseGrade({ typed, accepted }) === 3;
		const both = acceptedReverseAnswers(gehalt);
		expect(right(both, 'der Gehalt') && right(both, 'das Gehalt')).toBe(true);
		const salary = acceptedReverseAnswers(gehalt, 'das Gehalt, die Gehälter');
		expect(right(salary, 'das Gehalt')).toBe(true);
		expect(right(salary, 'der Gehalt')).toBe(false);
	});
});

describe('suggestReverseGrade', () => {
	const accepted = new Set(['喜欢']);
	it('is null for nothing typed', () => {
		expect(suggestReverseGrade({ typed: '', accepted })).toBeNull();
		expect(suggestReverseGrade({ typed: '  　', accepted })).toBeNull();
	});
	it('is Good when right and Again when wrong (a hint lowers it later, hints.ts)', () => {
		expect(suggestReverseGrade({ typed: ' 喜 欢 ', accepted })).toBe(3);
		expect(suggestReverseGrade({ typed: '高兴', accepted })).toBe(1);
	});
});

describe('typed answers with symbols', () => {
	it('keeps symbols and stays gradable for a symbol-only answer', () => {
		const e = entry({ written: 'C++', forms: [], variants: [] });
		const accepted = acceptedReverseAnswers(e);
		expect(suggestReverseGrade({ typed: 'C++', accepted })).toBe(3);
		expect(suggestReverseGrade({ typed: 'C', accepted })).toBe(1);
		const plus = acceptedReverseAnswers(entry({ written: '+' }));
		expect(suggestReverseGrade({ typed: '＋', accepted: plus })).toBe(3);
		expect(suggestReverseGrade({ typed: '$5', accepted: acceptedReverseAnswers(entry({ written: '5' })) })).toBe(1);
	});
});

describe('typed answers in German', () => {
	const haus = entry({
		language: 'de',
		written: 'Haus',
		readings: [{ type: 'article', value: 'das Haus, die Häuser', plain: 'das haus, die häuser', ord: 0 }]
	});
	const grade = (e: Entry, typed: string) =>
		suggestReverseGrade({ typed, accepted: acceptedReverseAnswers(e), language: e.language });

	it('accepts the noun alone and with its right article only', () => {
		expect(grade(haus, 'Haus')).toBe(3);
		expect(grade(haus, 'haus')).toBe(3);
		expect(grade(haus, 'das Haus')).toBe(3);
		expect(grade(haus, 'der Haus')).toBe(1);
		expect(grade(haus, 'die Haus')).toBe(1);
	});

	it('accepts both articles of a noun with two genders', () => {
		const see = entry({
			language: 'de',
			written: 'See',
			readings: [{ type: 'article', value: 'der/die See, die Seen', plain: '', ord: 0 }]
		});
		expect([grade(see, 'der See'), grade(see, 'die See'), grade(see, 'das See')]).toEqual([3, 3, 1]);
	});

	it('takes ae oe ue ss for ä ö ü ß', () => {
		const strasse = entry({ language: 'de', written: 'Straße' });
		expect(grade(strasse, 'Strasse')).toBe(3);
		expect(grade(strasse, 'Straße')).toBe(3);
		expect(grade(entry({ language: 'de', written: 'schön' }), 'schoen')).toBe(3);
		expect(grade(entry({ language: 'de', written: 'über' }), 'uber')).toBe(1);
	});

	it('keeps other languages as typed', () => {
		const e = entry({ language: 'es', written: 'bär' });
		expect(grade(e, 'baer')).toBe(1);
		expect(grade(entry({ language: 'es', written: 'casa' }), 'la casa')).toBe(1);
	});
});
