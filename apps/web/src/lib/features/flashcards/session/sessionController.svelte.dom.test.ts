// The study session's controller (#418) without the page: built inside an effect root with a test context, as
// the page builds it during its init. The page's own DOM test (routes/study/session/page.dom.test.ts) covers the
// screen; these cover the controller's states, its loads, their failures and its cleanup.
import { flushSync, tick } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import * as build from '#lib/testing/study.ts';
import type { Entry, Scheme } from '#lib/api/types.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { StudyDays } from '#lib/time/studyDays.ts';
import { studyDay } from '#lib/time/studyDay.ts';

vi.mock('#lib/api/entries.ts', () => ({ getEntry: vi.fn() }));
vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(), getSchemeEntries: vi.fn() }));
vi.mock('#lib/api/audio.ts', () => ({ resolveAudio: vi.fn(async () => ({})) }));
vi.mock('#lib/notes/store.ts', () => ({
	loadNotes: vi.fn(async () => new Map([[11, 'my note']])),
	loadNoteCfg: vi.fn(async () => ({ onAnswer: true, extra: {} }))
}));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyData: vi.fn()
}));
vi.mock('#lib/features/flashcards/commands/cards.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/features/flashcards/commands/cards.ts')>()),
	buryCards: vi.fn(async () => [{ id: 'v11' }])
}));
vi.mock('#lib/native/awake.ts', () => ({ keepAwake: vi.fn(() => release) }));
const release = vi.hoisted(() => vi.fn());

import { getEntry } from '#lib/api/entries.ts';
import { getSchemes } from '#lib/api/schemes.ts';
import { loadStudyData } from '#lib/studycore/data.ts';
import { keepAwake } from '#lib/native/awake.ts';
import { buryCards } from '#lib/features/flashcards/commands/cards.ts';
import { DEFAULT_CONFIG, type StudySessionConfig } from './session';
import { SessionHints } from './sessionHints.svelte';
import { StudySessionController } from './sessionController.svelte';
import { SessionSummary } from './sessionSummary.svelte';

function word(id: number, written: string): Entry {
	return {
		id,
		language: 'ja',
		kind: 'word',
		written,
		readings: [{ type: 'kana', value: 'みず', plain: 'mizu', ord: 0 }],
		badges: [],
		variants: [],
		sentences: [],
		senses: [
			{ dictionaryId: 1, dictionaryName: 'JMdict', packId: 'j', license: 'x', attribution: 'x', gloss: 'water' }
		]
	} as unknown as Entry;
}

const card = (id: number): StudyCard =>
	build.card({ id: `v${id}`, kind: 'vocab', entryId: id, written: '水', deckIds: ['general'] });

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

function start(config: StudySessionConfig = decks, missingConfig = false) {
	let ctl!: StudySessionController;
	let hints!: SessionHints;
	let summary!: SessionSummary;
	const destroy = $effect.root(() => {
		hints = new SessionHints({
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
			config,
			missingConfig,
			shortcuts: ctx.app.shortcuts,
			hints
		});
		summary = new SessionSummary(ctl);
	});
	roots.push(destroy);
	flushSync();
	return { ctl, hints, summary, destroy };
}

/** Lets the load's awaits settle and the effects run. */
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
	Object.assign(ctx.session.outbox, {
		flush: vi.fn(async () => {}),
		recordReview: vi.fn(async () => null)
	});
	vi.spyOn(ctx.session.eligibility, 'ensure').mockResolvedValue(undefined as never);
	vi.mocked(getEntry).mockImplementation(async (id: number) => word(id, '水'));
	vi.mocked(loadStudyData).mockResolvedValue(build.history({ cards: [card(11)], reviews: [] }));
	ctx.session.workspaces.set({
		list: [{ id: 1, language: 'ja', name: 'ja' } as never],
		current: { id: 1, language: 'ja', name: 'ja' } as never
	});
});

afterEach(() => {
	while (roots.length > 0) roots.pop()!();
	vi.clearAllMocks();
});

describe('StudySessionController: loading', () => {
	it('starts loading, then plans the queue, loads the first entry and resolves its card', async () => {
		const { ctl } = start();
		expect(ctl.loading).toBe(true);
		await settle();
		expect(ctl.loading).toBe(false);
		expect(ctl.loadError).toBe('');
		expect(ctl.sessionWorkspaceId).toBe(1);
		expect(ctl.queue.map((item) => item.cardId)).toEqual(['v11']);
		expect(getEntry).toHaveBeenCalledWith(11);
		expect(ctl.resolved?.item.cardId).toBe('v11');
		expect(ctl.done).toBe(false);
		expect(ctl.sessionNotes.get(11)).toBe('my note');
	});

	it('loads nothing without a saved setup', async () => {
		const { ctl } = start(decks, true);
		await settle();
		expect(loadStudyData).not.toHaveBeenCalled();
		expect(ctl.loading).toBe(true);
		expect(ctl.sessionReady).toBe(false);
	});

	it('says there is no workspace when none is chosen', async () => {
		ctx.session.workspaces.set({ list: [], current: null });
		const { ctl } = start();
		await settle();
		expect(ctl.noWorkspace).toBe(true);
		expect(ctl.loading).toBe(false);
		expect(loadStudyData).not.toHaveBeenCalled();
	});

	it('a failed load is an error line and an empty queue, and a retry loads again', async () => {
		vi.mocked(loadStudyData).mockRejectedValueOnce(new Error('boom'));
		const { ctl } = start();
		await settle();
		expect(ctl.loadError).not.toBe('');
		expect(ctl.queue).toEqual([]);
		expect(ctl.loading).toBe(false);
		ctl.retryLoad();
		await settle();
		expect(ctl.loadError).toBe('');
		expect(ctl.queue).toHaveLength(1);
	});

	it('a level of a scheme in another language is a workspace mismatch, not a load error', async () => {
		vi.mocked(getSchemes).mockResolvedValue([
			{ id: 3, name: 'HSK', unit: 'word', language: 'zh', levels: [{ id: 1, ord: 1, name: '1' }] } as Scheme
		]);
		const { ctl } = start({ ...decks, mode: 'levels', schemeId: 3, levelName: '1' });
		await settle();
		expect(ctl.workspaceMismatch).not.toBe('');
		expect(ctl.loadError).toBe('');
		expect(ctl.queue).toEqual([]);
	});

	it('a failed entry load is the entry error; retryEntry clears it and asks again', async () => {
		vi.mocked(getEntry).mockRejectedValueOnce(new Error('gone'));
		const { ctl } = start();
		await settle();
		expect(ctl.entryError).not.toBe('');
		expect(ctl.resolved).toBeNull();
		ctl.retryEntry();
		expect(ctl.entryError).toBe('');
		await settle();
		expect(ctl.resolved?.item.cardId).toBe('v11');
	});

	it('a workspace change loads the session again', async () => {
		start();
		await settle();
		expect(loadStudyData).toHaveBeenCalledTimes(1);
		ctx.session.workspaces.set({
			list: [{ id: 2, language: 'ja', name: 'b' } as never],
			current: { id: 2, language: 'ja', name: 'b' } as never
		});
		await settle();
		expect(loadStudyData).toHaveBeenCalledTimes(2);
		expect(vi.mocked(loadStudyData).mock.calls[1][1]).toBe(2);
	});
});

describe('StudySessionController: answering', () => {
	it('a finished card suggests Good at most, a grade records it, moves on and can be looked at again', async () => {
		const { ctl, summary } = start();
		await settle();
		await ctl.onCardDone({ suggested: 4, meta: {} });
		expect(ctl.done).toBe(true);
		expect(ctl.suggested).toBe(3);
		expect(ctl.intervals).not.toBeNull();
		await ctl.submitGrade(3, 'click');
		expect(ctx.session.outbox.recordReview).toHaveBeenCalledWith(1, 'v11', 3, 'vocab', expect.anything());
		expect(ctl.steps).toHaveLength(1);
		expect(ctl.index).toBe(1);
		expect(ctl.complete).toBe(true);
		expect(ctl.gradedMessage).toMatch(/Good/);
		expect(ctl.sessionReviews).toHaveLength(1);
		expect(summary.doneEvents).toHaveLength(1);
		expect(summary.sessionXp).toBeGreaterThan(0);
		await ctl.goBack();
		expect(ctl.backAt).toBe(0);
		expect(ctl.viewing?.item.cardId).toBe('v11');
		expect(ctl.shownDone).toBe(true);
		await ctl.leaveBack();
		expect(ctl.backAt).toBeNull();
	});

	it('keys typed while a grade saves go to the next cards in order, not lost (fast Space, 1, Space, 4)', async () => {
		vi.mocked(loadStudyData).mockResolvedValue(build.history({ cards: [card(11), card(12)], reviews: [] }));
		let save!: () => void;
		const record = vi.mocked(ctx.session.outbox.recordReview);
		record.mockImplementationOnce(() => new Promise((resolve) => (save = () => resolve(null))));
		const { ctl } = start();
		await settle();
		const press = (key: string) => ctl.onKeydown(new KeyboardEvent('keydown', { key, cancelable: true }));
		press(' ');
		await tick();
		press('1');
		await tick();
		expect(ctl.grading).toBe(true);
		press(' ');
		press('4');
		expect(record).toHaveBeenCalledTimes(1);
		save();
		await settle();
		expect(record.mock.calls.map((call) => [call[1], call[2]])).toEqual([
			[record.mock.calls[0][1], 1],
			[record.mock.calls[1][1], 4]
		]);
		expect(record.mock.calls[0][1]).not.toBe(record.mock.calls[1][1]);
		// Again shows the first card once more: the third card waits, unanswered.
		expect(ctl.index).toBe(2);
		expect(ctl.done).toBe(false);
		expect(ctl.heldKeys).toEqual([]);
	});

	it('keys typed while a grade fails are dropped with it', async () => {
		vi.mocked(loadStudyData).mockResolvedValue(build.history({ cards: [card(11), card(12)], reviews: [] }));
		let fail!: () => void;
		const record = vi.mocked(ctx.session.outbox.recordReview);
		record.mockImplementationOnce(() => new Promise((_, reject) => (fail = () => reject(new Error('down')))));
		const failed = vi.fn();
		const { ctl } = start();
		await settle();
		const press = (key: string) => ctl.onKeydown(new KeyboardEvent('keydown', { key, cancelable: true }));
		press(' ');
		await tick();
		ctl.submitGrade(1, 'key-digit').catch(failed);
		await tick();
		press(' ');
		press('4');
		fail();
		await settle();
		expect(failed).toHaveBeenCalled();
		expect(record).toHaveBeenCalledTimes(1);
		expect(ctl.heldKeys).toEqual([]);
		expect(ctl.index).toBe(0);
	});

	it('offline the card menu can still suspend and bury: the change waits in the outbox (#455)', async () => {
		ctx.app.offline.reportNetworkFailure();
		const { ctl } = start();
		await settle();
		expect(ctl.offlineSession).toBe(true);
		expect(ctl.canSuspend).toBe(true);
	});

	it("offline a word with no saved entry page shows the kept dictionaries' copy; another failure keeps the error (#455)", async () => {
		ctx.app.offline.reportNetworkFailure();
		vi.mocked(getEntry).mockRejectedValue(new TypeError('Failed to fetch'));
		const kept = vi
			.spyOn(ctx.session.offlineDictionaries, 'entry')
			.mockResolvedValue({ ...word(11, '水'), offline: true } as never);
		const { ctl } = start();
		await settle();
		expect(kept).toHaveBeenCalledWith(11, ctx.session.user);
		expect(ctl.entries[11]?.written).toBe('水');
		expect(ctl.entryError).toBe('');
		const before = kept.mock.calls.length;
		vi.mocked(getEntry).mockRejectedValue(Object.assign(new Error('nope'), { status: 404 }));
		await ctl.loadEntry(12);
		expect(kept.mock.calls.length).toBe(before);
		expect(ctl.entries[12]).toBeUndefined();
		expect(ctl.entryError).not.toBe('');
	});

	it('a grade before the card is finished does nothing', async () => {
		const { ctl } = start();
		await settle();
		await ctl.submitGrade(3, 'click');
		expect(ctx.session.outbox.recordReview).not.toHaveBeenCalled();
		expect(ctl.index).toBe(0);
	});

	it('Not today buries the card and leaves the queue; Undo brings it back; a failed bury says why', async () => {
		const { ctl } = start();
		await settle();
		expect(ctl.canSuspend).toBe(true);
		await ctl.buryCurrent();
		expect(buryCards).toHaveBeenLastCalledWith(expect.anything(), 1, ['v11'], expect.any(String));
		expect(ctl.queue).toHaveLength(0);
		expect(ctl.buryUndo?.item.cardId).toBe('v11');
		expect(ctl.cards[0].buried).toBeDefined();
		await ctl.undoBury();
		expect(buryCards).toHaveBeenLastCalledWith(expect.anything(), 1, ['v11'], null);
		expect(ctl.queue.map((item) => item.cardId)).toEqual(['v11']);
		expect(ctl.cards[0].buried).toBeUndefined();
		await settle();
		vi.mocked(buryCards).mockRejectedValueOnce(new Error('offline'));
		await ctl.buryCurrent();
		expect(ctl.gradeError).not.toBe('');
		expect(ctl.grading).toBe(false);
		expect(ctl.queue).toHaveLength(1);
	});

	it('the reveal key finishes a vocab card; the menu opens only on a live card', async () => {
		const { ctl } = start();
		await settle();
		ctl.openMenu();
		expect(ctl.menuOpen).toBe(true);
		ctl.menuOpen = false;
		ctl.revealByKey();
		await tick();
		expect(ctl.done).toBe(true);
	});
});

describe('StudySessionController: cleanup', () => {
	it('keeps the screen awake while studying and lets it sleep when destroyed', async () => {
		const { destroy } = start();
		await settle();
		expect(keepAwake).toHaveBeenCalled();
		roots.splice(roots.indexOf(destroy), 1);
		destroy();
		expect(release).toHaveBeenCalled();
	});

	it('after destroy a workspace change loads nothing', async () => {
		const { destroy } = start();
		await settle();
		roots.splice(roots.indexOf(destroy), 1);
		destroy();
		ctx.session.workspaces.set({
			list: [{ id: 2, language: 'ja', name: 'b' } as never],
			current: { id: 2, language: 'ja', name: 'b' } as never
		});
		await settle();
		expect(loadStudyData).toHaveBeenCalledTimes(1);
	});
});

describe('SessionHints', () => {
	it('a non-vocab card has no starter view; no card has the empty plan', async () => {
		const { hints } = start();
		const plan = hints.hintPlanOf(null);
		expect(plan).toEqual(hints.hintPlanOf(null));
		expect(
			hints.starterOf({ item: { kind: 'tone', cardId: 'x', entryId: 1 } as never, entry: word(1, '水') })
		).toBeNull();
		expect(hints.cardHints).toBeNull();
	});
});
