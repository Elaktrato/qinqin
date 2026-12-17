// The client rule of the offline dictionaries (docs/contracts/offline/README.md "Client rule", versioning.json) and
// what a background check does with each kept dictionary, as pure functions.

import type { OfflineCatalogue, OfflineDictionaryRow, OfflineStrokesRow } from '#lib/api/offline.ts';
import type { DictionaryRecord, InstalledRevision, StrokeFileRecord } from './db';

export type OfflineAction = 'keep' | 'download' | 'delete' | 'wait' | 'unsupported' | 'reset';

export type Installed = Pick<InstalledRevision, 'revision' | 'contentHash' | 'formatVersion'>;

type Row = Pick<OfflineDictionaryRow, 'state' | 'revision' | 'formatVersion' | 'contentHash'>;

/**
 * offlineAction decides what the device does with one dictionary it keeps. Order: reset (another instance), delete
 * (not in the catalogue), wait or keep (no file yet), unsupported (unknown format), download (nothing installed, or
 * the revision, hash or format differs: never compare magnitudes), keep.
 */
export function offlineAction(
	installed: Installed | null,
	row: Row | null,
	knownFormats: readonly number[],
	local: string | null,
	remote: string
): OfflineAction {
	if (local !== null && local !== remote) return 'reset';
	if (row === null) return 'delete';
	if (row.state === 'building' || row.state === 'failed') return installed !== null ? 'keep' : 'wait';
	if (!knownFormats.includes(row.formatVersion)) return 'unsupported';
	if (installed === null) return 'download';
	if (
		installed.revision !== row.revision ||
		installed.contentHash !== row.contentHash ||
		installed.formatVersion !== row.formatVersion
	)
		return 'download';
	return 'keep';
}

/** The parts of navigator.connection the update rule reads (Network Information API; Chrome and the WebView only). */
export interface ConnectionLike {
	saveData?: boolean;
	type?: string;
}

/**
 * metered: the browser says the connection is metered or asks to save data (owner ruling 3). Without the Network
 * Information API (Safari, Firefox) it is false: updates run automatically there.
 */
export function metered(connection: ConnectionLike | undefined | null): boolean {
	return connection?.saveData === true || connection?.type === 'cellular';
}

/** One step a check plans for a kept dictionary or stroke file. */
export type PlanStep =
	| { kind: 'reset' }
	| { kind: 'delete'; target: 'dictionary'; id: number }
	| { kind: 'delete'; target: 'strokes'; language: string }
	| { kind: 'install'; target: 'dictionary'; row: OfflineDictionaryRow; update: boolean }
	| { kind: 'install'; target: 'strokes'; row: OfflineStrokesRow; update: boolean }
	| { kind: 'offer'; target: 'dictionary'; id: number; revision: number; bytes: number }
	| { kind: 'offer'; target: 'strokes'; language: string; revision: number; bytes: number };

/**
 * planChecks applies offlineAction to every kept dictionary and stroke file. An install of a revision the device
 * already uses is an update: on a metered connection it becomes an offer ("Update available (size)") unless
 * `manual` (the person pressed the button). A first install always runs (the person just switched it on), and so
 * does the resume of an interrupted one. A reset stands alone: everything else waits for the next check.
 */
export function planChecks(
	cat: OfflineCatalogue,
	kept: readonly DictionaryRecord[],
	strokes: readonly StrokeFileRecord[],
	local: string | null,
	opts: { metered: boolean; manual?: boolean; knownFormats: readonly number[] }
): PlanStep[] {
	if (local !== null && local !== cat.instanceId) return [{ kind: 'reset' }];
	const steps: PlanStep[] = [];
	const decide = (
		installed: Installed | null,
		resuming: boolean,
		row: OfflineDictionaryRow | OfflineStrokesRow | undefined
	) =>
		offlineAction(installed, row ?? null, opts.knownFormats, local, cat.instanceId) === 'download' &&
		row !== undefined && { update: installed !== null && !resuming, row };
	for (const d of kept) {
		const row = cat.dictionaries.find((r) => r.id === d.id);
		if (row === undefined) {
			steps.push({ kind: 'delete', target: 'dictionary', id: d.id });
			continue;
		}
		const resuming =
			d.installing !== null &&
			d.installing.revision === row.revision &&
			d.installing.contentHash === row.contentHash;
		const go = decide(d.active, resuming, row);
		if (!go) continue;
		if (go.update && opts.metered && !opts.manual)
			steps.push({ kind: 'offer', target: 'dictionary', id: d.id, revision: row.revision, bytes: row.bytes });
		else steps.push({ kind: 'install', target: 'dictionary', row, update: go.update });
	}
	for (const s of strokes) {
		const row = cat.strokes.find((r) => r.language === s.language);
		if (row === undefined) {
			steps.push({ kind: 'delete', target: 'strokes', language: s.language });
			continue;
		}
		const resuming =
			s.installing !== null &&
			s.installing.revision === row.revision &&
			s.installing.contentHash === row.contentHash;
		const go = decide(s.active, resuming, row);
		if (!go) continue;
		if (go.update && opts.metered && !opts.manual)
			steps.push({
				kind: 'offer',
				target: 'strokes',
				language: s.language,
				revision: row.revision,
				bytes: row.bytes
			});
		else steps.push({ kind: 'install', target: 'strokes', row, update: go.update });
	}
	return steps;
}

/**
 * MAIN_DICTIONARIES are the dictionaries offered first for a workspace language (the issue: CC-CEDICT for Chinese,
 * JMdict and KANJIDIC2 for Japanese), by pack id; the offer never downloads by itself.
 */
export const MAIN_DICTIONARIES: Readonly<Record<string, readonly string[]>> = {
	zh: ['cedict'],
	ja: ['jmdict', 'kanjidic2']
};

/** offered: the catalogue rows of a language's main dictionaries the device does not keep yet. */
export function offered(
	cat: OfflineCatalogue,
	language: string,
	kept: readonly DictionaryRecord[]
): OfflineDictionaryRow[] {
	const main = MAIN_DICTIONARIES[language] ?? [];
	return cat.dictionaries.filter(
		(d) =>
			d.language === language &&
			d.scope === 'server' &&
			main.includes(d.packId) &&
			!kept.some((k) => k.id === d.id)
	);
}

/**
 * glossLanguageUpdates: the kept dictionary records whose meaning language is not the catalogue row's, with the row's
 * put on. A record kept before the catalogue named it (contract 191) lacks it and keeps its revision, so no install
 * would ever bring it; a check puts it on. Records without a row, or rows without a language, are left alone.
 */
export function glossLanguageUpdates(cat: OfflineCatalogue, kept: readonly DictionaryRecord[]): DictionaryRecord[] {
	const out: DictionaryRecord[] = [];
	for (const rec of kept) {
		const language = cat.dictionaries.find((d) => d.id === rec.id)?.glossLanguage;
		if (language && rec.glossLanguage !== language) out.push({ ...rec, glossLanguage: language });
	}
	return out;
}
