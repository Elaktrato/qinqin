import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { gzipSync } from 'node:zlib';
import { createHash } from 'node:crypto';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import type { OfflineCatalogue, OfflineDictionaryRow } from '#lib/api/offline.ts';
import type { ConnectionLike } from '#lib/offline/catalogue.ts';
import { inThreadSink } from '#lib/offline/install.ts';
import { OfflineDictionaries } from '#lib/offline/offline.svelte.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';

// The session's instance is replaced by one over a fake IndexedDB and a fake server.
let current: OfflineDictionaries;
function use(ctx: TestContext): void {
	Object.defineProperty(ctx.session, 'offlineDictionaries', { get: () => current, configurable: true });
}

import KeepOffline from './KeepOffline.svelte';
import OfflineDictionariesSection from './OfflineDictionariesSection.svelte';

const bytes = new Uint8Array(
	gzipSync('["e",1,"word",0,false,{},[["好",[],0]],[["pinyin","hǎo","hao3",[],0]]]\n["s",1,0,[],[],["good"],[],""]\n')
);
const sha256 = createHash('sha256').update(bytes).digest('hex');

function dict(over: Partial<OfflineDictionaryRow> = {}): OfflineDictionaryRow {
	return {
		id: 7,
		packId: 'cedict',
		name: 'CC-CEDICT',
		version: '1',
		language: 'zh',
		glossLanguage: 'en',
		scope: 'server',
		state: 'ready',
		formatVersion: 1,
		revision: 1,
		contentHash: 'sha256:' + '1'.repeat(64),
		bytes: bytes.length,
		entries: 1,
		chunks: [{ sha256, bytes: bytes.length }],
		builtAt: '2026-12-07T00:00:00Z',
		license: 'CC BY-SA 4.0',
		attribution: 'CC-CEDICT',
		notice: '',
		...over
	};
}

let rows: OfflineDictionaryRow[];
let connection: ConnectionLike | undefined;
let persist: boolean;
let estimate: { quota?: number; usage?: number } | undefined;

function setViewport(): void {
	vi.stubGlobal('matchMedia', (query: string) => ({
		matches: query.includes('max-width'),
		media: query,
		addEventListener() {},
		removeEventListener() {}
	}));
	Object.defineProperty(window, 'innerWidth', { value: 390, configurable: true });
}

let ctx: TestContext;
beforeEach(() => {
	setViewport();
	rows = [dict()];
	connection = undefined;
	persist = true;
	estimate = undefined;
	current = new OfflineDictionaries({
		factory: new IDBFactory(),
		catalogue: async (): Promise<OfflineCatalogue> => ({
			format: 1,
			instanceId: 'inst',
			dictionaries: rows,
			strokes: []
		}),
		overlay: async (language) => ({ format: 1, language, corrections: [] }),
		fetchChunk: async () => bytes.slice(),
		sink: (db) => inThreadSink(db),
		connection: () => connection,
		persist: async () => persist,
		storage: async () => estimate ?? {},
		now: () => 0
	});
	ctx = testContext();
	use(ctx);
	ctx.app.auth.set({
		token: 't',
		user: {
			id: 1,
			username: 'a',
			admin: false,
			email: null,
			emailVerified: false,
			mustChangePassword: false,
			createdAt: 't'
		} as never
	});
	ctx.session.workspaces.set({
		list: [{ id: 7, language: 'zh', name: '' } as never],
		current: { id: 7, language: 'zh', name: '' } as never
	});
});
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

describe('Keep on this device (#455, phone width)', () => {
	it('shows the download size, keeps the dictionary on and shows the kept size', async () => {
		render(KeepOffline, { props: { id: 7 }, context: ctx.context });
		const sw = await screen.findByRole('switch', { name: /Keep on this device/ });
		expect(sw.getAttribute('aria-checked')).toBe('false');
		expect(sw.textContent).toMatch(/to download/);
		await fireEvent.click(sw);
		await waitFor(() => expect(current.keptRecord(7)?.active?.revision).toBe(1));
		await waitFor(() => expect(screen.getByRole('switch').textContent).toMatch(/Kept · /));
		expect(screen.getByRole('switch').getAttribute('aria-checked')).toBe('true');
	});

	it('turning it off deletes the dictionary from the device', async () => {
		await current.refreshCatalogue();
		await current.keep(rows[0], 1);
		render(KeepOffline, { props: { id: 7 }, context: ctx.context });
		const sw = await screen.findByRole('switch');
		expect(sw.getAttribute('aria-checked')).toBe('true');
		await fireEvent.click(sw);
		await waitFor(() => expect(current.kept).toEqual([]));
		expect(screen.getByRole('switch').getAttribute('aria-checked')).toBe('false');
	});

	it('a dictionary the server is still preparing says so', async () => {
		rows = [dict({ state: 'building', revision: 0, contentHash: '', bytes: 0, chunks: [], builtAt: null })];
		await current.refreshCatalogue();
		await current.keep(rows[0], 1);
		render(KeepOffline, { props: { id: 7 }, context: ctx.context });
		expect((await screen.findByRole('switch')).textContent).toMatch(/preparing it/);
	});

	it('on a metered connection an update waits behind "Update available (size)"', async () => {
		await current.refreshCatalogue();
		await current.keep(rows[0], 1);
		rows = [dict({ revision: 2, contentHash: 'sha256:' + '2'.repeat(64) })];
		connection = { type: 'cellular' };
		await current.check(1, { force: true });
		render(KeepOffline, { props: { id: 7 }, context: ctx.context });
		const button = await screen.findByRole('button', { name: /Update available \(/ });
		await fireEvent.click(button);
		await waitFor(() => expect(current.keptRecord(7)?.active?.revision).toBe(2));
		await waitFor(() => expect(screen.queryByRole('button', { name: /Update available/ })).toBeNull());
	});

	it('names about how much the dictionary takes on this device before it is kept', async () => {
		rows = [dict({ deviceBytes: 136_000_000 })];
		render(KeepOffline, { props: { id: 7 }, context: ctx.context });
		const sw = await screen.findByRole('switch', { name: /Keep on this device/ });
		await waitFor(() => expect(sw.textContent).toMatch(/to download · about 136 MB on this device/));
		await fireEvent.click(sw);
		await waitFor(() =>
			expect(screen.getByRole('switch').textContent).toMatch(/Kept · about 136 MB on this device/)
		);
	});

	it('a calm note when the browser has less room than that, and keeping still works', async () => {
		rows = [dict({ deviceBytes: 136_000_000 })];
		estimate = { quota: 200 * 1_000_000, usage: 100 * 1_000_000 };
		render(KeepOffline, { props: { id: 7 }, context: ctx.context });
		expect(
			await screen.findByText('The browser reports about 100 MB free for this app, which may not be enough.')
		).toBeTruthy();
		const sw = screen.getByRole('switch');
		expect(sw.hasAttribute('disabled')).toBe(false);
		await fireEvent.click(sw);
		await waitFor(() => expect(current.keptRecord(7)?.active?.revision).toBe(1));
		await waitFor(() => expect(screen.queryByText(/may not be enough/)).toBeNull());
	});

	it('no note when there is room', async () => {
		rows = [dict({ deviceBytes: 136_000_000 })];
		estimate = { quota: 2 * 1_000_000_000, usage: 0 };
		render(KeepOffline, { props: { id: 7 }, context: ctx.context });
		await screen.findByRole('switch');
		await waitFor(() => expect(current.free).toBe(2 * 1_000_000_000));
		expect(screen.queryByText(/may not be enough/)).toBeNull();
	});

	it('is hidden for a dictionary the catalogue does not list', async () => {
		render(KeepOffline, { props: { id: 99 }, context: ctx.context });
		await waitFor(() => expect(current.catalogue).not.toBeNull());
		expect(screen.queryByRole('switch')).toBeNull();
	});
});

describe('Settings → App: offline dictionaries (#455, phone width)', () => {
	it('offers the main dictionary of the workspace language, then lists it with the total', async () => {
		render(OfflineDictionariesSection, { context: ctx.context });
		expect(await screen.findByText('No dictionary is kept on this device yet.')).toBeTruthy();
		expect(screen.getByRole('heading', { name: /Suggested for/ })).toBeTruthy();
		await fireEvent.click(await screen.findByRole('switch', { name: /CC-CEDICT/ }));
		await waitFor(() => expect(screen.getByText(/On this device: /)).toBeTruthy());
		expect(screen.queryByText('No dictionary is kept on this device yet.')).toBeNull();
		expect(screen.queryByRole('heading', { name: /Suggested for/ })).toBeNull();
	});

	it('the suggested dictionary shows both sizes, and the total is about its size on the device', async () => {
		rows = [dict({ deviceBytes: 136_000_000 })];
		render(OfflineDictionariesSection, { context: ctx.context });
		const sw = await screen.findByRole('switch', { name: /CC-CEDICT/ });
		await waitFor(() => expect(sw.textContent).toMatch(/to download · about 136 MB on this device/));
		await fireEvent.click(sw);
		expect(await screen.findByText('On this device: about 136 MB')).toBeTruthy();
	});

	it('says when the browser refused persistent storage', async () => {
		persist = false;
		render(OfflineDictionariesSection, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('switch', { name: /CC-CEDICT/ }));
		expect(await screen.findByText(/did not promise to keep these files/)).toBeTruthy();
	});

	it('says when the list could not be loaded', async () => {
		current = new OfflineDictionaries({
			factory: new IDBFactory(),
			catalogue: async () => {
				throw new Error('offline');
			},
			overlay: async (language) => ({ format: 1, language, corrections: [] }),
			sink: (db) => inThreadSink(db),
			connection: () => undefined,
			persist: undefined,
			now: () => 0
		});
		render(OfflineDictionariesSection, { context: ctx.context });
		expect(await screen.findByText('The list of offline dictionaries could not be loaded.')).toBeTruthy();
	});
});
