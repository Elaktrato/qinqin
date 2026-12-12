import { describe, expect, it } from 'vitest';
import { appSectionView, clearOfflineData } from './appSectionView';
import { IDBFactory } from 'fake-indexeddb';
import { OfflineDB } from '#lib/offline/db.ts';
import { FakeCacheStorage } from '../testing/fakeCaches';

const base = {
	secure: true,
	standalone: false,
	ios: false,
	canPrompt: false,
	prepared: null,
	usage: null
};

describe('appSectionView: what is on the device and what waits (#455)', () => {
	const held = {
		dictionaries: { count: 2, bytes: 40 * 1024 * 1024 },
		strokes: { count: 1, bytes: 2 * 1024 * 1024 },
		pictures: { count: 0, bytes: 0 }
	};

	it('lists the kept dictionaries, the cards, the stroke files and the pictures with their sizes; zero is left out', () => {
		const v = appSectionView({
			...base,
			prepared: { workspaceId: 1, cards: 12, at: '2026-12-07T08:00:00Z' },
			device: held
		});
		expect(v.deviceLines).toEqual([
			{ text: '2 dictionaries', size: '40.0 MB' },
			{ text: '12 cards for offline study', size: null },
			{ text: 'Stroke order for 1 language', size: '2.0 MB' }
		]);
		expect(v.deviceNothing).toBeNull();
		const pictures = appSectionView({ ...base, device: { ...held, pictures: { count: 3, bytes: 1536 } } });
		expect(pictures.deviceLines.at(-1)).toEqual({ text: '3 picture packages', size: '1.5 KB' });
	});

	it('says so when nothing is kept', () => {
		const v = appSectionView({
			...base,
			device: {
				dictionaries: { count: 0, bytes: 0 },
				strokes: { count: 0, bytes: 0 },
				pictures: { count: 0, bytes: 0 }
			}
		});
		expect(v.deviceLines).toEqual([]);
		expect(v.deviceNothing).toBe('Nothing is kept for offline use yet.');
	});

	it('says what waits to be sent, or that nothing does; over plain http too', () => {
		expect(appSectionView({ ...base, queued: { reviews: 3, newCards: 2, changes: 0 } }).waitingLine).toBe(
			'Waiting to be sent: 3 reviews and 2 new cards.'
		);
		expect(appSectionView({ ...base }).waitingLine).toBe('Nothing is waiting to be sent.');
		const http = appSectionView({ ...base, secure: false, queued: { reviews: 0, newCards: 0, changes: 1 } });
		expect(http.waitingLine).toBe('Waiting to be sent: 1 card change.');
		expect(http.deviceLines).toEqual([]);
	});

	it('over plain http it says offline use needs https', () => {
		expect(appSectionView({ ...base, secure: false }).httpOffline).toBe(
			'Offline use needs https: over plain http the app works only while it reaches the server.'
		);
		expect(appSectionView({ ...base }).httpOffline).toBeNull();
	});
});

describe('appSectionView', () => {
	it('an insecure context gets the HTTPS note and nothing else', () => {
		const v = appSectionView({ ...base, secure: false, canPrompt: true });
		expect(v.httpsNote).toMatch(/HTTPS/);
		expect(v.showInstall).toBe(false);
		expect(v.iosHint).toBe(false);
		expect(v.offlineLine).toBeNull();
		expect(v.storageLine).toBeNull();
		expect(v.showClear).toBe(false);
	});

	it('the install button needs a captured prompt and no standalone run', () => {
		expect(appSectionView({ ...base }).showInstall).toBe(false);
		expect(appSectionView({ ...base, canPrompt: true }).showInstall).toBe(true);
		expect(appSectionView({ ...base, canPrompt: true, standalone: true }).showInstall).toBe(false);
		expect(appSectionView({ ...base, standalone: true }).installedNote).toBe(true);
	});

	it('iOS gets the Share text, but not when installed or when a prompt exists', () => {
		expect(appSectionView({ ...base, ios: true }).iosHint).toBe(true);
		expect(appSectionView({ ...base, ios: true, standalone: true }).iosHint).toBe(false);
		expect(appSectionView({ ...base, ios: true, canPrompt: true }).iosHint).toBe(false);
	});

	it('offline status from what was prepared', () => {
		expect(appSectionView({ ...base }).offlineLine).toBe(
			"Offline: not prepared yet. Open the app online and it saves today's cards."
		);
		const at = new Date(2026, 10, 16, 14, 2).toISOString();
		expect(appSectionView({ ...base, prepared: { workspaceId: 1, cards: 120, at } }).offlineLine).toBe(
			'Offline: ready - 120 cards saved at 14:02'
		);
		expect(appSectionView({ ...base, prepared: { workspaceId: 1, cards: 1, at } }).offlineLine).toBe(
			'Offline: ready - 1 card saved at 14:02'
		);
	});

	it('storage use from the estimate', () => {
		expect(
			appSectionView({ ...base, usage: { usage: 12.3 * 1024 * 1024, quota: 4.2 * 1024 ** 3 } }).storageLine
		).toBe('Storage used: 12.3 MB of 4.2 GB');
		expect(appSectionView({ ...base }).storageLine).toBeNull();
	});
});

describe('clearOfflineData', () => {
	it('deletes the API partitions, the kept packages (#274) and the receipts, never the review outbox', async () => {
		const caches = new FakeCacheStorage();
		for (const n of [
			'qinqin-api-v1-aaa',
			'qinqin-api-v1-bbb',
			'qinqin-shell-x',
			'qinqin-hanzi-v1',
			'qinqin-fonts-v1',
			'qinqin-packages-v1'
		])
			await caches.open(n);
		const data = new Map<string, string>([
			['qinqin.pwa.prepared.1.7', '{}'],
			['qinqin.pwa.prepared.2.3', '{}'],
			['qinqin.study.pending.v2', '[{"x":1}]'],
			['qinqin.token', 'secret']
		]);
		const storage = {
			get length() {
				return data.size;
			},
			key: (i: number) => [...data.keys()][i] ?? null,
			getItem: (k: string) => data.get(k) ?? null,
			setItem: (k: string, v: string) => void data.set(k, v),
			removeItem: (k: string) => void data.delete(k)
		} as Storage;
		const factory = new IDBFactory();
		const offline = new OfflineDB(factory);
		await offline.ensureInstance('inst');
		await offline.close();
		await clearOfflineData(caches, storage, factory);
		expect((await caches.keys()).sort()).toEqual(['qinqin-fonts-v1', 'qinqin-hanzi-v1', 'qinqin-shell-x']);
		expect([...data.keys()].sort()).toEqual(['qinqin.study.pending.v2', 'qinqin.token']);
		// The offline dictionaries (#455): the whole database, server-wide dictionaries too.
		expect(await new OfflineDB(factory).meta()).toBeUndefined();
	});
});
