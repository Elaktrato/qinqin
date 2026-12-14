// Pure logic of "Check my understanding" (#235, docs/contracts/comprehension/): the passage sent, the local grading of
// a choice question and the score.
import type { ComprehensionQuestion } from '#lib/api/comprehension.ts';

/** The most a request sends, in code points (the server's ai.MaxComprehensionTextRunes). */
export const MAX_PASSAGE = 6000;

/** The longest short answer, in characters (the server's ai.MaxComprehensionAnswerRunes; a longer one is 413). */
export const MAX_ANSWER = 300;

/** The chapter's text, a paragraph a line, cut at MAX_PASSAGE code points (the start of a longer chapter). */
export function passageOf(paragraphs: readonly (readonly { text: string }[])[], max = MAX_PASSAGE): string {
	const text = paragraphs
		.map((p) => p.map((run) => run.text).join(''))
		.filter((p) => p.trim() !== '')
		.join('\n');
	const runes = Array.from(text);
	return runes.length > max ? runes.slice(0, max).join('') : text;
}

/** Whether the option picked is the right one of a choice question (graded on the device). */
export function choiceRight(q: ComprehensionQuestion, picked: number): boolean {
	return q.kind === 'choice' && q.correct === picked;
}

/** How many of the answered questions were right, of how many asked. */
export function scoreOf(results: readonly (boolean | null)[]): { right: number; answered: number; total: number } {
	return {
		right: results.filter((r) => r === true).length,
		answered: results.filter((r) => r !== null).length,
		total: results.length
	};
}
