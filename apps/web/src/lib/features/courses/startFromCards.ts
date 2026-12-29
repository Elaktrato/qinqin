// Where a learner who already studies with cards could start a course (docs/contracts/courses/start.json): an
// intermediate learner with a thousand known words was told to "start at the very beginning". The suggestion is the
// first section with words of which the learner knows less than START_SHARE, once a section with words before it is
// known that well; the learner may still start at the beginning. Known is the shared predicate (studycore/known.ts),
// so a word counts once its card is mature or it is marked known. Pure.

/** The share of a section's words a learner knows for the section to be behind them. */
export const START_SHARE = 0.8;

/** What the rule reads of a filled course (`Course` of lib/api/courses.ts has it all). */
export interface StartCourse {
	sections: readonly { id: string; units: readonly { words: readonly { entryId: number }[] }[] }[];
}

export interface StartSuggestion {
	/** The section to start at: placement into it skips every section before it. */
	section: string;
	/** The known words of the sections before it, of all their words. */
	known: number;
	total: number;
}

/**
 * suggestedStart is the section a learner who knows the words `isKnown` says could start at, or null when the
 * course's first section with words is not known well enough (or the course has none).
 */
export function suggestedStart(course: StartCourse, isKnown: (entryId: number) => boolean): StartSuggestion | null {
	let known = 0;
	let total = 0;
	// The last section with words and the known words before it: where a learner who knows every section starts.
	let last: StartSuggestion | null = null;
	for (const section of course.sections) {
		const words = section.units.flatMap((u) => u.words);
		if (words.length === 0) continue;
		const k = words.filter((w) => isKnown(w.entryId)).length;
		if (k < START_SHARE * words.length) return total === 0 ? null : { section: section.id, known, total };
		last = total === 0 ? null : { section: section.id, known, total };
		known += k;
		total += words.length;
	}
	return last;
}
