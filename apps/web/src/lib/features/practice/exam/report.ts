// What a report shows of a handed-in exam (#659, docs/contracts/exam-packs/README.md, "Scores"): the scored parts
// (as on the JLPT: language knowledge = vocabulary and grammar, and reading, each scaled to 0–60, or at N4 and N5
// both together as one section scaled to 0–120; as on the HSK: reading and writing, each scaled to 0–100; as on common
// CEFR exams: vocabulary, grammar and reading, each scaled to 0–100; as on the TOPIK: reading on 0–100 and the level
// it reaches), an estimate of passing, the results by question type, the missed
// questions and what they tested.

import { questionsOf, type ExamRecord } from './exam';
import { isRightAnswer, type ExamAnswer, type ExamItem, type ExamQuestion, type ExamTests, type Section } from './pack';

export interface Tally {
	right: number;
	total: number;
}

/** A section's score on an HSK or CEFR paper: right out of total on the 0–100 scale. */
export interface HskPart extends Tally {
	section: Section;
	scaled: number;
}

export interface ExamScore {
	scoring: ExamRecord['scoring'];
	/** HSK and CEFR scoring: the sections taken, in exam order, each 0–100; TOPIK scoring: reading, 0–100 (empty for the JLPT). */
	hskParts: HskPart[];
	/** TOPIK scoring: the level's marks on the 0–100 reading scale, lowest first (else empty). */
	topikMarks: readonly TopikMark[];
	/** TOPIK scoring: the highest level whose mark the score reaches, or null (also for other scorings). */
	topikLevel: number | null;
	knowledge: Tally & { scaled: number };
	reading: Tally & { scaled: number };
	sections: Record<Section, Tally>;
	/** The scaled score and its maximum (JLPT: 120 with both parts, 60 with one, 120 at N4/N5; HSK and CEFR: 100 per section taken). */
	total: number;
	max: number;
	/** The pass mark on that scale, and whether the exam reaches it (JLPT, both parts: each needs PART_MINIMUM too). */
	passMark: number;
	passed: boolean;
	/** JLPT: one of the two parts (language knowledge, reading) had no questions; HSK and CEFR: a one-part exam. */
	partOnly: boolean;
	/** JLPT N4 and N5: language knowledge and reading are scored as one section out of 120. */
	combined: boolean;
	right: number;
	questions: number;
}

/**
 * The JLPT's pass mark out of 180 per level, and whether language knowledge and reading are one scored section (N4,
 * N5: 0–120) or two (N1–N3: 0–60 each, at least 19 each). Listening (0–60) is not part of practice exams, so a pass
 * mark is the real one scaled to the 120 points taken, rounded up. The real N4/N5 section minimum (38 of 120) is left
 * out: the scaled pass mark (54 or more) is always above it. An unknown level counts as N1.
 */
const JLPT_LEVELS: Readonly<Record<string, { pass: number; combined: boolean }>> = {
	n1: { pass: 100, combined: false },
	n2: { pass: 90, combined: false },
	n3: { pass: 95, combined: false },
	n4: { pass: 90, combined: true },
	n5: { pass: 80, combined: true }
};
export const PART_MINIMUM = 19;
export const PART_MAX = 60;
export const COMBINED_MAX = 120;

/**
 * jlptPass: the level's pass mark out of 120 (both parts, or the combined section) and for a one-part exam: half of
 * it, rounded up, out of 60 at N1–N3; at N4/N5 a part is scored on the same 120 scale, so the same mark.
 */
export function jlptPass(level: string): { both: number; one: number; combined: boolean } {
	const rule = JLPT_LEVELS[level] ?? JLPT_LEVELS.n1;
	const both = Math.ceil((rule.pass * 2 * PART_MAX) / 180);
	return { both, one: rule.combined ? both : Math.ceil(both / 2), combined: rule.combined };
}

/** JLPT N1: 100 of 180 to pass, at least 19 of 60 in each part; without listening, 100/180 of 120 rounds up to 67. */
export const PASS_BOTH = jlptPass('n1').both;
export const PASS_ONE = jlptPass('n1').one;

/**
 * HSK and CEFR: each section is out of 100; the pass mark is 60% of the sections taken (180 of 300, 120 of 200). Common
 * CEFR exams (Goethe, telc, ÖSD) pass a part at 60 of 100 too.
 */
export const HSK_PART_MAX = 100;
export const HSK_PASS_SHARE = 0.6;

/** A TOPIK level and the reading score (0–100) it takes. */
export interface TopikMark {
	level: number;
	mark: number;
}

/**
 * The TOPIK's level marks, by paper: TOPIK I (listening and reading, 200 points) gives level 1 from 80 and level 2
 * from 140; TOPIK II (listening, writing and reading, 300 points) level 3 from 120, 4 from 150, 5 from 190, 6 from
 * 230. Practice exams take reading alone (out of 100), so each mark is the real one scaled to it, rounded up. A level
 * other than topik1 reads as TOPIK II.
 */
export function topikMarks(level: string): readonly TopikMark[] {
	const [max, marks] =
		level === 'topik1'
			? [
					200,
					[
						[1, 80],
						[2, 140]
					]
				]
			: [
					300,
					[
						[3, 120],
						[4, 150],
						[5, 190],
						[6, 230]
					]
				];
	return marks.map(([l, m]) => ({ level: l, mark: Math.ceil((m * HSK_PART_MAX) / max) }));
}

const isRight = (r: ExamRecord, q: ExamQuestion) => isRightAnswer(q, r.answers[q.id]);

function tally(r: ExamRecord, keep: (item: ExamItem) => boolean): Tally {
	const qs = questionsOf(r.items).filter(({ item }) => keep(item));
	return { right: qs.filter(({ q }) => isRight(r, q)).length, total: qs.length };
}

/** scaled: right out of total on the 0–60 scale, rounded. */
export function scaled(t: Tally): number {
	return t.total === 0 ? 0 : Math.round((t.right / t.total) * PART_MAX);
}

/** scoreExam scores a handed-in exam. */
export function scoreExam(r: ExamRecord): ExamScore {
	const sections = {
		vocab: tally(r, (it) => it.section === 'vocab'),
		grammar: tally(r, (it) => it.section === 'grammar'),
		reading: tally(r, (it) => it.section === 'reading'),
		writing: tally(r, (it) => it.section === 'writing')
	};
	const k: Tally = {
		right: sections.vocab.right + sections.grammar.right,
		total: sections.vocab.total + sections.grammar.total
	};
	const knowledge = { ...k, scaled: scaled(k) };
	const reading = { ...sections.reading, scaled: scaled(sections.reading) };
	const right = knowledge.right + reading.right + sections.writing.right;
	const questions = knowledge.total + reading.total + sections.writing.total;
	if (r.scoring === 'hsk' || r.scoring === 'cefr') {
		// The sections with questions, in exam order: reading and writing on an HSK paper, vocabulary, grammar and
		// reading on a CEFR one (a paper holds no other sections).
		const hskParts = (['vocab', 'grammar', 'reading', 'writing'] as const)
			.filter((s) => sections[s].total > 0)
			.map((s) => ({
				section: s,
				...sections[s],
				scaled: Math.round((sections[s].right / sections[s].total) * HSK_PART_MAX)
			}));
		const max = hskParts.length * HSK_PART_MAX;
		const passMark = Math.ceil(max * HSK_PASS_SHARE);
		const total = hskParts.reduce((n, p) => n + p.scaled, 0);
		return {
			scoring: r.scoring,
			hskParts,
			topikMarks: [],
			topikLevel: null,
			knowledge,
			reading,
			sections,
			total,
			max,
			passMark,
			passed: max > 0 && total >= passMark,
			partOnly: r.mode === 'part',
			combined: false,
			right,
			questions
		};
	}
	if (r.scoring === 'topik') {
		// Reading alone, 0–100: the level reached is the highest whose scaled mark the score meets.
		const part = sections.reading;
		const hskParts =
			part.total > 0
				? [
						{
							section: 'reading' as const,
							...part,
							scaled: Math.round((part.right / part.total) * HSK_PART_MAX)
						}
					]
				: [];
		const total = hskParts[0]?.scaled ?? 0;
		const marks = topikMarks(r.level);
		const reached = marks.filter((m) => hskParts.length > 0 && total >= m.mark);
		return {
			scoring: 'topik',
			hskParts,
			topikMarks: marks,
			topikLevel: reached.length > 0 ? reached[reached.length - 1].level : null,
			knowledge,
			reading,
			sections,
			total,
			max: HSK_PART_MAX,
			passMark: marks[0].mark,
			passed: reached.length > 0,
			partOnly: false,
			combined: false,
			right,
			questions
		};
	}
	const pass = jlptPass(r.level);
	// A JLPT exam is part-only when it has no questions in one of the two parts, whatever its plan.
	const both = knowledge.total > 0 && reading.total > 0;
	if (pass.combined) {
		// One section: every question counts alike, right ÷ questions × 120; a one-part exam on the same scale.
		const all = knowledge.total + reading.total;
		const total = all === 0 ? 0 : Math.round(((knowledge.right + reading.right) / all) * COMBINED_MAX);
		return {
			scoring: 'jlpt',
			hskParts: [],
			topikMarks: [],
			topikLevel: null,
			knowledge,
			reading,
			sections,
			total,
			max: COMBINED_MAX,
			passMark: pass.both,
			passed: all > 0 && total >= pass.both,
			partOnly: !both,
			combined: true,
			right,
			questions
		};
	}
	const total = knowledge.scaled + reading.scaled;
	return {
		scoring: 'jlpt',
		hskParts: [],
		topikMarks: [],
		topikLevel: null,
		knowledge,
		reading,
		sections,
		total,
		max: both ? 2 * PART_MAX : PART_MAX,
		passMark: both ? pass.both : pass.one,
		passed: both
			? total >= pass.both && knowledge.scaled >= PART_MINIMUM && reading.scaled >= PART_MINIMUM
			: total >= pass.one,
		partOnly: !both,
		combined: false,
		right,
		questions
	};
}

/**
 * wholeExam: the exam took every scored part (JLPT: both parts; HSK and CEFR: a full or short exam; TOPIK: always), so
 * totals compare.
 */
export function wholeExam(_r: ExamRecord, s: ExamScore): boolean {
	return !s.partOnly;
}

/**
 * The types whose missed questions make no sense without their text in the report: the text holds the blanks the
 * questions fill, or the sentences and places (가)–(라), ㉠–㉣ the choices name.
 */
const PASSAGE_IN_REPORT: ReadonlySet<string> = new Set([
	'text-grammar',
	'cloze',
	'cloze-long',
	'passage-sentences',
	'sentence-sequence',
	'insert-sentence'
]);

export const passageInReport = (type: string): boolean => PASSAGE_IN_REPORT.has(type);

/** The results per question type, in the order the exam had them. */
export function byType(r: ExamRecord): { type: string; section: Section; right: number; total: number }[] {
	const out: { type: string; section: Section; right: number; total: number }[] = [];
	for (const { item, q } of questionsOf(r.items)) {
		let row = out.find((x) => x.type === item.type);
		if (row === undefined) {
			row = { type: item.type, section: item.section, right: 0, total: 0 };
			out.push(row);
		}
		row.total++;
		if (isRight(r, q)) row.right++;
	}
	return out;
}

export interface Missed {
	item: ExamItem;
	q: ExamQuestion;
	/** The number of the question in the exam, from 1. */
	n: number;
	/** The chosen choice (or the typed answer), or null for no answer. */
	chosen: ExamAnswer | null;
}

/** The questions answered wrong or not at all, in exam order. */
export function missedQuestions(r: ExamRecord): Missed[] {
	return questionsOf(r.items).flatMap(({ item, q }, i) =>
		isRight(r, q) ? [] : [{ item, q, n: i + 1, chosen: Object.hasOwn(r.answers, q.id) ? r.answers[q.id] : null }]
	);
}

/** The words the missed questions tested, once each (by form and reading), in exam order. */
export function missedWords(r: ExamRecord): NonNullable<ExamTests['word']>[] {
	const out: NonNullable<ExamTests['word']>[] = [];
	for (const { q } of missedQuestions(r)) {
		const w = q.tests?.word;
		if (w !== undefined && !out.some((x) => x.form === w.form && x.reading === w.reading)) out.push(w);
	}
	return out;
}

/** The grammar lessons the missed questions tested, with how many questions each missed, most first. */
export function missedGrammar(r: ExamRecord): { lesson: string; missed: number }[] {
	const out: { lesson: string; missed: number }[] = [];
	for (const { q } of missedQuestions(r)) {
		const g = q.tests?.grammar;
		if (g === undefined) continue;
		const row = out.find((x) => x.lesson === g);
		if (row === undefined) out.push({ lesson: g, missed: 1 });
		else row.missed++;
	}
	return out.sort((a, b) => b.missed - a.missed);
}

/**
 * explanationOf is a question's explanation in `language`, else in English: the exam's own copy first, then the
 * installed pack's (`installed`), because a full exam's event has no room for its explanations (examPayload). A
 * question the pack has changed since is not explained from it. Empty when neither has one.
 */
export function explanationOf(q: ExamQuestion, installed: ExamQuestion | undefined, language: string): string {
	const same =
		installed !== undefined &&
		installed.stem === q.stem &&
		installed.answer === q.answer &&
		installed.choices.length === q.choices.length &&
		installed.choices.every((c, i) => c === q.choices[i]);
	const pack = same ? installed.explanation : {};
	return q.explanation[language] || pack[language] || q.explanation.en || pack.en || '';
}

/** A grammar lesson a question tests, as the report links it: its pack, its id and, once known, its title. */
export interface LessonLink {
	pack: string;
	lesson: string;
	title?: string;
}

/**
 * lessonLinks: a resolver of a question's `tests.grammar` ref ("<pack>:<lessonId>") against the installed grammar packs
 * of the language. The named pack's lesson when that pack holds it; else the same lesson id in another installed pack (a
 * German exam names de-grammar-en, a learner may have de-grammar-hr instead, or an older de-grammar-en without it); else the ref as written, untitled.
 */
export function lessonLinks(
	packs: readonly { packId: string; lessons?: readonly { id: string; title: string }[] }[]
): (ref: string) => LessonLink {
	const titles = new Map<string, string>();
	const byLesson = new Map<string, LessonLink>();
	for (const p of packs) {
		for (const l of p.lessons ?? []) {
			titles.set(`${p.packId}:${l.id}`, l.title);
			if (!byLesson.has(l.id)) byLesson.set(l.id, { pack: p.packId, lesson: l.id, title: l.title });
		}
	}
	return (ref) => {
		const at = ref.indexOf(':');
		const pack = ref.slice(0, at);
		const lesson = ref.slice(at + 1);
		const title = titles.get(ref);
		if (title !== undefined) return { pack, lesson, title };
		return byLesson.get(lesson) ?? { pack, lesson };
	};
}
