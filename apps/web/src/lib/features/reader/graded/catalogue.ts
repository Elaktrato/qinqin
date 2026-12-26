// The graded readers' catalogue as the Sources page shows it (#231, docs/contracts/graded/README.md): the level
// choices of a language and the texts of a choice, in catalogue order (level by level).
import type { GradedText, SourceInfo } from '#lib/api/types.ts';
import { profileOf } from '#lib/languages/profiles.ts';

/** GRADED_SOURCE is the library source of the graded readers: a graded book's `source`. */
export const GRADED_SOURCE = 'graded';

/** gradedServes: whether the graded readers have texts in `language` (the sources' list, GET /api/library/sources).
 * A language without texts (French, say) gets no Graded tile and no "Just starting?"
 * link. */
export function gradedServes(sources: readonly SourceInfo[], language: string): boolean {
	return sources.some((s) => s.id === GRADED_SOURCE && s.languages.includes(language));
}

/** A level choice: its index in the scheme and its name ("HSK 2", "≈ N4"). */
export interface LevelChoice {
	level: number;
	name: string;
}

/** levelChoices are the levels the texts have, lowest first, each once. */
export function levelChoices(texts: readonly GradedText[]): LevelChoice[] {
	const out: LevelChoice[] = [];
	for (const t of texts) if (!out.some((c) => c.level === t.level)) out.push({ level: t.level, name: t.levelName });
	return out.sort((a, b) => a.level - b.level);
}

/** textsAt are the texts of one level (all of them for null), in catalogue order. */
export function textsAt(texts: readonly GradedText[], level: number | null): GradedText[] {
	return level === null ? [...texts] : texts.filter((t) => t.level === level);
}

/** KIND_KEYS name each kind's label in the message catalogue. */
export const KIND_KEYS = {
	story: 'reader.graded.kind.story',
	dialogue: 'reader.graded.kind.dialogue',
	info: 'reader.graded.kind.info'
} as const;

/** lengthKey names the message for a text's length: a language written with spaces between words (German, Russian,
 * Portuguese) counts words, Chinese and Japanese count characters (docs/contracts/graded/README.md, Text file). */
export function lengthKey(language: string): 'reader.graded.length' | 'reader.graded.lengthWords' {
	return profileOf(language).segmentation === 'spaces' ? 'reader.graded.lengthWords' : 'reader.graded.length';
}

/**
 * withWordOf: whether a gloss's reading is the word itself with more around it, as a German noun's article line
 * (der Nachtzug for Nachtzug): the list then shows that line in place of the word, not the word twice.
 */
export function withWordOf(reading: string, word: string): boolean {
	return reading !== word && word !== '' && reading.split(/\s+/u).includes(word);
}

/**
 * chapterGlosses: the words above the level a chapter of a graded text uses: the text's glosses (every chapter's,
 * as the catalogue lists them) whose word or article line appears in the chapter's paragraphs.
 */
export function chapterGlosses(
	glosses: readonly GradedText['glosses'][number][],
	paragraphs: readonly string[]
): GradedText['glosses'][number][] {
	const text = paragraphs.join('\n');
	return glosses.filter((g) => g.word !== '' && text.includes(g.word));
}
