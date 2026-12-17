// The session-done summary (#359, SessionDone board): every number from the session's own log.
import { describe, expect, it } from 'vitest';
import { studyDay } from '#lib/time/studyDay.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { gradeSplit, hardOnesConfig, minutesOf, moreCardsConfig, nextDue, troubleCards } from './doneSummary';
import type { StudySessionConfig } from './session';

const answer = (cardId: string, grade: number) => ({ payload: { cardId, grade } });

describe('gradeSplit', () => {
	it('counts each grade of the recorded answers; nothing else', () => {
		const events = [answer('a', 1), answer('a', 3), answer('b', 2), answer('c', 3), answer('d', 4), answer('e', 7)];
		expect(gradeSplit(events)).toEqual({ 1: 1, 2: 1, 3: 2, 4: 1 });
		expect(gradeSplit([])).toEqual({ 1: 0, 2: 0, 3: 0, 4: 0 });
	});
});

describe('troubleCards', () => {
	it('cards graded Again or Hard, the most Agains first, then the most Hards, then the order met', () => {
		const events = [
			answer('easy', 4),
			answer('hard1', 2),
			answer('again1', 1),
			answer('again2', 1),
			answer('again2', 1),
			answer('again2', 3),
			answer('hard2', 2),
			answer('hard2', 2)
		];
		expect(troubleCards(events)).toEqual([
			{ cardId: 'again2', again: 2, hard: 0 },
			{ cardId: 'again1', again: 1, hard: 0 },
			{ cardId: 'hard2', again: 0, hard: 2 },
			{ cardId: 'hard1', again: 0, hard: 1 }
		]);
	});

	it('at most `max`', () => {
		const events = ['a', 'b', 'c', 'd', 'e', 'f'].map((id) => answer(id, 1));
		expect(troubleCards(events).map((c) => c.cardId)).toEqual(['a', 'b', 'c', 'd', 'e']);
		expect(troubleCards(events, 2)).toHaveLength(2);
	});
});

describe('minutesOf', () => {
	it('whole minutes, at least one once a card was answered; none without a start', () => {
		expect(minutesOf(0, 14 * 60_000 + 29_000)).toBe(14);
		expect(minutesOf(0, 14 * 60_000 + 31_000)).toBe(15);
		expect(minutesOf(0, 10_000)).toBe(1);
		expect(minutesOf(null, 10_000)).toBe(0);
	});
});

describe('nextDue', () => {
	const day = studyDay([{ zone: 'UTC', from: null }]);
	const card = (id: string, extra: Partial<StudyCard> = {}): StudyCard => ({
		id,
		kind: 'vocab',
		entryId: 1,
		deckIds: ['general'],
		createdAt: '2026-11-01T00:00:00Z',
		...extra
	});
	const now = new Date('2026-12-05T09:00:00Z');

	it('still due now, later today (the first one), and the learner day after', () => {
		const due: Record<string, string> = {
			overdue: '2026-12-04T10:00:00Z',
			soon: '2026-12-05T12:00:00Z',
			later: '2026-12-05T20:00:00Z',
			tomorrow1: '2026-12-06T08:00:00Z',
			tomorrow2: '2026-12-06T23:00:00Z',
			after: '2026-12-08T08:00:00Z',
			suspended: '2026-12-05T11:00:00Z',
			buried: '2026-12-05T11:00:00Z'
		};
		const cards = [
			...Object.keys(due)
				.filter((id) => id !== 'suspended' && id !== 'buried')
				.map((id) => card(id)),
			card('suspended', { suspended: { at: '2026-12-01T00:00:00Z', reason: 'manual' } }),
			card('buried', { buried: { day: '2026-12-05' } }),
			card('never')
		];
		expect(nextDue({ cards, dueOf: (id) => due[id] ?? null, now, studyDay: day })).toEqual({
			now: 1,
			later: 2,
			laterIn: 3 * 3_600_000,
			// tomorrow1, tomorrow2 and the card buried for today only (it is back tomorrow, as the forecast has it).
			tomorrow: 3
		});
	});

	it('a card resting through tomorrow is not due tomorrow', () => {
		const resting = card('r', { buried: { day: '2026-12-05', until: '2026-12-06' } });
		expect(nextDue({ cards: [resting], dueOf: () => '2026-12-06T08:00:00Z', now, studyDay: day }).tomorrow).toBe(0);
	});

	it('a card on the last day of its rest is back tomorrow, even when it was due before', () => {
		const lastDay = card('r', { buried: { day: '2026-12-01', until: '2026-12-05' } });
		expect(nextDue({ cards: [lastDay], dueOf: () => '2026-12-03T08:00:00Z', now, studyDay: day })).toEqual({
			now: 0,
			later: 0,
			laterIn: null,
			tomorrow: 1
		});
	});

	it('nothing later today: no first time', () => {
		expect(nextDue({ cards: [card('x')], dueOf: () => '2026-12-07T00:00:00Z', now, studyDay: day })).toEqual({
			now: 0,
			later: 0,
			laterIn: null,
			tomorrow: 0
		});
	});
});

describe('follow-up sessions', () => {
	const config: StudySessionConfig = {
		mode: 'decks',
		schemeId: null,
		levelName: null,
		deckIds: ['d1'],
		newLimit: 20,
		reviewLimit: 100,
		cardTypes: ['vocab', 'reverse'],
		seed: 1,
		from: '/flashcards',
		grammar: true
	};

	it('10 more cards: a cram of the same decks and kinds, ten cards, a fresh seed, no grammar round', () => {
		expect(moreCardsConfig(config, 7)).toEqual({
			...config,
			seed: 7,
			grammar: undefined,
			practice: { type: 'cram', source: 'setup', size: 10 }
		});
	});

	it('the hard ones: a cram over exactly those cards, back to where the session began', () => {
		const next = hardOnesConfig(['c1', 'c2'], config, 9);
		expect(next.cardIds).toEqual(['c1', 'c2']);
		expect(next.practice).toEqual({ type: 'cram', source: 'cards', size: null });
		expect(next.from).toBe('/flashcards');
		expect(next.seed).toBe(9);
	});
});
