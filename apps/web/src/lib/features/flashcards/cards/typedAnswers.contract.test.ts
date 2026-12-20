import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/cards/typed-answers.json';
import { answerKey } from '#lib/exercises/cloze.ts';
import { acceptedReverseAnswers, suggestReverseGrade } from './reverse';
import { checkDictation } from './dictation';

// docs/contracts/cards/typed-answers.json (#709): typed answers by the profile's folding.
describe('docs/contracts/cards/typed-answers.json', () => {
	it.each(fixture.cases)('$lang: $typed for $answer is right: $right', ({ lang, typed, answer, right }) => {
		expect(answerKey(typed, lang) === answerKey(answer, lang)).toBe(right);
		const accepted = acceptedReverseAnswers({ written: answer, forms: [], variants: [], language: lang });
		expect(suggestReverseGrade({ typed, accepted, language: lang })).toBe(right ? 3 : 1);
	});

	it.each(fixture.cases)(
		'$lang: a dictation card of $answer typed $typed shows $shown',
		({ lang, typed, answer, right, shown }) => {
			// Folding decides what is right, never what is shown: the ё form stays ё in the feedback.
			const check = checkDictation({ language: lang, entry: { written: answer, readings: [] }, typed });
			expect(check.verdict === 'right').toBe(right);
			expect(check.answer).toBe(shown);
		}
	);
});
