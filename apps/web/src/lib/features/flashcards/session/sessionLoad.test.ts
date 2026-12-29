// sessionLoad (#477, split out of the session controller): the configured level, the learner's notes and the queue
// planners, each called with a stand-in for the controller's fields it reads.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn(), getSchemeEntries: vi.fn() }));
vi.mock('#lib/notes/store.ts', () => ({ loadNotes: vi.fn(), loadNoteCfg: vi.fn() }));

import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import type { EntryBase, Scheme } from '#lib/api/types.ts';
import { t } from '#lib/i18n/index.ts';
import { loadNoteCfg, loadNotes } from '#lib/notes/store.ts';
import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { IDENTITY_CLOCK } from '#lib/studycore/studyClock.ts';
import type { StudyCardKind } from '#lib/studycore/types.ts';
import { memoryStorage, testContext, type TestContext } from '#lib/testing/context.ts';
import * as build from '#lib/testing/study.ts';
import { scheduleIndex } from '#lib/studycore/scheduler.ts';
import { practiceSessionConfig } from './practiceSession';
import { DEFAULT_CONFIG, SESSION_CONFIG_KEY, type StudySessionConfig } from './session';
import type { StudySessionController } from './sessionController.svelte';
import { newBook, type SessionDeps } from './sessionDeps';
import {
	LevelWorkspaceMismatch,
	levelEntriesRequest,
	loadSessionNotes,
	planQueue,
	sessionConfigPresent,
	type LevelRequest
} from './sessionLoad';

/** The controller fields sessionLoad reads and writes. */
interface ControllerStub {
	config: StudySessionConfig;
	kinds: StudyCardKind[];
	weights: readonly number[];
	sessionSeed: string;
	offlineSession: boolean;
	practiceMode: null;
	sessionLevel: string;
	sessionNotes: Map<number, string>;
}

function controller(config: Partial<StudySessionConfig> = {}): ControllerStub & StudySessionController {
	const stub: ControllerStub = {
		config: { ...DEFAULT_CONFIG, mode: 'decks', deckIds: ['general'], cardTypes: ['vocab'], ...config },
		kinds: ['vocab'],
		weights: DEFAULT_W,
		sessionSeed: 'seed',
		offlineSession: false,
		practiceMode: null,
		sessionLevel: '',
		sessionNotes: new Map()
	};
	return stub as ControllerStub & StudySessionController;
}

const scheme = (over: Partial<Scheme> = {}): Scheme => ({
	id: 4,
	name: 'JLPT',
	unit: 'character',
	language: 'ja',
	levels: [{ name: 'N5' }, { name: 'N4' }] as Scheme['levels'],
	...over
});

afterEach(() => {
	vi.unstubAllGlobals();
	vi.clearAllMocks();
});

describe('sessionConfigPresent', () => {
	it('says whether a setup was saved', () => {
		const storage = memoryStorage();
		vi.stubGlobal('sessionStorage', storage);
		expect(sessionConfigPresent()).toBe(false);
		storage.setItem(SESSION_CONFIG_KEY, '{}');
		expect(sessionConfigPresent()).toBe(true);
	});

	it('counts blocked or missing storage as present (no redirect loop)', () => {
		vi.stubGlobal('sessionStorage', undefined);
		expect(sessionConfigPresent()).toBe(true);
		vi.stubGlobal('sessionStorage', {
			getItem: () => {
				throw new Error('blocked');
			}
		});
		expect(sessionConfigPresent()).toBe(true);
	});
});

describe('levelEntriesRequest', () => {
	let d: SessionDeps;
	beforeEach(() => {
		d = { session: testContext().session } as SessionDeps;
	});

	it('asks for nothing in decks mode', async () => {
		await expect(levelEntriesRequest(controller(), d, 'ja')).resolves.toEqual({ entries: [], unit: 'word' });
		expect(getSchemes).not.toHaveBeenCalled();
	});

	it('refuses a levels session without a level', async () => {
		const c = controller({ mode: 'levels', schemeId: 4, levelName: null });
		await expect(levelEntriesRequest(c, d, 'ja')).rejects.toMatchObject({ key: 'study.session.levelUnset' });
	});

	it("loads the level's entries in its scheme's unit and names the level", async () => {
		const entries = [{ id: 11 }] as EntryBase[];
		vi.mocked(getSchemes).mockResolvedValue([scheme()]);
		vi.mocked(getSchemeEntries).mockResolvedValue(entries);
		const c = controller({ mode: 'levels', schemeId: 4, levelName: 'N5' });
		await expect(levelEntriesRequest(c, d, 'ja')).resolves.toEqual({ entries, unit: 'character' });
		expect(getSchemes).toHaveBeenCalledWith(d.session.caches.schemeList);
		expect(getSchemeEntries).toHaveBeenCalledWith(4, 'N5', 'character');
		expect(c.sessionLevel).toBe(t('study.session.levelName', { scheme: 'JLPT', level: 'N5' }));
		vi.mocked(getSchemes).mockResolvedValue([scheme({ unit: 'word' })]);
		await expect(levelEntriesRequest(c, d, 'ja')).resolves.toMatchObject({ unit: 'word' });
	});

	it("refuses a scheme of another workspace's language", async () => {
		vi.mocked(getSchemes).mockResolvedValue([scheme({ language: 'zh' })]);
		const c = controller({ mode: 'levels', schemeId: 4, levelName: 'N5' });
		const err = await levelEntriesRequest(c, d, 'ja').catch((e: unknown) => e);
		expect(err).toBeInstanceOf(LevelWorkspaceMismatch);
		expect(err).toMatchObject({ key: 'study.session.schemeMissing' });
		expect(c.sessionLevel).toBe('');
	});

	it('refuses a level the scheme no longer has', async () => {
		vi.mocked(getSchemes).mockResolvedValue([scheme()]);
		const c = controller({ mode: 'levels', schemeId: 4, levelName: 'N1' });
		const err = await levelEntriesRequest(c, d, 'ja').catch((e: unknown) => e);
		expect(err).toBeInstanceOf(LevelWorkspaceMismatch);
		expect(err).toMatchObject({ key: 'study.session.levelGone', args: { level: 'N1', scheme: 'JLPT' } });
		expect(getSchemeEntries).not.toHaveBeenCalled();
	});
});

describe('loadSessionNotes', () => {
	const notes = new Map([[11, 'my note']]);
	function deps(requestSeq: number): SessionDeps {
		return { book: { ...newBook(), requestSeq } } as SessionDeps;
	}

	it('shows the notes when the learner asked for them on the answer', async () => {
		vi.mocked(loadNotes).mockResolvedValue(notes);
		vi.mocked(loadNoteCfg).mockResolvedValue({ onAnswer: true } as Awaited<ReturnType<typeof loadNoteCfg>>);
		const c = controller();
		await loadSessionNotes(c, deps(3), 7, 3);
		expect(loadNotes).toHaveBeenCalledWith(7);
		expect(c.sessionNotes).toBe(notes);
	});

	it('shows none when they are off, for a superseded load, or on a failure', async () => {
		vi.mocked(loadNotes).mockResolvedValue(notes);
		vi.mocked(loadNoteCfg).mockResolvedValue({ onAnswer: false } as Awaited<ReturnType<typeof loadNoteCfg>>);
		const c = controller();
		await loadSessionNotes(c, deps(3), 7, 3);
		expect(c.sessionNotes.size).toBe(0);
		vi.mocked(loadNoteCfg).mockResolvedValue({ onAnswer: true } as Awaited<ReturnType<typeof loadNoteCfg>>);
		await loadSessionNotes(c, deps(4), 7, 3);
		expect(c.sessionNotes.size).toBe(0);
		vi.mocked(loadNotes).mockRejectedValue(new Error('offline'));
		await expect(loadSessionNotes(c, deps(3), 7, 3)).resolves.toBeUndefined();
		expect(c.sessionNotes.size).toBe(0);
	});
});

describe('planQueue', () => {
	let ctx: TestContext;
	beforeEach(() => {
		ctx = testContext();
	});

	const NOW = new Date('2026-03-01T12:00:00Z');
	const words = [1, 2, 3].map((n) => build.card({ id: `v${n}`, entryId: n }));
	const noLevel: LevelRequest = { entries: [], unit: 'word' };

	function plan(c: StudySessionController, data = build.history({ cards: words })) {
		return planQueue(c, ctx.session, {
			data,
			levelRequest: noLevel,
			keyOf: null,
			schedules: scheduleIndex(data.cards, data.reviews, DEFAULT_W, IDENTITY_CLOCK),
			loaded: contextForData(ctx.session.zone, data, 1),
			now: NOW,
			workspaceId: 1,
			language: 'ja'
		});
	}

	const ids = (items: { card?: { id: string } | null }[]) => items.map((item) => item.card?.id);

	it("plans a deck session's new cards within the new-card limit", () => {
		const all = plan(controller({ newLimit: 20 }));
		expect(ids(all.queue).sort()).toEqual(['v1', 'v2', 'v3']);
		const two = plan(controller({ newLimit: 2 }));
		expect(two.queue).toHaveLength(2);
	});

	it("keeps a deck session to the mistake notebook's cards when it names them", () => {
		const { queue } = plan(controller({ cardIds: ['v2'] }));
		expect(ids(queue)).toEqual(['v2']);
	});

	it('crams exactly the chosen cards, with no reserve', () => {
		const c = controller(practiceSessionConfig(['v3', 'v1'], '/flashcards/cards', 1));
		const { queue, reserve, backfillLeft } = plan(c);
		expect(ids(queue).sort()).toEqual(['v1', 'v3']);
		expect(reserve).toEqual([]);
		expect(backfillLeft).toBe(0);
	});

	it('plans a focus session from its source only, with no reserve', () => {
		// No card is a leech: the focus on leeches has nothing to study, where the decks would offer all three.
		const c = controller({ practice: { type: 'focus', source: 'leeches', size: 10 } });
		const { queue, reserve, backfillLeft } = plan(c);
		expect(queue).toEqual([]);
		expect(reserve).toEqual([]);
		expect(backfillLeft).toBe(0);
	});
});
