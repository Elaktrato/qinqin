// The lesson flows of the course player (#222, Rulings 13–25): what a lesson of each kind shows, step by step, and
// the questions of its short check; how a finished run is scored and graded. The unit tests and section exams are
// tests.ts (#224), built from the same questions. Pure and deterministic for a seed: the components only show the steps.

import type { Course, CourseChoice, CourseLesson, CoursePage, CourseTitle, CourseUnit } from '#lib/api/courses.ts';
import { shuffleTokens } from '#lib/exercises/wordSalad.ts';
import { uiText } from './uiText';

/**
 * A word as a lesson shows it: its course word plus the first gloss of its dictionary entry (null: not loaded). A
 * course word also has its Taiwan reading ('' when none) and bopomofo; a script lesson's character has neither.
 */
export interface WordInfo {
	key: string;
	form: string;
	reading: string;
	taiwan?: string;
	bopomofo?: string;
	entryId: number;
	gloss: string | null;
}

export type QuestionType = 'meaning' | 'form' | 'listen' | 'reading' | 'grammar' | 'text' | 'check' | 'build';

export interface Question {
	id: string;
	type: QuestionType;
	/** The word's key. */
	word: string;
	/**
	 * meaning: the form; form: the gloss; listen: the form, spoken (never shown before the answer); reading: the form;
	 * grammar and text: the gap's translation, if any (the sentence is `gap`).
	 */
	prompt: string;
	answer: string;
	choices: string[];
	/** A fill-the-gap question (grammar, text): the sentence around the gap. */
	gap?: { before: string; after: string; translation: string | null };
	/** A grammar question's point (`<packId>:<lessonId>`); `word` holds it too. */
	point?: string;
	/** The unit the question is about (tests, #224). */
	unit?: string;
	/** A note's check: a text the voice says instead of a shown prompt. */
	say?: string;
	/** A sentence to build: its tiles, shuffled (the answer is the tiles in order, joined by spaces). */
	tiles?: string[];
	/** A sentence to build: its reading, Taiwan reading ('' when none) and bopomofo, shown once answered. */
	readings?: { reading: string; taiwan: string; bopomofo: string };
}

export type Step =
	| { kind: 'intro'; word: string }
	| { kind: 'character'; char: string }
	| { kind: 'scripts'; scripts: string[] }
	| { kind: 'grammar'; point: string; available: boolean }
	| { kind: 'reading' }
	| { kind: 'say'; word: string }
	/** `skipped`: on a note's last page, the quick checks to hear that are left out for want of a voice (#570). */
	| { kind: 'page'; title: CourseTitle; page: CoursePage; n: number; of: number; skipped?: number }
	| { kind: 'choose'; choice: CourseChoice }
	| { kind: 'question'; question: Question };

export interface LessonFlow {
	steps: Step[];
	/** The words the finished lesson records (Ruling 24). */
	words: string[];
	/** Finishing adds the words as cards with their first review (Ruling 16). */
	cards: boolean;
}

/** A lesson as the player gets it: a lesson of the unit, or one of its catch-up lessons (kind `words`). */
export type FlowLesson = CourseLesson;

export interface FlowInput {
	course: Course;
	info: ReadonlyMap<string, WordInfo>;
	/** Words the learner met (the derived state's `met`). */
	met: ReadonlySet<string>;
	/** A voice can speak the language (the listening questions). */
	voice: boolean;
	seed: string;
	/** The script lesson's characters, as dictionary entries where found. */
	characters?: ReadonlyMap<string, WordInfo>;
	/** The interface language: a note's checks and a sentence's translation are in it (default `en`). */
	uiLanguage?: string;
	/**
	 * The languages the workspace wants its grammar lessons explained in, in order (#766: its choice, its meaning
	 * language, the interface language); default the interface language.
	 */
	grammarLanguages?: readonly string[];
	/** The course's Chinese in the learner's script (a note's checks); default as written. */
	convert?: (text: string) => string;
}

/** BUILD_JOIN joins a sentence's tiles into a build question's answer. */
export const BUILD_JOIN = ' ';

/** The most choices a question shows. */
export const CHOICES = 4;
/** The most words a listening or speaking lesson goes through. */
const MAX_SOUND_WORDS = 10;

/**
 * shortGloss: the first sense's text up to its first `;` (Ruling 14); null without one. With `order` (the person's
 * dictionary order, dictionaryPrefs: their own, else the dictionaries in the interface language first), the first
 * sense of the first dictionary in it that has one: a Spanish speaker's word shows its Spanish meaning when a Spanish
 * dictionary has the word, else the next dictionary's.
 */
export function shortGloss(
	senses: readonly { gloss: string; dictionaryId?: number }[],
	order: readonly number[] = []
): string | null {
	const rank = (id: number | undefined): number => {
		const i = id === undefined ? -1 : order.indexOf(id);
		return i < 0 ? order.length : i;
	};
	const ordered = senses
		.map((sense, i) => ({ sense, i }))
		.sort((a, b) => rank(a.sense.dictionaryId) - rank(b.sense.dictionaryId) || a.i - b.i);
	const first = ordered[0]?.sense.gloss.split(';')[0]?.trim() ?? '';
	return first === '' ? null : first;
}

/** The unit with the id and its section; null when the course has none. */
export function findUnit(course: Course, id: string): { unit: CourseUnit; section: Course['sections'][number] } | null {
	for (const section of course.sections)
		for (const unit of section.units) if (unit.id === id) return { unit, section };
	return null;
}

/** choicePool: the words other choices come from, nearest first: the unit's, then the section's, then the course's (Ruling 13). */
export function choicePool(course: Course, unitId: string, info: ReadonlyMap<string, WordInfo>): WordInfo[][] {
	const at = findUnit(course, unitId);
	const tiers: string[][] = [];
	if (at) {
		tiers.push(at.unit.words.map((w) => w.key));
		tiers.push(at.section.units.flatMap((u) => u.words.map((w) => w.key)));
	}
	tiers.push(course.sections.flatMap((s) => s.units.flatMap((u) => u.words.map((w) => w.key))));
	const seen = new Set<string>();
	return tiers.map((keys) => {
		const out: WordInfo[] = [];
		for (const k of keys) {
			const w = info.get(k);
			if (w === undefined || seen.has(k)) continue;
			seen.add(k);
			out.push(w);
		}
		return out;
	});
}

/** question: a meaning, form or listening question on a word, three other choices from the nearest tiers. */
export function question(
	type: 'meaning' | 'form' | 'listen',
	w: WordInfo,
	others: readonly (readonly WordInfo[])[],
	seed: string,
	n: number
): Question {
	const value = (x: WordInfo) => (type === 'meaning' ? x.gloss : x.form);
	const answer = value(w)!;
	// Each tier shuffled for the question, the nearest tier first.
	const ordered = others.flatMap((tier, i) => shuffleTokens([...tier], `${seed}:${w.key}:${type}:${n}:${i}`));
	const near = [
		...new Set(
			ordered
				.filter((o) => o.key !== w.key)
				.map(value)
				.filter((v): v is string => v !== null && v !== answer)
		)
	].slice(0, CHOICES - 1);
	return {
		id: `${type}:${w.key}:${n}`,
		type,
		word: w.key,
		prompt: type === 'form' ? w.gloss! : w.form,
		answer,
		choices: shuffleTokens([answer, ...near], `${seed}:${w.key}:${type}:${n}:order`)
	};
}

function asked(words: readonly WordInfo[]): WordInfo[] {
	return words.filter((w) => w.gloss !== null);
}

/** checkQuestions: one meaning question per word, then form questions up to `count`, at most two per word. */
function checkQuestions(
	words: readonly WordInfo[],
	others: readonly (readonly WordInfo[])[],
	count: number,
	seed: string
): Step[] {
	const ws = asked(words);
	const steps: Step[] = ws.map((w, i) => ({ kind: 'question', question: question('meaning', w, others, seed, i) }));
	const total = Math.min(Math.max(ws.length, count), 2 * ws.length);
	for (let i = 0; steps.length < total; i++)
		steps.push({ kind: 'question', question: question('form', ws[i % ws.length], others, seed, ws.length + i) });
	return steps;
}

function infos(keys: readonly string[], info: ReadonlyMap<string, WordInfo>): WordInfo[] {
	return keys.map((k) => info.get(k)).filter((w): w is WordInfo => w !== undefined);
}

/**
 * grammarIn: the grammar lesson to show in the first of `languages` that has it (#725; the workspace's explanation
 * languages in order, #766): the same lesson of that language's pack when the course names one (`in`) and it is
 * installed, else the lesson as the course names it. `own` is the named lesson's language: the server's `explained`
 * (de-course names de-grammar-hr, explained in Croatian, and lists the English lessons in `in`), else English.
 */
export function grammarIn(
	lesson: { point: string; available: boolean; in?: Readonly<Record<string, { point: string; available: boolean }>> },
	languages: string | readonly string[],
	/** The language the lesson as named is explained in (English unless the server says otherwise). */
	own: string = 'en'
): { point: string; available: boolean } {
	for (const language of typeof languages === 'string' ? [languages] : languages) {
		const code = language.split('-')[0] ?? language;
		// A preferred language the named lesson is already in wins over a later one of `in` (#766).
		if (code === own && lesson.available) break;
		const alt = lesson.in?.[language] ?? lesson.in?.[code];
		if (alt?.available) return { point: alt.point, available: true };
	}
	return { point: lesson.point, available: lesson.available };
}

/**
 * buildLessonFlow: the steps of one lesson of a unit; null for a unit the course does not have. No steps: nothing to
 * practise (a practice, listening or speaking lesson without words, a listening lesson without a voice).
 */
export function buildLessonFlow(input: FlowInput & { unit: string; lesson: FlowLesson }): LessonFlow | null {
	const at = findUnit(input.course, input.unit);
	if (at === null) return null;
	const { unit } = at;
	const { lesson, info, seed } = input;
	const others = choicePool(input.course, unit.id, info);
	const lessonQuestions = input.course.checkpoints.lesson.questions;
	const unitWords = infos(
		unit.words.map((w) => w.key),
		info
	);
	const none: LessonFlow = { steps: [], words: [], cards: false };
	switch (lesson.kind) {
		case 'words': {
			const words = infos(lesson.words, info);
			const steps: Step[] = lesson.words.map((word) => ({ kind: 'intro', word }));
			steps.push(...checkQuestions(words, others, lessonQuestions, seed));
			return { steps, words: [...lesson.words], cards: true };
		}
		case 'script': {
			const steps: Step[] = lesson.characters.map((char) => ({ kind: 'character', char }));
			if (lesson.scripts.length > 0) steps.push({ kind: 'scripts', scripts: [...lesson.scripts] });
			const chars = asked(
				lesson.characters.map((c) => input.characters?.get(c)).filter((w): w is WordInfo => w !== undefined)
			);
			const charPool = [chars, ...others];
			chars.forEach((w, i) =>
				steps.push({ kind: 'question', question: question('meaning', w, charPool, seed, i) })
			);
			return { ...none, steps };
		}
		case 'grammar':
			return {
				...none,
				steps: [
					{
						kind: 'grammar',
						...grammarIn(lesson, input.grammarLanguages ?? input.uiLanguage ?? 'en', lesson.explained)
					}
				]
			};
		case 'note': {
			// The pages, the set-up choice, then the quick checks (in the learner's script; `say` is only spoken, as
			// written); a check to hear needs a voice.
			const ui = input.uiLanguage ?? 'en';
			const convert = input.convert ?? ((text: string) => text);
			const steps: Step[] = lesson.pages.map((page, i) => ({
				kind: 'page',
				title: lesson.title,
				page,
				n: i + 1,
				of: lesson.pages.length
			}));
			// Without a voice the checks to hear are left out, and the last page says so (#570).
			const skipped = input.voice ? 0 : lesson.checks.filter((c) => c.say !== undefined).length;
			const last = steps.at(-1);
			if (skipped > 0 && last?.kind === 'page') last.skipped = skipped;
			if (lesson.choice !== null) steps.push({ kind: 'choose', choice: lesson.choice });
			lesson.checks.forEach((c, i) => {
				if (c.say !== undefined && !input.voice) return;
				const answer = uiText(c.answer, ui, convert);
				const wrong = [...new Set(c.wrong.map((w) => uiText(w, ui, convert)))].filter((w) => w !== answer);
				const id = `check:${lesson.id}:${i}`;
				steps.push({
					kind: 'question',
					question: {
						id,
						type: 'check',
						word: id,
						prompt: uiText(c.prompt, ui, convert),
						answer,
						choices: shuffleTokens([answer, ...wrong], `${seed}:${id}`),
						...(c.say === undefined ? {} : { say: c.say })
					}
				});
			});
			return { ...none, steps };
		}
		case 'build': {
			const ui = input.uiLanguage ?? 'en';
			const steps: Step[] = lesson.items.map((item, i) => {
				const id = `build:${lesson.id}:${i}`;
				const answer = item.tiles.join(BUILD_JOIN);
				let tiles = shuffleTokens([...item.tiles], `${seed}:${id}`);
				// Never handed over already in order, when another order exists.
				if (tiles.join(BUILD_JOIN) === answer && new Set(item.tiles).size > 1)
					tiles = [...tiles.slice(1), tiles[0]];
				return {
					kind: 'question',
					question: {
						id,
						type: 'build',
						word: id,
						// an English course's sentence has no English translation (contract 315): another one then
						prompt: item.translation[ui] ?? item.translation.en ?? Object.values(item.translation)[0],
						answer,
						choices: [],
						tiles,
						readings: { reading: item.reading, taiwan: item.taiwan, bopomofo: item.bopomofo }
					}
				};
			});
			return { ...none, steps };
		}
		case 'reading':
			return { ...none, steps: [{ kind: 'reading' }] };
		case 'practice': {
			const metWords = unitWords.filter((w) => input.met.has(w.key));
			const ws = asked(metWords.length > 0 ? metWords : unitWords);
			if (ws.length === 0) return none;
			const types: ('meaning' | 'form' | 'listen')[] = input.voice
				? ['meaning', 'form', 'listen']
				: ['meaning', 'form'];
			const order = shuffleTokens(ws, `${seed}:practice`);
			const steps: Step[] = [];
			for (let i = 0; i < 2 * lessonQuestions; i++) {
				steps.push({
					kind: 'question',
					question: question(types[i % types.length], order[i % order.length], others, seed, i)
				});
			}
			return { ...none, steps };
		}
		case 'listening': {
			// No words, or no voice to speak them: nothing to practise; the path leaves such a lesson out (#488).
			const ws = unitWords.slice(0, MAX_SOUND_WORDS);
			if (ws.length === 0 || !input.voice) return none;
			return {
				...none,
				steps: ws.map((w, i) => ({ kind: 'question', question: question('listen', w, others, seed, i) }))
			};
		}
		case 'speaking': {
			const ws = unitWords.slice(0, MAX_SOUND_WORDS);
			return { ...none, steps: ws.map((w) => ({ kind: 'say', word: w.key })) };
		}
	}
}

export interface Answer {
	/** The question's id. */
	id: string;
	word: string;
	right: boolean;
	/** A wrong question asked once more at the end (Ruling 15); it does not count in the score. */
	retry: boolean;
}

/** scoreOf: first tries right of all first tries. */
export function scoreOf(results: readonly Answer[]): { score: number; total: number } {
	const first = results.filter((r) => !r.retry);
	return { score: first.filter((r) => r.right).length, total: first.length };
}

/** wordGrades: Good (3) for a word whose every first try was right (or that was not asked), else Hard (2). */
export function wordGrades(words: readonly string[], results: readonly Answer[]): Map<string, 2 | 3> {
	const wrong = new Set(results.filter((r) => !r.retry && !r.right).map((r) => r.word));
	return new Map(words.map((w) => [w, wrong.has(w) ? 2 : 3]));
}
