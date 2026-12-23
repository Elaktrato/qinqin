import { describe, expect, it } from 'vitest';

import {
	HINT_REGISTRY,
	hintPatch,
	hintsForEntry,
	nextHint,
	readHintSettings,
	visibleHints,
	type HintPlan
} from './hints';

const plan: HintPlan = { always: ['reading'], onRequest: ['picture'] };

describe('the hint registry', () => {
	it('keeps one definition per kind in the fixed order', () => {
		expect(HINT_REGISTRY.map((d) => d.id)).toEqual(['reading', 'picture', 'written', 'romanisation']);
	});

	it('picture is ready (#212) and offered only for an entry that has one', () => {
		const picture = HINT_REGISTRY.find((d) => d.id === 'picture');
		expect(picture?.available({ hasReading: true, hasPicture: false })).toBe(false);
		expect(picture?.available({ hasReading: false, hasPicture: true })).toBe(true);
		expect(picture?.ready).toBe(true);
	});
});

describe('hintsForEntry', () => {
	it('reads what an entry offers', () => {
		expect(hintsForEntry({ readings: [{ type: 'pinyin', value: 'ma1' }] })).toEqual({
			hasReading: true,
			hasPicture: false,
			hasRomanisation: false,
			hasWritten: false
		});
		expect(hintsForEntry({ readings: [] })).toEqual({
			hasReading: false,
			hasPicture: false,
			hasRomanisation: false,
			hasWritten: false
		});
	});

	it('offers a picture only when the caller says the entry has one', () => {
		expect(hintsForEntry({ readings: [] }, { hasPicture: true })).toEqual({
			hasReading: false,
			hasPicture: true,
			hasRomanisation: false,
			hasWritten: false
		});
		expect(hintsForEntry({ readings: [] }, {})).toEqual({
			hasReading: false,
			hasPicture: false,
			hasRomanisation: false,
			hasWritten: false
		});
	});
});

describe('revealing one hint at a time', () => {
	const two: HintPlan = { always: [], onRequest: ['reading', 'picture'] };

	it('shows nothing until asked, then one more each time, in order', () => {
		expect(visibleHints(two, 0)).toEqual([]);
		expect(visibleHints(two, 1)).toEqual(['reading']);
		expect(visibleHints(two, 2)).toEqual(['reading', 'picture']);
		expect(visibleHints(two, 9)).toEqual(['reading', 'picture']);
	});

	it('always-shown hints come first and are not counted', () => {
		expect(visibleHints(plan, 0)).toEqual(['reading']);
	});

	it('names the next hint or null when none is left', () => {
		expect(nextHint(two, 0)).toBe('reading');
		expect(nextHint(two, 1)).toBe('picture');
		expect(nextHint(two, 2)).toBeNull();
	});
});

describe('hintPatch', () => {
	it('is a merge patch for one cell', () => {
		expect(hintPatch('reading', 'vocab', 'always')).toEqual({ hints: { reading: { vocab: 'always' } } });
	});

	it('round-trips through readHintSettings', () => {
		const settings = hintPatch('picture', 'cloze', 'hint');
		expect(readHintSettings(settings).picture.cloze).toBe('hint');
	});
});

describe('hintsForEntry: a Russian word (#719)', () => {
	it('offers its written form on a listening card even when its stress reading spells it (one vowel)', () => {
		const got = hintsForEntry({ written: 'дом', readings: [{ type: 'stress', value: 'дом' }] });
		expect(got).toEqual({ hasReading: false, hasPicture: false, hasRomanisation: false, hasWritten: true });
	});
});
