import { describe, expect, it } from 'vitest';
import { Warnings } from './warnings.svelte';
import type { Api } from '#lib/context/deps.ts';

const warning = {
	id: 1,
	source: 'server' as const,
	group: null,
	reason: 'spam',
	message: '',
	createdAt: '2026-12-02T10:00:00Z'
};

function fake(fail = false): { api: Api; calls: string[] } {
	const calls: string[] = [];
	const api = (async (path: string, init?: { method?: string }) => {
		calls.push(`${init?.method ?? 'GET'} ${path}`);
		if (path === '/api/safety/warnings') return { warnings: [warning] };
		if (fail) throw new Error('offline');
		return undefined;
	}) as unknown as Api;
	return { api, calls };
}

describe('Warnings', () => {
	it('loads once and hides a seen warning', async () => {
		const { api, calls } = fake();
		const w = new Warnings({ api, alive: () => true });
		w.start();
		w.start();
		await w.load();
		expect(w.list).toHaveLength(1);
		await w.seen(1);
		expect(w.list).toHaveLength(0);
		expect(calls).toEqual([
			'GET /api/safety/warnings',
			'GET /api/safety/warnings',
			'POST /api/safety/warnings/1/seen'
		]);
	});
	it('a failed seen brings the warning back', async () => {
		const { api } = fake(true);
		const w = new Warnings({ api, alive: () => true });
		await w.load();
		await expect(w.seen(1)).rejects.toThrow();
		expect(w.list).toHaveLength(1);
	});
	it('a late answer after the session ended is dropped', async () => {
		const { api } = fake();
		const w = new Warnings({ api, alive: () => false });
		await w.load();
		expect(w.list).toHaveLength(0);
	});
});
