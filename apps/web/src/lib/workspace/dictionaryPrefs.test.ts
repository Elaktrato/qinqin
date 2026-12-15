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
	dictionaryPrefs,
	entrySenses,
	lookupSenses,
	moveDictionaryTo,
	orderByDictionary,
	rankDictionaries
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
