import { describe, expect, it } from 'vitest';
import type { CharRow, Scheme } from '#lib/api/types.ts';
import type { SchemeLevelMembers } from '#lib/studycore/charGroups.ts';
import { readMasteryMap } from '#lib/stats/mapGrading.ts';
import { downCount, mapSet, setLabel } from '#lib/stats/mapSet.ts';

const HSK: Scheme = {
	id: 7,
	name: 'HSK 3.0 (characters)',
	unit: 'character',
	language: 'zh',
	packId: 'hsk-chars',
	levels: [
		{ id: 70, ord: 0, name: 'HSK 1' },
		{ id: 71, ord: 1, name: 'HSK 2' },
		{ id: 72, ord: 2, name: 'HSK 3' },
		{ id: 73, ord: 3, name: 'HSK 4' }
	]
};

const MEMBERS: SchemeLevelMembers[] = [
	{ levelId: 70, name: 'HSK 1', chars: new Set(['一', '二']) },
	{ levelId: 71, name: 'HSK 2', chars: new Set(['三']) },
	{ levelId: 72, name: 'HSK 3', chars: new Set(['四']) },
	{ levelId: 73, name: 'HSK 4', chars: new Set(['六']) }
];

const row = (i: number, c: string): CharRow => ({ i, c });
const CHARS = [row(1, '一'), row(2, '二'), row(3, '三'), row(4, '四'), row(5, '五'), row(6, '六')];
const glyphs = (rows: CharRow[] | null) => rows?.map((r) => r.c) ?? null;

describe('mapSet', () => {
	it('a pack grading: the study set of levels, outside characters only when included', () => {
		const settings = readMasteryMap({
			masteryMap: { grading: 'pack:hsk-chars', levels: { 'hsk-chars': [0, 1, 2] } }
		});
		const set = mapSet({ language: 'zh', chars: CHARS, schemes: [HSK], settings, members: MEMBERS });
		expect(set.grading).toBe('pack:hsk-chars');
		expect(set.scheme?.id).toBe(7);
		expect(set.levels?.set.map((l) => l.name)).toEqual(['HSK 1', 'HSK 2', 'HSK 3']);
		expect(glyphs(set.chars)).toEqual(['一', '二', '三', '四']);
		expect(set.label).toBe('HSK 1–3');

		const outside = mapSet({
			language: 'zh',
			chars: CHARS,
			schemes: [HSK],
			settings: { ...settings, includeOutside: true },
			members: MEMBERS
		});
		expect(glyphs(outside.chars)).toEqual(['一', '二', '三', '四', '五']);
	});

	it('a pack grading whose members are still loading has no characters yet', () => {
		const set = mapSet({
			language: 'zh',
			chars: CHARS,
			schemes: [HSK],
			settings: readMasteryMap({}),
			members: null
		});
		expect(set.grading).toBe('pack:hsk-chars');
		expect(set.chars).toBeNull();
		expect(set.levels).toBeNull();
	});

	it('a built-in grading shows every character under the grading name', () => {
		const settings = readMasteryMap({ masteryMap: { grading: 'strokes' } });
		const set = mapSet({ language: 'zh', chars: CHARS, schemes: [HSK], settings, members: null });
		expect(set.grading).toBe('strokes');
		expect(set.scheme).toBeNull();
		expect(glyphs(set.chars)).toEqual(CHARS.map((r) => r.c));
		expect(set.label).toBe(set.option?.label);
	});

	it('a language without a map has no grading and no characters', () => {
		const set = mapSet({ language: 'es', chars: [], schemes: [], settings: readMasteryMap({}), members: null });
		expect(set.grading).toBeNull();
		expect(set.chars).toEqual([]);
	});
});

describe('setLabel', () => {
	const levels = HSK.levels.map((l) => ({ levelId: l.id, ord: l.ord, name: l.name }));

	it('every level is the grading itself; one level its name', () => {
		expect(setLabel('HSK 3.0', levels, levels)).toBe('HSK 3.0');
		expect(setLabel('HSK 3.0', levels, [levels[1]])).toBe('HSK 2');
		expect(setLabel('Stroke count', null, null)).toBe('Stroke count');
	});

	it('a run of numbered levels shares its prefix; any other run names both ends', () => {
		expect(setLabel('HSK 3.0', levels, levels.slice(0, 3))).toBe('HSK 1–3');
		expect(setLabel('HSK 3.0', levels, levels.slice(1, 4))).toBe('HSK 2–4');
		const named = [
			{ levelId: 1, ord: 0, name: 'N5' },
			{ levelId: 2, ord: 1, name: 'N4' },
			{ levelId: 3, ord: 2, name: 'N3' }
		];
		expect(setLabel('JLPT', named, named.slice(0, 2))).toBe('N5–N4');
	});

	it('levels with a gap are listed', () => {
		expect(setLabel('HSK 3.0', levels, [levels[0], levels[2]])).toBe('HSK 1 and HSK 3');
	});
});

describe('downCount', () => {
	it('counts Mature and Mastered', () => {
		expect(downCount({ none: 5, new: 1, learning: 2, young: 3, mature: 4, mastered: 6 })).toBe(10);
	});
});
