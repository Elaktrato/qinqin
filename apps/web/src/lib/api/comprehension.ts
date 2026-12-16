// Comprehension questions for a chapter or text (#235, docs/contracts/comprehension/; server:
// handlers_comprehension.go): written and judged by the learner's own AI provider. Only the passage is sent.
import { api } from './client';
import type { ExampleLevel } from './examples';

/** One question: a choice question has options and the right one's index, a short one a model answer. */
export interface ComprehensionQuestion {
	kind: 'choice' | 'short';
	/** In the passage's language. */
	question: string;
	/** The question in the explanation language asked for (English when none). */
	translation: string;
	options: string[];
	/** The right option's index of a choice question; null for a short one. */
	correct: number | null;
	/** A short question's model answer; '' for a choice one. */
	answer: string;
	/** The passage's words that answer it; '' when the model's quote was not the passage's. */
	quote: string;
}

export interface ComprehensionSet {
	provider: string;
	model: string;
	questions: ComprehensionQuestion[];
}

export interface ComprehensionVerdict {
	correct: boolean;
	/** Short and kind, in the explanation language asked for (English when none). */
	explanation: string;
	quote: string;
}

/** The optional `explanationLanguage` member: left out for English, which a server before contract 186 rejects. */
function explanationOf(language: string): { explanationLanguage?: string } {
	return language === 'en' ? {} : { explanationLanguage: language };
}

/** POST /api/reader/comprehension. */
export function askQuestions(
	language: string,
	level: ExampleLevel,
	text: string,
	explanationLanguage = 'en'
): Promise<ComprehensionSet> {
	return api<ComprehensionSet, 'POST /api/reader/comprehension'>('/api/reader/comprehension', {
		method: 'POST',
		body: { language, level, text, ...explanationOf(explanationLanguage) }
	});
}

/** POST /api/reader/comprehension/judge: whether a short answer answers the question. */
export function judgeAnswer(
	language: string,
	text: string,
	q: Pick<ComprehensionQuestion, 'question' | 'answer' | 'quote'>,
	answer: string,
	explanationLanguage = 'en'
): Promise<ComprehensionVerdict> {
	return api<ComprehensionVerdict, 'POST /api/reader/comprehension/judge'>('/api/reader/comprehension/judge', {
		method: 'POST',
		body: {
			language,
			text,
			question: q.question,
			expected: q.answer,
			quote: q.quote,
			answer,
			...explanationOf(explanationLanguage)
		}
	});
}
