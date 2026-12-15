import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fakeDocument, manualTimers, newSession, studyContext, type TestContext } from '#lib/testing/context.ts';
import * as build from '#lib/testing/study.ts';
import { studyDay } from '#lib/time/studyDay.ts';
import type { Workspace } from '#lib/api/types.ts';
import type { WidgetCounts } from '#lib/native/widget.ts';

const studyListeners: ((ws: number) => void)[] = [];
const dayListeners: (() => void)[] = [];
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(),
	onStudyChange: vi.fn((_study: unknown, l: (ws: number) => void) => {
		studyListeners.push(l);
		return () => studyListeners.splice(studyListeners.indexOf(l), 1);
	})
}));
vi.mock('#lib/studycore/currentContext.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/currentContext.ts')>()),
	onContextStale: vi.fn((_days: unknown, l: () => void) => {
		dayListeners.push(l);
		return () => dayListeners.splice(dayListeners.indexOf(l), 1);
	})
}));

import { loadStudyHistory } from '#lib/studycore/data.ts';
import { EventLog } from '#lib/events/index.ts';
import {
	DEBOUNCE_MS,
	MAX_COUNT,
	MAX_NAME,
	computePhoneWidget,
	phoneWidgetCounts,
	startPhoneWidget,
	widgetName,
	type WidgetPort
} from './phoneWidget';

const NOW = Date.parse('2026-12-12T15:30:00Z');
const ws = (over: Partial<Workspace> = {}): Workspace => ({
	id: 1,
	language: 'ja',
	name: '',
	settings: {},
	updatedAt: '',
	...over
});

describe('phoneWidgetCounts', () => {
	it('is valid until the learner’s next day starts, in the learner’s zone', () => {
		const tokyo = studyDay([{ zone: 'Asia/Tokyo', from: null }]);
		const c = phoneWidgetCounts({ due: 12, fresh: 5, streak: 4, workspace: 'Japanese', now: NOW, day: tokyo });
		// 15:30 UTC is 00:30 on the 13th in Tokyo: the next day starts at midnight of the 14th, Tokyo time.
		expect(c).toEqual({
			due: 12,
			fresh: 5,
			streak: 4,
			workspace: 'Japanese',
			takenAt: NOW,
			staleAt: Date.parse('2026-12-13T15:00:00Z')
		});
		const utc = phoneWidgetCounts({ due: 0, fresh: 0, streak: 0, workspace: '', now: NOW, day: studyDay([]) });
		expect(utc.staleAt).toBe(Date.parse('2026-12-13T00:00:00Z'));
	});

	it('clamps every number and cuts a long name by characters', () => {
		const c = phoneWidgetCounts({
			due: 5_000_000,
			fresh: -3,
			streak: Number.NaN,
			workspace: `  ${'語'.repeat(80)}  `,
			now: NOW,
			day: studyDay([])
		});
		expect([c.due, c.fresh, c.streak]).toEqual([MAX_COUNT, 0, 0]);
		expect([...c.workspace]).toHaveLength(MAX_NAME);
	});
});

describe('widgetName', () => {
	it('is the workspace’s own name, else its language', () => {
		expect(widgetName([ws({ name: 'Kanji club' })], ws({ name: 'Kanji club' }))).toBe('Kanji club');
		expect(widgetName([ws()], ws())).toBe('Japanese');
	});
});

describe('computePhoneWidget', () => {
	let ctx: TestContext;
	beforeEach(() => {
		ctx = studyContext();
	});
	afterEach(() => vi.clearAllMocks());

	it('counts the new cards left today and nothing due for fresh cards', async () => {
		const cards = ['a', 'b', 'c'].map((id, i) => build.card({ id, entryId: 10 + i, written: id }));
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ cards }));
		const c = await computePhoneWidget(ctx.session, ws(), { online: false, servedFromCacheAt: null }, NOW);
		expect(c).toMatchObject({ due: 0, fresh: 3, streak: 0, workspace: 'Japanese', takenAt: NOW });
		expect(c.staleAt).toBeGreaterThan(NOW);
	});

	it('counts a reviewed card due again and the day’s streak', async () => {
		const card = build.card({ id: 'a', entryId: 10, written: 'a' });
		const reviews = [build.review({ cardId: 'a', ts: '2026-12-12T09:00:00.000Z', grade: 1 })];
		vi.mocked(loadStudyHistory).mockResolvedValue(build.history({ cards: [card], reviews }));
		const c = await computePhoneWidget(ctx.session, ws(), { online: false, servedFromCacheAt: null }, NOW);
		expect(c).toMatchObject({ due: 1, fresh: 0, streak: 1 });
	});
});

describe('startPhoneWidget', () => {
	let ctx: TestContext;
	const logListeners: ((ws: number) => void)[] = [];
	beforeEach(() => {
		studyListeners.length = 0;
		dayListeners.length = 0;
		logListeners.length = 0;
		vi.spyOn(EventLog.prototype, 'onChange').mockImplementation(((l: (ws: number) => void) => {
			logListeners.push(l);
			return () => logListeners.splice(logListeners.indexOf(l), 1);
		}) as never);
		ctx = studyContext();
	});
	afterEach(() => vi.restoreAllMocks());

	function setup(opts: { available?: boolean; workspace?: Workspace | null } = {}) {
		const timers = manualTimers();
		const doc = fakeDocument();
		const port = { set: vi.fn(async (_c: WidgetCounts) => true), clear: vi.fn(async () => undefined) };
		let n = 0;
		const compute = vi.fn(async (w: Workspace, now: number) => ({
			due: ++n,
			fresh: 0,
			streak: 0,
			workspace: String(w.id),
			takenAt: now,
			staleAt: now + 1
		}));
		let current: Workspace | null = opts.workspace === undefined ? ws() : opts.workspace;
		const handle = startPhoneWidget(
			ctx.session,
			{ online: true, servedFromCacheAt: null },
			{
				timers,
				document: doc,
				now: () => NOW,
				workspace: () => current,
				compute,
				port: port as WidgetPort,
				available: () => opts.available ?? true
			}
		);
		const settle = async () => {
			timers.advance(DEBOUNCE_MS);
			for (let i = 0; i < 5; i++) await Promise.resolve();
		};
		return { timers, doc, port, compute, handle, settle, setWorkspace: (w: Workspace | null) => (current = w) };
	}

	it('does nothing outside the shell', async () => {
		const s = setup({ available: false });
		await s.settle();
		expect(s.compute).not.toHaveBeenCalled();
		expect(studyListeners).toHaveLength(0);
	});

	it('hands the counts over on start, once for a burst of study changes', async () => {
		const s = setup();
		await s.settle();
		expect(s.port.set).toHaveBeenCalledTimes(1);
		for (const l of studyListeners) l(1);
		for (const l of studyListeners) l(1);
		await s.settle();
		expect(s.port.set).toHaveBeenCalledTimes(2);
		expect(s.port.set.mock.calls[1][0]).toMatchObject({ due: 2 });
	});

	it('sends again after a review is posted (a session’s grades go to the event log)', async () => {
		const s = setup();
		await s.settle();
		for (const l of logListeners) l(1);
		for (const l of logListeners) l(7);
		await s.settle();
		expect(s.port.set).toHaveBeenCalledTimes(2);
		newSession(ctx, 'signOut');
		expect(logListeners).toHaveLength(0);
	});

	it('ignores a study change of another workspace', async () => {
		const s = setup();
		await s.settle();
		for (const l of studyListeners) l(7);
		await s.settle();
		expect(s.port.set).toHaveBeenCalledTimes(1);
	});

	it('sends again at the day change, back in the front and on request (a workspace switch)', async () => {
		const s = setup();
		await s.settle();
		for (const l of dayListeners) l();
		await s.settle();
		s.doc.dispatch(new Event('visibilitychange'));
		await s.settle();
		s.setWorkspace(ws({ id: 2 }));
		s.handle.request();
		await s.settle();
		expect(s.port.set).toHaveBeenCalledTimes(4);
		expect(s.port.set.mock.calls[3][0]).toMatchObject({ workspace: '2' });
	});

	it('clears the widget when there is no workspace', async () => {
		const s = setup({ workspace: null });
		await s.settle();
		expect(s.port.set).not.toHaveBeenCalled();
		expect(s.port.clear).toHaveBeenCalledTimes(1);
	});

	it('clears the widget when the session ends (signing out) and stops listening', async () => {
		const s = setup();
		await s.settle();
		newSession(ctx, 'signOut');
		expect(s.port.clear).toHaveBeenCalledTimes(1);
		expect(studyListeners).toHaveLength(0);
		expect(dayListeners).toHaveLength(0);
		s.handle.request();
		await s.settle();
		expect(s.port.set).toHaveBeenCalledTimes(1);
	});

	it('a failure is a warning, never thrown into the UI', async () => {
		const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined);
		const s = setup();
		s.compute.mockRejectedValueOnce(new Error('cache gone'));
		await s.settle();
		expect(warn).toHaveBeenCalled();
		expect(s.port.set).not.toHaveBeenCalled();
		warn.mockRestore();
	});
});
