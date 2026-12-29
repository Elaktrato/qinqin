import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';
import {
	DICTIONARY_NAMES_KEY,
	DICTIONARY_ORDER_KEY,
	LOOKUP_HIDDEN_KEY,
	MAX_DICTIONARY_NAME,
	dictionaryLabel,
	dictionaryNamePatch,
	defaultDictionaryOrder,
	dictionaryPrefs,
	entrySenses,
	glossLanguageOf,
	lookupSenses,
	moveDictionaryTo,
	orderByDictionary,
	rankDictionaries,
	sameLanguage
} from './dictionaryPrefs';

// docs/contracts/settings/dictionary-prefs.json (#397): the person's names, order and lookup switch, per workspace.
type Sense = { dictionaryId: number; dictionaryName: string; gloss: string };
const fixture = JSON.parse(
	readFileSync(resolve(__dirname, '../../../../../docs/contracts/settings/dictionary-prefs.json'), 'utf8'),
	// "$string:n" is a string of n x characters.
	(_, v) => (typeof v === 'string' && /^\$string:\d+$/.test(v) ? 'x'.repeat(Number(v.slice(8))) : v)
) as {
	keys: { order: string; names: string; lookupHidden: string };
	maxNameLength: number;
	parseOrder: { name: string; settings: Record<string, unknown>; expect: number[] }[];
	parseNames: { name: string; settings: Record<string, unknown>; expect: Record<string, string> }[];
	parseLookupHidden: { name: string; settings: Record<string, unknown>; expect: number[] }[];
	label: { name: string; settings: Record<string, unknown>; id: number; packName: string; expect: string }[];
	namePatch: { name: string; id: number; value: string; expect: unknown }[];
	rank: { name: string; dictionaries: number[]; order: number[]; expect: number[] }[];
	moveTo: { name: string; dictionaries: number[]; order: number[]; id: number; index: number; expect: number[] }[];
	lookup: { name: string; settings: Record<string, unknown>; senses: Sense[]; expect: Sense[] }[];
	entry: { name: string; settings: Record<string, unknown>; senses: Sense[]; expect: Sense[] }[];
};

const ws = (settings: Record<string, unknown>) => ({ id: 1, language: 'zh', settings }) as unknown as Workspace;
const dicts = (ids: number[]) => ids.map((id) => ({ id }));

describe('dictionary-prefs contract', () => {
	it('names the keys and the longest name', () => {
		expect([DICTIONARY_ORDER_KEY, DICTIONARY_NAMES_KEY, LOOKUP_HIDDEN_KEY]).toEqual([
			fixture.keys.order,
			fixture.keys.names,
			fixture.keys.lookupHidden
		]);
		expect(MAX_DICTIONARY_NAME).toBe(fixture.maxNameLength);
	});

	it.each(fixture.parseOrder.map((c) => [c.name, c] as const))('order: %s', (_, c) => {
		expect(dictionaryPrefs(ws(c.settings)).order).toEqual(c.expect);
	});

	it.each(fixture.parseNames.map((c) => [c.name, c] as const))('names: %s', (_, c) => {
		expect(
			Object.fromEntries([...dictionaryPrefs(ws(c.settings)).names].map(([id, n]) => [String(id), n]))
		).toEqual(c.expect);
	});

	it.each(fixture.parseLookupHidden.map((c) => [c.name, c] as const))('lookup hidden: %s', (_, c) => {
		expect([...dictionaryPrefs(ws(c.settings)).lookupHidden]).toEqual(c.expect);
	});

	it.each(fixture.label.map((c) => [c.name, c] as const))('label: %s', (_, c) => {
		expect(dictionaryLabel(dictionaryPrefs(ws(c.settings)), c.id, c.packName)).toBe(c.expect);
	});

	it.each(fixture.namePatch.map((c) => [c.name, c] as const))('name patch: %s', (_, c) => {
		expect(dictionaryNamePatch(c.id, c.value)).toEqual(c.expect);
	});

	it.each(fixture.rank.map((c) => [c.name, c] as const))('rank: %s', (_, c) => {
		expect(rankDictionaries(dicts(c.dictionaries), c.order).map((d) => d.id)).toEqual(c.expect);
	});

	it.each(fixture.moveTo.map((c) => [c.name, c] as const))('moveTo: %s', (_, c) => {
		expect(moveDictionaryTo(dicts(c.dictionaries), c.order, c.id, c.index)).toEqual(c.expect);
	});

	it.each(fixture.lookup.map((c) => [c.name, c] as const))('lookup: %s', (_, c) => {
		expect(lookupSenses(c.senses, dictionaryPrefs(ws(c.settings)))).toEqual(c.expect);
	});

	it.each(fixture.entry.map((c) => [c.name, c] as const))('entry: %s', (_, c) => {
		expect(entrySenses(c.senses, dictionaryPrefs(ws(c.settings)))).toEqual(c.expect);
	});

	it('no workspace: nothing set', () => {
		const p = dictionaryPrefs(null);
		expect([p.order, [...p.names], [...p.lookupHidden]]).toEqual([[], [], []]);
	});
});

describe('orderByDictionary', () => {
	const groups = [{ dictionaryId: 1 }, { dictionaryId: 2 }, { dictionaryId: 3 }, { dictionaryId: 4 }];
	it('meanings follow the dictionary order setting; dictionaries it does not name keep the server order after', () => {
		expect(orderByDictionary(groups, [3, 1]).map((g) => g.dictionaryId)).toEqual([3, 1, 2, 4]);
	});
	it('without a setting the server order stays', () => {
		expect(orderByDictionary(groups, [])).toEqual(groups);
	});
});

describe('the default order: dictionaries in the interface language first', () => {
	// 1 JMdict (English, no glossLanguage), 2 JMdict Spanish, 3 a German one, 4 another Spanish one.
	const dicts = [
		{ id: 1 },
		{ id: 2, glossLanguage: 'es' },
		{ id: 3, glossLanguage: 'de' },
		{ id: 4, glossLanguage: 'es' }
	];
	const senses = [1, 2, 3, 4].map((id) => ({ dictionaryId: id, dictionaryName: `d${id}`, gloss: `g${id}` }));

	it('puts the dictionaries glossed in the interface language first, the rest in server order', () => {
		expect(defaultDictionaryOrder(dicts, 'es')).toEqual([2, 4, 1, 3]);
		expect(defaultDictionaryOrder(dicts, 'es-MX')).toEqual([2, 4, 1, 3]);
		expect(defaultDictionaryOrder(dicts, 'en')).toEqual([1, 2, 3, 4]);
		expect(defaultDictionaryOrder(dicts, 'ja')).toEqual([1, 2, 3, 4]);
	});

	it('then English, then the rest: the same ranking as the server (lexicon.PreferGlossLanguage)', () => {
		// The server lists the Spanish JMdict before the English one (installed first).
		const esFirst = [{ id: 7, glossLanguage: 'es' }, { id: 8 }];
		expect(defaultDictionaryOrder(esFirst, 'ja')).toEqual([8, 7]);
		expect(defaultDictionaryOrder(esFirst, 'es')).toEqual([7, 8]);
		const mixed = [{ id: 9, glossLanguage: 'de' }, { id: 10, glossLanguage: 'es' }, { id: 11 }];
		expect(defaultDictionaryOrder(mixed, 'ja')).toEqual([11, 9, 10]);
		expect(defaultDictionaryOrder(mixed, 'es')).toEqual([10, 11, 9]);
	});

	it('a dictionary that states no gloss language is English', () => {
		expect(glossLanguageOf({ id: 1 })).toBe('en');
		expect(glossLanguageOf({ id: 1, glossLanguage: '' })).toBe('en');
		expect(sameLanguage('de', 'de-AT')).toBe(true);
		expect(sameLanguage('de', 'en')).toBe(false);
	});

	it('dictionaryPrefs uses it when the workspace has no stored order', () => {
		const prefs = dictionaryPrefs(ws({}), { dictionaries: dicts, language: 'de' });
		expect(prefs.order).toEqual([3, 1, 2, 4]);
		expect(prefs.glossLanguages.get(1)).toBe('en');
		expect(prefs.glossLanguages.get(2)).toBe('es');
		expect(entrySenses(senses, prefs).map((s) => s.dictionaryId)).toEqual([3, 1, 2, 4]);
		expect(orderByDictionary(senses, prefs.order).map((s) => s.dictionaryId)).toEqual([3, 1, 2, 4]);
	});

	it('a stored order still wins', () => {
		const prefs = dictionaryPrefs(ws({ [DICTIONARY_ORDER_KEY]: [4, 1] }), { dictionaries: dicts, language: 'de' });
		expect(prefs.order).toEqual([4, 1]);
		expect(orderByDictionary(senses, prefs.order).map((s) => s.dictionaryId)).toEqual([4, 1, 2, 3]);
	});

	it('rankDictionaries and moveDictionaryTo follow it with the interface language', () => {
		expect(rankDictionaries(dicts, [], 'es').map((d) => d.id)).toEqual([2, 4, 1, 3]);
		expect(rankDictionaries(dicts, []).map((d) => d.id)).toEqual([1, 2, 3, 4]);
		expect(rankDictionaries(dicts, [3], 'es').map((d) => d.id)).toEqual([3, 1, 2, 4]);
		// Moving the English one below the Spanish ones starts from the order shown.
		expect(moveDictionaryTo(dicts, [], 1, 3, 'es')).toEqual([2, 4, 3, 1]);
	});

	it("without the installed list (loading, or the browser add-on) the senses' own glossLanguage ranks them", () => {
		const glossed = [
			{ dictionaryId: 1, dictionaryName: 'd1', gloss: 'eat', glossLanguage: 'en' },
			{ dictionaryId: 2, dictionaryName: 'd2', gloss: 'comer', glossLanguage: 'es' },
			{ dictionaryId: 3, dictionaryName: 'd3', gloss: 'essen', glossLanguage: 'de' }
		];
		const empty = dictionaryPrefs(ws({}), { dictionaries: [], language: 'es' });
		expect(empty.defaultLanguage).toBe('es');
		expect(lookupSenses(glossed, empty).map((s) => s.dictionaryId)).toEqual([2, 1, 3]);
		expect(entrySenses(glossed, empty).map((s) => s.dictionaryId)).toEqual([2, 1, 3]);
		// The list knows 1 and 3 only: 2 (unknown to it) still ranks by its senses' language.
		const partial = dictionaryPrefs(ws({}), {
			dictionaries: [{ id: 3, glossLanguage: 'de' }, { id: 1 }],
			language: 'es'
		});
		expect(entrySenses(glossed, partial).map((s) => s.dictionaryId)).toEqual([2, 1, 3]);
		// A stored order wins over the senses' languages.
		const stored = dictionaryPrefs(ws({ [DICTIONARY_ORDER_KEY]: [3] }), { dictionaries: [], language: 'es' });
		expect(stored.defaultLanguage).toBeUndefined();
		expect(entrySenses(glossed, stored).map((s) => s.dictionaryId)).toEqual([3, 1, 2]);
	});

	it('without the installed dictionaries nothing changes', () => {
		const prefs = dictionaryPrefs(ws({}));
		expect(prefs.order).toEqual([]);
		expect(prefs.glossLanguages.size).toBe(0);
	});
});

describe("the administrator's default order (defaultRank)", () => {
	// 1 CC-CEDICT (English), 2 HanDeDict (German), 3 a Spanish one; the administrator put 2 then 1.
	const dicts = [
		{ id: 1, defaultRank: 2 },
		{ id: 2, glossLanguage: 'de', defaultRank: 1 },
		{ id: 3, glossLanguage: 'es' }
	];

	it('puts the placed dictionaries first in its order, whatever the interface language; the rest by language', () => {
		expect(defaultDictionaryOrder(dicts, 'en')).toEqual([2, 1, 3]);
		expect(defaultDictionaryOrder(dicts, 'es')).toEqual([2, 1, 3]);
		expect(defaultDictionaryOrder([{ id: 4 }, { id: 5, glossLanguage: 'es' }, ...dicts], 'es')).toEqual([
			2, 1, 5, 3, 4
		]);
	});

	it("is the workspace's order without one of its own; its own wins", () => {
		const view = { dictionaries: dicts, language: 'es' };
		expect(dictionaryPrefs(ws({}), view).order).toEqual([2, 1, 3]);
		expect(dictionaryPrefs(ws({ dictionaryOrder: [3, 1] }), view).order).toEqual([3, 1]);
	});

	it('holds on the entry for senses of dictionaries the list does not name', () => {
		const prefs = dictionaryPrefs(ws({}), { dictionaries: dicts, language: 'en' });
		const senses = [9, 1, 2].map((id) => ({ dictionaryId: id, dictionaryName: `d${id}`, gloss: `g${id}` }));
		expect(entrySenses(senses, prefs).map((s) => s.dictionaryId)).toEqual([2, 1, 9]);
	});
});
