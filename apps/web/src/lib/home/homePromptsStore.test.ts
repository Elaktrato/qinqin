import { describe, expect, it, vi } from 'vitest';
import { memoryStorage } from '#lib/testing/context.ts';
import type { Api } from '#lib/context/deps.ts';
import { dismissHomePrompt, loadHomePrompts, mirrorKey, type HomePromptsPlace } from './homePromptsStore';

const NOW = Date.parse('2026-12-08T10:00:00Z');

/** A fake /api/rows for the one user-global row; `offline` makes every call fail. */
function place(stored: unknown = null, opts: { user?: number | null; offline?: boolean } = {}) {
	const state = { stored, puts: [] as unknown[], reads: 0, offline: opts.offline ?? false };
	const api = vi.fn(async (path: string, options?: { method?: string; body?: unknown }) => {
		if (state.offline) throw new Error('offline');
		if (options?.method === 'PUT') {
			state.stored = options.body;
			state.puts.push(options.body);
			return {
				key: 'home-prompts',
				workspaceId: null,
				data: options.body,
				version: 1,
				updatedAt: '2026-12-08T00:00:00Z',
				deletedAt: null
			};
		}
		state.reads++;
		expect(path).toBe('/api/rows?prefix=home-prompts');
		return state.stored === null
			? []
			: [
					{
						key: 'home-prompts',
						userId: 1,
						workspaceId: null,
						data: state.stored,
						version: 1,
						updatedAt: '2026-12-08T00:00:00Z',
						deletedAt: null
					}
				];
	}) as unknown as Api;
	let now = NOW;
	const local = memoryStorage();
	const p: HomePromptsPlace & { tick(ms: number): void } = {
		user: opts.user === undefined ? 1 : opts.user,
		deps: { api, local: () => local, now: () => now },
		tick: (ms) => void (now += ms)
	};
	return { p, state, local };
}

describe('homePromptsStore', () => {
	it('reads the row once a minute at most', async () => {
		const { p, state } = place({ version: 1, milestonesHiddenAt: '2026-12-01T00:00:00Z' });
		expect((await loadHomePrompts(p)).milestonesHiddenAt).toBe('2026-12-01T00:00:00Z');
		await loadHomePrompts(p);
		expect(state.reads).toBe(1);
		p.tick(61_000);
		await loadHomePrompts(p);
		expect(state.reads).toBe(2);
	});

	it('a dismissal lands in the mirror and the row, other keys kept', async () => {
		const { p, state, local } = place({ version: 1, levelCheck: { ja: '2026-12-01T00:00:00Z' }, other: 1 });
		await loadHomePrompts(p);
		await dismissHomePrompt(p, { levelCheck: { zh: '2026-12-08T10:00:00.000Z' } });
		expect(state.stored).toEqual({
			version: 1,
			other: 1,
			levelCheck: { ja: '2026-12-01T00:00:00Z', zh: '2026-12-08T10:00:00.000Z' }
		});
		expect(JSON.parse(local.getItem(mirrorKey(1)) ?? 'null').levelCheck.zh).toBe('2026-12-08T10:00:00.000Z');
		expect((await loadHomePrompts(p)).levelCheck.zh).toBe('2026-12-08T10:00:00.000Z');
	});

	it('offline: the mirror holds the dismissal, and the next read writes it back to the row', async () => {
		const { p, state } = place(null, { offline: true });
		await dismissHomePrompt(p, { milestonesHiddenAt: '2026-12-08T10:00:00.000Z' });
		expect((await loadHomePrompts(p)).milestonesHiddenAt).toBe('2026-12-08T10:00:00.000Z');
		state.offline = false;
		p.tick(61_000);
		expect((await loadHomePrompts(p)).milestonesHiddenAt).toBe('2026-12-08T10:00:00.000Z');
		await vi.waitFor(() =>
			expect(state.stored).toEqual({ version: 1, milestonesHiddenAt: '2026-12-08T10:00:00.000Z' })
		);
	});

	it('the mirror is per user, and no user is never dismissed', async () => {
		const { p, local } = place(null, { offline: true });
		await dismissHomePrompt(p, { milestonesHiddenAt: '2026-12-08T10:00:00.000Z' });
		expect(local.getItem(mirrorKey(2))).toBeNull();
		const signedOut = place(null, { user: null });
		await dismissHomePrompt(signedOut.p, { milestonesHiddenAt: '2026-12-08T10:00:00.000Z' });
		expect(await loadHomePrompts(signedOut.p)).toEqual({ levelCheck: {}, milestonesHiddenAt: null });
		expect(signedOut.state.puts).toEqual([]);
	});
});
