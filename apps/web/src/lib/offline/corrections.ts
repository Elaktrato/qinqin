// The corrections overlay on the device (#333, docs/contracts/offline/README.md "Corrections overlay"): the approved
// corrections the person sees, fetched per language and replaced whole when it changes, and the layer applied to an
// entry read from the kept files. The server sends only the corrections that apply now, in layer order, so the
// device applies each item in turn without a base check.

import { getOverlay, type Overlay, type OverlayItem } from '#lib/api/offline.ts';
import type { OfflineDB } from './db';

export interface LayerReading {
	type: string;
	value: string;
	plain: string;
}

export interface LayerSense {
	dictionaryId: number;
	ord: number;
	pos: string[];
	glosses: string[];
	rich: string;
}

export interface LayerEntry {
	readings: LayerReading[];
	/** The kept senses of the entry, by dictionary, each dictionary's in the server's order. */
	senses: LayerSense[];
}

/** The index in senses of sense `ord` of dictionary `dict` (its position among that dictionary's senses), or -1. */
function senseAt(senses: readonly LayerSense[], dict: number, ord: number): number {
	let n = 0;
	for (let i = 0; i < senses.length; i++) {
		if (senses[i].dictionaryId !== dict) continue;
		if (n === ord) return i;
		n++;
	}
	return -1;
}

function lastOf(senses: readonly LayerSense[], dict: number): number {
	let last = -1;
	senses.forEach((s, i) => {
		if (s.dictionaryId === dict) last = i;
	});
	return last;
}

/**
 * applyOverlay layers an entry's overlay items, in the order given, on the entry from the kept files (which it does
 * not change): a reading correction replaces the readings (a kept reading keeps its plain form, a new one's is its
 * value); a sense correction replaces sense `ord` of its dictionary (rich cleared) or adds one after that
 * dictionary's last (`ord` -1). A sense correction of a dictionary the device does not keep (no sense of it on the
 * entry) is skipped. An example changes nothing stored and is listed as applied, like online.
 */
export function applyOverlay(entry: LayerEntry, items: readonly OverlayItem[]): LayerEntry & { applied: number[] } {
	const readings = entry.readings.map((r) => ({ ...r }));
	let outReadings = readings;
	const senses = entry.senses.map((s) => ({ ...s }));
	const applied: number[] = [];
	for (const item of items) {
		const p = item.patch;
		if (item.kind === 'example') {
			applied.push(item.id);
			continue;
		}
		if (item.kind === 'reading' && p.readings) {
			outReadings = p.readings.map((r) => ({
				type: r.type,
				value: r.value,
				plain:
					entry.readings.find((k) => k.type === r.type && k.value === r.value && k.plain !== '')?.plain ??
					r.value
			}));
			applied.push(item.id);
			continue;
		}
		const s = p.sense;
		if (s === undefined) continue;
		if (s.ord < 0) {
			const at = lastOf(senses, s.dictionaryId);
			if (at < 0) continue;
			senses.splice(at + 1, 0, {
				dictionaryId: s.dictionaryId,
				ord: senses[at].ord + 1,
				pos: [...s.pos],
				glosses: [...s.glosses],
				rich: ''
			});
			applied.push(item.id);
			continue;
		}
		const i = senseAt(senses, s.dictionaryId, s.ord);
		if (i < 0) continue;
		senses[i] = { ...senses[i], pos: [...s.pos], glosses: [...s.glosses], rich: '' };
		applied.push(item.id);
	}
	return { readings: outReadings, senses, applied };
}

/** overlayItemsOf: the items of one entry, in the overlay's (layer) order. */
export function overlayItemsOf(items: readonly OverlayItem[], entryId: number): OverlayItem[] {
	return items.filter((c) => c.entryId === entryId);
}

/**
 * refreshOverlay fetches a language's overlay and stores it for the signed-in person when it changed. Returns true
 * when the stored overlay changed.
 */
export async function refreshOverlay(
	db: OfflineDB,
	language: string,
	userId: number,
	fetch: (language: string) => Promise<Overlay> = getOverlay,
	now: () => Date = () => new Date()
): Promise<boolean> {
	const overlay = await fetch(language);
	const body = JSON.stringify(overlay.corrections);
	const stored = await db.corrections(language);
	if (stored !== undefined && stored.userId === userId && stored.body === body) return false;
	await db.putCorrections({ language, userId, body, items: overlay.corrections, fetchedAt: now().toISOString() });
	return true;
}

/** storedOverlay: the stored items of a language for the signed-in person (none for anyone else). */
export async function storedOverlay(db: OfflineDB, language: string, userId: number): Promise<OverlayItem[]> {
	const stored = await db.corrections(language);
	return stored !== undefined && stored.userId === userId ? stored.items : [];
}
