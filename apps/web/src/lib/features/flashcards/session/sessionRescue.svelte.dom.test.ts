// Leech rescue in a session (sessionRescue.ts): the rescued card leaves the queue (also when it is on screen), the
// leech line says what happened, a changed grade keeps it out, and a late result never touches a newer leech line.
import { flushSync, tick } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import * as build from '#lib/testing/study.ts';
import type { Entry } from '#lib/api/types.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { StudyDays } from '#lib/time/studyDays.ts';
import { studyDay } from '#lib/time/studyDay.ts';

vi.mock('#lib/api/entries.ts', () => ({ getEntry: vi.fn() }));
vi.mock('#lib/api/audio.ts', () => ({ resolveAudio: vi.fn(async () => ({})) }));
vi.mock('#lib/notes/store.ts', () => ({
	loadNotes: vi.fn(async () => new Map()),
	loadNoteCfg: vi.fn(async () => ({ onAnswer: true, extra: {} }))
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyData: vi.fn()
}));
vi.mock('#lib/features/flashcards/commands/bulk.ts', () => ({ bulkCards: vi.fn(async () => []) }));
vi.mock('#lib/native/awake.ts', () => ({ keepAwake: vi.fn(() => () => {}) }));

import { getEntry } from '#lib/api/entries.ts';
import { loadStudyData } from '#lib/studycore/data.ts';
import { bulkCards } from '#lib/features/flashcards/commands/bulk.ts';
import { DEFAULT_CONFIG, type StudySessionConfig } from './session';
import { SessionHints } from './sessionHints.svelte';
import { StudySessionController } from './sessionController.svelte';

const word = (id: number): Entry =>
	({
		id,
		language: 'ja',
		kind: 'word',
		written: '水',
		readings: [{ type: 'kana', value: 'みず', plain: 'mizu', ord: 0 }],
		badges: [],
		variants: [],
		sentences: [],
		senses: [{ dictionaryId: 1, dictionaryName: 'J', packId: 'j', license: 'x', attribution: 'x', gloss: 'water' }]
	}) as unknown as Entry;

const card = (id: number): StudyCard =>
	build.card({ id: `v${id}`, kind: 'vocab', entryId: id, written: '水', deckIds: ['general'], tags: ['leech'] });

const decks: StudySessionConfig = {
	...DEFAULT_CONFIG,
	mode: 'decks',
	deckIds: ['general'],
	cardTypes: ['vocab'],
	newLimit: 20,
	reviewLimit: 100
};

let ctx: TestContext;
const roots: (() => void)[] = [];

function start(): StudySessionController {
	let ctl!: StudySessionController;
	const destroy = $effect.root(() => {
		const hints = new SessionHints({
			session: ctx.session,
			romanisation: {
				prefs: {},
				shows: () => true,
				showsText: () => true,
				text: (t: string) => t ?? '',
				shown: (r: unknown) => r,
				hidden: () => []
			} as never,
			cardHints: () => null,
			shownEntryId: () => ctl.shownCard?.entry.id,
			history: () => [...ctl.reviews, ...ctl.sessionReviews]
		});
		ctl = new StudySessionController({
			session: ctx.session,
			app: ctx.app,
			config: decks,
			missingConfig: false,
			shortcuts: ctx.app.shortcuts,
			hints
		});
	});
	roots.push(destroy);
	flushSync();
	return ctl;
}

async function settle(): Promise<void> {
	for (let i = 0; i < 20; i++) {
		await new Promise((r) => setTimeout(r, 0));
		flushSync();
	}
	await tick();
}

beforeEach(() => {
	ctx = testContext();
	vi.spyOn(StudyDays.prototype, 'day').mockImplementation((() => studyDay([])) as never);
	vi.spyOn(StudyDays.prototype, 'effectiveHistory').mockImplementation((() => []) as never);
	vi.spyOn(StudyDays.prototype, 'onChange').mockImplementation((() => () => {}) as never);
	Object.assign(ctx.session.outbox, { flush: vi.fn(async () => {}), recordReview: vi.fn(async () => null) });
	vi.spyOn(ctx.session.eligibility, 'ensure').mockResolvedValue(undefined as never);
	vi.mocked(getEntry).mockImplementation(async (id: number) => word(id));
	vi.mocked(loadStudyData).mockResolvedValue(build.history({ cards: [card(11), card(12)], reviews: [] }));
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'ja', name: 'ja' } as never],
		current: { id: 1, language: 'ja', name: 'ja' } as never
	});
});

afterEach(() => {
	while (roots.length > 0) roots.pop()!();
	vi.clearAllMocks();
});

const REST = { type: 'rest', day: '2026-12-17', until: '2026-12-23' } as const;

describe('rescueLeech', () => {
	it('a rest of the card on screen takes it out, says so and keeps it out of the session', async () => {
		const ctl = start();
		await settle();
		const onScreen = ctl.queue[ctl.index].cardId;
		ctl.leechCardId = onScreen;
		ctl.rescueOpen = true;
		await ctl.rescueLeech(REST);
		expect(bulkCards).toHaveBeenCalledWith(expect.anything(), 1, [onScreen], REST);
		expect(ctl.queue.map((item) => item.cardId)).not.toContain(onScreen);
		expect(ctl.rescued.has(onScreen)).toBe(true);
		expect(ctl.cards.find((c) => c.id === onScreen)?.buried).toEqual({ day: REST.day, until: REST.until });
		expect(ctl.rescueOpen).toBe(false);
		expect(ctl.leechCardId).toBeNull();
		expect(ctl.leechNote).toMatch(/The card rests/);
	});

	it('a fresh start of a card further on drops its later showings, not the card on screen', async () => {
		const ctl = start();
		await settle();
		const [first, later] = ctl.queue.map((item) => item.cardId);
		ctl.leechCardId = later;
		await ctl.rescueLeech({ type: 'restart', at: '2026-12-17T09:00:00Z' });
		expect(ctl.queue.map((item) => item.cardId)).toEqual([first]);
		const rescued = ctl.cards.find((c) => c.id === later)!;
		expect(rescued.reset).toEqual({ at: '2026-12-17T09:00:00Z' });
		expect(rescued.tags).toBeUndefined();
		expect(ctl.leechNote).toMatch(/starts over/);
	});

	it('a late result leaves a newer leech line as it is', async () => {
		const ctl = start();
		await settle();
		const [first, later] = ctl.queue.map((item) => item.cardId);
		let finish!: () => void;
		vi.mocked(bulkCards).mockImplementationOnce(() => new Promise((r) => (finish = () => r([]))));
		ctl.leechCardId = later;
		const running = ctl.rescueLeech(REST);
		ctl.leechCardId = first;
		ctl.leechNote = 'a newer leech';
		finish();
		await running;
		expect(ctl.leechCardId).toBe(first);
		expect(ctl.leechNote).toBe('a newer leech');
		expect(ctl.rescued.has(later)).toBe(true);
	});

	it('grading waits while a rescue is saving, and a rescue waits for a grade being saved', async () => {
		const ctl = start();
		await settle();
		const [, later] = ctl.queue.map((item) => item.cardId);
		ctl.rescueBusy = true;
		ctl.done = true;
		await ctl.submitGrade(3, 'key-digit');
		expect(ctx.session.outbox.recordReview).not.toHaveBeenCalled();
		ctl.rescueBusy = false;
		ctl.grading = true;
		ctl.leechCardId = later;
		await ctl.rescueLeech(REST);
		expect(bulkCards).not.toHaveBeenCalled();
		expect(ctl.queue.map((item) => item.cardId)).toContain(later);
	});

	it('the card menu waits while a rescue is saving', async () => {
		const ctl = start();
		await settle();
		expect(ctl.canSuspend).toBe(true);
		ctl.rescueBusy = true;
		expect(ctl.canSuspend).toBe(false);
	});

	it('a failed write keeps the sheet open with the error', async () => {
		const ctl = start();
		await settle();
		vi.mocked(bulkCards).mockRejectedValueOnce(new Error('offline'));
		ctl.leechCardId = ctl.queue[0].cardId;
		ctl.rescueOpen = true;
		await ctl.rescueLeech(REST);
		expect(ctl.rescueError).not.toBe('');
		expect(ctl.rescueOpen).toBe(true);
	});
});
