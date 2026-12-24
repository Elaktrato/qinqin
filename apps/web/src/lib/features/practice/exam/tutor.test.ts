import { describe, expect, it } from 'vitest';
import type { ExamRecord } from './exam';
import { MAX_TUTOR_FACT, MAX_TUTOR_MISSED, tutorFacts } from './tutor';

const r: ExamRecord = {
	id: 'R',
	ts: '2026-12-23T09:00:00Z',
	pack: 'ja-exam-n1',
	version: '1',
	level: 'n1',
	scoring: 'jlpt',
	mode: 'full',
	minutes: 110,
	seconds: 100,
	items: [
		{
			id: 'v1',
			section: 'vocab',
			type: 'kanjiReading',
			texts: [],
			questions: [
				{
					id: 'v1',
					stem: '__把握__する',
					choices: ['はあく', 'はく', 'ばあく', 'はおく'],
					answer: 0,
					explanation: { en: '' },
					tests: { word: { form: '把握', reading: 'はあく' } }
				}
			]
		},
		{
			id: 't1',
			section: 'grammar',
			type: 'textGrammar',
			texts: [{ text: '本文' }],
			questions: [
				{
					id: 't1-1',
					stem: '',
					choices: ['a', 'b', 'c', 'd'],
					answer: 1,
					explanation: { en: '' },
					tests: { grammar: 'ja-grammar:n1-ni-kakawarazu' }
				}
			]
		},
		{
			id: 'r1',
			section: 'reading',
			type: 'shortText',
			texts: [{ text: '本文' }],
			questions: [
				{
					id: 'r1-1',
					stem: '筆者の考えは？',
					choices: ['a', 'b', 'c', 'd'],
					answer: 2,
					explanation: { en: '' }
				}
			]
		}
	],
	answers: { v1: 1, 'r1-1': 2 }
};

describe('tutorFacts', () => {
	it('gives the scores, then one line per missed question', () => {
		expect(tutorFacts(r, (ref) => `title of ${ref}`)).toEqual([
			'Scores: language knowledge (vocabulary and grammar) 0 of 2 right; reading 1 of 1 right; 3 questions in all.',
			'Missed (kanjiReading): __把握__する — chose "はく", right "はあく"; tests the word 把握 (はあく).',
			'Missed (textGrammar): blank 1 of a text — no answer, right "b"; tests the grammar point title of ja-grammar:n1-ni-kakawarazu.'
		]);
	});

	it('names the place a paragraph-order question asks for', () => {
		const order: ExamRecord = {
			...r,
			scoring: 'hsk',
			level: 'hsk5',
			answers: { 'o1-1': 0 },
			items: [
				{
					id: 'o1',
					section: 'reading',
					type: 'paragraph-order',
					texts: [],
					bank: ['乙', '甲', '丙'],
					questions: ['o1-1', 'o1-2', 'o1-3'].map((id, i) => ({
						id,
						stem: '',
						choices: ['乙', '甲', '丙'],
						answer: [1, 0, 2][i],
						explanation: { en: '' }
					}))
				}
			]
		};
		expect(tutorFacts(order, (ref) => ref)[1]).toBe(
			'Missed (paragraph-order): which part of a text comes in place 1 — chose "乙", right "甲".'
		);
	});

	it(`sends at most ${MAX_TUTOR_MISSED} missed questions`, () => {
		const many: ExamRecord = {
			...r,
			answers: {},
			items: Array.from({ length: 70 }, (_, i) => ({
				...r.items[2],
				id: `x${i}`,
				questions: [{ ...r.items[2].questions[0], id: `x${i}` }]
			}))
		};
		expect(tutorFacts(many)).toHaveLength(1 + MAX_TUTOR_MISSED);
	});

	it('cuts a line to what the server takes', () => {
		const facts = tutorFacts(r, () => '長'.repeat(500));
		expect(facts[2].length).toBe(MAX_TUTOR_FACT);
		expect(facts[2].endsWith('…')).toBe(true);
	});
});
