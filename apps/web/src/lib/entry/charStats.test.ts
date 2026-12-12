import { describe, expect, it } from 'vitest';
import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { IDENTITY_CLOCK } from '#lib/studycore/studyClock.ts';
import { masteryForChars } from '#lib/studycore/mastery.ts';
import { scheduleFor } from '#lib/studycore/scheduler.ts';
import { liveReviews } from '#lib/studycore/replaced.ts';
import * as build from '#lib/testing/study.ts';
import { charStats } from './charStats';

const NOW = new Date('2026-03-20T00:00:00Z');
const at = (day: number) => new Date(Date.UTC(2026, 2, day, 9)).toISOString();

// 故 in two words and its own writing card; 乡 only in 故乡.
const cards = [
	build.card({ id: 'w1', entryId: 10, written: '故乡' }),
	build.card({ id: 'w2', entryId: 11, written: '故事' }),
	build.card({ id: 'k1', entryId: 20, written: '故', kind: 'writing', entryKind: 'character' }),
	build.card({ id: 'x1', entryId: 30, written: '你好' })
];
const reviews = [
	build.review({ cardId: 'w1', ts: at(3), grade: 3, meta: { durationMs: 4000 } }),
	build.review({ cardId: 'w1', ts: at(5), grade: 1, meta: { durationMs: 9000 } }),
	build.review({ cardId: 'w1', ts: at(6), grade: 3 }),
	build.review({ cardId: 'k1', ts: at(4), grade: 4, mode: 'writing', meta: { durationMs: 2000 } }),
	// A changed grade (#131): the Again at day 8 is replaced by a Good in the same second.
	build.review({ cardId: 'w2', ts: at(8), grade: 1, id: 'r-a' }),
	build.review({ cardId: 'w2', ts: at(8), grade: 3, id: 'r-b', replaces: 'r-a' }),
	build.review({ cardId: 'x1', ts: at(2), grade: 3 })
];

describe('charStats', () => {
	const s = charStats('故', { cards, reviews }, NOW, DEFAULT_W, IDENTITY_CLOCK);

	it('stage and score agree with the character map (masteryForChars)', () => {
		const m = masteryForChars(['故'], cards, liveReviews(reviews), NOW, DEFAULT_W, IDENTITY_CLOCK).get('故')!;
		expect(s.studied).toBe(true);
		expect(s.score).toBe(m.score);
		expect(s.stage).toBe(m.stage);
	});

	it('counts the review history of the cards that carry it, replaced reviews left out', () => {
		expect(s.reviews).toBe(5);
		expect(s.lapses).toBe(1);
		expect(s.correct).toBe(80);
		expect(s.timeMs).toBe(15000);
		expect(s.firstSeen).toBe(at(3));
	});

	it('next due is the soonest due of its cards', () => {
		const dues = ['w1', 'w2', 'k1']
			.map((id) => scheduleFor(id, liveReviews(reviews), NOW, DEFAULT_W, IDENTITY_CLOCK)!.due)
			.sort();
		expect(s.nextDue).toBe(dues[0]);
	});

	it('memory over time: one point per review, lapses marked, the last point is the score', () => {
		expect(s.memory.map((p) => p.ts)).toEqual([at(3), at(4), at(5), at(6), at(8)]);
		expect(s.memory.map((p) => p.lapse)).toEqual([false, false, true, false, false]);
		expect(s.memory.at(-1)!.value).toBe(s.score);
	});

	it('by card kind: each kind it was studied in with that kind’s score', () => {
		expect(s.byKind.map((k) => k.kind)).toEqual(['vocab', 'writing']);
		for (const k of s.byKind) expect(k.value).toBeGreaterThan(0);
	});

	it('the words you study that use it, with their stage', () => {
		expect(s.words.map((w) => w.written)).toEqual(['故乡', '故事']);
		expect(s.words.map((w) => w.entryId)).toEqual([10, 11]);
		for (const w of s.words) expect(w.stage).not.toBe('none');
	});

	it('a character never studied is empty', () => {
		const empty = charStats('龍', { cards, reviews }, NOW, DEFAULT_W, IDENTITY_CLOCK);
		expect(empty.studied).toBe(false);
		expect(empty.stage).toBe('none');
		expect(empty.reviews).toBe(0);
		expect(empty.memory).toEqual([]);
		expect(empty.nextDue).toBeNull();
		expect(empty.firstSeen).toBeNull();
	});
});
