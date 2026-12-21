import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../docs/contracts/segment/stress.json';
import type { SegmentMatch } from '#lib/api/types.ts';
import type { KnownIndex } from '#lib/studycore/known.ts';
import { DEFAULT_DISPLAY, type ReadingsMode } from './displaySettings';
import { annotateParagraph } from './smartReadings';

// docs/contracts/segment/stress.json (#719): the stress reading the server gives each Russian match, and the vowels the
// Reader draws a mark over (`marks`). The Go side (server/internal/segment/stress_contract_test.go) checks the tokens.
const NONE: KnownIndex = { scores: new Map(), carded: new Set(), marks: new Set() };

function matchesOf(c: (typeof fixture.cases)[number]): SegmentMatch[] {
	return c.tokens.map((t, i) => ({
		surface: t.surface,
		start: t.start,
		end: t.end,
		lemma: t.surface,
		reason: '',
		entries: [{ id: i + 1, kind: 'word' as const }],
		...(t.reading === null ? {} : { reading: { type: 'stress', value: t.reading } })
	}));
}

const display = (readings: ReadingsMode) => ({ ...DEFAULT_DISPLAY, readings });

describe('docs/contracts/segment/stress.json: the Reader draws the marks', () => {
	it.each(fixture.cases)('$name', (c) => {
		const pieces = annotateParagraph([{ text: c.text }], matchesOf(c), NONE, display('always'), 'ru');
		expect(pieces.filter((p) => p.source === 'stress').map((p) => [p.start, p.end])).toEqual(
			c.marks.map((m) => [m, m + 1])
		);
		expect(pieces.every((p) => p.source === 'stress' && p.rt === undefined && !p.concealed)).toBe(true);
	});

	it('draws none when readings are never shown', () => {
		const [c] = fixture.cases;
		expect(annotateParagraph([{ text: c.text }], matchesOf(c), NONE, display('never'), 'ru')).toEqual([]);
	});

	it('conceals the marks of a known word in smart mode', () => {
		const [c] = fixture.cases;
		const known: KnownIndex = { scores: new Map([[2, 95]]), carded: new Set([2]), marks: new Set() };
		const pieces = annotateParagraph([{ text: c.text }], matchesOf(c), known, display('smart'), 'ru');
		// пошла is the second token (entry 2): its mark is concealed, the others shown.
		expect(pieces.filter((p) => p.concealed).map((p) => p.start)).toEqual([c.marks[1]]);
		expect(pieces.filter((p) => !p.concealed).map((p) => p.start)).toEqual([c.marks[0], c.marks[2], c.marks[3]]);
	});
});
