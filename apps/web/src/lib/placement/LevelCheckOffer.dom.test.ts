import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testContext, type Route, type TestContext } from '#lib/testing/context.ts';
import { mirrorKey } from '#lib/home/homePromptsStore.ts';

vi.mock('#lib/api/schemes.ts', () => ({ getSchemes: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));

import { getSchemes } from '#lib/api/schemes.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import LevelCheckOffer from './LevelCheckOffer.svelte';

const cards = (n: number) => Array.from({ length: n }, (_, i) => ({ id: `c${i}` }) as never);
/** A review of each card: the cards a learner has studied. */
const reviewsOf = (n: number) => Array.from({ length: n }, (_, i) => ({ payload: { cardId: `c${i}` } }) as never);
/** A history whose `n` cards were each reviewed once (`reviewed` of them, when given). */
const history = (n: number, reviewed = n) => ({ decks: [], cards: cards(n), reviews: reviewsOf(reviewed) }) as never;

const ZH1 = { id: 1, language: 'zh', name: 'zh' } as never;
const ZH2 = { id: 2, language: 'zh', name: 'zh 2' } as never;
const JA = { id: 3, language: 'ja', name: 'ja' } as never;

let ctx: TestContext;
/** The user-global row `home-prompts` as the fake server holds it. */
let row: unknown;
let now: number;
const rowRoutes: Record<string, Route> = {
	'GET /api/rows': () =>
		row === null
			? []
			: [
					{
						key: 'home-prompts',
						userId: 1,
						workspaceId: null,
						data: row,
						version: 1,
						updatedAt: '2026-12-08T00:00:00Z',
						deletedAt: null
					}
				],
	'PUT /api/rows/home-prompts': (body) => {
		row = body;
		return {
			key: 'home-prompts',
			userId: 1,
			workspaceId: null,
			data: body,
			version: 1,
			updatedAt: '2026-12-08T00:00:00Z',
			deletedAt: null
		};
	}
};

function freshContext(current = ZH1): TestContext {
	const next = testContext({ routes: rowRoutes, deps: { now: () => now } });
	next.session.workspaces.set({ list: [ZH1, ZH2, JA], current });
	return next;
}

async function quiet(): Promise<void> {
	await new Promise((r) => setTimeout(r, 10));
	expect(screen.queryByTestId('level-check-offer')).toBeNull();
}

beforeEach(() => {
	vi.clearAllMocks();
	localStorage.clear();
	row = null;
	now = Date.parse('2026-12-08T10:00:00Z');
	ctx = freshContext();
	vi.mocked(getSchemes).mockResolvedValue([
		{
			id: 9,
			name: 'HSK',
			unit: 'word',
			language: 'zh',
			packId: 'hsk-words',
			levels: [{ id: 1, ord: 1, name: 'HSK 1' }]
		}
	]);
	vi.mocked(loadStudyHistory).mockResolvedValue(history(25));
});
afterEach(() => cleanup());

describe('LevelCheckOffer', () => {
	it('is offered to a learner who has started, labelled experimental, and links to the check', async () => {
		render(LevelCheckOffer, { context: ctx.context });
		const offer = await screen.findByTestId('level-check-offer');
		expect(offer.textContent).toContain('Experimental');
		expect(offer.querySelector('a')?.getAttribute('href')).toBe('/settings?tab=known#level-check');
	});

	it('Not now hides it and is remembered', async () => {
		const first = render(LevelCheckOffer, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Not now' }));
		expect(screen.queryByTestId('level-check-offer')).toBeNull();
		first.unmount();
		render(LevelCheckOffer, { context: ctx.context });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalledTimes(2));
		await new Promise((r) => setTimeout(r, 10));
		expect(screen.queryByTestId('level-check-offer')).toBeNull();
	});

	it('Not now is synced, per language: not back in another workspace of the language, nor after a remount on a new device', async () => {
		render(LevelCheckOffer, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Not now' }));
		await waitFor(() => expect(row).toEqual({ version: 1, levelCheck: { zh: '2026-12-08T10:00:00.000Z' } }));
		ctx.session.workspaces.set({ list: [ZH1, ZH2, JA], current: ZH2 });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalledTimes(2));
		await quiet();
		cleanup();
		// Another device: no mirror, a new session; the row alone keeps it away.
		localStorage.clear();
		ctx = freshContext(ZH1);
		render(LevelCheckOffer, { context: ctx.context });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalledTimes(3));
		await quiet();
	});

	it('another language is a different check: a Japanese workspace still offers its own', async () => {
		row = { version: 1, levelCheck: { zh: '2026-12-08T09:00:00.000Z' } };
		vi.mocked(getSchemes).mockResolvedValue([
			{
				id: 9,
				name: 'JLPT',
				unit: 'word',
				language: 'ja',
				packId: 'jlpt-words',
				levels: [{ id: 1, ord: 1, name: 'N5' }]
			}
		] as never);
		ctx = freshContext(JA);
		render(LevelCheckOffer, { context: ctx.context });
		expect(await screen.findByTestId('level-check-offer')).toBeTruthy();
	});

	it('the snooze ends after 30 days', async () => {
		row = { version: 1, levelCheck: { zh: '2026-11-08T11:00:00.000Z' } };
		render(LevelCheckOffer, { context: ctx.context });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalled());
		await quiet();
		cleanup();
		now = Date.parse('2026-12-08T11:00:00Z');
		ctx = freshContext();
		render(LevelCheckOffer, { context: ctx.context });
		expect(await screen.findByTestId('level-check-offer')).toBeTruthy();
	});

	it('offline, Not now holds on this device across a remount', async () => {
		const offline: Route = () => {
			throw new Error('offline');
		};
		ctx = testContext({
			routes: { 'GET /api/rows': offline, 'PUT /api/rows/home-prompts': offline },
			deps: { now: () => now }
		});
		ctx.session.workspaces.set({ list: [ZH1, ZH2, JA], current: ZH1 });
		const first = render(LevelCheckOffer, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Not now' }));
		first.unmount();
		expect(localStorage.getItem(mirrorKey(1))).toContain('"zh"');
		render(LevelCheckOffer, { context: ctx.context });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalledTimes(2));
		await quiet();
	});

	it('an old "Not now" of this device becomes the synced snooze', async () => {
		localStorage.setItem('qinqin.levelcheck.dismissed.1', '1');
		render(LevelCheckOffer, { context: ctx.context });
		await waitFor(() => expect(row).toEqual({ version: 1, levelCheck: { zh: '2026-12-08T10:00:00.000Z' } }));
		await quiet();
		expect(localStorage.getItem('qinqin.levelcheck.dismissed.1')).toBeNull();
	});

	it('is quiet on a fresh workspace and without a level list', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history(0));
		render(LevelCheckOffer, { context: ctx.context });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalled());
		await new Promise((r) => setTimeout(r, 10));
		expect(screen.queryByTestId('level-check-offer')).toBeNull();
		cleanup();
		vi.mocked(loadStudyHistory).mockResolvedValue(history(25));
		vi.mocked(getSchemes).mockResolvedValue([]);
		render(LevelCheckOffer, { context: ctx.context });
		await new Promise((r) => setTimeout(r, 10));
		expect(screen.queryByTestId('level-check-offer')).toBeNull();
	});

	it('is quiet while the cards are new: a Starter set added at once is not a start yet', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(history(161, 0));
		render(LevelCheckOffer, { context: ctx.context });
		await waitFor(() => expect(loadStudyHistory).toHaveBeenCalled());
		await quiet();
	});

	it('is quiet when the requests fail', async () => {
		vi.mocked(getSchemes).mockRejectedValue(new Error('offline'));
		render(LevelCheckOffer, { context: ctx.context });
		await new Promise((r) => setTimeout(r, 10));
		expect(screen.queryByTestId('level-check-offer')).toBeNull();
	});
});
