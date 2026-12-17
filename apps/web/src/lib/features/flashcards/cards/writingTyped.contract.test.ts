import { describe, expect, it } from 'vitest';

import fixture from '../../../../../../../docs/contracts/cards/writing-typed.json';
import { checkTypedWriting, readWritingSettings, typedWritingResult, writingPatch } from './writingTyped';

// docs/contracts/cards/writing-typed.json: a writing card answered by typing, its check, result and setting.
describe('typed writing (docs/contracts/cards/writing-typed.json)', () => {
	for (const c of fixture.check) {
		it(`check: ${c.name}`, () => {
			const got = checkTypedWriting(c.written, c.chars, c.typed);
			const want = c.expect as typeof c.expect & { typedMarks?: string[]; answerMarks?: string[] };
			expect(got.verdict).toBe(want.verdict);
			expect(got.outcomes.map((o) => o.char)).toEqual(c.chars);
			expect(got.outcomes.map((o) => o.mistakes)).toEqual(want.mistakes);
			expect(got.outcomes.map((o) => o.revealed)).toEqual(want.revealed);
			if (want.typedMarks !== undefined) expect(got.typedMarks.map((m) => m.mark)).toEqual(want.typedMarks);
			if (want.answerMarks !== undefined) expect(got.answerMarks.map((m) => m.mark)).toEqual(want.answerMarks);
			const result = typedWritingResult(got);
			expect(result.suggested).toBe(want.result.suggested);
			expect(result.meta).toEqual({ mistakes: want.result.mistakes, hints: want.result.hints });
		});
	}

	for (const c of fixture.settings) {
		it(`settings: ${c.name}`, () => {
			expect(readWritingSettings(c.settings as Record<string, unknown> | null).answer).toBe(c.expect);
		});
	}

	it('the patch sets the one member', () => {
		expect(writingPatch('type')).toEqual({ writing: { answer: 'type' } });
		expect(readWritingSettings(writingPatch('type')).answer).toBe('type');
	});
});
