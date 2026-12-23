// What the translation pages show (#307): the Tatoeba credit of a prompt as the entry page shows a sentence's, the
// level and source names, and the answer field's gate. Pure, so the components stay thin.

import { t } from '#lib/i18n/index.ts';
import type { SentenceCredit } from '#lib/api/types.ts';
import { ANSWER_RUNES, type PromptCredit, type PromptSource } from './exercise';

export const TATOEBA_SENTENCE_URL = 'https://tatoeba.org/en/sentences/show/';

/** tatoebaCredit: the prompt's credit in the shape of a pack sentence's (the original by its owner, the prompt by its translator). */
export function tatoebaCredit(c: PromptCredit): SentenceCredit {
	return {
		source: 'Tatoeba',
		id: c.id,
		owner: c.owner,
		url: TATOEBA_SENTENCE_URL + c.id,
		translationId: c.translationId,
		translationOwner: c.translationOwner,
		translationUrl: c.translationId > 0 ? TATOEBA_SENTENCE_URL + c.translationId : ''
	};
}

export const SOURCES: readonly PromptSource[] = ['tatoeba', 'course', 'ai'];

/** The label of where a translation prompt came from (Tatoeba, a course, or the AI). */
export function sourceLabel(source: PromptSource): string {
	if (source === 'tatoeba') return t('practice.translation.source.tatoeba');
	if (source === 'course') return t('practice.translation.source.course');
	return t('practice.translation.source.ai');
}

/** answerProblem: why an answer cannot be sent yet ('' when it can). */
export function answerProblem(answer: string): string {
	const trimmed = answer.trim();
	if (trimmed === '') return t('practice.translation.typeFirst');
	if ([...trimmed].length > ANSWER_RUNES) return t('practice.translation.tooLong', { max: ANSWER_RUNES });
	return '';
}

/** oneLine: what the answer field sends (line breaks from a paste become spaces). */
export function oneLine(answer: string): string {
	return answer.replace(/\s+/g, ' ').trim();
}
