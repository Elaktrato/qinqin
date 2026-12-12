// Offline card writes (#455, docs/contracts/pwa/outbox-v4.json): a card write the server cannot take waits in the
// outbox, is shown at once and after a reload, and the flush sends it before the reviews, merged with what another
// device wrote to the same card id.
import { IDBFactory } from 'fake-indexeddb';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

import { newSession, studyContext, type TestContext } from '#lib/testing/context.ts';
import { browserTimers, type Timers } from '#lib/context/deps.ts';
import { StudyServer } from '#lib/testing/studyServer.ts';
import { addCard, suspendCards } from '#lib/features/flashcards/commands/cards.ts';
import { deckSessionPlan } from '#lib/features/flashcards/session/cardFlow.ts';
import { DEFAULT_W } from './fsrsParams';
import { UTC_CONTEXT } from './studyContext';
import { getStudyData, loadStudyData } from './data';
import { cardRow, type CardRow } from './rows';
import type { StudyCard } from './types';
import versions from '../../../../../docs/contracts/sync/push-versions.json';

const WS = 7;
const ENTRY = 1201;
let ctx: TestContext;
let server: StudyServer;
let factory: IDBFactory;
/** While true every push and event post fails as a network failure (the pull still answers: the saved pages). */
let offline = false;
let posted: string[] = [];
/**
 * The clock of the server and the session (ms). It moves only when a timer fires: a timer set for `ms` runs on the next
 * turn and moves the clock to its due time. So a test decides which second a write and a pull fall into, and the
 * flush's wait for the pull window costs no real time.
 */
let clock = 0;
const warpTimers: Timers = {
	...browserTimers,
	set(fn, ms) {
		const due = clock + ms;
		return setTimeout(() => {
			clock = Math.max(clock, due);
			fn();
		}, 0);
	},
	clear(handle) {
		clearTimeout(handle as ReturnType<typeof setTimeout>);
	}
};

function serverCard(over: Partial<StudyCard> = {}, at = '2026-12-07T06:00:00.000Z', deleted = false): CardRow {
	const card: StudyCard = {
		id: `c-vocab-${ENTRY}`,
		kind: 'vocab',
		entryId: ENTRY,
		deckIds: ['general'],
		createdAt: '2026-12-06T20:00:00.000Z',
		...over
	};
	return { ...cardRow(card), workspaceId: WS, version: 1, updatedAt: at, deletedAt: deleted ? at : null } as CardRow;
}

function storedCard(id = `c-vocab-${ENTRY}`): CardRow | undefined {
	return server.typedRows('cards', WS).find((row) => (row as CardRow).id === id) as CardRow | undefined;
}

function context(): TestContext {
	return studyContext({ deps: { indexedDB: factory, now: () => clock, timers: warpTimers } });
}

beforeEach(() => {
	factory = new IDBFactory();
	// A quarter past the start of a second of today.
	clock = Math.floor(Date.now() / 1000) * 1000 + 250;
	offline = false;
	posted = [];
	const local = new Map<string, string>([['qinqin.token', 'test-token']]);
	vi.stubGlobal('localStorage', {
		getItem: (k: string) => local.get(k) ?? null,
		setItem: (k: string, v: string) => void local.set(k, v),
		removeItem: (k: string) => void local.delete(k),
		key: (i: number) => [...local.keys()][i] ?? null,
		get length() {
			return local.size;
		}
	});
	server = new StudyServer({ now: () => clock });
	server.extra = (url, init) => {
		if (url.pathname !== '/api/events/batch') return undefined;
		const body = JSON.parse(String(init?.body)) as { events: { id: string }[] };
		for (const event of body.events) posted.push(`event:${event.id}`);
		return new Response(JSON.stringify({ accepted: body.events.length, duplicates: 0 }), {
			headers: { 'content-type': 'application/json' }
		});
	};
	vi.stubGlobal(
		'fetch',
		vi.fn(async (input: unknown, init?: RequestInit) => {
			const path = String(input);
			if (offline && (path.startsWith('/api/sync/push') || path.startsWith('/api/events/batch')))
				throw new TypeError('Failed to fetch');
			if (path.startsWith('/api/sync/push')) posted.push('push');
			return server.fetch(input, init);
		})
	);
	ctx = context();
});

afterEach(() => {
	ctx.app.auth.set({ token: null, user: null }, 'expired');
	vi.unstubAllGlobals();
});

describe('a card added while the server cannot be reached', () => {
	it('is queued, shown at once, and lands once when the connection is back', async () => {
		await getStudyData(ctx.session.study, WS);
		offline = true;
		const card = await addCard(ctx.session.study, WS, ENTRY, { written: '书', deckIds: ['d1'] });
		expect(card.id).toBe(`c-vocab-${ENTRY}`);
		expect((await getStudyData(ctx.session.study, WS)).cards.map((c) => c.id)).toEqual([card.id]);
		expect(ctx.session.outbox.pendingKinds(1)).toEqual({ reviews: 0, newCards: 1, changes: 0 });
		expect(ctx.app.offline.queuedKinds).toEqual({ reviews: 0, newCards: 1, changes: 0 });
		expect(storedCard()).toBeUndefined();

		offline = false;
		await ctx.session.outbox.flush();
		expect(storedCard()).toMatchObject({ id: card.id, deckIds: ['d1'], written: '书', deletedAt: null });
		expect(server.typedRows('cards', WS)).toHaveLength(1);
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
		expect((await getStudyData(ctx.session.study, WS)).cards.map((c) => c.id)).toEqual([card.id]);
	});

	it('a review of it waits too, and the flush sends the card before the review', async () => {
		await getStudyData(ctx.session.study, WS);
		offline = true;
		const card = await addCard(ctx.session.study, WS, ENTRY, { written: '书' });
		const review = await ctx.session.outbox.recordReview(WS, card.id, 3);
		expect(ctx.session.outbox.pendingKinds(1)).toEqual({ reviews: 1, newCards: 1, changes: 0 });
		expect((await loadStudyData(ctx.session.study, WS)).reviews.map((r) => r.id)).toEqual([review!.id]);

		offline = false;
		posted = [];
		await ctx.session.outbox.flush();
		expect(posted).toEqual(['push', `event:${review!.id}`]);
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
	});

	it('the same word added on another device meanwhile: one row, merged by the survivor rules', async () => {
		await getStudyData(ctx.session.study, WS);
		offline = true;
		await addCard(ctx.session.study, WS, ENTRY, { written: '书', deckIds: ['d1'] });
		// Device B added the word earlier, to another deck, and its write reached the server first.
		server.putTyped('cards', serverCard({ deckIds: ['d2'] }, new Date(clock - 1_000).toISOString()));

		offline = false;
		await ctx.session.outbox.flush();
		const row = storedCard()!;
		expect(server.typedRows('cards', WS)).toHaveLength(1);
		expect(row.deckIds).toEqual(['d2', 'd1']);
		expect(row.createdAt).toBe('2026-12-06T20:00:00.000Z');
		expect(row.written).toBe('书');
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
	});

	it('the same word added on another device within the second before the flush: merged, not overwritten', async () => {
		await getStudyData(ctx.session.study, WS);
		offline = true;
		await addCard(ctx.session.study, WS, ENTRY, { written: '书', deckIds: ['d1'] });
		// Device B's write reaches the server in the same second the flush starts: a pull now would not see it yet.
		server.putTyped('cards', serverCard({ deckIds: ['d2'] }, new Date(clock).toISOString()));

		offline = false;
		await ctx.session.outbox.flush();
		const row = storedCard()!;
		expect(server.typedRows('cards', WS)).toHaveLength(1);
		expect(row.deckIds).toEqual(['d2', 'd1']);
		expect(row.createdAt).toBe('2026-12-06T20:00:00.000Z');
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
	});

	it('a push skipped because a newer write landed in between is read and merged again', async () => {
		await getStudyData(ctx.session.study, WS);
		offline = true;
		await addCard(ctx.session.study, WS, ENTRY, { deckIds: ['d1'] });
		offline = false;
		// The first push is answered as skipped, and another device's write lands right then.
		const answer = server.fetch;
		let pushes = 0;
		vi.mocked(fetch).mockImplementation(async (input, init) => {
			if (String(input) === '/api/sync/push' && pushes++ === 0) {
				// Stamped this very second: the pull's window ends at the start of the current second (sync contract), so the
				// read again waits until its window covers the skip.
				server.putTyped('cards', serverCard({ deckIds: ['d3'] }, new Date(clock).toISOString()));
				return Response.json({
					dataAccepted: 0,
					dataSkipped: 1,
					dataRefused: 0,
					skipped: [{ collection: 'cards', id: `c-vocab-${ENTRY}` }]
				});
			}
			return answer(input, init);
		});
		await ctx.session.outbox.flush();
		expect(pushes).toBe(2);
		expect(storedCard()!.deckIds).toEqual(['d3', 'd1']);
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
	});

	// docs/contracts/sync/push-versions.json `race` (contract 159): the write lands after the flush's pull, in the same
	// second, before its push. Without the version check the push won as a plain last write and the write was lost.
	it('the same word added on another device between the flush pull and its push, in the same second: merged after the read again', async () => {
		const { race } = versions;
		await getStudyData(ctx.session.study, WS);
		offline = true;
		await addCard(ctx.session.study, WS, ENTRY, { deckIds: race.queued.deckIds });
		offline = false;
		const answer = server.fetch;
		let pushes = 0;
		const pullSeconds: number[] = [];
		vi.mocked(fetch).mockImplementation(async (input, init) => {
			if (String(input).startsWith('/api/sync/pull')) pullSeconds.push(Math.floor(clock / 1000));
			if (String(input) === '/api/sync/push' && pushes++ === 0) {
				// The other device's add reaches the server now: after the pull, in that pull's second, before this push.
				expect(Math.floor(clock / 1000)).toBe(pullSeconds.at(-1));
				server.putTyped('cards', serverCard({ deckIds: race.between.deckIds }, new Date(clock).toISOString()));
			}
			return answer(input, init);
		});
		await ctx.session.outbox.flush();
		expect(pushes).toBe(race.expect.pushes);
		expect(server.typedRows('cards', WS)).toHaveLength(1);
		expect(storedCard()!.deckIds).toEqual(race.expect.deckIds);
		expect(storedCard()!.version).toBe(race.expect.version);
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
	});

	it('another device writes before every push: merged again three times, then kept for the next flush, nothing overwritten', async () => {
		await getStudyData(ctx.session.study, WS);
		offline = true;
		await addCard(ctx.session.study, WS, ENTRY, { deckIds: ['d1'] });
		offline = false;
		const answer = server.fetch;
		let pushes = 0;
		let busy = true;
		vi.mocked(fetch).mockImplementation(async (input, init) => {
			if (busy && String(input) === '/api/sync/push') {
				pushes++;
				const held = storedCard();
				server.putTyped('cards', {
					...serverCard({ deckIds: [`b${pushes}`] }, new Date(clock).toISOString()),
					version: (held?.version ?? 0) + 1
				});
			}
			return answer(input, init);
		});
		await ctx.session.outbox.flush();
		expect(pushes).toBe(4);
		expect(storedCard()).toMatchObject({ deckIds: ['b4'], version: 4 });
		expect(ctx.session.outbox.pendingCount(1)).toBe(1);

		// The other device stops; the next flush merges with its last write.
		busy = false;
		await ctx.session.outbox.flush();
		expect(storedCard()).toMatchObject({ deckIds: ['b4', 'd1'], version: 5 });
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
	});

	it('a card this tab wrote online, changed offline later: the flush reads its server version and sends the change', async () => {
		await getStudyData(ctx.session.study, WS);
		await addCard(ctx.session.study, WS, ENTRY, { deckIds: ['d1'] });
		expect(storedCard()!.version).toBe(1);
		// The server stamps its write stamp to the second (this stand-in keeps the pushed stamp): the pulled copy is then
		// older than the tab's own, so the tab keeps holding its write, whose server version it does not know.
		const landed = storedCard()!;
		server.putTyped('cards', {
			...landed,
			updatedAt: new Date(Math.floor(Date.parse(landed.updatedAt) / 1000) * 1000).toISOString()
		});
		clock += 2_000;
		await ctx.session.study.cache.view(WS, { force: true });
		expect(ctx.session.study.cache.heldRow(WS, `cards:c-vocab-${ENTRY}`)?.version).toBe(0);
		// Later the change is made offline.
		clock += 120_000;
		offline = true;
		await suspendCards(ctx.session.study, WS, [`c-vocab-${ENTRY}`]);
		offline = false;
		posted = [];
		await ctx.session.outbox.flush();
		expect(posted).toEqual(['push']);
		expect(storedCard()).toMatchObject({ deckIds: ['d1'], version: 2 });
		expect(storedCard()!.extra.suspended).toBeDefined();
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
	});

	it('an add brings a card deleted on another device back', async () => {
		server.putTyped('cards', serverCard({}, '2026-12-01T00:00:00.000Z'));
		await getStudyData(ctx.session.study, WS);
		server.putTyped('cards', serverCard({}, new Date(clock - 2_000).toISOString(), true));
		// This device has not seen the deletion; its add of the word again (another card kind keeps the test honest) is queued.
		offline = true;
		await addCard(ctx.session.study, WS, ENTRY, { kind: 'sentence', deckIds: ['d1'] });
		await ctx.session.outbox.queueRows([
			{
				...ctx.session.outbox.queuedRows(1, WS)[0],
				key: `row:${WS}:cards:c-vocab-${ENTRY}`,
				mode: 'add',
				body: {
					...cardRow({
						id: `c-vocab-${ENTRY}`,
						kind: 'vocab',
						entryId: ENTRY,
						deckIds: ['d1'],
						createdAt: '2026-12-07T08:00:00.000Z'
					})
				}
			}
		]);
		offline = false;
		await ctx.session.outbox.flush();
		expect(storedCard()).toMatchObject({ deletedAt: null, deckIds: ['d1'] });
	});
});

describe('a change to a card made offline', () => {
	it('suspends at once; dropped with a note when the card was deleted on another device meanwhile', async () => {
		server.putTyped('cards', serverCard({}, '2026-12-01T00:00:00.000Z'));
		await getStudyData(ctx.session.study, WS);
		offline = true;
		await suspendCards(ctx.session.study, WS, [`c-vocab-${ENTRY}`]);
		expect((await getStudyData(ctx.session.study, WS)).cards[0].suspended).toBeDefined();
		expect(ctx.session.outbox.pendingKinds(1)).toEqual({ reviews: 0, newCards: 0, changes: 1 });
		server.putTyped('cards', serverCard({}, new Date(clock - 1_000).toISOString(), true));

		offline = false;
		const shown = vi.spyOn(ctx.session.notices, 'show');
		await ctx.session.outbox.flush();
		expect(storedCard()!.deletedAt).not.toBeNull();
		expect(shown).toHaveBeenCalledWith('1 card change was dropped: the card was deleted on another device.');
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
	});

	it('a 4xx refusal drops it with a note; a 503 keeps it', async () => {
		server.putTyped('cards', serverCard({}, '2026-12-01T00:00:00.000Z'));
		await getStudyData(ctx.session.study, WS);
		offline = true;
		await suspendCards(ctx.session.study, WS, [`c-vocab-${ENTRY}`]);
		offline = false;
		const answer = server.fetch;
		let status = 503;
		vi.mocked(fetch).mockImplementation(async (input, init) =>
			String(input) === '/api/sync/push'
				? Response.json({ error: 'bad_request', message: 'no' }, { status })
				: answer(input, init)
		);
		await ctx.session.outbox.flush();
		expect(ctx.session.outbox.pendingCount(1)).toBe(1);
		status = 400;
		const shown = vi.spyOn(ctx.session.notices, 'show');
		// The 503 backed off; an explicit trigger (back online) tries at once.
		await ctx.session.outbox.flush();
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
		expect(shown).toHaveBeenCalledWith('1 card change was not saved: the server refused it.');
	});

	it('a write that lands online replaces the queued write of the same card', async () => {
		server.putTyped('cards', serverCard({ deckIds: ['d2'] }, '2026-12-01T00:00:00.000Z'));
		await getStudyData(ctx.session.study, WS);
		offline = true;
		await suspendCards(ctx.session.study, WS, [`c-vocab-${ENTRY}`]);
		offline = false;
		await ctx.session.outbox.queueRows([]);
		// Back online the learner moves the card before the flush ran: planned over the queued suspension.
		const { moveCards } = await import('#lib/features/flashcards/commands/cards.ts');
		await moveCards(ctx.session.study, WS, [`c-vocab-${ENTRY}`], 'general');
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
		expect(storedCard()).toMatchObject({ deckIds: ['general'] });
		expect(storedCard()!.extra.suspended).toBeDefined();
	});
});

describe('durability (fake-indexeddb)', () => {
	it('a queued card survives a kill and an offline reload, shown over the saved pages, and lands once', async () => {
		await getStudyData(ctx.session.study, WS);
		offline = true;
		await addCard(ctx.session.study, WS, ENTRY, { written: '书' });
		// The tab is killed: no sign-out, a new app on the same device later.
		ctx.app.auth.set({ token: null, user: null }, 'expired');
		ctx = context();
		// Offline reload: the pull answers from the saved pages (the server's rows, without the card).
		const data = await getStudyData(ctx.session.study, WS);
		expect(data.cards.map((c) => c.id)).toEqual([`c-vocab-${ENTRY}`]);
		expect(ctx.session.outbox.pendingKinds(1)).toEqual({ reviews: 0, newCards: 1, changes: 0 });

		offline = false;
		await ctx.session.outbox.flush();
		await ctx.session.outbox.flush();
		expect(server.typedRows('cards', WS)).toHaveLength(1);
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
	});
});

describe('the planner offline', () => {
	it('plans the cards added offline as new cards the same day, within the new-card limit', async () => {
		await getStudyData(ctx.session.study, WS);
		offline = true;
		for (const id of [ENTRY, ENTRY + 1, ENTRY + 2]) await addCard(ctx.session.study, WS, id, { written: '书' });
		const data = await loadStudyData(ctx.session.study, WS);
		const plan = deckSessionPlan({
			ctx: UTC_CONTEXT,
			cards: data.cards,
			reviews: data.reviews,
			deckIds: ['general'],
			kinds: ['vocab'],
			newLimit: 2,
			reviewLimit: 100,
			now: new Date(clock),
			w: DEFAULT_W,
			language: 'zh',
			offline: true
		});
		expect(plan.queue.map((item) => item.cardId)).toEqual([`c-vocab-${ENTRY}`, `c-vocab-${ENTRY + 1}`]);
		expect(plan.queue.every((item) => !item.virtual)).toBe(true);
	});
});

describe('sign-out', () => {
	it('deletes the queued card writes (owner ruling 1); another session finds none', async () => {
		await getStudyData(ctx.session.study, WS);
		offline = true;
		await addCard(ctx.session.study, WS, ENTRY);
		expect(ctx.session.outbox.pendingKinds(1).newCards).toBe(1);
		newSession(ctx, 'signOut');
		await ctx.session.outbox.ready();
		expect(ctx.session.outbox.pendingCount(1)).toBe(0);
		expect((await getStudyData(ctx.session.study, WS)).cards).toEqual([]);
	});
});
