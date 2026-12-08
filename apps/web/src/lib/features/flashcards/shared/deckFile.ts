// The deck file of a shared deck (#142, docs/contracts/shared-decks/deck-file.json): the same reader as the
// server's (shareddecks.ParseFile), used to refuse a wrong file before it is sent.

export const DECK_FORMAT = 'qinqin-deck';
export const LIMITS = {
	maxWords: 2000,
	name: 100,
	description: 2000,
	level: 40,
	author: 100,
	written: 100,
	reading: 100,
	fileBytes: 1048576
} as const;
export const LICENCES = ['CC-BY-4.0', 'CC-BY-SA-4.0', 'CC0-1.0'] as const;
export const CARD_TYPES = ['reverse', 'cloze', 'listening', 'dictation', 'speaking'] as const;

export interface DeckWord {
	written: string;
	reading: string;
}

export interface DeckFile {
	format: typeof DECK_FORMAT;
	formatVersion: 1;
	sourceId: string;
	version: number;
	name: string;
	description: string;
	language: string;
	level: string;
	licence: string;
	author: string;
	cardTypes: string[];
	words: DeckWord[];
}

const SOURCE_ID = /^[0-9a-f]{32}$/;
const LANGUAGE = /^[a-z]{2,3}(-[a-z0-9]{1,8})*$/;

/** cleanText trims a text and checks it: null when it is too long, required and empty, or holds a control character. */
export function cleanText(value: unknown, max: number, required: boolean, multiline = false): string | null {
	if (value === undefined || value === null) value = '';
	if (typeof value !== 'string') return null;
	const s = value.trim();
	if ((required && s === '') || [...s].length > max) return null;
	for (const ch of s) {
		const c = ch.codePointAt(0) ?? 0;
		const control = c < 0x20 || (c >= 0x7f && c <= 0x9f);
		if (control && !(multiline && ch === '\n')) return null;
	}
	return s;
}

function positiveInt(v: unknown): number | null {
	return typeof v === 'number' && Number.isInteger(v) && v >= 1 && v <= 2 ** 31 - 1 ? v : null;
}

/** cleanCardTypes keeps the known opt-in kinds once, in kind order. */
export function cleanCardTypes(kinds: readonly unknown[]): string[] {
	return CARD_TYPES.filter((k) => kinds.includes(k));
}

/** parseDeckFile reads a deck file (parsed JSON); null when it breaks a rule. */
export function parseDeckFile(raw: unknown): DeckFile | null {
	if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return null;
	const o = raw as Record<string, unknown>;
	if (o.format !== DECK_FORMAT || o.formatVersion !== 1) return null;
	if (typeof o.sourceId !== 'string' || !SOURCE_ID.test(o.sourceId)) return null;
	const version = positiveInt(o.version);
	if (version === null) return null;
	let cardTypes: string[] = [];
	if (o.cardTypes !== undefined && o.cardTypes !== null) {
		if (!Array.isArray(o.cardTypes) || o.cardTypes.some((k) => typeof k !== 'string')) return null;
		cardTypes = cleanCardTypes(o.cardTypes);
	}
	if (typeof o.language !== 'string' || !LANGUAGE.test(o.language)) return null;
	if (typeof o.licence !== 'string' || !(LICENCES as readonly string[]).includes(o.licence)) return null;
	const name = cleanText(o.name, LIMITS.name, true);
	const description = cleanText(o.description, LIMITS.description, false, true);
	const level = cleanText(o.level, LIMITS.level, false);
	const author = cleanText(o.author, LIMITS.author, true);
	if (name === null || description === null || level === null || author === null) return null;
	if (!Array.isArray(o.words) || o.words.length === 0 || o.words.length > LIMITS.maxWords) return null;
	const words: DeckWord[] = [];
	const seen = new Set<string>();
	for (const w of o.words) {
		if (typeof w !== 'object' || w === null) return null;
		const x = w as Record<string, unknown>;
		if (typeof x.written !== 'string') return null;
		const written = cleanText(x.written, LIMITS.written, true);
		const reading = cleanText(x.reading, LIMITS.reading, false);
		if (written === null || reading === null) return null;
		const key = `${written}\u0000${reading}`;
		if (seen.has(key)) continue;
		seen.add(key);
		words.push({ written, reading });
	}
	return {
		format: DECK_FORMAT,
		formatVersion: 1,
		sourceId: o.sourceId,
		version,
		name,
		description,
		language: o.language,
		level,
		licence: o.licence,
		author,
		cardTypes,
		words
	};
}

/** deckFileName is the name a downloaded deck file is saved as. */
export function deckFileName(sourceId: string): string {
	return `qinqin-deck-${sourceId}.qinqin-deck.json`;
}
