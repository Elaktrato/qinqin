// Phrasebooks (docs/contracts/phrasebooks/README.md): useful sentences of the study language by situation. The two
// routes are read leniently: a phrase or situation the app cannot read is left out, never the whole phrasebook. The
// service worker keeps both answers (lib/pwa/sw/classify.ts), so a phrasebook opened once opens offline.

import { api } from '#lib/api/client.ts';

/** The situations in the order the app shows them (docs/contracts/phrasebooks/situations.json). */
export const SITUATIONS = [
	'essentials',
	'transport',
	'directions',
	'hotel',
	'eating',
	'diet',
	'shopping',
	'sightseeing',
	'smalltalk',
	'pharmacy',
	'doctor',
	'emergency',
	'phone',
	'problems'
] as const;

export type SituationId = (typeof SITUATIONS)[number];

/** A text per explanation language. */
export type Texts = Readonly<Record<string, string>>;

export interface Phrase {
	text: string;
	reading: string;
	translation: Texts;
	note: Texts | null;
	/** A phrase the learner hears (the waiter's question) rather than says. */
	hear: boolean;
}

export interface Situation {
	id: SituationId;
	tip: Texts | null;
	phrases: Phrase[];
}

/** A phrasebook as GET /api/phrasebooks lists it. */
export interface PhrasebookInfo {
	packId: string;
	name: string;
	language: string;
	license: string;
	attribution: string;
	hash: string;
	/** The pack's short word for the course card ('' for none). */
	mark: string;
	phrases: number;
}

export interface Phrasebook extends PhrasebookInfo {
	situations: Situation[];
}

const isRecord = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const str = (v: unknown): string => (typeof v === 'string' ? v : '');

export function isSituation(id: string): id is SituationId {
	return (SITUATIONS as readonly string[]).includes(id);
}

function texts(v: unknown): Texts | null {
	if (!isRecord(v)) return null;
	const out: Record<string, string> = {};
	for (const [k, x] of Object.entries(v)) if (typeof x === 'string' && x.trim() !== '') out[k] = x;
	return Object.keys(out).length > 0 ? out : null;
}

function parsePhrase(v: unknown): Phrase | null {
	if (!isRecord(v)) return null;
	const text = str(v.text).trim();
	const translation = texts(v.translation);
	if (text === '' || translation === null) return null;
	return { text, reading: str(v.reading), translation, note: texts(v.note), hear: v.hear === true };
}

function parseSituation(v: unknown): Situation | null {
	if (!isRecord(v) || !isSituation(str(v.id))) return null;
	const phrases = Array.isArray(v.phrases) ? v.phrases.map(parsePhrase).filter((p): p is Phrase => p !== null) : [];
	if (phrases.length === 0) return null;
	return { id: str(v.id) as SituationId, tip: texts(v.tip), phrases };
}

/** parseInfo reads one listed phrasebook; null when it has no id or no phrases (a file the server cannot read). */
export function parseInfo(v: unknown): PhrasebookInfo | null {
	if (!isRecord(v) || str(v.packId) === '') return null;
	const phrases = typeof v.phrases === 'number' && Number.isInteger(v.phrases) ? v.phrases : 0;
	if (phrases <= 0) return null;
	return {
		packId: str(v.packId),
		name: str(v.name),
		language: str(v.language),
		license: str(v.license),
		attribution: str(v.attribution),
		hash: str(v.hash),
		mark: str(v.mark),
		phrases
	};
}

/** parsePhrasebook reads GET /api/phrasebooks/{id}: known situations in the app's order, each once. */
export function parsePhrasebook(v: unknown): Phrasebook | null {
	const info = isRecord(v) ? parseInfo(v) : null;
	if (info === null || !isRecord(v)) return null;
	const byId = new Map<SituationId, Situation>();
	for (const raw of Array.isArray(v.situations) ? v.situations : []) {
		const s = parseSituation(raw);
		if (s !== null && !byId.has(s.id)) byId.set(s.id, s);
	}
	const situations = SITUATIONS.flatMap((id) => byId.get(id) ?? []);
	return situations.length > 0 ? { ...info, situations } : null;
}

/** GET /api/phrasebooks?language=: the installed phrasebooks of the language, readable ones only. */
export async function listPhrasebooks(language: string): Promise<PhrasebookInfo[]> {
	const v = await api<{ packs?: unknown }, 'GET /api/phrasebooks'>(
		`/api/phrasebooks?language=${encodeURIComponent(language)}`
	);
	return Array.isArray(v?.packs) ? v.packs.map(parseInfo).filter((p): p is PhrasebookInfo => p !== null) : [];
}

/** GET /api/phrasebooks/{id}: the whole phrasebook; null when it is not readable. */
export async function getPhrasebook(id: string): Promise<Phrasebook | null> {
	return parsePhrasebook(
		await api<unknown, 'GET /api/phrasebooks/{id}'>(`/api/phrasebooks/${encodeURIComponent(id)}`)
	);
}

/** The base language of an interface language tag: zh-Hans → zh. */
const base = (tag: string): string => tag.split('-')[0].toLowerCase();

/**
 * textIn picks the text for the interface language: its own, else one of the same base language, else English,
 * else the first there is.
 */
export function textIn(t: Texts, language: string): string {
	if (t[language]) return t[language];
	const same = Object.keys(t).find((k) => base(k) === base(language));
	if (same) return t[same];
	return t.en ?? Object.values(t)[0] ?? '';
}

/**
 * translationIn is a phrase's translation for the interface language, or '' where it is the phrase itself (an English
 * phrasebook read in English gives each phrase as its own English translation).
 */
export function translationIn(p: Phrase, language: string): string {
	const tr = textIn(p.translation, language);
	return tr === p.text ? '' : tr;
}

/** sayAndHear splits a situation's phrases into those the learner says and those it hears, in order. */
export function sayAndHear(s: Situation): { say: Phrase[]; hear: Phrase[] } {
	return { say: s.phrases.filter((p) => !p.hear), hear: s.phrases.filter((p) => p.hear) };
}

/** fold makes a text comparable for search: lower case, without accents or stress marks. */
function fold(s: string): string {
	return s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
}

/**
 * searchPhrases finds phrases whose text, reading or translation (in the interface language or English) holds the
 * query, across all situations, in situation order; an empty query finds nothing.
 */
export function searchPhrases(
	book: Pick<Phrasebook, 'situations'>,
	query: string,
	language: string
): { situation: SituationId; phrase: Phrase }[] {
	const q = fold(query.trim());
	if (q === '') return [];
	const out: { situation: SituationId; phrase: Phrase }[] = [];
	for (const s of book.situations) {
		for (const p of s.phrases) {
			const hay = [p.text, p.reading, textIn(p.translation, language), p.translation.en ?? ''].map(fold);
			if (hay.some((h) => h.includes(q))) out.push({ situation: s.id, phrase: p });
		}
	}
	return out;
}
