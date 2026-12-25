// An exam pack as the practice exams use it (#659, docs/contracts/exam-packs/README.md): the routes' answers read
// leniently into one shape, where a single question is an item with one question and no text.

export const SECTIONS = ['vocab', 'grammar', 'reading', 'writing'] as const;
export type Section = (typeof SECTIONS)[number];

/**
 * How a report scores an exam of the paper: as the JLPT (two parts on 0–60), as the HSK (sections on 0–100), as a CEFR
 * exam (vocabulary, grammar and reading, each on 0–100) or as the TOPIK (reading on 0–100, read as the TOPIK level
 * reached).
 */
export type Scoring = 'jlpt' | 'hsk' | 'cefr' | 'topik';

/** scoringOf reads a pack's or an event's scoring: an absent or unknown one is the JLPT's. */
export const scoringOf = (v: unknown): Scoring => (v === 'hsk' || v === 'cefr' || v === 'topik' ? v : 'jlpt');

/** What a question tests: a dictionary word or a grammar lesson ("ja-grammar:n1-…"). */
export interface ExamTests {
	word?: { form: string; reading?: string };
	grammar?: string;
}

export interface ExamQuestion {
	id: string;
	/** The stem; empty for a text-grammar blank. Notation: `__x__` underline, `（\u3000）` gap (an ideographic space), `＿★＿` the starred blank, `（yě）` the pinyin of a character to write. */
	stem: string;
	/** The choices (a bank item's questions: the bank); none for a typed answer. */
	choices: string[];
	/** The right choice's index; -1 for a typed answer. */
	answer: number;
	/** A typed answer's accepted answers (write-character); then there are no choices. */
	accept?: string[];
	/** A sentence-order question's parts in their right order. */
	order?: number[];
	/** Per language, `en` always there. */
	explanation: Record<string, string>;
	tests?: ExamTests;
}

export interface ExamText {
	label?: string;
	text: string;
}

/**
 * One unit an exam draws: a single question (no texts), a text (or several) with its questions, or a bank of options
 * with the questions that each choose one of them (`bank`; each question's choices are the bank).
 */
export interface ExamItem {
	id: string;
	section: Section;
	type: string;
	texts: ExamText[];
	bank?: string[];
	questions: ExamQuestion[];
}

/** An answer: the chosen choice's index, or a typed answer. */
export type ExamAnswer = number | string;

/** isTyped: the question takes a typed answer. */
export const isTyped = (q: Pick<ExamQuestion, 'accept'>): boolean => q.accept !== undefined;

/** isRightAnswer: the answer is right (a typed one: one of the accepted answers, spaces around it ignored). */
export function isRightAnswer(q: ExamQuestion, a: ExamAnswer | undefined): boolean {
	if (a === undefined) return false;
	if (q.accept !== undefined) return typeof a === 'string' && q.accept.includes(a.trim());
	return a === q.answer;
}

/** isAnswer: a reader keeps an answer the question can take (a choice's index, or text for a typed one). */
export function isAnswer(q: ExamQuestion, a: unknown): a is ExamAnswer {
	if (q.accept !== undefined) return typeof a === 'string';
	return typeof a === 'number' && Number.isInteger(a) && a >= 0 && a < q.choices.length;
}

export interface ExamPaperType {
	type: string;
	section: Section;
	/** Items a full exam draws, and a short one. */
	items: number;
	short: number;
	instruction: Record<string, string>;
	/** Items the pack holds of the type. */
	available: number;
}

export interface ExamPackInfo {
	packId: string;
	name: string;
	version: string;
	language: string;
	level: string;
	license: string;
	attribution: string;
	notice: string;
	minutes: number;
	shortMinutes: number;
	scoring: Scoring;
	types: ExamPaperType[];
}

export interface ExamPack extends ExamPackInfo {
	items: ExamItem[];
}

function isRecord(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}
const str = (v: unknown): string => (typeof v === 'string' ? v : '');
const int = (v: unknown): number => (typeof v === 'number' && Number.isInteger(v) ? v : 0);

function texts(v: unknown): Record<string, string> {
	if (!isRecord(v)) return {};
	const out: Record<string, string> = {};
	for (const [k, x] of Object.entries(v)) if (typeof x === 'string' && x !== '') out[k] = x;
	return out;
}

export function isSection(v: unknown): v is Section {
	return typeof v === 'string' && (SECTIONS as readonly string[]).includes(v);
}

function parseTests(v: unknown): ExamTests | undefined {
	if (!isRecord(v)) return undefined;
	if (isRecord(v.word) && str(v.word.form) !== '') {
		const reading = str(v.word.reading);
		return { word: reading === '' ? { form: str(v.word.form) } : { form: str(v.word.form), reading } };
	}
	if (str(v.grammar) !== '') return { grammar: str(v.grammar) };
	return undefined;
}

/**
 * parseQuestion reads one question; null unless it has three or four choices (a bank item's question: the bank's, 3
 * to 7) and the right one's index, or (a typed answer) a list of accepted answers and no choices.
 */
export function parseQuestion(v: unknown, bank?: readonly string[]): ExamQuestion | null {
	if (!isRecord(v) || str(v.id) === '') return null;
	if (bank === undefined && Array.isArray(v.accept)) {
		const accept = v.accept.filter((a): a is string => typeof a === 'string' && a !== '');
		if (accept.length === 0) return null;
		const q: ExamQuestion = {
			id: str(v.id),
			stem: str(v.stem),
			choices: [],
			answer: -1,
			accept,
			explanation: texts(v.explanation)
		};
		const tests = parseTests(v.tests);
		if (tests !== undefined) q.tests = tests;
		return q;
	}
	const choices = bank !== undefined ? [...bank] : Array.isArray(v.choices) ? v.choices.map(str) : [];
	if (bank === undefined ? choices.length < 3 || choices.length > 4 : choices.length < 3 || choices.length > 7)
		return null;
	const answer = v.answer;
	if (typeof answer !== 'number' || !Number.isInteger(answer) || answer < 0 || answer >= choices.length) return null;
	const q: ExamQuestion = { id: str(v.id), stem: str(v.stem), choices, answer, explanation: texts(v.explanation) };
	if (Array.isArray(v.order) && v.order.length === 4 && v.order.every((n) => Number.isInteger(n))) {
		q.order = v.order as number[];
	}
	const tests = parseTests(v.tests);
	if (tests !== undefined) q.tests = tests;
	return q;
}

/**
 * parseItem reads an item as the pack writes it (a single question's fields at the top, `passage` and `questions`,
 * or `bank` and `questions`) or as an exam event keeps it (`texts`, `bank` and `questions`); null when it holds no
 * readable question.
 */
export function parseItem(v: unknown): ExamItem | null {
	if (!isRecord(v) || str(v.id) === '' || !isSection(v.section) || str(v.type) === '') return null;
	const rawTexts = Array.isArray(v.texts)
		? v.texts
		: isRecord(v.passage) && Array.isArray(v.passage.texts)
			? v.passage.texts
			: [];
	const itemTexts: ExamText[] = rawTexts
		.filter(isRecord)
		.map((t) => (str(t.label) === '' ? { text: str(t.text) } : { label: str(t.label), text: str(t.text) }));
	const bank = Array.isArray(v.bank) ? v.bank.map(str) : undefined;
	const questions = Array.isArray(v.questions)
		? v.questions.map((q) => parseQuestion(q, bank)).filter((q): q is ExamQuestion => q !== null)
		: [parseQuestion(v)].filter((q): q is ExamQuestion => q !== null);
	if (questions.length === 0) return null;
	const item: ExamItem = { id: str(v.id), section: v.section, type: str(v.type), texts: itemTexts, questions };
	if (bank !== undefined) item.bank = bank;
	return item;
}

/** parsePackInfo reads one pack of GET /api/exam-packs; null without an id or a paper. */
export function parsePackInfo(v: unknown): ExamPackInfo | null {
	if (!isRecord(v) || str(v.packId) === '' || !Array.isArray(v.types)) return null;
	const types: ExamPaperType[] = v.types.filter(isRecord).flatMap((t) =>
		isSection(t.section) && str(t.type) !== ''
			? [
					{
						type: str(t.type),
						section: t.section,
						items: int(t.items),
						short: int(t.short),
						instruction: texts(t.instruction),
						available: int(t.available)
					}
				]
			: []
	);
	if (types.length === 0 || int(v.minutes) <= 0) return null;
	return {
		packId: str(v.packId),
		name: str(v.name),
		version: str(v.version),
		language: str(v.language),
		level: str(v.level),
		license: str(v.license),
		attribution: str(v.attribution),
		notice: str(v.notice),
		minutes: int(v.minutes),
		shortMinutes: int(v.shortMinutes) || int(v.minutes),
		scoring: scoringOf(v.scoring),
		types
	};
}

/** parsePack reads GET /api/exam-packs/{id}; null when it is not a readable pack. */
export function parsePack(v: unknown): ExamPack | null {
	const info = parsePackInfo(v);
	if (info === null || !isRecord(v) || !Array.isArray(v.items)) return null;
	return { ...info, items: v.items.map(parseItem).filter((it): it is ExamItem => it !== null) };
}

/** The questions of a pack's paper in a section, or in every section. */
export function sectionsOf(types: readonly ExamPaperType[]): Section[] {
	return SECTIONS.filter((s) => types.some((t) => t.section === s));
}
