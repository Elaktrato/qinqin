import { describe, expect, it } from 'vitest';
import { memoryStorage, newSession, testContext } from '#lib/testing/context.ts';
import type { ExamItem } from './pack';
import {
	clearRunning,
	clockText,
	forgetRunningExams,
	loadRunning,
	parseRunning,
	RUNNING_TTL_MS,
	saveRunning,
	screensOf,
	secondsLeft,
	type RunningExam
} from './running';

const item = (id: string, n: number): ExamItem => ({
	id,
	section: 'reading',
	type: 'shortText',
	texts: n > 1 ? [{ text: '本文' }] : [],
	questions: Array.from({ length: n }, (_, i) => ({
		id: n > 1 ? `${id}-${i + 1}` : id,
		stem: 's',
		choices: ['a', 'b', 'c', 'd'],
		answer: 0,
		explanation: { en: 'why' }
	}))
});

const start = Date.UTC(2026, 11, 23, 9, 0, 0);
const exam: RunningExam = {
	pack: 'ja-exam-n1',
	version: '1',
	level: 'n1',
	scoring: 'jlpt',
	mode: 'part',
	part: 'reading',
	minutes: 30,
	startedAt: start,
	items: [item('a', 1), item('b', 3), item('c', 1)],
	answers: { a: 2 },
	flagged: ['b-2'],
	translated: true,
	instructions: { shortText: { en: 'Read', ja: '読んで' } }
};

describe('the running exam', () => {
	it('survives in storage per workspace and is cleared', () => {
		const storage = memoryStorage();
		expect(saveRunning(storage, 3, exam)).toBe(true);
		expect(loadRunning(storage, 3, start + 1000)).toEqual(exam);
		expect(loadRunning(storage, 4, start + 1000)).toBeNull();
		clearRunning(storage, 3);
		expect(loadRunning(storage, 3, start + 1000)).toBeNull();
	});

	it('is kept until RUNNING_TTL_MS after its time ended, and dropped when unreadable', () => {
		const raw = JSON.stringify(exam);
		const end = start + 30 * 60_000;
		expect(parseRunning(raw, end + RUNNING_TTL_MS)).not.toBeNull();
		expect(parseRunning(raw, end + RUNNING_TTL_MS + 1)).toBeNull();
		expect(parseRunning('{', start)).toBeNull();
		expect(parseRunning(JSON.stringify({ ...exam, items: [] }), start)).toBeNull();
		expect(parseRunning(JSON.stringify({ ...exam, minutes: 0 }), start)).toBeNull();
	});

	it('keeps the scoring of an HSK or TOPIK exam, and reads an unknown one as the JLPT', () => {
		for (const scoring of ['hsk', 'topik'] as const)
			expect(parseRunning(JSON.stringify({ ...exam, scoring }), start)?.scoring).toBe(scoring);
		expect(parseRunning(JSON.stringify({ ...exam, scoring: 'toefl' }), start)?.scoring).toBe('jlpt');
	});

	it('keeps going when storage throws', () => {
		const broken = {
			setItem: () => {
				throw new Error('full');
			},
			removeItem: () => {
				throw new Error('blocked');
			}
		};
		expect(saveRunning(broken, 1, exam)).toBe(false);
		expect(() => clearRunning(broken, 1)).not.toThrow();
		expect(saveRunning(null, 1, exam)).toBe(false);
	});

	it('counts the seconds left down to 0 and writes them as a clock', () => {
		expect(secondsLeft(exam, start)).toBe(1800);
		expect(secondsLeft(exam, start + 61_500)).toBe(1739);
		expect(secondsLeft(exam, start + 31 * 60_000)).toBe(0);
		expect(clockText(1739)).toBe('0:28:59');
		expect(clockText(6600)).toBe('1:50:00');
		expect(clockText(-5)).toBe('0:00:00');
	});

	it('puts a text and all its questions on one screen', () => {
		expect(screensOf(exam.items).map((s) => [s.item.id, s.first, s.count])).toEqual([
			['a', 0, 1],
			['b', 1, 3],
			['c', 4, 1]
		]);
	});
});

describe('forgetRunningExams', () => {
	it('removes every running exam and nothing else', () => {
		const storage = memoryStorage();
		storage.setItem('qinqin.exam.running.1', '{}');
		storage.setItem('qinqin.exam.running.2', '{}');
		storage.setItem('qinqin.other', 'kept');
		forgetRunningExams(storage);
		expect(storage.getItem('qinqin.exam.running.1')).toBeNull();
		expect(storage.getItem('qinqin.exam.running.2')).toBeNull();
		expect(storage.getItem('qinqin.other')).toBe('kept');
		forgetRunningExams(null);
	});

	it('an explicit sign-out drops the running exams; an expired session keeps them', () => {
		const storage = memoryStorage();
		const ctx = testContext({ deps: { local: () => storage } });
		storage.setItem('qinqin.exam.running.5', '{}');
		newSession(ctx, 'expired');
		expect(storage.getItem('qinqin.exam.running.5')).toBe('{}');
		newSession(ctx, 'signOut');
		expect(storage.getItem('qinqin.exam.running.5')).toBeNull();
	});
});
