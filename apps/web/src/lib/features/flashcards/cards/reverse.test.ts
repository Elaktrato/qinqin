import { describe, expect, it } from 'vitest';

import type { Entry } from '#lib/api/types.ts';
import { dictionaryPrefs } from '#lib/workspace/dictionaryPrefs.ts';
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
		// One Spanish gloss and an English one: no lang of their own.
		expect(
			buildReverseFront(
				mixed,
				undefined,
				dicts([
					[1, 'en'],
					[2, 'es']
				])
			).lang
		).toBeUndefined();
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
