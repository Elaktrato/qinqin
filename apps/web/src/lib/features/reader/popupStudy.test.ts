// The reader popup's study facts (#362, design §12 "Reader popup"): the mastery ring of a looked-up word or
// character and the tags, from the study data, through the shared stage module.
import { describe, expect, it } from 'vitest';
import type { LookupResult } from '#lib/api/types.ts';
import type { Schedule } from '#lib/studycore/scheduler.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { popupStudy, popupTags, reviewsOfCards } from './popupStudy';

const card = (
	id: string,
	entryId: number,
	written: string,
	deckIds = ['general'],
	kind: StudyCard['kind'] = 'vocab'
): StudyCard => ({
	id,
	kind,
	entryId,
	written,
	deckIds,
	createdAt: '2026-11-01T00:00:00Z'
});
const sched = (state: number, stability: number): Schedule => ({
	due: '2026-12-10T00:00:00Z',
	stability,
	difficulty: 5,
	state
});

const word = { entryId: 7, kind: 'word' as const, term: '故乡' };

describe('popupStudy', () => {
	it('a word without a card has no ring and no decks', () => {
		expect(popupStudy(word, [card('c1', 8, '学习')], () => null)).toEqual({ mastery: null, decks: 0 });
	});

	it('a word with a card never reviewed is New at 0', () => {
		expect(popupStudy(word, [card('c1', 7, '故乡', ['general', 'd1'])], () => null)).toEqual({
			mastery: { value: 0, stage: 'new' },
			decks: 2
		});
	});

	it('the ring is the vocab card score and its stage from the schedule (stage module)', () => {
		const schedules: Record<string, Schedule> = { c1: sched(2, 60) };
		const out = popupStudy(word, [card('c1', 7, '故乡', ['d1', 'd1', 'd2'])], (id) => schedules[id] ?? null);
		expect(out.mastery?.stage).toBe('mature');
		// cardScore(60) = round(100 * log2(61) / log2(366)) = 70.
		expect(out.mastery?.value).toBe(70);
		expect(out.decks).toBe(2);
		expect(popupStudy(word, [card('c1', 7, '故乡')], () => sched(2, 200)).mastery?.stage).toBe('mastered');
		expect(popupStudy(word, [card('c1', 7, '故乡')], () => sched(1, 2)).mastery?.stage).toBe('learning');
	});

	it('only the vocab card of the entry counts for a word (a sentence card is not the word)', () => {
		const out = popupStudy(word, [card('s1', 7, '故乡', ['general'], 'sentence')], () => sched(2, 60));
		expect(out).toEqual({ mastery: null, decks: 0 });
	});

	it('a character is scored from every reviewed card that contains it; only those are replayed', () => {
		const asked: string[] = [];
		const cards = [card('c1', 7, '故乡'), card('c2', 9, '学习'), card('c3', 10, '乡下')];
		const out = popupStudy({ entryId: 30, kind: 'character', term: '乡' }, cards, (id) => {
			asked.push(id);
			return sched(2, 60);
		});
		expect(asked.sort()).toEqual(['c1', 'c3']);
		expect(out.mastery).toEqual({ value: 70, stage: 'mature' });
		expect(out.decks).toBe(0);
	});

	it('a character nobody studied has no ring', () => {
		expect(
			popupStudy({ entryId: 30, kind: 'character', term: '乡' }, [card('c2', 9, '学习')], () => sched(2, 60))
		).toEqual({
			mastery: null,
			decks: 0
		});
	});
});

describe('reviewsOfCards', () => {
	it('keeps only the reviews of the given cards, in order', () => {
		const r = (id: string, cardId: string) => ({ id, payload: { cardId } }) as never;
		expect(
			reviewsOfCards([r('1', 'a'), r('2', 'b'), r('3', 'a')], new Set(['a'])).map((x: { id: string }) => x.id)
		).toEqual(['1', '3']);
	});
});

describe('popupTags', () => {
	const result = {
		levels: [{ scheme: 'HSK 3.0', level: 'HSK 3' }],
		frequencies: [{ packId: 1, packName: 'SUBTLEX', rank: 1200 }],
		reasons: [],
		tags: ['noun']
	} as unknown as LookupResult;

	it('level first, then frequency, then the word kind, then "In n decks" in the accent', () => {
		const tags = popupTags(result, 2);
		expect(tags.map((t) => t.kind)).toEqual(['level', 'frequency', 'wordKind', 'own']);
		expect(tags[0].label).toBe('HSK 3');
		expect(tags[3].label).toBe('In 2 decks');
	});

	it('no deck tag without a card; one deck says so in the singular', () => {
		expect(popupTags(result, 0).some((t) => t.kind === 'own')).toBe(false);
		expect(popupTags(result, 1).at(-1)?.label).toBe('In 1 deck');
	});

	it('an inflection chain is a word-kind tag', () => {
		const inflected = { ...result, reasons: ['past', 'polite'], tags: [] } as unknown as LookupResult;
		expect(popupTags(inflected, 0).find((t) => t.kind === 'wordKind')?.label).toBe('past → polite');
	});
});
