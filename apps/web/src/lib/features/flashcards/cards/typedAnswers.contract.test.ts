import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/cards/typed-answers.json';
import { answerKey } from '#lib/exercises/cloze.ts';
import { typedSlip } from '#lib/languages/typedSpelling.ts';
import { acceptedReverseAnswers, suggestReverseGrade } from './reverse';
import { checkDictation } from './dictation';

interface TypedCase {
	lang: string;
	typed: string;
	answer: string;
	others?: string[];
	right: boolean;
	slip?: 'marks' | 'older';
	shown: string;
}
const cases = fixture.cases as TypedCase[];

// docs/contracts/cards/typed-answers.json (#709, #735): typed answers by the profile's folding; in Portuguese a slip
// of marks or an older spelling is right with a correction unless it hits another word of the dictionary (others).
describe('docs/contracts/cards/typed-answers.json', () => {
	it.each(cases)('$lang: $typed for $answer is right: $right', ({ lang, typed, answer, others, right, slip }) => {
		const otherKeys = new Set((others ?? []).map((o) => answerKey(o, lang)));
		const same = answerKey(typed, lang) === answerKey(answer, lang);
		const slipped = same ? null : typedSlip(answerKey(typed, lang), answerKey(answer, lang), lang, otherKeys);
		expect(slipped ?? undefined).toBe(slip);
		expect(same || slipped !== null).toBe(right);
		const accepted = acceptedReverseAnswers({ written: answer, forms: [], variants: [], language: lang });
		expect(suggestReverseGrade({ typed, accepted, language: lang, others: otherKeys })).toBe(right ? 3 : 1);
	});

	it.each(cases)(
		'$lang: a dictation card of $answer typed $typed shows $shown',
		({ lang, typed, answer, others, right, shown }) => {
			// Folding decides what is right, never what is shown: the ё form stays ё in the feedback.
			const check = checkDictation({
				language: lang,
				entry: { written: answer, readings: [] },
				typed,
				others: new Set((others ?? []).map((o) => answerKey(o, lang)))
			});
			expect(check.verdict === 'right').toBe(right);
			expect(check.answer).toBe(shown);
		}
	);
});
