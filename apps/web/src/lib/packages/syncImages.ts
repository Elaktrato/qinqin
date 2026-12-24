// Installing the images packages of a language on this device (#274; docs/contracts/images/README.md, "Offline"),
// and its lemma-rules package (#455; docs/contracts/lemma/README.md, "Rule-table packs"): the catalogue rows of the
// type that cover the language, each decided by the client rule (packageAction), downloaded, checked whole
// (checkPackage), read once (so a file the reader cannot read is never kept) and kept (PackageStore). Offline
// preparation runs it; nothing else downloads a package.
import { primaryLanguage } from '#lib/languages/primary.ts';
import type { Catalogue } from '../api/packages';
import { checkPackage } from './check';
import { IMAGES_FORMATS, readImagesPackage } from './imagesIndex';
import { LEMMA_RULES_FORMATS, readLemmaRules } from './lemmaRules';
import type { PackageStore } from './store';
import { packageAction } from './versioning';

export interface SyncImagesDeps {
	language: string;
	catalogue: () => Promise<Catalogue | null>;
	download: (url: string) => Promise<Uint8Array>;
	store: PackageStore;
}

export interface SyncImagesResult {
	downloaded: string[];
	removed: string[];
	/** Bytes downloaded this round. */
	bytes: number;
}

/** A package type this client keeps: its formats and the read that proves a downloaded file usable. */
interface KeptType {
	type: string;
	formats: readonly number[];
	read: (data: Uint8Array) => unknown;
}

const IMAGES: KeptType = { type: 'images', formats: IMAGES_FORMATS, read: readImagesPackage };
const LEMMA_RULES: KeptType = { type: 'lemma-rules', formats: LEMMA_RULES_FORMATS, read: readLemmaRules };

/** syncImagePackages brings the kept images packages of `language` up to the catalogue. Throws on a failed step. */
export function syncImagePackages(d: SyncImagesDeps): Promise<SyncImagesResult> {
	return syncPackagesOf(IMAGES, d);
}

/** syncLemmaRulesPackages brings the kept lemma-rules package of `language` up to the catalogue. Throws on a failed step. */
export function syncLemmaRulesPackages(d: SyncImagesDeps): Promise<SyncImagesResult> {
	return syncPackagesOf(LEMMA_RULES, d);
}

async function syncPackagesOf(t: KeptType, d: SyncImagesDeps): Promise<SyncImagesResult> {
	const out: SyncImagesResult = { downloaded: [], removed: [], bytes: 0 };
	// A profile code (zh-TW) asks for its primary language's packages.
	const language = primaryLanguage(d.language);
	const catalogue = await d.catalogue();
	if (catalogue === null) return out;
	let kept = await d.store.list();
	if (kept.some((k) => k.instanceId !== catalogue.instanceId)) {
		// Another database behind the same address: nothing kept belongs to it.
		await d.store.clear();
		out.removed.push(...kept.map((k) => k.id));
		kept = [];
	}
	for (const row of catalogue.packages) {
		if (row.type !== t.type || !row.languages.includes(language)) continue;
		const have = kept.find((k) => k.id === row.id) ?? null;
		const action = packageAction(have, row, t.formats, have?.instanceId ?? null, catalogue.instanceId);
		if (action === 'delete') {
			await d.store.remove(row.id);
			out.removed.push(row.id);
		}
		if (action !== 'download' || row.url === null) continue;
		const bytes = await d.download(row.url);
		const checked = await checkPackage(bytes, row, catalogue.instanceId, t.formats);
		t.read(checked.files.get('data.sqlite') ?? new Uint8Array());
		await d.store.put(
			{
				id: row.id,
				type: row.type,
				revision: row.revision,
				contentHash: row.contentHash,
				formatVersion: row.formatVersion,
				instanceId: catalogue.instanceId,
				languages: row.languages,
				bytes: row.bytes
			},
			bytes
		);
		out.downloaded.push(row.id);
		out.bytes += bytes.length;
	}
	return out;
}
