// The entry page from the kept dictionaries (#455): the device's rows of an entry, with the corrections overlay
// (corrections.ts), in the shape of GET /api/entries/{id} (lib/api/types.ts `Entry`), marked `offline: true`. What
// only the server has is empty: example sentences, scheme badges (levels), the person's notes and recordings, and a
// dictionary the device does not keep. The page says so ("Offline copy").
//
// Server rules followed (server/internal/api/entry_view.go): senses by dictionary id, then the server's order; the
// headword is the display form (displayForm.ts); `senses` one row per gloss; the radical is the lowest radical link;
// a word's characters are its distinct Han characters (at most eight), each the character entry with that form.

import type {
	AppliedCorrection,
	Entry,
	EntryBase,
	EntryCharacter,
	OfflineMarked,
	SenseGroup,
	SenseView
} from '#lib/api/types.ts';
import type { OverlayItem } from '#lib/api/offline.ts';
import { displayForm } from '#lib/entry/displayForm.ts';
import { usesHan } from '#lib/languages/index.ts';
import { applyOverlay, overlayItemsOf, storedOverlay, type LayerSense } from './corrections';
import type { DictionaryRecord, EntryRecord, OfflineDB, SenseRecord } from './db';

/** An entry answered from the device. */
export type OfflineEntry = OfflineMarked<Entry>;

/** MAX_CHARACTERS: the characters of a word the page lists (the server's maxEntryCharacters). */
const MAX_CHARACTERS = 8;
const HAN = /\p{Script=Han}/u;

/** glossLanguageOf: a kept dictionary's meaning language; undefined when its record predates it. */
export function glossLanguageOf(d: DictionaryRecord | undefined): string | undefined {
	const language = d?.glossLanguage?.trim();
	return language ? language : undefined;
}

function primary(code: string): string {
	return code.trim().toLowerCase().split(/[-_]/)[0] ?? '';
}

/**
 * preferGlossLanguage: the senses of dictionaries glossed in `preferred` (the interface language) first, then those
 * in English (a record that names no language counts as English), then the rest, each part in its given order: the
 * server's ranking where it picks one gloss (lexicon.PreferGlossLanguage).
 */
export function preferGlossLanguage<T extends { dict: number }>(
	senses: readonly T[],
	dicts: ReadonlyMap<number, DictionaryRecord>,
	preferred: string | undefined
): T[] {
	const want = primary(preferred ?? '');
	const rank = (s: T) => {
		const l = primary(glossLanguageOf(dicts.get(s.dict)) ?? 'en');
		if (want !== '' && l === want) return 0;
		return l === 'en' ? 1 : 2;
	};
	return senses
		.map((s, i) => ({ s, i }))
		.sort((a, b) => rank(a.s) - rank(b.s) || a.i - b.i)
		.map((x) => x.s);
}

/** The kept dictionaries by id (the active ones). */
export async function keptDictionaries(db: OfflineDB): Promise<Map<number, DictionaryRecord>> {
	return new Map((await db.dictionaries()).filter((d) => d.active !== null).map((d) => [d.id, d]));
}

/** recordsOf: an entry's records in every kept dictionary, by dictionary id. */
export async function recordsOf(db: OfflineDB, id: number): Promise<EntryRecord[]> {
	return (await db.entriesById(id)).sort((a, b) => a.dict - b.dict);
}

/** sensesOfAll: the senses of an entry's records, by dictionary id, each dictionary's in the server's order. */
export async function sensesOfAll(db: OfflineDB, records: readonly EntryRecord[]): Promise<SenseRecord[]> {
	const out: SenseRecord[] = [];
	for (const r of records) out.push(...(await db.sensesOf(r.dict, r.rev, r.id)));
	return out;
}

async function linkTargets(db: OfflineDB, records: readonly EntryRecord[], type: string): Promise<number[]> {
	const ids = new Set<number>();
	for (const r of records)
		for (const l of await db.linksFrom(r.dict, r.rev, r.id)) if (l.type === type) ids.add(l.toId);
	return [...ids].sort((a, b) => a - b);
}

/** The display form of a record with the first sense's tags (usually kana) and the readings shown. */
function writtenOf(
	record: EntryRecord,
	readings: readonly { type: string; value: string; flags?: readonly string[] }[],
	firstSense: SenseRecord | undefined
): string {
	return displayForm({ forms: record.forms, readings, senses: firstSense ? [{ tags: firstSense.tags }] : [] });
}

/**
 * baseOf: the EntryBase of an entry from its records (the first is the entry line; every dictionary repeats it),
 * its first sense and readings (the corrected ones when given).
 */
export function baseOf(
	records: readonly EntryRecord[],
	language: string,
	firstSense: SenseRecord | undefined,
	radicalId: number | null,
	readings?: readonly { type: string; value: string; plain: string }[]
): EntryBase {
	const r = records[0];
	const shown = readings ?? r.readings;
	return {
		id: r.id,
		language,
		kind: r.kind,
		written: writtenOf(
			r,
			readings
				? readings.map((x) => ({
						...x,
						flags: r.readings.find((k) => k.type === x.type && k.value === x.value)?.flags ?? []
					}))
				: r.readings,
			firstSense
		),
		readings: shown.map((x, ord) => ({ type: x.type, value: x.value, plain: x.plain, ord })),
		attrs: { ...r.attrs },
		radicalId
	};
}

/** baseById: the EntryBase of an entry kept on the device, or null. */
export async function baseById(
	db: OfflineDB,
	dicts: Map<number, DictionaryRecord>,
	id: number
): Promise<EntryBase | null> {
	const records = await recordsOf(db, id);
	if (records.length === 0) return null;
	const first = (await db.sensesOf(records[0].dict, records[0].rev, id))[0];
	const radical = (await linkTargets(db, records, 'radical'))[0] ?? null;
	return baseOf(records, dicts.get(records[0].dict)?.language ?? '', first, radical);
}

function scopeOf(d: DictionaryRecord | undefined): SenseGroup['scope'] {
	return d?.scope === 'group' || d?.scope === 'personal' ? d.scope : undefined;
}

function richOf(text: string): unknown {
	if (text === '') return undefined;
	try {
		return JSON.parse(text) as unknown;
	} catch {
		return undefined;
	}
}

/** The correction behind each sense after the overlay (null: the pack's), by the overlay's own placement rules. */
function senseCorrections(senses: readonly LayerSense[], items: readonly OverlayItem[]): (OverlayItem | null)[] {
	const dicts = senses.map((s) => s.dictionaryId);
	const marks: (OverlayItem | null)[] = senses.map(() => null);
	for (const item of items) {
		const s = item.patch.sense;
		if (item.kind === 'reading' || item.kind === 'example' || s === undefined) continue;
		const at = dicts.flatMap((d, i) => (d === s.dictionaryId ? [i] : []));
		if (at.length === 0) continue;
		if (s.ord < 0) {
			const i = at[at.length - 1] + 1;
			dicts.splice(i, 0, s.dictionaryId);
			marks.splice(i, 0, item);
		} else if (s.ord < at.length) {
			marks[at[s.ord]] = item;
		}
	}
	return marks;
}

/** A sense after the overlay: the layered values, the pack's sense at that place (null: an added one) and the correction behind it. */
export interface LayeredSense {
	sense: LayerSense;
	pack: SenseRecord | null;
	mark: OverlayItem | null;
}

/**
 * layerOverlay: an entry's readings and senses (every kept dictionary's, in order) with the overlay items applied
 * (applyOverlay), each sense with the pack's sense at its place: tags and xrefs stay with it; an added sense has none.
 */
export function layerOverlay(
	readings: readonly { type: string; value: string; plain: string }[],
	senses: readonly SenseRecord[],
	items: readonly OverlayItem[]
): { readings: { type: string; value: string; plain: string }[]; senses: LayeredSense[]; applied: number[] } {
	const layer = senses.map((s) => ({
		dictionaryId: s.dict,
		ord: s.ord,
		pos: s.pos,
		glosses: s.glosses,
		rich: s.rich
	}));
	const out = applyOverlay(
		{ readings: readings.map((r) => ({ type: r.type, value: r.value, plain: r.plain })), senses: layer },
		items
	);
	const marks = senseCorrections(layer, items);
	const layered: LayeredSense[] = [];
	let k = 0;
	out.senses.forEach((sense, i) => {
		const mark = marks[i] ?? null;
		const added = mark !== null && (mark.patch.sense?.ord ?? 0) < 0;
		layered.push({ sense, pack: added ? null : (senses[k++] ?? null), mark });
	});
	return { readings: out.readings, senses: layered, applied: out.applied };
}

async function charactersOf(
	db: OfflineDB,
	dicts: Map<number, DictionaryRecord>,
	language: string,
	written: string,
	glossLanguage: string | undefined
): Promise<EntryCharacter[]> {
	const out: EntryCharacter[] = [];
	const seen = new Set<number>();
	for (const ch of new Set([...written].filter((c) => HAN.test(c)))) {
		if (out.length === MAX_CHARACTERS) break;
		const candidates = (await db.entriesByForm(ch))
			.filter((e) => e.kind === 'character' && dicts.get(e.dict)?.language === language)
			.sort((a, b) => a.id - b.id);
		const picked = candidates.find((e) => e.forms[0]?.text === ch) ?? candidates[0];
		if (picked === undefined || seen.has(picked.id)) continue;
		seen.add(picked.id);
		const records = await recordsOf(db, picked.id);
		const senses = await sensesOfAll(db, records);
		const radicalId = (await linkTargets(db, records, 'radical'))[0];
		const radical = radicalId === undefined ? null : await baseById(db, dicts, radicalId);
		const reading = picked.readings[0];
		const strokes = Number.parseInt((picked.attrs.strokes ?? '').trim(), 10);
		out.push({
			id: picked.id,
			written: ch,
			reading: reading ? { type: reading.type, value: reading.value } : null,
			// As the server: the interface language's dictionaries first, then English.
			gloss: preferGlossLanguage(senses, dicts, glossLanguage).flatMap((s) => s.glosses)[0] ?? '',
			radical: radical ? { id: radical.id, written: radical.written } : null,
			strokes: Number.isFinite(strokes) ? strokes : 0,
			levels: []
		});
	}
	return out;
}

/**
 * offlineEntry: the entry `id` from the kept dictionaries with the signed-in person's corrections overlay, or null
 * when no kept dictionary has it.
 */
export async function offlineEntry(
	db: OfflineDB,
	id: number,
	userId: number | null,
	glossLanguage?: string
): Promise<OfflineEntry | null> {
	const dicts = await keptDictionaries(db);
	const records = (await recordsOf(db, id)).filter((r) => dicts.has(r.dict));
	if (records.length === 0) return null;
	const first = records[0];
	const language = dicts.get(first.dict)?.language ?? '';
	const senses = await sensesOfAll(db, records);
	const items = userId === null ? [] : overlayItemsOf(await storedOverlay(db, language, userId), id);
	const layered = layerOverlay(first.readings, senses, items);
	const radicalId = (await linkTargets(db, records, 'radical'))[0] ?? null;
	const base = baseOf(records, language, senses[0], radicalId, layered.readings);
	const senseGroups: SenseGroup[] = [];
	const flat: SenseView[] = [];
	layered.senses.forEach(({ sense: s, pack, mark }) => {
		const d = dicts.get(s.dictionaryId);
		const credit = {
			dictionaryId: s.dictionaryId,
			dictionaryName: d?.name || d?.packId || '',
			packId: d?.packId ?? '',
			license: d?.license ?? '',
			attribution: d?.attribution ?? ''
		};
		const group: SenseGroup = {
			...credit,
			pos: [...s.pos],
			tags: pack ? [...pack.tags] : [],
			glosses: [...s.glosses],
			xrefs: pack ? [...pack.xrefs] : []
		};
		const gl = glossLanguageOf(d);
		if (gl !== undefined) group.glossLanguage = gl;
		const rich = richOf(s.rich);
		if (rich !== undefined) group.rich = rich;
		const scope = scopeOf(d);
		if (scope !== undefined) group.scope = scope;
		if (mark) {
			group.corrected = mark.groupId === null ? 'server' : 'group';
			group.correctionId = mark.id;
		}
		senseGroups.push(group);
		for (const gloss of s.glosses)
			flat.push(gl === undefined ? { ...credit, gloss } : { ...credit, gloss, glossLanguage: gl });
	});
	const variants: EntryBase[] = [];
	for (const v of await linkTargets(db, records, 'variant')) {
		const b = await baseById(db, dicts, v);
		if (b !== null) variants.push(b);
	}
	const corrections: AppliedCorrection[] = items
		.filter((c) => layered.applied.includes(c.id))
		.map((c) => {
			const out: AppliedCorrection = {
				id: c.id,
				kind: c.kind,
				group: c.groupId === null ? null : { id: c.groupId, name: c.groupName ?? '' }
			};
			if (c.patch.example) out.example = { text: c.patch.example.text, translation: c.patch.example.translation };
			return out;
		});
	const entry: OfflineEntry = {
		...base,
		badges: [],
		variants,
		sentences: [],
		senses: flat,
		forms: first.forms.map((f) =>
			f.pri > 0 ? { text: f.text, flags: [...f.flags], pri: f.pri } : { text: f.text, flags: [...f.flags] }
		),
		senseGroups,
		characters:
			base.kind === 'word' && usesHan(language)
				? await charactersOf(db, dicts, language, base.written, glossLanguage)
				: [],
		// The server adds its own key first; the device has the forms (and a kana word's readings), which the images
		// packages map too.
		pictureTargets:
			first.forms.length > 0
				? first.forms.map((f) => f.text)
				: first.readings.filter((r) => r.type === 'kana').map((r) => r.value),
		offline: true
	};
	if (corrections.length > 0) entry.corrections = corrections;
	return entry;
}
