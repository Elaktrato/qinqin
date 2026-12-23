import { describe, expect, it } from 'vitest';
import type { StudyEvent } from '#lib/events/index.ts';
import {
	drawExam,
	examEvent,
	examHistory,
	examNoteEvent,
	examPayload,
	MAX_EXAM_PAYLOAD,
	parseExamEvent,
	planCounts,
	planMinutes,
	planQuestions,
	seenItems,
	type ExamRecord
} from './exam';
import type { ExamItem, ExamPack, ExamQuestion, Section } from './pack';

const q = (id: string, answer = 0): ExamQuestion => ({
	id,
	stem: `stem ${id}`,
	choices: ['a', 'b', 'c', 'd'],
	answer,
	explanation: { en: 'why' }
});
const single = (id: string, section: Section, type: string): ExamItem => ({
	id,
	section,
	type,
	texts: [],
	questions: [q(id)]
});
const text = (id: string, n: number): ExamItem => ({
	id,
	section: 'reading',
	type: 'shortText',
	texts: [{ text: '本文' }],
	questions: Array.from({ length: n }, (_, i) => q(`${id}-${i + 1}`))
});

const pack: ExamPack = {
	packId: 'ja-exam-n1',
	name: 'N1',
	version: '1',
	language: 'ja',
	level: 'n1',
	scoring: 'jlpt',
	license: 'CC BY 4.0',
	attribution: '',
	notice: '',
	minutes: 110,
	shortMinutes: 30,
	types: [
		{ type: 'kanjiReading', section: 'vocab', items: 3, short: 1, instruction: {}, available: 4 },
		{ type: 'grammarForm', section: 'grammar', items: 2, short: 1, instruction: {}, available: 2 },
		{ type: 'shortText', section: 'reading', items: 1, short: 0, instruction: {}, available: 2 }
	],
	items: [
		single('k1', 'vocab', 'kanjiReading'),
		single('k2', 'vocab', 'kanjiReading'),
		single('k3', 'vocab', 'kanjiReading'),
		single('k4', 'vocab', 'kanjiReading'),
		single('g1', 'grammar', 'grammarForm'),
		single('g2', 'grammar', 'grammarForm'),
		text('t1', 2),
		text('t2', 4)
	]
};

describe('planning an exam', () => {
	it('counts items per type for the full, short and part exams', () => {
		expect(planCounts(pack, { mode: 'full' })).toEqual([
			{ type: 'kanjiReading', count: 3 },
			{ type: 'grammarForm', count: 2 },
			{ type: 'shortText', count: 1 }
		]);
		expect(planCounts(pack, { mode: 'short' })).toEqual([
			{ type: 'kanjiReading', count: 1 },
			{ type: 'grammarForm', count: 1 }
		]);
		expect(planCounts(pack, { mode: 'part', part: 'reading' })).toEqual([{ type: 'shortText', count: 1 }]);
	});

	it('counts a text by its average number of questions', () => {
		expect(planQuestions(pack, { mode: 'full' })).toBe(3 + 2 + 3);
		expect(planQuestions(pack, { mode: 'part', part: 'reading' })).toBe(3);
	});

	it('gives a part its share of the full time, at least 5 minutes', () => {
		expect(planMinutes(pack, { mode: 'full' })).toBe(110);
		expect(planMinutes(pack, { mode: 'short' })).toBe(30);
		expect(planMinutes(pack, { mode: 'part', part: 'vocab' })).toBe(Math.round((110 * 3) / 8));
		expect(planMinutes(pack, { mode: 'part', part: 'reading' })).toBe(Math.round((110 * 3) / 8));
		const tiny = { ...pack, minutes: 10 };
		expect(planMinutes(tiny, { mode: 'part', part: 'grammar' })).toBe(5);
	});
});

describe('drawExam', () => {
	it('draws the counts per type in paper order, a text with all its questions', () => {
		const items = drawExam(pack, { mode: 'full' }, new Map(), () => 0.5);
		expect(items.map((it) => it.type)).toEqual([
			'kanjiReading',
			'kanjiReading',
			'kanjiReading',
			'grammarForm',
			'grammarForm',
			'shortText'
		]);
		expect(items[5].questions.length).toBeGreaterThan(1);
	});

	it('draws items never seen first, then the ones seen longest ago', () => {
		const seen = new Map([
			['k1', 300],
			['k2', 100],
			['k3', 200]
		]);
		const items = drawExam(pack, { mode: 'full' }, seen, () => 0.5);
		expect(items.slice(0, 3).map((it) => it.id)).toEqual(['k4', 'k2', 'k3']);
		expect(drawExam(pack, { mode: 'part', part: 'reading' }, new Map([['t1', 5]]), () => 0.5)[0].id).toBe('t2');
	});

	it('orders unseen items by the random numbers', () => {
		const rs = [0.9, 0.1, 0.5, 0.3];
		let i = 0;
		const items = drawExam(pack, { mode: 'part', part: 'vocab' }, new Map(), () => rs[i++ % rs.length]);
		expect(items.map((it) => it.id)).toEqual(['k2', 'k4', 'k3']);
	});
});

const record = (over: Partial<ExamRecord> = {}): Omit<ExamRecord, 'id' | 'ts'> => ({
	pack: 'ja-exam-n1',
	version: '1',
	level: 'n1',
	scoring: 'jlpt',
	mode: 'full',
	minutes: 110,
	seconds: 3000,
	items: [single('k1', 'vocab', 'kanjiReading'), text('t1', 2)],
	answers: { k1: 0, 't1-2': 3 },
	...over
});

describe('the exam event', () => {
	it('keeps the members in the contract order and only answers of drawn questions', () => {
		const p = examPayload(record({ answers: { k1: 0, gone: 2 } }));
		expect(Object.keys(p)).toEqual(['pack', 'version', 'level', 'mode', 'minutes', 'seconds', 'items', 'answers']);
		expect(p.answers).toEqual({ k1: 0 });
		const items = p.items as Record<string, unknown>[];
		expect(Object.keys(items[0])).toEqual(['id', 'section', 'type', 'questions']);
		expect(Object.keys(items[1])).toEqual(['id', 'section', 'type', 'texts', 'questions']);
	});

	it('keeps explanations in the given languages, and drops them to stay under the backup limit', () => {
		const multi = (id: string): ExamItem => ({
			...single(id, 'vocab', 'kanjiReading'),
			questions: [{ ...q(id), explanation: { en: 'e', ja: 'j', de: 'd' } }]
		});
		const items = (p: Record<string, unknown>) => p.items as { questions: { explanation: object }[] }[];
		const small = examPayload(record({ items: [multi('a')] }), ['en', 'de']);
		expect(items(small)[0].questions[0].explanation).toEqual({ en: 'e', de: 'd' });

		const long = (id: string): ExamItem => ({
			...single(id, 'vocab', 'kanjiReading'),
			questions: [{ ...q(id), explanation: { en: 'e'.repeat(1000), de: 'd'.repeat(4000) } }]
		});
		const many = Array.from({ length: 40 }, (_, i) => long(`l${i}`));
		const bytes = (p: unknown) => new TextEncoder().encode(JSON.stringify(p)).length;
		const englishOnly = examPayload(record({ items: many }), ['en', 'de']);
		expect(items(englishOnly)[0].questions[0].explanation).toEqual({ en: 'e'.repeat(1000) });
		expect(bytes(englishOnly)).toBeLessThanOrEqual(MAX_EXAM_PAYLOAD);

		const huge = Array.from({ length: 80 }, (_, i) => long(`h${i}`));
		const none = examPayload(record({ items: huge }), ['en', 'de']);
		expect(items(none)[0].questions[0].explanation).toEqual({});
		expect(bytes(none)).toBeLessThanOrEqual(MAX_EXAM_PAYLOAD);
	});

	it('stays under the cap at the pack limits: texts, then long stems and choices go', () => {
		const bytes = (p: unknown) => new TextEncoder().encode(JSON.stringify(p)).length;
		const big = (id: string): ExamItem => ({
			id,
			section: 'reading',
			type: 'longText',
			texts: [{ text: '長'.repeat(5000) }],
			questions: Array.from({ length: 4 }, (_, i) => ({
				...q(`${id}-${i + 1}`),
				stem: '問'.repeat(600),
				choices: Array.from({ length: 4 }, () => '選'.repeat(300))
			}))
		});
		for (const n of [3, 12, 60]) {
			const p = examPayload(
				record({ items: Array.from({ length: n }, (_, i) => big(`b${i}`)), answers: { 'b0-1': 0 } })
			);
			expect(bytes(p)).toBeLessThanOrEqual(MAX_EXAM_PAYLOAD);
			expect(p.answers).toEqual({ 'b0-1': 0 });
			const back = parseExamEvent({ id: 'X', ts: '2026-12-23T09:00:00Z', type: 'exam', payload: p });
			expect(back?.items).toHaveLength(n);
			expect(back?.items[0].questions).toHaveLength(4);
		}
	});

	it('names the part only for a part exam', () => {
		expect(examPayload(record({ mode: 'part', part: 'reading' })).part).toBe('reading');
		expect('part' in examPayload(record({ mode: 'full', part: 'reading' }))).toBe(false);
	});

	it('reads back what it wrote', () => {
		const now = Date.UTC(2026, 11, 23, 9, 0, 0);
		const ev = examEvent(7, record({ mode: 'part', part: 'reading' }), now);
		expect(ev).toMatchObject({ workspaceId: 7, type: 'exam', ts: '2026-12-23T09:00:00.000Z' });
		const back = parseExamEvent({ id: ev.id, ts: ev.ts, type: ev.type, payload: ev.payload });
		expect(back).toEqual({ id: ev.id, ts: ev.ts, ...record({ mode: 'part', part: 'reading' }) });
	});

	it('drops what it cannot read', () => {
		const base = { id: 'x', ts: '2026-12-23T09:00:00Z', type: 'exam' };
		expect(parseExamEvent({ ...base, type: 'grammar.run', payload: examPayload(record()) })).toBeNull();
		expect(parseExamEvent({ ...base, payload: { pack: 'p', items: [] } })).toBeNull();
		const back = parseExamEvent({
			...base,
			payload: { ...examPayload(record()), mode: 'odd', answers: { k1: 7, 't1-1': 1.5, 't1-2': 2, nope: 1 } }
		});
		expect(back?.mode).toBe('full');
		expect(back?.answers).toEqual({ 't1-2': 2 });
	});
});

describe('examHistory', () => {
	const ev = (id: string, ts: string, type: string, payload: unknown) =>
		({ id, ts, type, payload, workspaceId: 1, device: 'web' }) as unknown as StudyEvent;

	it('lists the exams newest first with the latest note of each', () => {
		const a = examEvent(1, record(), Date.UTC(2026, 11, 20));
		const b = examEvent(1, record({ mode: 'short' }), Date.UTC(2026, 11, 22));
		const note1 = examNoteEvent(
			1,
			{ exam: a.id, text: 'old', words: [], grammar: [], provider: 'p', model: 'm' },
			Date.UTC(2026, 11, 21)
		);
		const note2 = examNoteEvent(
			1,
			{ exam: a.id, text: 'new', words: [{ form: '語' }], grammar: ['ja-grammar:x'], provider: 'p', model: 'm' },
			Date.UTC(2026, 11, 23)
		);
		const h = examHistory([note2, b, a, note1].map((e) => ev(e.id, e.ts, e.type, e.payload)));
		expect(h.exams.map((r) => r.id)).toEqual([b.id, a.id]);
		expect(h.notes.get(a.id)).toMatchObject({ text: 'new', words: [{ form: '語' }], grammar: ['ja-grammar:x'] });
		expect(h.notes.has(b.id)).toBe(false);
	});

	it('remembers when each item was last drawn, per pack', () => {
		const h = examHistory([
			ev('A', '2026-12-20T00:00:00.000Z', 'exam', examPayload(record())),
			ev(
				'B',
				'2026-12-22T00:00:00.000Z',
				'exam',
				examPayload(record({ items: [single('k1', 'vocab', 'kanjiReading')] }))
			),
			ev('C', '2026-12-23T00:00:00.000Z', 'exam', examPayload(record({ pack: 'other' })))
		]);
		const seen = seenItems(h.exams, 'ja-exam-n1');
		expect(seen.get('k1')).toBe(Date.UTC(2026, 11, 22));
		expect(seen.get('t1')).toBe(Date.UTC(2026, 11, 20));
	});
});
