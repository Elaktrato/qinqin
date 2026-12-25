// Explain this sentence (docs/contracts/explain/README.md; server: handlers_explain.go): how one sentence of the
// Reader is built, written by the learner's own AI provider and saved on the server, so the same sentence costs once.
import { api } from './client';

/** One word or set phrase of the sentence, as the model split it. */
export interface ExplainedWord {
	/** The sentence's own text. */
	text: string;
	/** Its reading where the script does not show it (pinyin, kana), else ''. */
	reading: string;
	/** Its meaning in this sentence, in the explanation language. */
	meaning: string;
	/** Its job in the sentence (subject, object marker...), in the explanation language. */
	role: string;
}

/** A grammar point of the sentence; pack, lesson and title name the installed lesson that teaches it, or are ''. */
export interface ExplainedPoint {
	point: string;
	note: string;
	pack: string;
	lesson: string;
	title: string;
}

export interface SentenceExplanation {
	translation: string;
	words: ExplainedWord[];
	grammar: ExplainedPoint[];
	provider: string;
	model: string;
	/** When it was written (RFC 3339). */
	createdAt: string;
	/** Whether it was saved before this request (no provider call, nothing spent). */
	saved: boolean;
}

/** POST /api/reader/explain. `again` asks the provider anew instead of sending the saved answer. */
export function explainSentence(
	language: string,
	sentence: string,
	explanationLanguage = 'en',
	again = false
): Promise<SentenceExplanation> {
	return api<SentenceExplanation, 'POST /api/reader/explain'>('/api/reader/explain', {
		method: 'POST',
		body: {
			language,
			sentence,
			...(explanationLanguage === 'en' ? {} : { explanationLanguage }),
			...(again ? { again } : {})
		}
	});
}
