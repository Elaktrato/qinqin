// The Anki import (#60, docs/contracts/anki-import/): the browser sends the same file to the preview and to the
// import; nothing of it is kept on the server between them. Both answers are decoded strictly.
import { api } from './client';

/** The intake's cap of the anki rule (docs/contracts/uploads/intake.json). */
export const ANKI_MAX_BYTES = 128 * 1024 * 1024;

export interface AnkiMapping {
	written: number;
	/** -1: no reading field. */
	reading: number;
}

export interface AnkiNoteType {
	id: string;
	name: string;
	cloze: boolean;
	fields: string[];
	mapping: AnkiMapping;
	notes: number;
	samples: string[][];
}

export interface AnkiCounts {
	notes: number;
	cards: number;
	matched: number;
	unmatched: number;
	reviews: number;
	withoutHistory: number;
	otherCards: number;
	media: number;
}

export interface AnkiPreview {
	format: 'apkg' | 'csv';
	noteTypes: AnkiNoteType[];
	decks: { name: string; cards: number }[];
	counts: AnkiCounts;
	unmatched: { written: string; reading: string }[];
}

export interface AnkiResult {
	decksCreated: number;
	cardsCreated: number;
	cardsJoined: number;
	cardsAlready: number;
	cardsUnreadable: number;
	reviewsAdded: number;
	reviewsKnown: number;
	unmatched: number;
	otherCards: number;
	withoutHistory: number;
	media: number;
}

/** What the learner chose: the field mapping per note type and the deck (`anki`: keep Anki's decks). */
export interface AnkiChoice {
	workspaceId: number;
	mappings: Record<string, AnkiMapping>;
	deck: string;
}

const COUNTS = ['notes', 'cards', 'matched', 'unmatched', 'reviews', 'withoutHistory', 'otherCards', 'media'] as const;
const RESULT = [
	'decksCreated',
	'cardsCreated',
	'cardsJoined',
	'cardsAlready',
	'cardsUnreadable',
	'reviewsAdded',
	'reviewsKnown',
	'unmatched',
	'otherCards',
	'withoutHistory',
	'media'
] as const;

function isObj(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}

function isCount(v: unknown): v is number {
	return typeof v === 'number' && Number.isInteger(v) && v >= 0;
}

function isStrings(v: unknown): v is string[] {
	return Array.isArray(v) && v.every((s) => typeof s === 'string');
}

function counts<K extends string>(v: unknown, keys: readonly K[]): Record<K, number> | null {
	if (!isObj(v)) return null;
	const out = {} as Record<K, number>;
	for (const k of keys) {
		const n = v[k];
		if (!isCount(n)) return null;
		out[k] = n;
	}
	return out;
}

function noteType(v: unknown): AnkiNoteType | null {
	if (!isObj(v) || typeof v.id !== 'string' || typeof v.name !== 'string' || typeof v.cloze !== 'boolean')
		return null;
	if (!isStrings(v.fields) || !isCount(v.notes) || !Array.isArray(v.samples) || !v.samples.every(isStrings))
		return null;
	const m = v.mapping;
	if (!isObj(m) || !Number.isInteger(m.written) || !Number.isInteger(m.reading)) return null;
	const written = m.written as number;
	const reading = m.reading as number;
	if (written < 0 || written >= v.fields.length || reading < -1 || reading >= v.fields.length) return null;
	return {
		id: v.id,
		name: v.name,
		cloze: v.cloze,
		fields: v.fields,
		mapping: { written, reading },
		notes: v.notes,
		samples: v.samples
	};
}

/** decodeAnkiPreview: the preview answer, or null when it breaks the contract. */
export function decodeAnkiPreview(v: unknown): AnkiPreview | null {
	if (!isObj(v) || (v.format !== 'apkg' && v.format !== 'csv')) return null;
	if (!Array.isArray(v.noteTypes) || !Array.isArray(v.decks) || !Array.isArray(v.unmatched)) return null;
	const noteTypes = v.noteTypes.map(noteType);
	if (noteTypes.some((n) => n === null)) return null;
	const decks: { name: string; cards: number }[] = [];
	for (const d of v.decks) {
		if (!isObj(d) || typeof d.name !== 'string' || !isCount(d.cards)) return null;
		decks.push({ name: d.name, cards: d.cards });
	}
	const unmatched: { written: string; reading: string }[] = [];
	for (const u of v.unmatched) {
		if (!isObj(u) || typeof u.written !== 'string' || typeof u.reading !== 'string') return null;
		unmatched.push({ written: u.written, reading: u.reading });
	}
	const c = counts(v.counts, COUNTS);
	if (c === null) return null;
	return { format: v.format, noteTypes: noteTypes as AnkiNoteType[], decks, counts: c, unmatched };
}

/** decodeAnkiResult: the import's answer, or null when it breaks the contract. */
export function decodeAnkiResult(v: unknown): AnkiResult | null {
	return counts(v, RESULT);
}

function form(file: File, choice: AnkiChoice): FormData {
	const f = new FormData();
	f.set('workspace', String(choice.workspaceId));
	f.set('mapping', JSON.stringify(choice.mappings));
	f.set('deck', choice.deck);
	f.set('file', file, file.name);
	return f;
}

/** A server answer this version cannot read. */
export class AnkiAnswerError extends Error {
	constructor() {
		super('anki import: the answer breaks the contract');
		this.name = 'AnkiAnswerError';
	}
}

/** previewAnkiImport reads the file on the server: note types, decks, counts; nothing is stored. */
export async function previewAnkiImport(file: File, choice: AnkiChoice): Promise<AnkiPreview> {
	const out = decodeAnkiPreview(
		await api<unknown>('/api/import/anki/preview', { method: 'POST', body: form(file, choice) })
	);
	if (out === null) throw new AnkiAnswerError();
	return out;
}

/** runAnkiImport imports the file with the learner's choice. */
export async function runAnkiImport(file: File, choice: AnkiChoice): Promise<AnkiResult> {
	const out = decodeAnkiResult(await api<unknown>('/api/import/anki', { method: 'POST', body: form(file, choice) }));
	if (out === null) throw new AnkiAnswerError();
	return out;
}
