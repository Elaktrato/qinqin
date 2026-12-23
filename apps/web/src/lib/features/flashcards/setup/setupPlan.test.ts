import { describe, expect, it } from 'vitest';
import type { EntryBase, Scheme } from '#lib/api/types.ts';
import * as build from '#lib/testing/study.ts';
import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { deckDue, planSetup, type SetupPlanInput } from './setupPlan';
import { UTC_CONTEXT } from '#lib/studycore/studyContext.ts';

const NOW = new Date('2026-03-01T12:00:00Z');

function vocab(n: number, deckIds = ['general']) {
	return build.card({
		id: `c-vocab-${n}`,
		kind: 'vocab',
		entryId: n,
		written: `w${n}`,
		deckIds,
		createdAt: `2026-01-0${n}T00:00:00.000Z`
	});
}

const charScheme = {
	id: 3,
	name: 'JLPT kanji',
	unit: 'character',
	language: 'ja',
	levels: [{ id: 31, ord: 1, name: 'N5' }]
} as Scheme;

const glyphs = [
	{ id: 11, kind: 'character', written: '日' },
	{ id: 12, kind: 'character', written: '月' },
	{ id: 13, kind: 'character', written: '火' }
] as unknown as EntryBase[];

function input(over: Partial<SetupPlanInput> = {}): SetupPlanInput {
	return {
		status: 'ready',
		mode: 'decks',
		deckIds: ['general'],
		kinds: ['vocab'],
		newLimit: 20,
		reviewLimit: 100,
		cards: [],
		reviews: [],
		deckSettings: {},
		weights: DEFAULT_W,
		ctx: UTC_CONTEXT,
		language: 'ja',
		level: {
			scheme: null,
			levelName: null,
			schemesLoaded: false,
			schemeError: '',
			schemeCount: 0,
			entries: [],
			loading: false,
			error: ''
		},
		...over
	};
}

describe('planSetup, decks', () => {
	it('counts due and new cards of the selected decks', () => {
		const reviewed = build.review({ cardId: 'c-vocab-1', ts: '2026-02-01T10:00:00Z', grade: 3 });
		const plan = planSetup(
			input({ cards: [vocab(1), vocab(2), vocab(3), vocab(4, ['d9'])], reviews: [reviewed] }),
			NOW
		);
		expect(plan.counts).toEqual({ due: 1, fresh: 2 });
		expect(plan.session).toBe(3);
		expect(plan.guidance).toBe('');
	});

	it('"this session" is capped by the saved limits, the counts are not', () => {
		const plan = planSetup(input({ cards: [vocab(1), vocab(2), vocab(3)], newLimit: 2 }), NOW);
		expect(plan.counts.fresh).toBe(3);
		expect(plan.session).toBe(2);
	});

	it('the daily limits apply to both, Study all ignores them', () => {
		const ctx = { ...UTC_CONTEXT, limits: { workspace: { new: 1 }, decks: {}, existingDecks: null } } as never;
		const plan = planSetup(input({ cards: [vocab(1), vocab(2), vocab(3)], ctx }), NOW);
		expect(plan.counts.fresh).toBe(1);
		expect(plan.allCounts.fresh).toBe(3);
		expect(plan.noDailyLimit).toBe(false);
	});

	it('says what is missing', () => {
		expect(planSetup(input({ status: 'no-workspace' }), NOW).guidance).toMatch(/Choose a workspace/);
		expect(planSetup(input({ status: 'loading' }), NOW).guidance).toMatch(/Loading/);
		expect(planSetup(input({ kinds: [] }), NOW).guidance).toBe('Select at least one card type.');
		expect(planSetup(input({ deckIds: [] }), NOW).guidance).toBe('Select at least one deck to start.');
		expect(planSetup(input(), NOW).guidance).toMatch(/^The selected decks have no cards yet/);
		const reviewed = build.review({ cardId: 'c-vocab-1', ts: '2026-02-28T10:00:00Z', grade: 4 });
		// The word makes no other card (the eligibility index): nothing at all is left.
		expect(
			planSetup(input({ cards: [vocab(1)], reviews: [reviewed], skip: new Set(['sentence:1']) }), NOW).guidance
		).toBe('Nothing is due and no new cards are left in the selected decks.');
		// It could still make a word salad: another card type has something.
		expect(planSetup(input({ cards: [vocab(1)], reviews: [reviewed] }), NOW).guidance).toBe(
			'Nothing is left to study with the chosen card types. Choose another one.'
		);
	});

	it('warns about a selected kind with nothing to study', () => {
		const plan = planSetup(input({ cards: [vocab(1)], kinds: ['vocab', 'reverse'] }), NOW);
		expect(plan.warnings).toEqual(['Reverse: nothing to study in the selected decks right now.']);
	});

	it('counts the companions a deck session plans', () => {
		const plan = planSetup(input({ cards: [vocab(1)], kinds: ['vocab', 'writing'], language: 'ja' }), NOW);
		expect(plan.byKind.writing).toBeGreaterThanOrEqual(0);
		expect(plan.companions).toBe(plan.byKind.writing);
	});

	it('offline (or from the saved copy) counts no companions, as the session plans none, and keeps the types offered', () => {
		const cards = [1, 2, 3].map((n) =>
			build.card({
				id: `c-vocab-${n}`,
				kind: 'vocab',
				entryId: n,
				written: '你好',
				deckIds: ['general'],
				createdAt: `2026-01-0${n}T00:00:00.000Z`
			})
		);
		const online = planSetup(input({ cards, kinds: ['vocab', 'tone'], language: 'zh' }), NOW);
		expect(online.companions).toBeGreaterThan(0);
		const offline = planSetup(input({ cards, kinds: ['vocab', 'tone'], language: 'zh', offline: true }), NOW);
		expect(offline.companions).toBe(0);
		expect(offline.counts.fresh).toBe(3);
		expect(offline.session).toBe(3);
		expect(offline.available).toEqual(online.available);
		expect(offline.warnings).toEqual([]);
	});
});

describe('planSetup, levels', () => {
	const level = {
		scheme: charScheme,
		levelName: 'N5',
		schemesLoaded: true,
		schemeError: '',
		schemeCount: 1,
		entries: glyphs,
		loading: false,
		error: ''
	};

	it('counts a character level', () => {
		const plan = planSetup(input({ mode: 'levels', level }), NOW);
		expect(plan.counts).toEqual({ due: 0, fresh: 3 });
		expect(plan.levelUnit).toBe('character');
		expect(plan.levelEntryTotal).toBe(3);
		expect(plan.guidance).toBe('');
	});

	it('a level not resolved yet or gone says so', () => {
		expect(planSetup(input({ mode: 'levels', level: { ...level, schemesLoaded: false } }), NOW).guidance).toBe(
			'Loading level schemes…'
		);
		expect(
			planSetup(input({ mode: 'levels', level: { ...level, scheme: null, schemeCount: 0 } }), NOW).guidance
		).toBe('No level schemes are installed for this workspace language.');
		expect(planSetup(input({ mode: 'levels', level: { ...level, levelName: 'N1' } }), NOW).guidance).toBe(
			'Choose a scheme and a level to start.'
		);
		expect(planSetup(input({ mode: 'levels', level: { ...level, loading: true } }), NOW).guidance).toBe(
			'Loading this level…'
		);
	});

	it('never counts reverse or cloze, and warns about other kinds', () => {
		const plan = planSetup(input({ mode: 'levels', level, kinds: ['vocab', 'sentence', 'reverse'] }), NOW);
		expect(plan.warnings).toEqual(['Character levels study recognition and writing cards.']);
	});
});

describe('planSetup on a vacation day', () => {
	it('deckDue: each deck alone, due and new together; nothing before the data is ready (#358)', () => {
		const reviewed = build.review({ cardId: 'c-vocab-1', ts: '2026-02-01T10:00:00Z', grade: 3 });
		const cards = [vocab(1), vocab(2), vocab(3, ['d9']), vocab(4, ['d9', 'general'])];
		expect(deckDue(input({ cards, reviews: [reviewed] }), ['general', 'd9', 'gone'], NOW)).toEqual({
			general: 3,
			d9: 2,
			gone: 0
		});
		expect(deckDue(input({ status: 'loading', cards }), ['general'], NOW)).toEqual({});
	});

	it('counts nothing', () => {
		const ctx = { ...UTC_CONTEXT, vacationToday: true };
		const plan = planSetup(input({ cards: [vocab(1)], ctx }), NOW);
		expect(plan.counts).toEqual({ due: 0, fresh: 0 });
	});
});

describe('planSetup, the card types with something to study (#289)', () => {
	const han = (n: number, written: string, deckIds = ['general']) =>
		build.card({
			id: `c-vocab-${n}`,
			kind: 'vocab',
			entryId: n,
			written,
			deckIds,
			createdAt: `2026-01-0${n}T00:00:00.000Z`
		});
	const reverseOn = { general: { deckId: 'general', cardTypes: ['reverse' as const, 'cloze' as const], extra: {} } };

	it('offers the language kinds that have an item in the Study all plan; the rest are hidden with a reason', () => {
		const cards = [han(1, '学校'), han(2, '水')];
		// Neither word has a sentence; 学校 has stroke data, 水 none (the index).
		const skip = new Set(['sentence:1', 'sentence:2', 'cloze:1', 'cloze:2', 'writing:2', 'writing:1']);
		const plan = planSetup(input({ cards, skip, language: 'zh' }), NOW);
		expect(plan.available).toEqual(['vocab', 'tone']);
		expect(plan.hidden).toEqual([
			{ kind: 'sentence', reason: 'noSentences' },
			{ kind: 'writing', reason: 'noWriting' }
		]);
		const noTone = planSetup(input({ cards, skip: new Set([...skip, 'tone:1', 'tone:2']), language: 'zh' }), NOW);
		expect(noTone.hidden).toContainEqual({ kind: 'tone', reason: 'noPinyin' });
	});

	it('single characters (是, a course’s script lessons) get sentence and tone cards like words', () => {
		const char = (n: number, written: string) =>
			build.card({
				id: `c-vocab-${n}`,
				kind: 'vocab',
				entryId: n,
				written,
				entryKind: 'character',
				deckIds: ['general']
			});
		const cards = [char(1, '是'), char(2, '我')];
		const plan = planSetup(input({ cards, language: 'zh' }), NOW);
		expect(plan.hidden.map((h) => h.kind)).not.toContain('sentence');
		expect(plan.hidden.map((h) => h.kind)).not.toContain('tone');
		// Ruled out by the eligibility index (no sentence): the usual reason, not "come with words".
		const none = planSetup(
			input({ cards, language: 'zh', skip: new Set(['sentence:1', 'sentence:2']) }),
			NOW
		);
		expect(none.hidden).toContainEqual({ kind: 'sentence', reason: 'noSentences' });
	});

	it('offers Read the sentence (#184) only when the selected decks hold such a card, and never warns without one', () => {
		const cards = [han(1, '学校')];
		const without = planSetup(input({ cards, kinds: ['vocab', 'read'], skip: new Set(['writing:1']) }), NOW);
		expect(without.available).not.toContain('read');
		expect(without.hidden.map((h) => h.kind)).not.toContain('read');
		expect(without.warnings.join(' ')).not.toMatch(/Read the sentence/);
		const read = build.card({ id: 'c-read-1', kind: 'read', entryId: 1, sentenceId: 9 });
		const withCard = planSetup(
			input({ cards: [...cards, read], kinds: ['vocab', 'read'], skip: new Set(['writing:1']) }),
			NOW
		);
		expect(withCard.available).toContain('read');
		expect(withCard.byKind.read).toBe(1);
		expect(withCard.companions).toBe(withCard.byKind.sentence);
	});

	it('a type whose words all have their card and none is due: nothing to study now', () => {
		const cards = [han(1, '学校'), build.card({ id: 'c-sentence-1', kind: 'sentence', entryId: 1, sentenceId: 9 })];
		const reviews = [
			build.review({ cardId: 'c-vocab-1', ts: '2026-02-28T10:00:00Z', grade: 4 }),
			build.review({ cardId: 'c-sentence-1', ts: '2026-02-28T10:00:00Z', grade: 4, mode: 'sentence' })
		];
		const plan = planSetup(input({ cards, reviews, skip: new Set(['writing:1']) }), NOW);
		expect(plan.hidden).toEqual([
			{ kind: 'vocab', reason: 'nothingNow' },
			{ kind: 'sentence', reason: 'nothingNow' },
			{ kind: 'writing', reason: 'noWriting' }
		]);
		expect(plan.guidance).toBe('Nothing is due and no new cards are left in the selected decks.');
	});

	it('opt-in kinds: only when a selected deck switches them on (the modal), or always (Advanced); cloze is not hidden by reverse', () => {
		const cards = [han(1, '学校')];
		expect(planSetup(input({ cards }), NOW).available).not.toContain('cloze');
		const modal = planSetup(input({ cards, deckSettings: reverseOn }), NOW);
		expect(modal.available).toEqual(expect.arrayContaining(['reverse', 'cloze']));
		const advanced = planSetup(input({ cards, optIns: 'any' }), NOW);
		expect(advanced.available).toEqual(expect.arrayContaining(['reverse', 'cloze']));
		const noCloze = planSetup(input({ cards, optIns: 'any', skip: new Set(['cloze:1']) }), NOW);
		expect(noCloze.hidden).toContainEqual({ kind: 'cloze', reason: 'noSentences' });
	});

	it('a hidden selected type gets no "nothing of this type" warning; nothing is hidden before the data is ready', () => {
		const cards = [han(1, '学校')];
		const plan = planSetup(input({ cards, kinds: ['vocab', 'sentence'], skip: new Set(['sentence:1']) }), NOW);
		expect(plan.hidden).toContainEqual({ kind: 'sentence', reason: 'noSentences' });
		expect(plan.warnings).toEqual([]);
		const loading = planSetup(input({ status: 'loading', cards, skip: new Set(['sentence:1']) }), NOW);
		expect(loading.hidden).toEqual([]);
		expect(loading.available).toEqual(['vocab', 'sentence', 'writing']);
	});

	it("counts what Study all holds of each offered kind, selected or not (Start's mix-in rows, #358)", () => {
		const cards = [han(1, '学校'), han(2, '水')];
		const skip = new Set(['sentence:1', 'sentence:2', 'cloze:1', 'cloze:2', 'writing:2']);
		// Only Vocab is selected; Writing and Tone still count what they would add.
		const plan = planSetup(input({ cards, skip, language: 'zh', kinds: ['vocab'] }), NOW);
		expect(plan.kindCounts.vocab).toBe(2);
		expect(plan.kindCounts.writing).toBe(1);
		expect(plan.kindCounts.tone).toBe(2);
		expect(plan.kindCounts.sentence).toBeUndefined();
		const modal = planSetup(input({ cards, skip, language: 'zh', deckSettings: reverseOn }), NOW);
		expect(modal.kindCounts.reverse).toBe(2);
		expect(planSetup(input({ status: 'loading', cards, language: 'zh' }), NOW).kindCounts).toEqual({});
	});

	it('a level session counts each kind it offers', () => {
		const level = {
			scheme: charScheme,
			levelName: 'N5',
			schemesLoaded: true,
			schemeError: '',
			schemeCount: 1,
			entries: glyphs,
			loading: false,
			error: ''
		};
		const plan = planSetup(input({ mode: 'levels', level }), NOW);
		expect(plan.kindCounts.vocab).toBe(3);
		expect(plan.kindCounts.writing).toBeGreaterThan(0);
		expect(plan.kindCounts.sentence).toBeUndefined();
	});

	it('a level session offers only what its unit studies', () => {
		const level = {
			scheme: charScheme,
			levelName: 'N5',
			schemesLoaded: true,
			schemeError: '',
			schemeCount: 1,
			entries: glyphs,
			loading: false,
			error: ''
		};
		const plan = planSetup(input({ mode: 'levels', level }), NOW);
		expect(plan.available).toEqual(['vocab', 'writing']);
		expect(plan.hidden).toEqual([{ kind: 'sentence', reason: 'notInLevels' }]);
	});
});
