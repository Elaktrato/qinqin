import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it, vi } from 'vitest';

import fixture from '../../../../../docs/contracts/lemma/package.json';
import type { Catalogue, CatalogueRow } from '../api/packages';
import { FakeCacheStorage } from '../testing/fakeCaches';
import { checkPackage, sha256Hex } from './check';
import { keptLemmaTable, LEMMA_RULES_FORMATS, readLemmaRules } from './lemmaRules';
import { PackageStore, type PackageCaches } from './store';
import { syncImagePackages, syncLemmaRulesPackages } from './syncImages';

// docs/contracts/lemma/package.qqpkg: a lemma-rules package the server's builder wrote (Go:
// server/internal/datapkg/lemma_package_fixture_test.go). The web keeps it for the Reader popup's offline match
// (#455) and reads the table the package carries byte for byte.
const file = new Uint8Array(readFileSync(join(__dirname, '../../../../../docs/contracts/lemma', fixture.file)));
const ORIGIN = 'https://qinqin.test';

async function catalogueWith(over: Partial<CatalogueRow> = {}): Promise<Catalogue> {
	const row: CatalogueRow = {
		id: fixture.id,
		type: 'lemma-rules',
		languages: ['ja'],
		formatVersion: 1,
		revision: fixture.revision,
		contentHash: fixture.contentHash,
		sha256: await sha256Hex(file),
		bytes: file.length,
		url: `/api/packages/${fixture.id}/${fixture.revision}`,
		state: 'ready',
		builtAt: '2026-11-16T10:00:00Z',
		requires: [],
		optional: false,
		licenseTexts: true,
		sources: [],
		updatedAt: '2026-11-16T10:00:00Z',
		deletedAt: null,
		...over
	};
	return { format: 1, instanceId: fixture.instanceId, languages: ['ja'], building: false, packages: [row] };
}

const storeOf = (caches: FakeCacheStorage) => new PackageStore(caches as unknown as PackageCaches, ORIGIN);

describe('docs/contracts/lemma/package.qqpkg', () => {
	it('passes the checks and holds the table byte for byte', async () => {
		const checked = await checkPackage(
			file,
			{
				id: fixture.id,
				revision: fixture.revision,
				contentHash: fixture.contentHash,
				sha256: await sha256Hex(file)
			},
			fixture.instanceId,
			LEMMA_RULES_FORMATS
		);
		expect([...readLemmaRules(checked.files.get('data.sqlite')!)]).toEqual([[fixture.language, fixture.rulesJson]]);
	});
});

describe('syncLemmaRulesPackages and keptLemmaTable', () => {
	it("keeps the language's package once and answers its parsed table", async () => {
		const store = storeOf(new FakeCacheStorage());
		const download = vi.fn(async () => file);
		const catalogue = await catalogueWith();
		const tables = new Map();
		expect(await keptLemmaTable(store, 'ja', tables)).toBeNull();
		expect(
			await syncLemmaRulesPackages({ language: 'ja', catalogue: async () => catalogue, download, store })
		).toEqual({ downloaded: [fixture.id], removed: [], bytes: file.length });
		expect(
			(await syncLemmaRulesPackages({ language: 'ja', catalogue: async () => catalogue, download, store }))
				.downloaded
		).toEqual([]);
		expect(download).toHaveBeenCalledTimes(1);
		const table = await keptLemmaTable(store, 'ja', tables);
		expect(table?.version).toBe('fixture');
		expect(table?.deinflect('食べます').map((c) => [c.form, c.reasons])).toEqual([
			['食べ', ['polite']],
			['食べる', ['polite', 'stem']]
		]);
		expect(await keptLemmaTable(store, 'zh', tables)).toBeNull();
	});

	it('is not touched by the images sync, and another language keeps nothing', async () => {
		const store = storeOf(new FakeCacheStorage());
		const catalogue = await catalogueWith();
		await syncImagePackages({
			language: 'ja',
			catalogue: async () => catalogue,
			download: async () => file,
			store
		});
		await syncLemmaRulesPackages({
			language: 'ko',
			catalogue: async () => catalogue,
			download: async () => file,
			store
		});
		expect(await store.list()).toEqual([]);
	});

	it('refuses a changed file whole', async () => {
		const store = storeOf(new FakeCacheStorage());
		const bad = file.slice();
		bad[bad.length - 30] ^= 1;
		await expect(
			syncLemmaRulesPackages({
				language: 'ja',
				catalogue: () => catalogueWith(),
				download: async () => bad,
				store
			})
		).rejects.toThrow();
		expect(await store.list()).toEqual([]);
	});

	it('answers null when no store exists', async () => {
		expect(await keptLemmaTable(null, 'ja', new Map())).toBeNull();
	});
});
