import { describe, expect, it } from 'vitest';
import type { ExamRecord } from './exam';
import type { ExamItem, ExamQuestion, ExamTests, Section } from './pack';
import {
	byType,
	explanationOf,
	missedGrammar,
	missedQuestions,
	missedWords,
	jlptPass,
	PASS_BOTH,
	scaled,
	scoreExam
} from './report';

const q = (id: string, tests?: ExamTests): ExamQuestion => ({
	id,
	stem: id,
	choices: ['a', 'b', 'c', 'd'],
	answer: 1,
	explanation: { en: '' },
	...(tests ? { tests } : {})
});
const item = (id: string, section: Section, type: string, questions: ExamQuestion[]): ExamItem => ({
	id,
	section,
	type,
	texts: [],
	questions
});

/** n questions of a section, the first `right` answered right. */
function section(section: Section, type: string, n: number, right: number) {
	const items = Array.from({ length: n }, (_, i) => item(`${section}${i}`, section, type, [q(`${section}${i}`)]));
	const answers = Object.fromEntries(items.slice(0, right).map((it) => [it.id, 1]));
	return { items, answers };
}

function rec(...parts: ReturnType<typeof section>[]): ExamRecord {
	return {
		id: 'R',
		ts: '2026-12-23T09:00:00Z',
		pack: 'ja-exam-n1',
		version: '1',
		level: 'n1',
		scoring: 'jlpt',
		mode: 'full',
		minutes: 110,
		seconds: 100,
		items: parts.flatMap((p) => p.items),
		answers: Object.assign({}, ...parts.map((p) => p.answers))
	};
}

describe('scoreExam', () => {
	it('scales each part to 60', () => {
		expect(scaled({ right: 0, total: 0 })).toBe(0);
		expect(scaled({ right: 1, total: 3 })).toBe(20);
		expect(scaled({ right: 10, total: 10 })).toBe(60);
	});

	it('passes with both parts at 67 of 120 and each part at 19 or more', () => {
		// knowledge 12/20 = 36, reading 11/20 = 33 → 69
		const s = scoreExam(
			rec(
				section('vocab', 'kanjiReading', 10, 6),
				section('grammar', 'grammarForm', 10, 6),
				section('reading', 'shortText', 20, 11)
			)
		);
		expect(s).toMatchObject({
			total: 69,
			max: 120,
			passMark: PASS_BOTH,
			passed: true,
			partOnly: false,
			right: 23,
			questions: 40
		});
		expect(s.knowledge).toEqual({ right: 12, total: 20, scaled: 36 });
		expect(s.sections.grammar).toEqual({ right: 6, total: 10 });
	});

	it('fails over the pass mark when one part is under its minimum', () => {
		// knowledge 20/20 = 60, reading 6/20 = 18 → 78, but reading < 19
		const s = scoreExam(rec(section('vocab', 'kanjiReading', 20, 20), section('reading', 'shortText', 20, 6)));
		expect(s.total).toBe(78);
		expect(s.passed).toBe(false);
	});

	it('scores one part out of 60 with a pass mark of 34', () => {
		const pass = scoreExam(rec(section('reading', 'shortText', 10, 6)));
		expect(pass).toMatchObject({ total: 36, max: 60, passMark: 34, passed: true, partOnly: true });
		expect(scoreExam(rec(section('reading', 'shortText', 10, 5))).passed).toBe(false);
	});
});

describe('scoreExam per JLPT level', () => {
	const at = (level: string, mode: ExamRecord['mode'], ...parts: ReturnType<typeof section>[]): ExamRecord => ({
		...rec(...parts),
		level,
		mode
	});

	it("scales each level's pass mark of 180 to the 120 points taken, rounded up", () => {
		expect(jlptPass('n1')).toEqual({ both: 67, one: 34, combined: false });
		expect(jlptPass('n2')).toEqual({ both: 60, one: 30, combined: false });
		expect(jlptPass('n3')).toEqual({ both: 64, one: 32, combined: false });
		expect(jlptPass('n4')).toEqual({ both: 60, one: 30, combined: true });
		expect(jlptPass('n5')).toEqual({ both: 54, one: 27, combined: true });
		expect(jlptPass('hsk3')).toEqual(jlptPass('n1'));
	});

	it('passes N2 at 60 of 120 with each part at 19 or more', () => {
		// knowledge 10/20 = 30, reading 10/20 = 30 → 60
		const s = scoreExam(
			at('n2', 'full', section('vocab', 'context', 20, 10), section('reading', 'shortText', 20, 10))
		);
		expect(s).toMatchObject({ total: 60, max: 120, passMark: 60, passed: true, combined: false });
	});

	it('scores N4 and N5 as one section out of 120, every question alike', () => {
		// 13 of 20 vocabulary and 2 of 10 reading: 15/30 × 120 = 60
		const s = scoreExam(
			at('n4', 'full', section('vocab', 'context', 20, 13), section('reading', 'shortText', 10, 2))
		);
		expect(s).toMatchObject({ total: 60, max: 120, passMark: 60, passed: true, partOnly: false, combined: true });
		// N5 passes at 54: 13/30 × 120 = 52 is under it
		const low = scoreExam(
			at('n5', 'full', section('vocab', 'context', 20, 11), section('reading', 'shortText', 10, 2))
		);
		expect(low).toMatchObject({ total: 52, passMark: 54, passed: false, combined: true });
	});

	it('scores a one-part N5 exam on the same 120 scale', () => {
		const s = scoreExam(at('n5', 'part', section('vocab', 'context', 10, 5)));
		expect(s).toMatchObject({ total: 60, max: 120, passMark: 54, passed: true, partOnly: true, combined: true });
	});
});

describe('the missed questions', () => {
	const r: ExamRecord = {
		...rec(),
		items: [
			item('v1', 'vocab', 'kanjiReading', [q('v1', { word: { form: '語彙', reading: 'ごい' } })]),
			item('v2', 'vocab', 'context', [q('v2', { word: { form: '語彙', reading: 'ごい' } })]),
			item('g1', 'grammar', 'grammarForm', [q('g1', { grammar: 'ja-grammar:a' })]),
			item('t1', 'grammar', 'textGrammar', [
				q('t1-1', { grammar: 'ja-grammar:b' }),
				q('t1-2', { grammar: 'ja-grammar:b' })
			]),
			item('v3', 'vocab', 'kanjiReading', [q('v3', { word: { form: '字' } })])
		],
		answers: { v1: 0, v2: 1, g1: 2, 't1-1': 3, v3: 1 }
	};

	it('lists them in exam order with their number and the choice made', () => {
		expect(missedQuestions(r).map((m) => [m.q.id, m.n, m.chosen])).toEqual([
			['v1', 1, 0],
			['g1', 3, 2],
			['t1-1', 4, 3],
			['t1-2', 5, null]
		]);
	});

	it('names each tested word once and the grammar lessons, most missed first', () => {
		expect(missedWords(r)).toEqual([{ form: '語彙', reading: 'ごい' }]);
		expect(missedGrammar(r)).toEqual([
			{ lesson: 'ja-grammar:b', missed: 2 },
			{ lesson: 'ja-grammar:a', missed: 1 }
		]);
	});

	it('counts the results by question type in exam order', () => {
		expect(byType(r)).toEqual([
			{ type: 'kanjiReading', section: 'vocab', right: 1, total: 2 },
			{ type: 'context', section: 'vocab', right: 1, total: 1 },
			{ type: 'grammarForm', section: 'grammar', right: 0, total: 1 },
			{ type: 'textGrammar', section: 'grammar', right: 0, total: 2 }
		]);
	});
});

describe("a question's explanation", () => {
	const kept = (explanation: Record<string, string>): ExamQuestion => ({ ...q('a'), explanation });

	it("is the event's in the interface language, else the pack's, else the English one", () => {
		const pack = kept({ en: 'pack en', ja: 'pack ja' });
		expect(explanationOf(kept({ en: 'en', ja: 'ja' }), pack, 'ja')).toBe('ja');
		expect(explanationOf(kept({ en: 'en' }), pack, 'ja')).toBe('pack ja');
		expect(explanationOf(kept({ en: 'en' }), pack, 'de')).toBe('en');
		expect(explanationOf(kept({}), pack, 'de')).toBe('pack en');
		expect(explanationOf(kept({}), undefined, 'de')).toBe('');
	});

	it('is never one of a question the pack has changed since', () => {
		const pack = kept({ en: 'pack en' });
		expect(explanationOf(kept({}), { ...pack, stem: 'other' }, 'en')).toBe('');
		expect(explanationOf(kept({}), { ...pack, answer: 2 }, 'en')).toBe('');
		expect(explanationOf(kept({}), { ...pack, choices: ['a', 'b', 'd', 'c'] }, 'en')).toBe('');
	});
});
