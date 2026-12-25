import { describe, expect, it, vi } from 'vitest';
import type { AiStatus } from '#lib/api/ai.ts';

// The session's own status load (GET /api/ai/status) fails as if offline; a test that needs an answer uses setAi.
vi.mock('#lib/api/ai.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/ai.ts')>()),
	getAiStatus: vi.fn(() => Promise.reject(new TypeError('offline')))
}));
import type { EventSource } from '#lib/context/deps.ts';
import { setAi, testContext, updateWorkspaces } from '#lib/testing/context.ts';
import { AiAvailability, aiReady } from './aiReady.svelte';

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

describe('AiAvailability', () => {
	it('fetches the status once, on the first read, and is not available until it is in', async () => {
		const fetch = vi.fn(async () => status(true));
		const ai = new AiAvailability({ status: fetch, alive: () => true });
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

	it('counts a failed load as no AI, and asks again when the browser is back online', async () => {
		const fetch = vi.fn<() => Promise<AiStatus>>().mockRejectedValueOnce(new TypeError('offline'));
		fetch.mockResolvedValue(status(true));
		const ai = new AiAvailability({ status: fetch, alive: () => true });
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

	it('takes a fresh status from Settings → AI over an answer still on its way', async () => {
		let answer: (s: AiStatus) => void = () => undefined;
		const ai = new AiAvailability({
			status: () => new Promise<AiStatus>((resolve) => (answer = resolve)),
			alive: () => true
		});
		void ai.available;
		ai.set(status(false));
		expect(ai.unavailable).toBe(true);
		expect(ai.knownNoKey).toBe(true);
		answer(status(true));
		await Promise.resolve();
		expect(ai.available).toBe(false);
	});

	it('sets nothing once the session ended', async () => {
		let alive = true;
		let answer: (s: AiStatus) => void = () => undefined;
		const ai = new AiAvailability({
			status: () => new Promise<AiStatus>((resolve) => (answer = resolve)),
			alive: () => alive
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
