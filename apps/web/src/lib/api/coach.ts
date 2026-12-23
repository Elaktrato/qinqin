// The weekly coach's written version (docs/contracts/weekly/, "The coach"): POST /api/weekly/coach turns the plan's
// points into a short note with the learner's AI provider. Nothing is stored.

import { api } from './client';

export interface CoachNote {
	provider: string;
	model: string;
	text: string;
}

/** writeCoachNote: the points written up in `explanationLanguage` (English for 'en'). */
export function writeCoachNote(
	language: string,
	facts: readonly string[],
	explanationLanguage: string
): Promise<CoachNote> {
	return api<CoachNote, 'POST /api/weekly/coach'>('/api/weekly/coach', {
		method: 'POST',
		body: { language, facts: [...facts], ...(explanationLanguage === 'en' ? {} : { explanationLanguage }) }
	});
}
