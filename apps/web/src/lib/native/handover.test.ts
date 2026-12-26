import { readdirSync, readFileSync } from 'node:fs';
import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it } from 'vitest';
import { DEVICE_FILE_DATABASES, deviceFileCount } from './handover';

// What holds the Android app on a plain-http server's own web app (#456): files only this phone keeps.

const source = (path: string) => readFileSync(new URL(`../${path}`, import.meta.url), 'utf8');

describe('device files', () => {
	it('names the databases their modules use', () => {
		const modules = [
			'features/reader/bookPhotos.ts',
			'features/reader/pdf/bookPdfs.ts',
			'features/reader/video/secondSubtitle.ts',
			'speaking/recordings.ts',
			'features/reader/video/lineClips.ts'
		];
		DEVICE_FILE_DATABASES.forEach((name, i) => expect(source(modules[i])).toContain(`'${name}'`));
	});

	it('knows every IndexedDB database of the web app: a file only this phone has must hold the switch', () => {
		// What else the web app keeps in IndexedDB, and why moving to the other origin loses nothing.
		const elsewhere: Record<string, string> = {
			'qinqin-outbox': 'counted as the outbox (studycore/outboxStore.ts)',
			'qinqin-offline-v1': "the server's dictionaries, downloaded again (offline/db.ts)",
			'qinqin-phrasebook-audio':
				"the phrasebook's audio, saved again from the server's voice (courses/phrasebook/offlineAudio.ts)"
		};
		const known = new Set<string>([...DEVICE_FILE_DATABASES, ...Object.keys(elsewhere)]);
		const names = new Set<string>();
		const pattern = /(?:dbName:\s*|\b\w*(?:DB|DB_NAME)\s*=\s*)'(qinqin-[a-z0-9-]+)'/g;
		const files = readdirSync(new URL('../', import.meta.url), { recursive: true, encoding: 'utf8' });
		for (const file of files) {
			if (!/\.(ts|svelte)$/.test(file) || /\.test\.ts$/.test(file)) continue;
			for (const m of source(file).matchAll(pattern)) names.add(m[1]);
		}
		expect(names.size).toBeGreaterThanOrEqual(known.size);
		expect([...names].filter((n) => !known.has(n))).toEqual([]);
	});

	it('counts every store of the databases that exist, and creates none', async () => {
		const factory = new IDBFactory();
		expect(await deviceFileCount(factory)).toBe(0);
		expect(await factory.databases()).toEqual([]);
		const db = await new Promise<IDBDatabase>((resolve) => {
			const r = factory.open('qinqin-book-pdfs', 1);
			r.onupgradeneeded = () => r.result.createObjectStore('pdfs', { keyPath: 'id' });
			r.onsuccess = () => resolve(r.result);
		});
		const tx = db.transaction('pdfs', 'readwrite');
		tx.objectStore('pdfs').put({ id: '1:2' });
		tx.objectStore('pdfs').put({ id: '1:3' });
		await new Promise((resolve) => (tx.oncomplete = resolve));
		db.close();
		expect(await deviceFileCount(factory)).toBe(2);
		expect((await factory.databases()).map((d) => d.name)).toEqual(['qinqin-book-pdfs']);
	});
});
