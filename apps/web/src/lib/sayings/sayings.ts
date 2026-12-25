// Sayings and idioms (docs/contracts/sayings/answer.json): GET /api/sayings, a study language's chengyu, yojijukugo,
// proverbs and idioms, and GET /api/entries/{id}/sayings, those that use an entry's word. The decode is lenient:
// unknown keys are ignored, a saying without its text, kind or a meaning is dropped, and anything malformed is no
// saying.
import type { MessageKey } from '#lib/i18n/index.ts';

/** The kinds of saying, in the order the page offers them. */
export const SAYING_KINDS = ['chengyu', 'yojijukugo', 'proverb', 'idiom'] as const;
export type SayingKind = (typeof SAYING_KINDS)[number];

/** One character of a chengyu or yojijukugo with its entry and first meaning. */
export interface SayingChar {
	char: string;
	entryId: number | null;
	gloss: string;
}

export interface SayingExample {
	text: string;
	translation: string;
}

export interface Saying {
	id: string;
	text: string;
	variants: string[];
	reading: string;
	kind: SayingKind;
	literal: string;
	meanings: string[];
	examples: SayingExample[];
	origin: string;
	rude: boolean;
	entryId: number | null;
	characters: SayingChar[];
	/** The pack's name and licence, for the credit line. */
	source: string;
	license: string;
}

/** A page of the list: the sayings, how many match in all, and how many each kind has. */
export interface SayingsPage {
	total: number;
	kinds: { kind: SayingKind; count: number }[];
	sayings: Saying[];
}

const record = (v: unknown): Record<string, unknown> | null =>
	typeof v === 'object' && v !== null && !Array.isArray(v) ? (v as Record<string, unknown>) : null;

const text = (v: unknown): v is string => typeof v === 'string' && v.trim() !== '';
const str = (v: unknown): string => (typeof v === 'string' ? v : '');
const strings = (v: unknown): string[] => (Array.isArray(v) ? v.filter(text) : []);
const id = (v: unknown): number | null => (typeof v === 'number' && Number.isInteger(v) && v > 0 ? v : null);
const isKind = (v: unknown): v is SayingKind => SAYING_KINDS.includes(v as SayingKind);

function decodeSaying(raw: unknown): Saying | null {
	const r = record(raw);
	if (r === null || !text(r.text) || !isKind(r.kind)) return null;
	const meanings = strings(r.meanings);
	if (meanings.length === 0) return null;
	const examples = (Array.isArray(r.examples) ? r.examples : []).flatMap((x) => {
		const e = record(x);
		return e !== null && text(e.text) ? [{ text: e.text, translation: str(e.translation) }] : [];
	});
	const characters = (Array.isArray(r.characters) ? r.characters : []).flatMap((x) => {
		const c = record(x);
		return c !== null && text(c.char) ? [{ char: c.char, entryId: id(c.entryId), gloss: str(c.gloss) }] : [];
	});
	const source = record(r.source);
	return {
		id: text(r.id) ? r.id : r.text,
		text: r.text,
		variants: strings(r.variants),
		reading: str(r.reading),
		kind: r.kind,
		literal: str(r.literal),
		meanings,
		examples,
		origin: str(r.origin),
		rude: r.rude === true,
		entryId: id(r.entryId),
		characters,
		source: text(source?.name) ? source.name : text(source?.packId) ? source.packId : '',
		license: text(source?.license) ? source.license : ''
	};
}

function decodeList(v: unknown): Saying[] {
	return Array.isArray(v) ? v.map(decodeSaying).filter((s): s is Saying => s !== null) : [];
}

/** decodeSayingsPage is a list answer; an empty page for a malformed one. */
export function decodeSayingsPage(raw: unknown): SayingsPage {
	const r = record(raw);
	const sayings = decodeList(r?.sayings);
	const kinds = (Array.isArray(r?.kinds) ? r.kinds : []).flatMap((x) => {
		const k = record(x);
		return k !== null && isKind(k.kind) && typeof k.count === 'number' && k.count > 0
			? [{ kind: k.kind, count: k.count }]
			: [];
	});
	const total =
		typeof r?.total === 'number' && Number.isInteger(r.total) ? Math.max(r.total, sayings.length) : sayings.length;
	return { total, kinds, sayings };
}

/** decodeEntrySayings is an entry's sayings, in the answer's order; [] for none or a malformed answer. */
export function decodeEntrySayings(raw: unknown): Saying[] {
	return decodeList(record(raw)?.sayings);
}

/** The catalogue key naming each kind. */
export const KIND_LABELS: Readonly<Record<SayingKind, MessageKey>> = {
	chengyu: 'search.sayings.kind.chengyu',
	yojijukugo: 'search.sayings.kind.yojijukugo',
	proverb: 'search.sayings.kind.proverb',
	idiom: 'search.sayings.kind.idiom'
};

/** MAX_QUERY is the longest search the server takes, in characters (longer is a 400). */
export const MAX_QUERY = 100;

/** clipQuery is a search as sent: trimmed and clipped to MAX_QUERY characters (a link's ?q= can be longer). */
export function clipQuery(s: string): string {
	return [...s.trim()].slice(0, MAX_QUERY).join('');
}

/** PAGE_SIZE is how many sayings the page loads at a time. */
export const PAGE_SIZE = 30;

/** ENTRY_SAYINGS_FIRST is how many sayings an entry page shows before "Show more". */
export const ENTRY_SAYINGS_FIRST = 3;

/** sayingsHref is the Sayings page, with a search when given. */
export function sayingsHref(q = ''): string {
	return q === '' ? '/sayings' : `/sayings?q=${encodeURIComponent(q)}`;
}
