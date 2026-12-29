import { describe, expect, it } from 'vitest';
import { defaultExamPack, levelRank, studiedLevels } from './level';

const JLPT = ['N1', 'N2', 'N3', 'N4', 'N5'].map((l) => ({ packId: `ja-exam-${l.toLowerCase()}`, level: l }));
const HSK = [1, 2, 3, 4, 5, 6].map((n) => ({ packId: `zh-exam-hsk${n}`, level: `HSK ${n}` }));
const CEFR = ['b2', 'a1', 'b1', 'a2'].map((l) => ({ packId: `de-exam-${l}`, level: l }));
const none = { lastPack: null, declared: [] };

describe('levelRank', () => {
	it('counts JLPT down and other lists up', () => {
		expect(levelRank('N5')).toEqual({ scale: 'jlpt', rank: 1 });
		expect(levelRank('≈ N1')).toEqual({ scale: 'jlpt', rank: 5 });
		expect(levelRank('HSK 3')).toEqual({ scale: 'plain', rank: 3 });
		expect(levelRank('Beginner')).toBeNull();
	});

	it('orders CEFR levels A1 to C2', () => {
		expect(['a1', 'A2', 'b1', '≈ B2', 'c1', 'C2'].map((l) => levelRank(l))).toEqual(
			[1, 2, 3, 4, 5, 6].map((rank) => ({ scale: 'cefr', rank }))
		);
	});
});

describe('defaultExamPack', () => {
	it('opens a new learner on the easiest level, not the first pack', () => {
		expect(defaultExamPack(JLPT, none)).toBe('ja-exam-n5');
		expect(defaultExamPack(HSK, none)).toBe('zh-exam-hsk1');
		expect(defaultExamPack(CEFR, none)).toBe('de-exam-a1');
	});

	it('opens a German learner who declared A2 known on B1', () => {
		expect(defaultExamPack(CEFR, { lastPack: null, declared: ['German levels, estimated · ≈ A2'] })).toBe(
			'de-exam-b1'
		);
	});

	it('opens on the level after the one declared known', () => {
		expect(defaultExamPack(JLPT, { lastPack: null, declared: ['JLPT words (approximate) · ≈ N4'] })).toBe(
			'ja-exam-n3'
		);
		expect(defaultExamPack(HSK, { lastPack: null, declared: ['HSK 3.0 · HSK 2', 'HSK 3.0 · HSK 1'] })).toBe(
			'zh-exam-hsk3'
		);
		expect(defaultExamPack(JLPT, { lastPack: null, declared: ['JLPT words (approximate) · ≈ N1'] })).toBe(
			'ja-exam-n1'
		);
	});

	it('opens on the level of the exam handed in last before anything else', () => {
		expect(defaultExamPack(JLPT, { lastPack: 'ja-exam-n2', declared: ['JLPT words (approximate) · ≈ N4'] })).toBe(
			'ja-exam-n2'
		);
		expect(defaultExamPack(JLPT, { lastPack: 'gone', declared: [] })).toBe('ja-exam-n5');
	});

	it('keeps the first pack when no level has a number, and null without packs', () => {
		expect(defaultExamPack([{ packId: 'a', level: 'Beginner' }], none)).toBe('a');
		expect(defaultExamPack([], none)).toBeNull();
	});
});

describe('studied level decks (learner test 2026-12-29)', () => {
	const decks = [
		{ id: 'd1', source: { type: 'level', packId: 'hsk-words', level: 'HSK 1' } },
		{ id: 'd3', source: { type: 'level', packId: 'hsk-words', level: 'HSK 3' } },
		{ id: 'd4', source: { type: 'level', packId: 'hsk-words', level: 'HSK 4' } },
		{
			id: 'gone',
			source: { type: 'level', packId: 'hsk-words', level: 'HSK 6' },
			deletedAt: '2026-12-01T00:00:00Z'
		},
		{ id: 'general', source: null }
	];
	const cards = [
		{ id: 'a', deckIds: ['d1'] },
		{ id: 'b', deckIds: ['d3'] },
		{ id: 'c', deckIds: ['d3'] },
		{ id: 'd', deckIds: ['d4'] },
		{ id: 'e', deckIds: ['d4'] },
		{ id: 'f', deckIds: ['d4'] },
		{ id: 'g', deckIds: ['gone', 'general'] }
	];

	it('names the live level decks with at least half their cards reviewed', () => {
		expect(studiedLevels(decks, cards, new Set(['a', 'b', 'd', 'g']))).toEqual(['HSK 1', 'HSK 3']);
		expect(studiedLevels(decks, cards, new Set())).toEqual([]);
	});

	it('opens on the highest studied level, not the one after it', () => {
		expect(defaultExamPack(HSK, { ...none, studied: ['HSK 1', 'HSK 3'] })).toBe('zh-exam-hsk3');
	});

	it('the level after a declared one wins when it is higher', () => {
		expect(defaultExamPack(HSK, { lastPack: null, declared: ['HSK words · HSK 4'], studied: ['HSK 2'] })).toBe(
			'zh-exam-hsk5'
		);
	});

	it('a studied level of another scale or above every pack falls back sensibly', () => {
		expect(defaultExamPack(HSK, { ...none, studied: ['≈ N3'] })).toBe('zh-exam-hsk1');
		expect(defaultExamPack(HSK, { ...none, studied: ['HSK 7–9'] })).toBe('zh-exam-hsk6');
		expect(defaultExamPack(HSK, { lastPack: 'zh-exam-hsk2', declared: [], studied: ['HSK 3'] })).toBe(
			'zh-exam-hsk2'
		);
	});
});
