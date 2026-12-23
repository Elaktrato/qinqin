// The chunks of an offline file (docs/contracts/offline/chunks.json): checking the bytes, decompressing them,
// decoding each line strictly and writing one chunk's records in one IndexedDB transaction. Pure apart from the
// transaction, so the install worker and the page (where no Worker exists) share it.

import {
	done,
	STORES,
	type EntryRecord,
	type FormRecord,
	type LinkRecord,
	type ReadingRecord,
	type SenseRecord,
	type StrokeRecord
} from './db';
import { formKey } from '#lib/languages/diacritics.ts';
import { hangulInitials } from '#lib/languages/hangul.ts';
import { folds } from '#lib/languages/profiles.ts';

export const KNOWN_FORMATS: readonly number[] = [1];

export interface EntryLine {
	kind: 'entry';
	id: number;
	entryKind: string;
	pri: number;
	uk: boolean;
	attrs: Record<string, string>;
	forms: FormRecord[];
	readings: ReadingRecord[];
}

export interface SenseLine {
	kind: 'sense';
	entryId: number;
	ord: number;
	pos: string[];
	tags: string[];
	glosses: string[];
	xrefs: string[];
	rich: string;
}

export interface LinkLine {
	kind: 'link';
	fromId: number;
	toId: number;
	type: string;
}

export interface StrokeLine {
	kind: 'stroke';
	char: string;
	data: Record<string, unknown>;
}

export type Line = EntryLine | SenseLine | LinkLine | StrokeLine;

const isStr = (v: unknown): v is string => typeof v === 'string';
const isInt = (v: unknown): v is number => typeof v === 'number' && Number.isSafeInteger(v);
const isId = (v: unknown): v is number => isInt(v) && v > 0;
const isStrList = (v: unknown): v is string[] => Array.isArray(v) && v.every(isStr);
const isObj = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

function refuse(why: string): never {
	throw new Error(`offline line: ${why}`);
}

/** parseLine decodes one line; it throws on a line of an unknown kind, a missing member or a member of the wrong type. */
export function parseLine(text: string): Line {
	let v: unknown;
	try {
		v = JSON.parse(text);
	} catch {
		refuse('not JSON');
	}
	if (!Array.isArray(v) || v.length === 0) refuse('not an array');
	switch (v[0]) {
		case 'e': {
			const [, id, kind, pri, uk, attrs, forms, readings] = v;
			if (v.length !== 8 || !isId(id) || !isStr(kind) || !isInt(pri) || typeof uk !== 'boolean' || !isObj(attrs))
				refuse('an entry');
			if (!Object.values(attrs).every(isStr) || !Array.isArray(forms) || !Array.isArray(readings))
				refuse('an entry');
			return {
				kind: 'entry',
				id,
				entryKind: kind,
				pri,
				uk,
				attrs: attrs as Record<string, string>,
				forms: forms.map((f) => {
					if (!Array.isArray(f) || f.length !== 3 || !isStr(f[0]) || !isStrList(f[1]) || !isInt(f[2]))
						refuse('a form');
					return { text: f[0], flags: f[1], pri: f[2] };
				}),
				readings: readings.map((r) => {
					if (
						!Array.isArray(r) ||
						r.length !== 5 ||
						!isStr(r[0]) ||
						!isStr(r[1]) ||
						!isStr(r[2]) ||
						!isStrList(r[3]) ||
						!isInt(r[4])
					)
						refuse('a reading');
					return { type: r[0], value: r[1], plain: r[2], flags: r[3], pri: r[4] };
				})
			};
		}
		case 's': {
			const [, entryId, ord, pos, tags, glosses, xrefs, rich] = v;
			if (
				v.length !== 8 ||
				!isId(entryId) ||
				!isInt(ord) ||
				!isStrList(pos) ||
				!isStrList(tags) ||
				!isStrList(glosses) ||
				!isStrList(xrefs) ||
				!isStr(rich)
			) {
				refuse('a sense');
			}
			return { kind: 'sense', entryId, ord, pos, tags, glosses, xrefs, rich };
		}
		case 'l': {
			const [, fromId, toId, type] = v;
			if (v.length !== 4 || !isId(fromId) || !isId(toId) || !isStr(type)) refuse('a link');
			return { kind: 'link', fromId, toId, type };
		}
		case 'k': {
			const [, char, data] = v;
			if (v.length !== 3 || !isStr(char) || [...char].length !== 1 || !isObj(data)) refuse('a stroke line');
			return { kind: 'stroke', char, data };
		}
	}
	refuse('an unknown kind');
}

/** glossWords: the distinct lower-case words of glosses (letters and digits of any script), for the gloss index. */
export function glossWords(glosses: readonly string[]): string[] {
	const out = new Set<string>();
	for (const g of glosses) for (const w of g.toLowerCase().split(/[^\p{L}\p{N}]+/u)) if (w !== '') out.add(w);
	return [...out];
}

/** sha256Hex is the hex SHA-256 of bytes. */
export async function sha256Hex(bytes: Uint8Array): Promise<string> {
	const digest = await crypto.subtle.digest('SHA-256', bytes as unknown as BufferSource);
	return [...new Uint8Array(digest)].map((b) => b.toString(16).padStart(2, '0')).join('');
}

/** gunzip decompresses one gzip member (DecompressionStream: every target browser, Node 18+). */
export async function gunzip(bytes: Uint8Array): Promise<string> {
	const source = new ReadableStream<Uint8Array>({
		start(controller) {
			controller.enqueue(bytes);
			controller.close();
		}
	});
	const stream = source.pipeThrough(
		new DecompressionStream('gzip') as unknown as ReadableWritablePair<Uint8Array, Uint8Array>
	);
	return new Response(stream).text();
}

/** decodeChunk splits a decompressed chunk into decoded lines; a chunk always ends with a whole line. */
export function decodeChunk(text: string): Line[] {
	if (text !== '' && !text.endsWith('\n')) refuse('a chunk that does not end with a whole line');
	return text
		.split('\n')
		.filter((l) => l !== '')
		.map(parseLine);
}

/** Where a chunk's records go: its dictionary (or stroke file language) and the revision being written. */
export interface Target {
	kind: 'dictionary' | 'strokes';
	/** The dictionary id, or the stroke file's language. */
	id: number | string;
	rev: number;
	/** A dictionary's language: in Portuguese its forms are also found by their key (formKey, #735; Korean #209). */
	language?: string;
}

/** SEQ_PER_CHUNK spaces the sense sequence numbers of one chunk from the next (more lines than any chunk holds). */
const SEQ_PER_CHUNK = 10_000_000;

/**
 * writeLines checks one chunk's lines and writes them in one transaction (nothing is written when a line is out of
 * place). A sense or link line belongs to the entry line before it. Lines before the first entry line of a chunk
 * continue the last entry of the previous chunk: they must all name one entry, and its stored record gains their
 * gloss words. A sense's key carries its server `ord` and a sequence number from the chunk index and line, so the
 * senses of an entry read back in the server's order (`OfflineDB.sensesOf`) without state carried between chunks,
 * and a resumed install needs none. Returns the number of entry (or character) lines.
 */
export async function writeLines(
	db: IDBDatabase,
	target: Target,
	lines: readonly Line[],
	chunkIndex: number
): Promise<number> {
	if (target.kind === 'strokes') {
		const records: StrokeRecord[] = lines.map((l) => {
			if (l.kind !== 'stroke') refuse('a dictionary line in a stroke file');
			return { lang: target.id as string, rev: target.rev, char: l.char, data: l.data };
		});
		const tx = db.transaction(STORES.strokes, 'readwrite');
		const store = tx.objectStore(STORES.strokes);
		for (const r of records) store.put(r);
		await done(tx);
		return records.length;
	}
	const dict = target.id as number;
	const rev = target.rev;
	const entries = new Map<number, EntryRecord>();
	const senses: SenseRecord[] = [];
	const links: LinkRecord[] = [];
	let current: number | null = null; // the entry the next sense or link belongs to
	let carry: number | null = null; // the previous chunk's last entry, continued here
	const carryWords = new Set<string>();
	lines.forEach((l, i) => {
		switch (l.kind) {
			case 'entry':
				if (entries.has(l.id)) refuse('an entry twice in a chunk');
				entries.set(l.id, {
					dict,
					rev,
					id: l.id,
					kind: l.entryKind,
					pri: l.pri,
					uk: l.uk,
					attrs: l.attrs,
					forms: l.forms,
					readings: l.readings,
					// The forms, and their keys: in Portuguese café also as cafe (formKey, #735), in Korean 사람 also
					// as saram and as its initials ㅅㄹ (#209: the initial-consonant tier scans them).
					formTexts: [
						...new Set([
							...l.forms.map((f) => f.text),
							...l.forms.map((f) => formKey(target.language, f.text)).filter((k) => k !== ''),
							...(folds(target.language, 'hangul')
								? l.forms.map((f) => hangulInitials(f.text)).filter((k) => k !== '')
								: [])
						])
					],
					plains: [...new Set(l.readings.map((r) => r.plain).filter((p) => p !== ''))],
					glossWords: []
				});
				current = l.id;
				break;
			case 'sense':
			case 'link': {
				const owner = l.kind === 'sense' ? l.entryId : l.fromId;
				if (current === null) {
					if (carry !== null && carry !== owner) refuse('continued lines of two entries');
					carry = owner;
				} else if (owner !== current) {
					refuse(`a ${l.kind} of another entry`);
				}
				if (l.kind === 'sense') {
					senses.push({
						dict,
						rev,
						entryId: l.entryId,
						ord: l.ord,
						seq: chunkIndex * SEQ_PER_CHUNK + i,
						pos: l.pos,
						tags: l.tags,
						glosses: l.glosses,
						xrefs: l.xrefs,
						rich: l.rich
					});
					const words = glossWords(l.glosses);
					const e = current === null ? undefined : entries.get(current);
					if (e !== undefined) e.glossWords = [...new Set([...e.glossWords, ...words])];
					else for (const w of words) carryWords.add(w);
				} else {
					links.push({ dict, rev, fromId: l.fromId, toId: l.toId, type: l.type });
				}
				break;
			}
			case 'stroke':
				refuse('a stroke line in a dictionary file');
		}
	});
	const tx = db.transaction([STORES.entries, STORES.senses, STORES.links], 'readwrite');
	const entryStore = tx.objectStore(STORES.entries);
	for (const e of entries.values()) entryStore.put(e);
	for (const s of senses) tx.objectStore(STORES.senses).put(s);
	for (const k of links) tx.objectStore(STORES.links).put(k);
	if (carry !== null && carryWords.size > 0) {
		const r = entryStore.get([dict, rev, carry]);
		r.onsuccess = () => {
			const stored = r.result as EntryRecord | undefined;
			if (stored !== undefined) {
				stored.glossWords = [...new Set([...stored.glossWords, ...carryWords])];
				entryStore.put(stored);
			}
		};
	}
	await done(tx);
	return entries.size;
}

/**
 * processChunk is one chunk from bytes to rows: it checks the SHA-256 the catalogue names (a mismatch writes
 * nothing), decompresses, decodes every line, then writes them in one transaction. Returns the entry (or character)
 * lines written. The install worker runs it; the page runs it where no Worker exists.
 */
export async function processChunk(
	db: IDBDatabase,
	target: Target,
	bytes: Uint8Array,
	sha256: string,
	chunkIndex: number
): Promise<number> {
	if ((await sha256Hex(bytes)) !== sha256) throw new Error('offline chunk: the checksum does not match');
	return writeLines(db, target, decodeChunk(await gunzip(bytes)), chunkIndex);
}
