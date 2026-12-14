// The script the course shows its Chinese in (the workspace's `script` setting, lib/languages/hanScript.ts): the
// course's content is written in simplified characters and converted for a learner who chose traditional, with the
// Reader's converter (opencc-js, loaded on first use). If the converter cannot load (offline before it was ever
// fetched), the course shows simplified rather than nothing.

import { convertText, prepareVariant } from '#lib/features/reader/variants.ts';
import { hasHanScript, type HanScript } from '#lib/languages/hanScript.ts';
import type { RomanisationView } from '#lib/languages/useRomanisation.ts';
import type { Step, WordInfo } from './flow';
import { pinyinOf, taiwanFirst } from './taiwan';

/** A conversion of the course's Chinese; `variant` names the script it converts to (none: as written). */
export type Convert = ((text: string) => string) & { variant?: 'traditional' };

const same: Convert = (text) => text;

/** scriptVariant: the script a converter shows text in, for `studyLang` (undefined: as written, simplified). */
export function scriptVariant(convert: Convert): 'traditional' | undefined {
	return convert.variant;
}

/** scriptConverter: the conversion of the course's Chinese for the learner's script (identity for simplified). */
export async function scriptConverter(language: string, script: HanScript): Promise<Convert> {
	if (!hasHanScript(language) || script === 'simplified') return same;
	try {
		await prepareVariant('traditional');
		return Object.assign((text: string) => convertText(text, 'traditional'), { variant: 'traditional' as const });
	} catch {
		return same;
	}
}

/** convertInfo: a word map with each form shown in the script; the keys (the words' ids) stay as they are. */
export function convertInfo<T extends { form: string }>(
	info: ReadonlyMap<string, T>,
	convert: Convert
): Map<string, T> {
	if (convert === same) return new Map(info);
	return new Map([...info].map(([k, w]) => [k, { ...w, form: convert(w.form) }]));
}

/**
 * convertGaps: a test's fill-the-gap questions (the unit text, grammar sentences) in the script, the answer and its
 * choices with the same conversion so they still match; other steps as they are (their words come converted).
 */
export function convertGaps(steps: Step[], convert: Convert): Step[] {
	if (convert === same) return steps;
	return steps.map((s) => {
		if (s.kind !== 'question' || s.question.gap === undefined) return s;
		const q = s.question;
		const gap = q.gap!;
		return {
			...s,
			question: {
				...q,
				answer: convert(q.answer),
				choices: q.choices.map(convert),
				gap: {
					before: convert(gap.before),
					after: convert(gap.after),
					translation: gap.translation === null ? null : convert(gap.translation)
				}
			}
		};
	});
}

/**
 * testReading: the reading a test asks of a word (tests.ts TestInput.readingOf): the one the learner is taught, its
 * Taiwan reading for a Taiwan learner (#567), or '' when the learner's romanisation setting hides it (#284).
 */
export function testReading(w: WordInfo, language: string, convert: Convert, roman: RomanisationView): string {
	return roman.text(pinyinOf(w, taiwanFirst(language, scriptVariant(convert), roman.prefs)), language);
}
