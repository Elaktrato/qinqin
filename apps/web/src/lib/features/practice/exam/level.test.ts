import { describe, expect, it } from 'vitest';
import { defaultExamPack, levelRank } from './level';

const JLPT = ['N1', 'N2', 'N3', 'N4', 'N5'].map((l) => ({ packId: `ja-exam-${l.toLowerCase()}`, level: l }));
const HSK = [1, 2, 3, 4, 5, 6].map((n) => ({ packId: `zh-exam-hsk${n}`, level: `HSK ${n}` }));
const none = { lastPack: null, declared: [] };

describe('levelRank', () => {
	it('counts JLPT down and other lists up', () => {
		expect(levelRank('N5')).toEqual({ scale: 'jlpt', rank: 1 });
		expect(levelRank('≈ N1')).toEqual({ scale: 'jlpt', rank: 5 });
		expect(levelRank('HSK 3')).toEqual({ scale: 'plain', rank: 3 });
		expect(levelRank('Beginner')).toBeNull();
	});
});

describe('defaultExamPack', () => {
	it('opens a new learner on the easiest level, not the first pack', () => {
		expect(defaultExamPack(JLPT, none)).toBe('ja-exam-n5');
		expect(defaultExamPack(HSK, none)).toBe('zh-exam-hsk1');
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
		expect(
			defaultExamPack(JLPT, { lastPack: 'ja-exam-n2', declared: ['JLPT words (approximate) · ≈ N4'] })
		).toBe('ja-exam-n2');
		expect(defaultExamPack(JLPT, { lastPack: 'gone', declared: [] })).toBe('ja-exam-n5');
	});

	it('keeps the first pack when no level has a number, and null without packs', () => {
		expect(defaultExamPack([{ packId: 'a', level: 'Beginner' }], none)).toBe('a');
		expect(defaultExamPack([], none)).toBeNull();
	});
});
