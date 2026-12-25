import { describe, expect, it, vi } from 'vitest';
import type { AiStatus } from '#lib/api/ai.ts';

// The session's own status load (GET /api/ai/status) fails as if offline; a test that needs an answer uses setAi.
vi.mock('#lib/api/ai.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/ai.ts')>()),
	getAiStatus: vi.fn(() => Promise.reject(new TypeError('offline')))
}));
import type { EventSource, VisibilitySource } from '#lib/context/deps.ts';
import { manualTimers, setAi, testContext, updateWorkspaces } from '#lib/testing/context.ts';
import { AI_RETRY_MS, AI_STATUS_TIMEOUT_MS, AI_VISIBLE_REFRESH_MS, AiAvailability, aiReady } from './aiReady.svelte';

const status = (available: boolean): AiStatus => ({ available, reason: available ? '' : 'no_key' }) as AiStatus;

/** A window whose online event the test fires. */
function onlineWindow(): EventSource & { online(): void } {
	const target = new EventTarget();
	return {
		addEventListener: (type, fn) => target.addEventListener(type, fn),
		removeEventListener: (type, fn) => target.removeEventListener(type, fn),
		online: () => void target.dispatchEvent(new Event('online'))
	};
}

/** A document whose visibility the test sets, firing visibilitychange. */
function fakeDocument(): VisibilitySource & { show(): void; hide(): void } {
	const target = new EventTarget();
	let state = 'visible';
	return {
		get visibilityState() {
			return state;
		},
		addEventListener: (type, fn) => target.addEventListener(type, fn),
		removeEventListener: (type, fn) => target.removeEventListener(type, fn),
		show: () => {
			state = 'visible';
			target.dispatchEvent(new Event('visibilitychange'));
		},
		hide: () => {
			state = 'hidden';
			target.dispatchEvent(new Event('visibilitychange'));
		}
	};
}

describe('AiAvailability', () => {
	it('fetches the status once, on the first read, and is not available until it is in', async () => {
		const fetch = vi.fn(async () => status(true));
		const ai = new AiAvailability({ timers: manualTimers(), status: fetch, alive: () => true, now: () => 0 });
		expect(fetch).not.toHaveBeenCalled();
		expect(ai.available).toBe(false);
		expect(ai.settled).toBe(false);
		expect(ai.unavailable).toBe(false);
		expect(await ai.whenSettled()).toBe(true);
		expect(ai.available).toBe(true);
		expect(ai.status?.available).toBe(true);
		void ai.available;
		expect(fetch).toHaveBeenCalledTimes(1);
	});

	it('whenSettled waits for a refresh that replaced the first load, not only for the load it found', async () => {
		const answers: Array<(s: AiStatus) => void> = [];
		const fetch = vi.fn(() => new Promise<AiStatus>((resolve) => answers.push(resolve)));
		const ai = new AiAvailability({ timers: manualTimers(), status: fetch, alive: () => true, now: () => 0 });
		const settled = ai.whenSettled();
		void ai.refresh();
		let done = false;
		void settled.then(() => (done = true));
		// The first load answers, but it was replaced: its answer is dropped and the status is still unknown.
		answers[0](status(false));
		await Promise.resolve();
		await Promise.resolve();
		expect(done).toBe(false);
		expect(ai.settled).toBe(false);
		answers[1](status(true));
		expect(await settled).toBe(true);
		expect(ai.settled).toBe(true);
	});

	it('counts a failed load as no AI, and asks again when the browser is back online', async () => {
		const fetch = vi.fn<() => Promise<AiStatus>>().mockRejectedValueOnce(new TypeError('offline'));
		fetch.mockResolvedValue(status(true));
		const ai = new AiAvailability({ timers: manualTimers(), status: fetch, alive: () => true, now: () => 0 });
		const win = onlineWindow();
		const stop = ai.watch(win);
		expect(await ai.whenSettled()).toBe(false);
		expect(ai.unavailable).toBe(true);
		expect(ai.knownNoKey).toBe(false);
		expect(ai.status).toBeNull();
		win.online();
		await vi.waitFor(() => expect(ai.available).toBe(true));
		expect(fetch).toHaveBeenCalledTimes(2);
		// Online again after a good answer: nothing more is asked.
		win.online();
		stop();
		win.online();
		expect(fetch).toHaveBeenCalledTimes(2);
	});

	it('asks again when the page comes back into view, at most once a minute', async () => {
		let clock = 1_000;
		const fetch = vi.fn<() => Promise<AiStatus>>().mockResolvedValueOnce(status(true));
		fetch.mockResolvedValue(status(false));
		const ai = new AiAvailability({ timers: manualTimers(), status: fetch, alive: () => true, now: () => clock });
		const doc = fakeDocument();
		const stop = ai.watch(null, doc);
		expect(await ai.whenSettled()).toBe(true);
		// Back too soon: nothing is asked.
		clock += AI_VISIBLE_REFRESH_MS - 1;
		doc.hide();
		doc.show();
		expect(fetch).toHaveBeenCalledTimes(1);
		// A minute after the last ask: the key taken away elsewhere shows.
		clock += 1;
		doc.hide();
		expect(fetch).toHaveBeenCalledTimes(1);
		doc.show();
		await vi.waitFor(() => expect(ai.knownNoKey).toBe(true));
		expect(fetch).toHaveBeenCalledTimes(2);
		// A fresh status from Settings → AI counts as an ask too.
		clock += AI_VISIBLE_REFRESH_MS - 1;
		ai.set(status(true));
		clock += AI_VISIBLE_REFRESH_MS - 1;
		doc.show();
		expect(fetch).toHaveBeenCalledTimes(2);
		stop();
		clock += AI_VISIBLE_REFRESH_MS;
		doc.show();
		expect(fetch).toHaveBeenCalledTimes(2);
	});

	it('keeps a good answer when a refresh on coming back to the page fails', async () => {
		let clock = 0;
		const fetch = vi.fn<() => Promise<AiStatus>>(async () => status(true));
		const ai = new AiAvailability({ timers: manualTimers(), status: fetch, alive: () => true, now: () => clock });
		const doc = fakeDocument();
		ai.watch(null, doc);
		expect(await ai.whenSettled()).toBe(true);
		fetch.mockImplementationOnce(() => Promise.reject(new Error('500')));
		clock += AI_VISIBLE_REFRESH_MS;
		doc.show();
		await vi.waitFor(() => expect(fetch).toHaveBeenCalledTimes(2));
		await Promise.resolve();
		expect(ai.available).toBe(true);
		expect(ai.unavailable).toBe(false);
	});

	it('does not fetch on a return to the page before anything read the status', () => {
		const fetch = vi.fn(async () => status(true));
		const ai = new AiAvailability({ timers: manualTimers(), status: fetch, alive: () => true, now: () => 0 });
		const doc = fakeDocument();
		ai.watch(null, doc);
		doc.show();
		expect(fetch).not.toHaveBeenCalled();
	});

	it('after a failed load (an error while online), asks again on a read once the short wait is over', async () => {
		let clock = 0;
		const fetch = vi.fn<() => Promise<AiStatus>>().mockRejectedValueOnce(new Error('500'));
		fetch.mockResolvedValue(status(true));
		const ai = new AiAvailability({ timers: manualTimers(), status: fetch, alive: () => true, now: () => clock });
		expect(await ai.whenSettled()).toBe(false);
		// Within the wait: reads ask nothing.
		clock = AI_RETRY_MS - 1;
		void ai.available;
		void ai.settled;
		expect(fetch).toHaveBeenCalledTimes(1);
		clock = AI_RETRY_MS;
		void ai.available;
		void ai.available;
		await vi.waitFor(() => expect(ai.available).toBe(true));
		expect(fetch).toHaveBeenCalledTimes(2);
		// A good answer: later reads ask nothing more.
		clock += AI_RETRY_MS * 10;
		void ai.available;
		expect(fetch).toHaveBeenCalledTimes(2);
	});

	it('takes a fresh status from Settings → AI over an answer still on its way', async () => {
		let answer: (s: AiStatus) => void = () => undefined;
		const ai = new AiAvailability({
			timers: manualTimers(),
			status: () => new Promise<AiStatus>((resolve) => (answer = resolve)),
			alive: () => true,
			now: () => 0
		});
		void ai.available;
		ai.set(status(false));
		expect(ai.unavailable).toBe(true);
		expect(ai.knownNoKey).toBe(true);
		answer(status(true));
		await Promise.resolve();
		expect(ai.available).toBe(false);
	});

	it('gives up a load with no answer after the timeout: it counts as failed and the request is aborted', async () => {
		const timers = manualTimers();
		let signal: AbortSignal | null = null;
		const fetch = vi.fn((s: AbortSignal) => {
			signal = s;
			return new Promise<AiStatus>(() => undefined);
		});
		const ai = new AiAvailability({ timers, status: fetch, alive: () => true, now: () => 0 });
		const settled = ai.whenSettled();
		expect(ai.settled).toBe(false);
		timers.advance(AI_STATUS_TIMEOUT_MS - 1);
		await Promise.resolve();
		expect(ai.settled).toBe(false);
		timers.advance(1);
		expect(await settled).toBe(false);
		expect(ai.unavailable).toBe(true);
		expect((signal as AbortSignal | null)?.aborted).toBe(true);
	});

	it('clears the timeout once the answer is in', async () => {
		const timers = manualTimers();
		const ai = new AiAvailability({ timers, status: async () => status(true), alive: () => true, now: () => 0 });
		expect(await ai.whenSettled()).toBe(true);
		expect(timers.pending()).toBe(0);
	});

	it('sets nothing once the session ended', async () => {
		let alive = true;
		let answer: (s: AiStatus) => void = () => undefined;
		const ai = new AiAvailability({
			timers: manualTimers(),
			status: () => new Promise<AiStatus>((resolve) => (answer = resolve)),
			alive: () => alive,
			now: () => 0
		});
		void ai.available;
		alive = false;
		answer(status(true));
		await Promise.resolve();
		expect(ai.settled).toBe(false);
	});
});

describe('aiReady', () => {
	it('is true only with the AI switch on and an AI key; signed out it is false', () => {
		const ctx = testContext();
		setAi(ctx.session, true);
		expect(aiReady(ctx.session)).toBe(true);
		setAi(ctx.session, false);
		expect(aiReady(ctx.session)).toBe(false);
		setAi(ctx.session, true);
		ctx.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		expect(aiReady(ctx.session)).toBe(false);
		expect(aiReady(null)).toBe(false);
		expect(aiReady(undefined)).toBe(false);
	});

	it("keeps the session's AI voice silent once the person is known to have no AI key", () => {
		const ctx = testContext();
		const ws = {
			id: 1,
			language: 'zh',
			name: 'Chinese',
			settings: { aiVoice: { enabled: true, provider: 'openai' } }
		};
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws as never], current: ws as never }));
		setAi(ctx.session, true);
		expect(ctx.session.aiVoice.on).toBe(true);
		setAi(ctx.session, false);
		expect(ctx.session.aiVoice.on).toBe(false);
	});

	it('keeps the AI voice on when the status could not be had (offline), so saved clips still play', async () => {
		const ctx = testContext();
		const ws = {
			id: 1,
			language: 'zh',
			name: 'Chinese',
			settings: { aiVoice: { enabled: true, provider: 'openai' } }
		};
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws as never], current: ws as never }));
		expect(await ctx.session.ai.whenSettled()).toBe(false);
		expect(ctx.session.ai.unavailable).toBe(true);
		expect(ctx.session.ai.knownNoKey).toBe(false);
		expect(ctx.session.aiVoice.on).toBe(true);
	});
});
