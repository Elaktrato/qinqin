import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/client.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/api/client.ts')>()),
	api: vi.fn()
}));

import { api } from '#lib/api/client.ts';
import { FeatureSwitches } from './switches.svelte';
import type { SavedCopies } from '#lib/pwa/savedCopies.ts';
import { SWITCH_ONLY_FEATURES, coreFeatures, featureEnabled } from './index';

const fixture = JSON.parse(
	readFileSync(resolve(__dirname, '../../../../../docs/contracts/features/switches.json'), 'utf8')
) as {
	features: string[];
	switchOnly: string[];
	list: unknown[];
	reads: { name: string; list: unknown; enabled: Record<string, boolean> }[];
};

const mocked = vi.mocked(api);
const value = (p: FeatureSwitches) => ({ list: p.list, status: p.status });
let alive = true;
let switches: FeatureSwitches;

beforeEach(() => {
	mocked.mockReset();
	alive = true;
	switches = new FeatureSwitches({ api, alive: () => alive });
});

describe('docs/contracts/features/switches.json', () => {
	it('names the core features in the navigation order, then the switches that are no page', () => {
		expect(coreFeatures.map((f) => f.id)).toEqual(
			fixture.features.filter((id) => !fixture.switchOnly.includes(id))
		);
		expect(SWITCH_ONLY_FEATURES).toEqual(fixture.switchOnly);
	});

	it.each(fixture.reads)('$name', async ({ list, enabled }) => {
		mocked.mockResolvedValue(list);
		await switches.load();
		for (const [id, on] of Object.entries(enabled)) expect(featureEnabled(id, switches.list), id).toBe(on);
	});
});

describe("feature switches (the session's)", () => {
	it('loads the list and becomes ready', async () => {
		mocked.mockResolvedValue(fixture.list);
		const pending = switches.load();
		expect(switches.status).toBe('loading');
		await pending;
		expect(mocked).toHaveBeenCalledWith('/api/features');
		expect(value(switches).status).toBe('ready');
		expect(switches.list.map((s) => s.id)).toEqual(fixture.features);
	});

	it('ends in error with an empty list without throwing', async () => {
		mocked.mockRejectedValue(new Error('boom'));
		await expect(switches.load()).resolves.toBeUndefined();
		expect(value(switches)).toEqual({ list: [], status: 'error' });
	});

	it('saves one switch and reloads', async () => {
		mocked
			.mockResolvedValueOnce({ id: 'journal', enabled: false, updatedAt: '2026-11-24T10:00:00Z' })
			.mockResolvedValueOnce([]);
		await switches.save('journal', false);
		expect(mocked.mock.calls[0]).toEqual(['/api/features/journal', { method: 'PUT', body: { enabled: false } }]);
		expect(mocked.mock.calls[1]).toEqual(['/api/features']);
	});

	it('keeps a late answer of an ended session out', async () => {
		let resolve!: (v: unknown) => void;
		mocked.mockReturnValue(new Promise((r) => (resolve = r)));
		const pending = switches.load();
		alive = false;
		resolve(fixture.list);
		await pending;
		expect(switches.status).toBe('loading');
	});
});

/** A saved-copies reader answering every read with `read()` (#485). */
function savedFrom(read: () => Promise<unknown>): Pick<SavedCopies, 'read'> {
	return { read: <T>() => read() as Promise<T | undefined> };
}

describe('feature switches: the saved copy first (#485)', () => {
	it('the first load shows the saved switches until the answer replaces them; a failed answer keeps them', async () => {
		let answer: (list: unknown) => void = () => undefined;
		mocked.mockImplementation(() => new Promise((resolve) => (answer = resolve)) as never);
		const saved = savedFrom(async () => [{ id: 'reader', enabled: false }]);
		const s = new FeatureSwitches({ api, alive: () => true, saved });
		const load = s.load();
		await vi.waitFor(() =>
			expect(value(s)).toEqual({ list: [{ id: 'reader', enabled: false, updatedAt: null }], status: 'ready' })
		);
		answer([{ id: 'reader', enabled: true }]);
		await load;
		expect(value(s)).toEqual({ list: [{ id: 'reader', enabled: true, updatedAt: null }], status: 'ready' });

		const offline = new FeatureSwitches({ api, alive: () => true, saved });
		mocked.mockRejectedValueOnce(new TypeError('offline'));
		const failed = offline.load();
		await failed;
		await vi.waitFor(() => expect(offline.status).toBe('ready'));
	});

	it('an answer that came first is never replaced by the saved copy', async () => {
		mocked.mockResolvedValue([{ id: 'reader', enabled: true }]);
		let give: (v: unknown) => void = () => undefined;
		const s = new FeatureSwitches({
			api,
			alive: () => true,
			saved: savedFrom(() => new Promise((resolve) => (give = resolve)))
		});
		await s.load();
		give([{ id: 'reader', enabled: false }]);
		await Promise.resolve();
		expect(s.list).toEqual([{ id: 'reader', enabled: true, updatedAt: null }]);
	});
});

describe('feature switches in a workspace', () => {
	it("list applies the current workspace's own switches; account keeps the account's", async () => {
		let settings: unknown = { features: { reader: false } };
		const ws = new FeatureSwitches({ api, alive: () => true, workspaceSettings: () => settings });
		mocked.mockResolvedValue(fixture.list);
		await ws.load();
		expect(featureEnabled('reader', ws.list)).toBe(false);
		expect(featureEnabled('reader', ws.account)).toBe(true);
		settings = {};
		expect(featureEnabled('reader', ws.list)).toBe(true);
	});

	it('answers the same list while no switch changed (an unrelated workspace setting)', async () => {
		let settings: unknown = { features: { reader: false } };
		const ws = new FeatureSwitches({ api, alive: () => true, workspaceSettings: () => settings });
		mocked.mockResolvedValue(fixture.list);
		await ws.load();
		const first = ws.list;
		settings = { features: { reader: false }, readAloud: { rate: 1 } };
		expect(ws.list).toBe(first);
		settings = { features: { reader: true } };
		expect(ws.list).not.toBe(first);
	});
});
