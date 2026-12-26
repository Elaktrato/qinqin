// A lemma-rules package (docs/contracts/lemma/README.md, "Rule-table packs"; #455): the language's lemmatizer table,
// kept on the device for the Reader popup's offline match. The package holds one `lemma_rules` row with rules.json
// byte for byte; the table is parsed with the device's engine (lib/offline/lemma.ts), and one this engine cannot
// read (a newer format) is not used. Read once per kept revision into the caller's cache (the session's: record 0009).
import { primaryLanguage } from '#lib/languages/primary.ts';
import { LemmaTable } from '../offline/lemma';
import { checkPackage, sha256Hex } from './check';
import { openSqlite, SqliteError } from './sqlite';
import type { PackageStore } from './store';

/** The data.sqlite format versions of a lemma-rules package this client reads. */
export const LEMMA_RULES_FORMATS: readonly number[] = [1];

/** readLemmaRules reads a checked package's data.sqlite: its rows by language. Throws SqliteError for one it cannot read. */
export function readLemmaRules(data: Uint8Array): Map<string, string> {
	const out = new Map<string, string>();
	for (const r of openSqlite(data).rows('lemma_rules')) {
		if (typeof r.language !== 'string' || typeof r.rules_json !== 'string')
			throw new SqliteError('a lemma_rules row without its columns');
		out.set(r.language, r.rules_json);
	}
	return out;
}

/** The parsed tables by kept package revision and language; one per session. */
export type LemmaTableCache = Map<string, Promise<LemmaTable | null>>;

/**
 * keptLemmaTable: the table of `language` from the kept lemma-rules packages, or null when none is kept or the kept
 * one no longer checks or parses. Cached in `tables` by package revision.
 */
export async function keptLemmaTable(
	store: PackageStore | null,
	language: string,
	tables: LemmaTableCache
): Promise<LemmaTable | null> {
	if (store === null) return null;
	const lang = primaryLanguage(language);
	const kept = (await store.list()).find((k) => k.type === 'lemma-rules' && k.languages.includes(lang));
	if (kept === undefined) return null;
	const key = `${kept.instanceId}|${kept.id}|${kept.revision}|${kept.contentHash}|${lang}`;
	let table = tables.get(key);
	if (table === undefined) {
		table = (async () => {
			try {
				const file = await store.read(kept.id);
				if (file === null) return null;
				const checked = await checkPackage(
					file.bytes,
					{
						id: kept.id,
						revision: kept.revision,
						contentHash: kept.contentHash,
						sha256: await sha256Hex(file.bytes)
					},
					kept.instanceId,
					LEMMA_RULES_FORMATS
				);
				const json = readLemmaRules(checked.files.get('data.sqlite') ?? new Uint8Array()).get(lang);
				if (json === undefined) return null;
				const t = LemmaTable.parse(json);
				return t.language === lang ? t : null;
			} catch {
				// A kept file that no longer reads, or a table of a newer format: no deinflection offline.
				return null;
			}
		})();
		tables.set(key, table);
	}
	return table;
}
