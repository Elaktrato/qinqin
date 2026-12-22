// TypeScript mirrors of the grammar API (server/internal/grammar). The
// server always sends `pattern`, `distractors` and `schemeLevels` as arrays.

import type { DiagramPart } from '#lib/aids/diagrams.ts';
import type { GrammarProgress } from '#lib/studycore/grammarRuns.ts';

export interface SchemeLevel {
	scheme: string;
	level: string;
}

export interface Level {
	id: string;
	name: string;
	schemeLevels: SchemeLevel[];
}

export interface Example {
	id: string;
	text: string;
	reading: string;
	translation: string;
	focus: string;
	distractors: string[];
	/** When true, the sentence has a second legal order, so no word-order exercise is built (the cloze still is). */
	noOrder?: boolean;
	/** The sentence as role blocks, a grammar-diagram aid (#276; docs/contracts/aids/diagrams.json); absent on most. */
	diagram?: DiagramPart[];
}

export interface Lesson {
	id: string;
	level: string;
	title: string;
	summary: string;
	pattern: string[];
	body: string[];
	examples: Example[];
	/** The same grammar point in other packs, "<packId>:<lessonId>"; absent when none. */
	sameAs?: string[];
	/** The lesson's own topic tags (#373); absent when none. */
	tags?: string[];
	/** The dictionary words the lesson is about, as written (docs/contracts/grammar/README.md "Key words"); absent when none. */
	words?: string[];
}

export interface LessonSummary {
	id: string;
	level: string;
	title: string;
	summary: string;
	examples: number;
	/** The same grammar point in other packs, "<packId>:<lessonId>"; absent when none. */
	sameAs?: string[];
	/** The point's topic tags (#373): its own, then those of the installed points it shares; absent when none. */
	tags?: string[];
}

export interface PackInfo {
	packId: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	notice: string;
	/** The language the lessons are explained in (#766; en when the manifest names none). */
	glossLanguage?: string;
	/** The pack whose lessons this one explains under the same ids (#766); absent for a pack of its own. */
	translationOf?: string;
	levels: Level[];
	/** Omitted in a LessonView's pack. */
	lessons?: LessonSummary[];
}

/** An installed lesson of another pack that teaches the same point (sameAs, either direction). */
export interface RelatedLesson {
	pack: string;
	packName: string;
	lesson: string;
	level: string;
	title: string;
}

export interface LessonView {
	pack: PackInfo;
	lesson: Lesson;
	prev: string;
	next: string;
	/** Always an array from the server; older servers omit it. */
	related?: RelatedLesson[];
	/** The point's topic tags as the summaries give them (#373); older servers omit it. */
	tags?: string[];
	/** The key words a dictionary has, each with its entry; always an array from the server, absent offline. */
	wordEntries?: { word: string; entryId: number }[];
}

/** A learner's result for one lesson, replayed from its runs (lib/studycore/grammarRuns.ts). */
export type Progress = GrammarProgress;
