import { describe, expect, it } from 'vitest';

import fixture from '../../../../../../../docs/contracts/cards/dictation.json';
import { SPEECH_RATE } from '#lib/native/speech.ts';
import type { HintEntry } from '../face/hints';
import {
	DICTATION_SLOW,
	checkDictation,
	dictationHintEntry,
	dictationResult,
	nativeDictationRate,
	normaliseDictation,
	readDictationSettings,
	replayHints
} from './dictation';

type Entry = Parameters<typeof checkDictation>[0]['entry'];

// docs/contracts/cards/dictation.json: how a typed answer is checked and marked, replays and the setting (#229).
describe('dictation cards (docs/contracts/cards/dictation.json)', () => {
	for (const c of fixture.normalise) {
		it(`normalise: ${JSON.stringify(c.text)}`, () => {
			expect(normaliseDictation(c.text)).toBe(c.expect);
		});
	}

	for (const c of fixture.check) {
		it(`check: ${c.name}`, () => {
			const got = checkDictation({
				language: c.language,
				entry: c.entry as Entry,
				typed: c.typed,
				pinned: (c as { pinned?: string }).pinned
			});
			expect(got.verdict).toBe(c.expect.verdict);
			expect(got.grade).toBe(c.expect.grade);
			const want = c.expect as { answer?: string; typedMarks?: string[]; answerMarks?: string[] };
			if (want.answer !== undefined) expect(got.answer).toBe(want.answer);
			if (want.typedMarks !== undefined) expect(got.typedMarks.map((m) => m.mark)).toEqual(want.typedMarks);
			if (want.answerMarks !== undefined) expect(got.answerMarks.map((m) => m.mark)).toEqual(want.answerMarks);
		});
	}

	for (const c of fixture.replays) {
		it(`replays: ${c.plays} plays, ${c.freeReplays} free`, () => {
			expect(replayHints(c.plays, c.freeReplays)).toBe(c.expect);
		});
	}

	for (const c of fixture.result) {
		it(`result: ${c.name}`, () => {
			expect(dictationResult(c.grade as 1 | 2 | 3 | null, c.replayHints)).toEqual(c.expect);
		});
	}

	for (const c of fixture.settings) {
		it(`settings: ${c.name}`, () => {
			expect(readDictationSettings(c.settings as Record<string, unknown> | null)).toEqual(c.expect);
		});
	}

	for (const c of fixture.hintEntry) {
		it(`hintEntry: ${c.name}`, () => {
			expect(dictationHintEntry(c.entry as HintEntry)).toEqual(c.expect);
		});
	}

	it('rates: slow is 0.75 of each source', () => {
		expect(DICTATION_SLOW).toBe(fixture.rates.slow);
		expect(SPEECH_RATE).toBe(fixture.rates.native.normal);
		expect(nativeDictationRate(false)).toBeCloseTo(fixture.rates.native.normal, 6);
		expect(nativeDictationRate(true)).toBeCloseTo(fixture.rates.native.slow, 6);
	});
});
