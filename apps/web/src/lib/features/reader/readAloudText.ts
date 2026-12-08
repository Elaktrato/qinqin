// What read aloud (#232) says about itself: the problem message the bar shows, and the reader's live region text.
// The live region carries state changes only (reading, paused, stopped, the next chapter, the end, a problem): the
// learner's turn reads as "reading", so a screen reader never talks over the voice or the learner each sentence.
import { t } from '#lib/i18n/index.ts';
import { joinSentences } from '#lib/stats/forecast.ts';
import type { AloudEnd, AloudProblem, AloudState } from './readAloudPlayer.svelte';

/** problemText: what went wrong and what to do (language: the book's language name). */
export function problemText(problem: AloudProblem | null, language: string): string {
	switch (problem) {
		case 'missing':
			// No space after a full-width full stop (Japanese, Chinese).
			return joinSentences([t('reader.aloud.noVoice', { language }), t('reader.aloud.noVoiceFix')]);
		case 'unsupported':
			return t('reader.aloud.noSpeech');
		case 'failed':
			return t('reader.aloud.failed');
		case 'nothing':
			return t('reader.aloud.nothing');
		default:
			return '';
	}
}

/** liveText: the live region's text for the player's state. */
export function liveText(
	s: { state: AloudState; ended: AloudEnd | null; problem: AloudProblem | null },
	language: string
): string {
	switch (s.state) {
		case 'idle':
			return s.ended === 'stopped'
				? t('reader.aloud.stopped')
				: s.ended === 'book'
					? t('reader.aloud.bookEnd')
					: s.ended === 'selection'
						? t('reader.aloud.selectionEnd')
						: '';
		case 'checking':
			return t('reader.aloud.checking');
		case 'speaking':
		case 'turn':
			return t('reader.aloud.reading');
		case 'paused':
			return t('reader.aloud.paused');
		case 'turning':
			return t('reader.aloud.turning');
		case 'problem':
			return problemText(s.problem, language);
	}
}
