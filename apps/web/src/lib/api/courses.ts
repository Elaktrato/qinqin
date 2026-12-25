// Courses (#221): GET /api/courses (the installed course packs) and GET /api/courses/{id} (one course filled with
// words from the server's installed level packs). Contract: docs/contracts/courses/README.md; the filled course is
// fill.json's `expect` plus the pack's credits and the `fill` hash (the route's ETag). Signed-in users only.

import { api } from './client';

/** A text in the interface languages; `en` is always there. */
export type CourseTitle = Record<string, string>;

/** One installed course (GET /api/courses). */
export interface CourseInfo {
	id: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	notice: string;
	title: CourseTitle;
	/** 'base': the language's course along its levels; 'special': a specialised course for one scenario beside it. */
	kind: 'base' | 'special';
	/** One line on what the course is for, for its card; {} when it has none. */
	about: CourseTitle;
	/** A short word in the course's language its card shows while it has no picture; '' when it has none. */
	mark: string;
}

/**
 * A unit's word: the dictionary entry's key (the word's id in progress events), display form, reading, its Taiwan
 * reading where it differs ('' when none), its bopomofo (Chinese, of the Taiwan reading if any; else '') and entry id.
 */
export interface CourseWord {
	key: string;
	form: string;
	reading: string;
	taiwan: string;
	bopomofo: string;
	entryId: number;
	/** The frequency rank; null when the language's frequency pack has none. */
	rank: number | null;
	topics: string[];
	/** The reading the course names for its word ("Gehalt|das Gehalt, die Gehälter"), which its card is pinned to
	 * (that reading's meanings; a German noun's article and plural from that line); absent when it names none. */
	pin?: string;
	/** The meaning a specialised course names for its word, shown in place of the dictionary's first sense; absent
	 * when it names none. */
	meaning?: CourseTitle;
}

/**
 * A note's example line in the course's language: its pinyin (or other) reading, its Taiwan reading where it differs
 * ('' when none) and, for Chinese, its bopomofo (of the Taiwan reading if any).
 */
export interface CourseExample {
	text: string;
	reading: string;
	taiwan: string;
	bopomofo: string;
	translation: CourseTitle;
}

/** A page of a note: its text (paragraphs split by a blank line), its examples; asWritten: never converted. */
export interface CoursePage {
	body: CourseTitle;
	examples: CourseExample[];
	asWritten: boolean;
}

/** A quick check of a note: a prompt (or a text to hear, `say`), the answer and the wrong answers. */
export interface CourseCheck {
	prompt: CourseTitle;
	say?: string;
	answer: CourseTitle;
	wrong: CourseTitle[];
}

/** The set-up choices a note can end with: the script (simplified or traditional), the reading notation. */
export type CourseChoice = 'script' | 'reading';

/** A sentence to build from its tiles, given in the right order; its readings as an example's. */
export interface CourseBuildItem {
	tiles: string[];
	reading: string;
	taiwan: string;
	bopomofo: string;
	translation: CourseTitle;
}

export type CourseLesson =
	| { id: string; kind: 'words'; words: string[] }
	| {
			id: string;
			kind: 'note';
			title: CourseTitle;
			choice: CourseChoice | null;
			pages: CoursePage[];
			checks: CourseCheck[];
	  }
	| { id: string; kind: 'build'; items: CourseBuildItem[] }
	| { id: string; kind: 'script'; characters: string[]; scripts: string[] }
	| {
			id: string;
			kind: 'grammar';
			point: string;
			available: boolean;
			/** The same lesson in other explanation languages (the course's grammarLanguages), by language code. */
			in?: Record<string, { point: string; available: boolean }>;
			/** The language the named lesson is explained in, when it is installed and its pack is not explained in English. */
			explained?: string;
	  }
	| { id: string; kind: 'practice' | 'listening' | 'speaking' | 'reading' };

export interface CourseText {
	title: string;
	/** The title with stress marks (U+0301), in a language that writes its stress in the word (#725). */
	titleReading?: string;
	body: string;
	/** The body with stress marks, as `titleReading`. */
	reading?: string;
	translation?: CourseTitle;
}

export interface CourseUnit {
	id: string;
	title: CourseTitle;
	topics: string[];
	grammar: string[];
	characters: string[];
	scripts: string[];
	text: CourseText | null;
	focus: 'listening' | 'speaking' | null;
	/** A unit test closes the unit. */
	test: boolean;
	/** The reading notation the unit is for (shown only to a learner who sees it); null: every learner. */
	for: 'pinyin' | 'bopomofo' | null;
	words: CourseWord[];
	lessons: CourseLesson[];
}

export interface CourseSection {
	id: string;
	/** The 1-based level position in the course's level scheme; null for a start section without words. */
	level: number | null;
	levelName: string | null;
	title: CourseTitle;
	/** A section exam closes the section. */
	exam: boolean;
	units: CourseUnit[];
}

export interface Checkpoint {
	questions: number;
	passPercent?: number;
}

export interface Course {
	id: string;
	name: string;
	version: string;
	license: string;
	attribution: string;
	notice: string;
	/** Identifies the filled content; the route's ETag. */
	fill: string;
	language: string;
	title: CourseTitle;
	source: { kind: 'levels' | 'frequency' | 'listed' | 'none'; pack: string | null };
	checkpoints: {
		lesson: Checkpoint;
		unit: Checkpoint & { passPercent: number };
		section: Checkpoint & { passPercent: number };
	};
	sections: CourseSection[];
	unplaced: { key: string; form: string; reading: string; level: number; reason: string }[];
	counts: { candidates: number; placed: number; byTopic: number; unplaced: number };
}

type Obj = Record<string, unknown>;
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v);
const isStr = (v: unknown): v is string => typeof v === 'string';
// A member a server before contract 178 does not send (a word's or a line's Taiwan reading, a word's bopomofo).
const isOptStr = (v: unknown): v is string | undefined => v === undefined || typeof v === 'string';
const isInt = (v: unknown): v is number => typeof v === 'number' && Number.isInteger(v);
const isStrs = (v: unknown): v is string[] => Array.isArray(v) && v.every(isStr);
const isTitle = (v: unknown): v is CourseTitle => isObj(v) && isStr(v.en) && Object.values(v).every(isStr);
// A translation of a line or a text in the course's language: a title, but an English course's has no English (contract
// 322), only other languages: at least one.
const isTranslation = (v: unknown): v is CourseTitle =>
	isObj(v) && Object.keys(v).length > 0 && Object.values(v).every(isStr);
// A word's own meaning (contract 295): a title whose texts are never empty, as the server checks them.
const isMeaning = (v: unknown): v is CourseTitle => isTitle(v) && Object.values(v).every((t) => t !== '');

class Malformed extends Error {}
function need(ok: boolean): asserts ok {
	if (!ok) throw new Malformed();
}

function decodeWord(v: unknown): CourseWord {
	need(
		isObj(v) &&
			isStr(v.key) &&
			isStr(v.form) &&
			isStr(v.reading) &&
			isOptStr(v.taiwan) &&
			isOptStr(v.bopomofo) &&
			isInt(v.entryId) &&
			(v.rank === null || isInt(v.rank)) &&
			isStrs(v.topics) &&
			(v.meaning === undefined || isMeaning(v.meaning)) &&
			(v.pin === undefined || (isStr(v.pin) && v.pin !== ''))
	);
	return {
		key: v.key,
		form: v.form,
		reading: v.reading,
		taiwan: v.taiwan ?? '',
		bopomofo: v.bopomofo ?? '',
		entryId: v.entryId,
		rank: v.rank as number | null,
		topics: [...v.topics],
		...(v.pin === undefined ? {} : { pin: v.pin as string }),
		...(v.meaning === undefined ? {} : { meaning: { ...v.meaning } })
	};
}

/** decodeLesson reads one lesson; null for a kind this client does not know (a later server's), which it skips. */
function decodeLesson(v: unknown): CourseLesson | null {
	need(isObj(v) && isStr(v.id) && isStr(v.kind));
	switch (v.kind) {
		case 'words':
			need(isStrs(v.words));
			return { id: v.id, kind: 'words', words: [...v.words] };
		case 'script':
			need(isStrs(v.characters) && isStrs(v.scripts));
			return { id: v.id, kind: 'script', characters: [...v.characters], scripts: [...v.scripts] };
		case 'grammar': {
			need(
				isStr(v.point) &&
					typeof v.available === 'boolean' &&
					(v.in === undefined || isObj(v.in)) &&
					(v.explained === undefined || isStr(v.explained))
			);
			const lesson: Extract<CourseLesson, { kind: 'grammar' }> = {
				id: v.id,
				kind: 'grammar',
				point: v.point,
				available: v.available
			};
			if (v.in !== undefined) {
				const by: Record<string, { point: string; available: boolean }> = {};
				for (const [language, alt] of Object.entries(v.in as Record<string, unknown>)) {
					need(isObj(alt) && isStr(alt.point) && typeof alt.available === 'boolean');
					by[language] = { point: alt.point, available: alt.available };
				}
				lesson.in = by;
			}
			if (v.explained !== undefined) lesson.explained = v.explained;
			return lesson;
		}
		case 'note': {
			need(isTitle(v.title) && Array.isArray(v.pages) && Array.isArray(v.checks));
			// A choice this client does not know: the note without it.
			const choice = v.choice === 'script' || v.choice === 'reading' ? v.choice : null;
			need(v.choice === null || isStr(v.choice));
			return {
				id: v.id,
				kind: 'note',
				title: { ...v.title },
				choice,
				pages: v.pages.map(decodePage),
				checks: v.checks.map(decodeCheck)
			};
		}
		case 'build':
			need(Array.isArray(v.items));
			return { id: v.id, kind: 'build', items: v.items.map(decodeBuild) };
		case 'practice':
		case 'listening':
		case 'speaking':
		case 'reading':
			return { id: v.id, kind: v.kind };
	}
	return null;
}

function decodeExample(v: unknown): CourseExample {
	need(
		isObj(v) &&
			isStr(v.text) &&
			isStr(v.reading) &&
			isOptStr(v.taiwan) &&
			isStr(v.bopomofo) &&
			isTranslation(v.translation)
	);
	return {
		text: v.text,
		reading: v.reading,
		taiwan: v.taiwan ?? '',
		bopomofo: v.bopomofo,
		translation: { ...v.translation }
	};
}

function decodePage(v: unknown): CoursePage {
	need(isObj(v) && isTitle(v.body) && Array.isArray(v.examples) && typeof v.asWritten === 'boolean');
	return { body: { ...v.body }, examples: v.examples.map(decodeExample), asWritten: v.asWritten };
}

function decodeCheck(v: unknown): CourseCheck {
	need(isObj(v) && isTitle(v.prompt) && isTitle(v.answer) && Array.isArray(v.wrong) && v.wrong.every(isTitle));
	need(v.say === undefined || isStr(v.say));
	const c: CourseCheck = {
		prompt: { ...v.prompt },
		answer: { ...v.answer },
		wrong: (v.wrong as CourseTitle[]).map((w) => ({ ...w }))
	};
	if (isStr(v.say)) c.say = v.say;
	return c;
}

function decodeBuild(v: unknown): CourseBuildItem {
	need(
		isObj(v) &&
			isStrs(v.tiles) &&
			isStr(v.reading) &&
			isOptStr(v.taiwan) &&
			isStr(v.bopomofo) &&
			isTranslation(v.translation)
	);
	return {
		tiles: [...v.tiles],
		reading: v.reading,
		taiwan: v.taiwan ?? '',
		bopomofo: v.bopomofo,
		translation: { ...v.translation }
	};
}

function decodeText(v: unknown): CourseText | null {
	if (v === null) return null;
	need(
		isObj(v) &&
			isStr(v.title) &&
			isStr(v.body) &&
			(v.translation === undefined || isTranslation(v.translation)) &&
			(v.reading === undefined || isStr(v.reading)) &&
			(v.titleReading === undefined || isStr(v.titleReading))
	);
	const t: CourseText = { title: v.title, body: v.body };
	if (v.titleReading !== undefined) t.titleReading = v.titleReading as string;
	if (v.reading !== undefined) t.reading = v.reading as string;
	if (v.translation !== undefined) t.translation = { ...(v.translation as CourseTitle) };
	return t;
}

function decodeUnit(v: unknown): CourseUnit {
	need(
		isObj(v) &&
			isStr(v.id) &&
			isTitle(v.title) &&
			isStrs(v.topics) &&
			isStrs(v.grammar) &&
			isStrs(v.characters) &&
			isStrs(v.scripts)
	);
	need(v.focus === null || v.focus === 'listening' || v.focus === 'speaking');
	// `for` is a later member: a server before it sends none. None, or a notation this client does not know: every learner.
	need(v.for === undefined || v.for === null || isStr(v.for));
	need(typeof v.test === 'boolean' && Array.isArray(v.words) && Array.isArray(v.lessons));
	const lessons: CourseLesson[] = [];
	for (const l of v.lessons) {
		const lesson = decodeLesson(l);
		if (lesson !== null) lessons.push(lesson);
	}
	return {
		id: v.id,
		title: { ...v.title },
		topics: [...v.topics],
		grammar: [...v.grammar],
		characters: [...v.characters],
		scripts: [...v.scripts],
		text: decodeText(v.text),
		focus: v.focus as CourseUnit['focus'],
		test: v.test,
		for:
			v.for === 'pinyin' || v.for === 'bopomofo' || v.for === undefined || v.for === null
				? (v.for ?? null)
				: null,
		words: v.words.map(decodeWord),
		lessons
	};
}

function decodeSection(v: unknown): CourseSection {
	need(
		isObj(v) && isStr(v.id) && (v.level === null || isInt(v.level)) && (v.levelName === null || isStr(v.levelName))
	);
	need(isTitle(v.title) && typeof v.exam === 'boolean' && Array.isArray(v.units));
	return {
		id: v.id,
		level: v.level as number | null,
		levelName: v.levelName as string | null,
		title: { ...v.title },
		exam: v.exam,
		units: v.units.map(decodeUnit)
	};
}

function decodeCheckpoint(v: unknown, marked: boolean): Checkpoint {
	need(isObj(v) && isInt(v.questions) && (marked ? isInt(v.passPercent) : v.passPercent === undefined));
	return marked ? { questions: v.questions, passPercent: v.passPercent as number } : { questions: v.questions };
}

/** decodeCourse reads GET /api/courses/{id}; null when the body is not a filled course. */
export function decodeCourse(body: unknown): Course | null {
	try {
		const b = body;
		need(isObj(b));
		for (const k of ['id', 'name', 'version', 'license', 'attribution', 'notice', 'fill', 'language'] as const)
			need(isStr(b[k]));
		need(
			isTitle(b.title) &&
				isObj(b.source) &&
				isObj(b.checkpoints) &&
				isObj(b.counts) &&
				Array.isArray(b.sections) &&
				Array.isArray(b.unplaced)
		);
		const src = b.source;
		need(
			(src.kind === 'levels' || src.kind === 'frequency' || src.kind === 'listed' || src.kind === 'none') &&
				(src.pack === null || isStr(src.pack))
		);
		const cp = b.checkpoints;
		const counts = b.counts;
		for (const k of ['candidates', 'placed', 'byTopic', 'unplaced'] as const) need(isInt(counts[k]));
		const unplaced = b.unplaced.map((u) => {
			need(isObj(u) && isStr(u.key) && isStr(u.form) && isStr(u.reading) && isInt(u.level) && isStr(u.reason));
			return { key: u.key, form: u.form, reading: u.reading, level: u.level, reason: u.reason };
		});
		return {
			id: b.id as string,
			name: b.name as string,
			version: b.version as string,
			license: b.license as string,
			attribution: b.attribution as string,
			notice: b.notice as string,
			fill: b.fill as string,
			language: b.language as string,
			title: { ...b.title },
			source: { kind: src.kind, pack: src.pack as string | null },
			checkpoints: {
				lesson: decodeCheckpoint(cp.lesson, false),
				unit: decodeCheckpoint(cp.unit, true) as Checkpoint & { passPercent: number },
				section: decodeCheckpoint(cp.section, true) as Checkpoint & { passPercent: number }
			},
			sections: b.sections.map(decodeSection),
			unplaced,
			counts: {
				candidates: counts.candidates as number,
				placed: counts.placed as number,
				byTopic: counts.byTopic as number,
				unplaced: counts.unplaced as number
			}
		};
	} catch (e) {
		if (e instanceof Malformed) return null;
		throw e;
	}
}

/** decodeCourseList reads GET /api/courses, skipping a malformed entry. */
export function decodeCourseList(body: unknown): CourseInfo[] {
	if (!isObj(body) || !Array.isArray(body.courses)) return [];
	const out: CourseInfo[] = [];
	for (const c of body.courses) {
		if (!isObj(c) || !isTitle(c.title)) continue;
		const { id, name, version, language, license, attribution, notice } = c;
		if (![id, name, version, language, license, attribution, notice].every(isStr)) continue;
		// A kind this client does not know (a later server's) is shown as a specialised course.
		const kind = c.kind === 'base' || c.kind === undefined ? 'base' : 'special';
		const about = isTitle(c.about) ? { ...c.about } : {};
		const mark = isStr(c.mark) ? c.mark : '';
		out.push({
			id,
			name,
			version,
			language,
			license,
			attribution,
			notice,
			title: { ...c.title },
			kind,
			about,
			mark
		} as CourseInfo);
	}
	return out;
}

/** courses lists the installed courses, of one language when given. */
export async function courses(language?: string): Promise<CourseInfo[]> {
	const q = language ? `?${new URLSearchParams({ language })}` : '';
	return decodeCourseList(await api<unknown>(`/api/courses${q}`));
}

/** course loads one filled course; null when the server sent something that is not one. */
export async function course(id: string): Promise<Course | null> {
	return decodeCourse(await api<unknown>(`/api/courses/${encodeURIComponent(id)}`));
}
