// Search over the kept dictionaries (#455, docs/contracts/offline/search.json): the server's tiers
// (server/internal/lexicon/search.go) over the device database. In order: the exact written form; in an alphabetic
// language its other spellings (spellings.ts: haus for Haus, Strasse for Straße); in Russian, only when nothing was
// found, today's spellings of a word printed before the 1918 reform (pre1918.ts: хлѣбъ finds хлеб); in Korean (#209) the
// forms a Latin query's romanization is the key of and the forms an initial-consonant query stands for; the exact plain reading (the query
// normalised by the language pack, searchPlain.ts); in an alphabetic language the written forms the query begins (by
// rank, then the shortest form); a plain-reading prefix (bopomofo excluded), the two reading tiers each led by the
// readings that have the tones a Chinese query gives (`hao4` puts hào before hǎo); a bopomofo prefix of the query as
// typed, lower case; the glosses. Within a tier: usually-kana entries with a priority first, then priority, then
// entry id. An entry appears once, at its best tier.
//
// The gloss tier matches whole-word prefixes (owner ruling 4): the query must start a word of a gloss (`book` finds
// "bookstore", `ookstore` finds nothing), where the server matches any substring. The screen says offline results
// can differ. As on the server, the words found only by rude meanings (vulgar, derogatory: the sense display rule's
// marks, #789) come after the others of the gloss tier, each marked. A scheme or level filter needs the server's level lists: offline search answers null for it.

import type { SearchGloss, SearchHit } from '#lib/api/types.ts';
import { glossWords } from './chunks';
import type { DictionaryRecord, EntryRecord, OfflineDB } from './db';
import { baseOf, glossLanguageOf, keptDictionaries, recordsOf } from './entry';
import { searchPlain } from './searchPlain';
import { writtenPrefixes, writtenSpellings } from './spellings';
import { preReformSearchSpellings } from './pre1918';
import { currentSpellings, formFold, formKey, queryFold } from '#lib/languages/diacritics.ts';
import { hangulInitialQuery, hangulInitials, matchesInitialQuery, normalizeHangul } from '#lib/languages/hangul.ts';
import { folds } from '#lib/languages/profiles.ts';
import { glossRudeMark } from '#lib/entry/senseDisplay.ts';
import { strongerRude as stronger, type RudeMark } from '#lib/entry/glossLabels.ts';
import { matchTones, readingTones, readQueryTones } from '#lib/search/pinyinQuery.ts';

export interface OfflineSearchQuery {
	lang: string;
	text: string;
	kind?: string;
	scheme?: string;
	level?: string;
	limit?: number;
	/** The person's dictionary order (ids): among words a meaning finds equally well, an earlier dictionary's first. */
	dicts?: readonly number[];
}

/** One device hit: the entry id and why it matched ("written", "gloss" or a reading type); mark as the server's (#789). */
export interface OfflineHitId {
	id: number;
	source: string;
	mark?: RudeMark;
}

const DEFAULT_LIMIT = 50;
const MAX_LIMIT = 200;
/** The index hits one tier reads at most (a very short prefix of a large dictionary can pass it: ranks may then differ). */
const TIER_CAP = 2000;

type Reading = EntryRecord['readings'][number];

function rankCompare(a: EntryRecord, b: EntryRecord): number {
	const ak = a.uk && a.pri > 0 ? 1 : 0;
	const bk = b.uk && b.pri > 0 ? 1 : 0;
	return bk - ak || b.pri - a.pri || a.id - b.id;
}

function minType(types: string[]): string {
	return types.reduce((m, t) => (t < m ? t : m));
}

/** startsAtWord: lower-case text holds q at its start or right after a character that is no letter or digit. */
function startsAtWord(text: string, q: string): boolean {
	let from = 0;
	for (;;) {
		const at = text.indexOf(q, from);
		if (at < 0) return false;
		if (at === 0 || !/[\p{L}\p{N}]/u.test(text.slice(0, at).at(-1) ?? '')) return true;
		from = at + 1;
	}
}

/**
 * offlineSearchIds: the hits of a query over the kept dictionaries of its language, best first; null when the
 * query has a filter the device cannot answer (a scheme or level).
 */
export async function offlineSearchIds(db: OfflineDB, q: OfflineSearchQuery): Promise<OfflineHitId[] | null> {
	if (q.scheme || q.level) return null;
	const language = q.lang.toLowerCase();
	// Korean typed or pasted as conjoining jamo is the syllable blocks the forms store (#209).
	const text = folds(language, 'hangul') ? normalizeHangul(q.text.trim()) : q.text.trim();
	if (text === '') return [];
	const limit = Math.min(q.limit && q.limit > 0 ? q.limit : DEFAULT_LIMIT, MAX_LIMIT);
	const dicts = await keptDictionaries(db);
	const inScope = (e: EntryRecord) => dicts.get(e.dict)?.language === language && (!q.kind || e.kind === q.kind);

	const out: OfflineHitId[] = [];
	const seen = new Set<number>();
	const tier = (hits: { entry: EntryRecord; source: string }[]) => {
		const byId = new Map<number, { entry: EntryRecord; source: string }>();
		for (const h of hits) {
			if (!inScope(h.entry)) continue;
			const had = byId.get(h.entry.id);
			byId.set(h.entry.id, had === undefined ? h : { entry: had.entry, source: minType([had.source, h.source]) });
		}
		for (const h of [...byId.values()].sort((a, b) => rankCompare(a.entry, b.entry))) {
			if (out.length >= limit) return;
			if (seen.has(h.entry.id)) continue;
			seen.add(h.entry.id);
			out.push({ id: h.entry.id, source: h.source });
		}
	};
	const readingTier = (entries: EntryRecord[], match: (r: EntryRecord['readings'][number]) => boolean) =>
		tier(
			entries.flatMap((entry) => {
				const types = entry.readings.filter(match).map((r) => r.type);
				return types.length === 0 ? [] : [{ entry, source: minType(types) }];
			})
		);

	tier(
		(await db.entriesByForm(text))
			.filter((e) => e.forms.some((f) => f.text === text))
			.map((entry) => ({ entry, source: 'written' }))
	);
	// An alphabetic language's other spellings (haus for Haus, Strasse for Straße), after the form as typed.
	const spellings = writtenSpellings(language, text);
	if (spellings.length > 0 && out.length < limit) {
		const found = (await Promise.all(spellings.map((s) => db.entriesByForm(s)))).flat();
		tier(
			found
				.filter((e) => e.forms.some((f) => spellings.includes(f.text)))
				.map((entry) => ({ entry, source: 'written' }))
		);
	}
	// Portuguese (#735): the forms whose key is the query's (cafe finds café, acao ação: formFold), after the spellings;
	// then, only when nothing was found, the current spellings of a spelling from before 1990 (acção finds ação).
	const fold = queryFold(language, text);
	if (fold !== '' && out.length < limit) tier(await keyed(db, language, [fold]));
	// Korean (#209): a query of initial consonants finds the forms that begin with syllables of them (ㅅㄹ finds 사랑).
	if (out.length < limit) await initialTier(db, language, text, limit, out, seen, inScope);
	const current = currentSpellings(language, text);
	if (current.length > 0 && out.length === 0) {
		const keys = [...new Set(current.map((c) => formFold(language, c)).filter((k) => k !== ''))];
		if (keys.length > 0) tier(await keyed(db, language, keys));
		else {
			const found = (await Promise.all(current.map((c) => db.entriesByForm(c)))).flat();
			tier(
				found
					.filter((e) => e.forms.some((f) => current.includes(f.text)))
					.map((entry) => ({ entry, source: 'written' }))
			);
		}
	}
	// Russian: only when nothing was found, today's spellings of a word printed before the 1918 reform (хлѣбъ finds хлеб).
	const older = preReformSearchSpellings(language, text);
	if (older.length > 0 && out.length === 0) {
		const found = (await Promise.all(older.map((c) => db.entriesByForm(c)))).flat();
		tier(
			found
				.filter((e) => e.forms.some((f) => older.includes(f.text)))
				.map((entry) => ({ entry, source: 'written' }))
		);
	}
	// The written forms the query begins: after the exact readings, before the reading prefixes (the server's order).
	let prefixPending = writtenPrefixes(language, text).length > 0;
	const writtenPrefixTier = async () => {
		prefixPending = false;
		if (out.length < limit) await prefixTier(db, language, text, limit, out, seen, inScope);
	};
	const plain = searchPlain(language, text);
	if (plain !== '' && out.length < limit) {
		const exact = await db.entriesByPlain(plain);
		const isExact = (r: Reading) => r.plain === plain;
		const isPrefix = (r: Reading) => r.plain.startsWith(plain) && r.type !== 'bopomofo';
		const toned = toneMatch(language, text);
		// Every exact reading before the prefixes, the toned ones first in each (the server's order).
		if (toned !== null) readingTier(exact, (r) => isExact(r) && toned(r, false));
		if (out.length < limit) readingTier(exact, isExact);
		if (prefixPending) await writtenPrefixTier();
		if (out.length < limit) {
			const prefixed = await db.entriesByPlainPrefix(plain, TIER_CAP);
			if (toned !== null) readingTier(prefixed, (r) => isPrefix(r) && toned(r, true));
			if (out.length < limit) readingTier(prefixed, isPrefix);
		}
	}
	if (prefixPending) await writtenPrefixTier();
	const lower = text.toLowerCase();
	if (out.length < limit)
		readingTier(
			await db.entriesByPlainPrefix(lower, TIER_CAP),
			(r) => r.plain.startsWith(lower) && r.type === 'bopomofo'
		);
	if (out.length < limit) glossRanked(await glossTier(db, lower), limit, out, seen, inScope, q.dicts ?? []);
	return out;
}

/** keyed: the entries with a written form whose key (formKey) is one of keys, as written hits. */
async function keyed(
	db: OfflineDB,
	language: string,
	keys: readonly string[]
): Promise<{ entry: EntryRecord; source: string }[]> {
	const found = (await Promise.all(keys.map((k) => db.entriesByForm(k)))).flat();
	return found
		.filter((e) => e.forms.some((f) => keys.includes(formKey(language, f.text))))
		.map((entry) => ({ entry, source: 'written' }));
}

/**
 * prefixTier: the entries with a written form one of the query's prefixes begins (writtenPrefixes), by rank, then
 * the shortest such form, then id (the server's writtenPrefixTier); appended to out as the other tiers are. Each
 * prefix reads at most TIER_CAP index hits in key order before ranking, where the server ranks every match: a very
 * short prefix of a large dictionary can then rank differently, as in the plain-prefix tier.
 */
async function prefixTier(
	db: OfflineDB,
	language: string,
	text: string,
	limit: number,
	out: OfflineHitId[],
	seen: Set<number>,
	inScope: (e: EntryRecord) => boolean
): Promise<void> {
	const prefixes = writtenPrefixes(language, text);
	const shortest = new Map<number, { entry: EntryRecord; length: number }>();
	const scan = async (p: string, begins: (form: string) => boolean) => {
		for (const entry of await db.entriesByFormPrefix(p, TIER_CAP)) {
			if (!inScope(entry)) continue;
			for (const f of entry.forms) {
				if (!begins(f.text)) continue;
				const length = [...f.text].length;
				const had = shortest.get(entry.id);
				if (had === undefined || length < had.length) shortest.set(entry.id, { entry, length });
			}
		}
	};
	for (const p of prefixes) await scan(p, (form) => form.startsWith(p));
	// Portuguese (#735): the forms whose key the query's begins (caf finds café); Korean (#209): whose romanization
	// it begins (sar finds 사랑).
	const fold = queryFold(language, text);
	if (fold !== '') await scan(fold, (form) => formKey(language, form).startsWith(fold));
	const ranked = [...shortest.values()].sort((a, b) => {
		const ak = a.entry.uk && a.entry.pri > 0 ? 1 : 0;
		const bk = b.entry.uk && b.entry.pri > 0 ? 1 : 0;
		return bk - ak || b.entry.pri - a.entry.pri || a.length - b.length || a.entry.id - b.entry.id;
	});
	for (const { entry } of ranked) {
		if (out.length >= limit) return;
		if (seen.has(entry.id)) continue;
		seen.add(entry.id);
		out.push({ id: entry.id, source: 'written' });
	}
}

/**
 * initialTier: in Korean, the entries with a written form an initial-consonant query stands for (hangulInitialQuery:
 * ㅅㄹ finds 사랑 and 사람, 사ㄹ 사랑), read through the forms' initials kept in the form index (chunks.ts); the forms as
 * long as the query first, then by rank, then the shortest, then id (the server's initialTier). Like prefixTier it
 * ranks at most TIER_CAP index hits, so a lone consonant in a large dictionary may rank its longer words apart from
 * the server.
 */
async function initialTier(
	db: OfflineDB,
	language: string,
	text: string,
	limit: number,
	out: OfflineHitId[],
	seen: Set<number>,
	inScope: (e: EntryRecord) => boolean
): Promise<void> {
	if (!folds(language, 'hangul')) return;
	const q = hangulInitialQuery(text);
	if (q === null) return;
	// The form index keys each form by its initials: the initial each range begins with (a cluster typed as ㅄ is
	// already two ranges, ㅂ and ㅅ).
	const key = q.map((r) => hangulInitials(String.fromCodePoint(r.from))).join('');
	const shortest = new Map<number, { entry: EntryRecord; length: number }>();
	for (const entry of await db.entriesByFormPrefix(key, TIER_CAP)) {
		if (!inScope(entry)) continue;
		for (const f of entry.forms) {
			if (!matchesInitialQuery(q, f.text)) continue;
			const length = [...f.text].length;
			const had = shortest.get(entry.id);
			if (had === undefined || length < had.length) shortest.set(entry.id, { entry, length });
		}
	}
	const ranked = [...shortest.values()].sort((a, b) => {
		const al = a.length > q.length ? 1 : 0;
		const bl = b.length > q.length ? 1 : 0;
		const ak = a.entry.uk && a.entry.pri > 0 ? 1 : 0;
		const bk = b.entry.uk && b.entry.pri > 0 ? 1 : 0;
		return al - bl || bk - ak || b.entry.pri - a.entry.pri || a.length - b.length || a.entry.id - b.entry.id;
	});
	for (const { entry } of ranked) {
		if (out.length >= limit) return;
		if (seen.has(entry.id)) continue;
		seen.add(entry.id);
		out.push({ id: entry.id, source: 'written' });
	}
}

/**
 * toneMatch: for a Chinese query that gives tones (`ma3`, `wo3men`, `hào`), the test of a reading having them
 * (the server's lang.Zh ToneMatch); null for any other query, which ranks as before.
 */
function toneMatch(language: string, text: string): ((r: Reading, prefix: boolean) => boolean) | null {
	if (language !== 'zh') return null;
	const query = readQueryTones(text);
	if (query === null) return null;
	return (r, prefix) => {
		if (r.type !== 'pinyin') return false;
		const read = readingTones(r.value);
		return read !== null && matchTones(query, read, prefix);
	};
}

/**
 * glossRanked: the gloss tier's entries appended to out, by fit, then by the place in `order` (the person's dictionary
 * order) of the dictionary of their best fit, then by rank, those found only by rude meanings after all the others (the
 * server's rudeLast, #789), each with the strongest mark of its records; a plain match in any record makes the entry
 * plain.
 */
function glossRanked(
	found: readonly { entry: EntryRecord; mark: RudeMark | null; fit: number }[],
	limit: number,
	out: OfflineHitId[],
	seen: Set<number>,
	inScope: (e: EntryRecord) => boolean,
	order: readonly number[]
): void {
	const place = (dict: number) => {
		const i = order.indexOf(dict);
		return i < 0 ? order.length : i;
	};
	type Match = { entry: EntryRecord; plain: boolean; mark: RudeMark | null; fit: number; dict: number };
	const byId = new Map<number, Match>();
	for (const h of found) {
		if (!inScope(h.entry)) continue;
		const had: Match = byId.get(h.entry.id) ?? {
			entry: h.entry,
			plain: false,
			mark: null,
			fit: FIT_PARTIAL,
			dict: order.length
		};
		had.plain ||= h.mark === null;
		had.mark = stronger(had.mark, h.mark);
		if (h.mark === null) {
			const d = place(h.entry.dict);
			if (h.fit < had.fit || (h.fit === had.fit && d < had.dict)) {
				had.fit = h.fit;
				had.dict = d;
			}
		} else had.fit = Math.min(had.fit, h.fit);
		byId.set(h.entry.id, had);
	}
	const ranked = [...byId.values()].sort((a, b) => rankCompare(a.entry, b.entry));
	const plain = ranked.filter((r) => r.plain).sort((a, b) => a.fit - b.fit || a.dict - b.dict);
	for (const h of [...plain, ...ranked.filter((r) => !r.plain)]) {
		if (out.length >= limit) return;
		if (seen.has(h.entry.id)) continue;
		seen.add(h.entry.id);
		out.push(
			h.plain || h.mark === null
				? { id: h.entry.id, source: 'gloss' }
				: { id: h.entry.id, source: 'gloss', mark: h.mark }
		);
	}
}

/** How well a gloss fits the query (glossFit), best first, as the server's lexicon.glossFit. */
const FIT_WHOLE = 0;
const FIT_LABELLED = 1;
const FIT_WORD = 2;
const FIT_PARTIAL = 3;

/**
 * glossFit: whether one of a gloss's meanings, the parts between commas and semicolons, is the query (lowercased),
 * with or without a leading label in brackets, else whether the gloss holds the query as whole words. A whole meaning
 * ranks before a labelled one before whole words before a mere substring (hola, "hello, hi, hey", before ese,
 * "(Mexico, informal) hello", before sí, "hello? (used when answering a phone call)"; #207; for "eat", 먹다 before
 * 외식하다 "eat out" before 가열하다 "heat"; #209).
 */
export function glossFit(gloss: string, lower: string): number {
	let g = gloss.trim().toLowerCase();
	let fit = FIT_WHOLE;
	const label = /^\([^()]*\)/.exec(g);
	if (label) {
		g = g.slice(label[0].length);
		fit = FIT_LABELLED;
	}
	const want = lower.trim();
	if (g.split(/[,;]/).some((part) => part.trim() === want)) return fit;
	return holdsWord(g, want) ? FIT_WORD : FIT_PARTIAL;
}

const WORD_END = /[\p{L}\p{N}]$/u;
const WORD_START = /^[\p{L}\p{N}]/u;

/** holdsWord: whether g holds want with no letter or digit right before or after it. */
function holdsWord(g: string, want: string): boolean {
	if (want === '') return false;
	for (let i = g.indexOf(want); i >= 0; i = g.indexOf(want, i + 1)) {
		if (!WORD_END.test(g.slice(0, i)) && !WORD_START.test(g.slice(i + want.length))) return true;
	}
	return false;
}

/**
 * glossTier: the records with a gloss a word of which the query starts, each with the rude mark of its matching
 * glosses (glossRudeMark; null when one of them is plain, #789).
 */
async function glossTier(
	db: OfflineDB,
	lower: string
): Promise<{ entry: EntryRecord; mark: RudeMark | null; fit: number }[]> {
	const words = glossWords([lower]);
	if (words.length === 0) return [];
	// The longest word narrows best.
	const key = words.reduce((a, b) => (b.length > a.length ? b : a));
	const candidates = await db.entriesByGlossWord(key, TIER_CAP);
	const dicts = await keptDictionaries(db);
	const out: { entry: EntryRecord; mark: RudeMark | null; fit: number }[] = [];
	for (const entry of candidates) {
		let plain = false;
		let mark: RudeMark | null = null;
		let fit = FIT_PARTIAL;
		// The explicit words read a gloss in its own language (#799).
		const glossLanguage = glossLanguageOf(dicts.get(entry.dict));
		for (const sense of await db.sensesOf(entry.dict, entry.rev, entry.id))
			for (const gloss of sense.glosses) {
				if (!startsAtWord(gloss.toLowerCase(), lower)) continue;
				const m = glossRudeMark({ ...sense, glossLanguage }, gloss);
				if (m === null) {
					plain = true;
					fit = Math.min(fit, glossFit(gloss, lower));
				} else mark = stronger(mark, m);
			}
		if (plain) out.push({ entry, mark: null, fit });
		else if (mark !== null) out.push({ entry, mark, fit });
	}
	return out;
}

/** rudeGlossOf: the first rude gloss of senses a word of which the query starts; undefined without one. */
function rudeGlossOf(
	senses: readonly { tags: string[]; glosses: string[] }[],
	lower: string,
	glossLanguage: string | undefined
): string | undefined {
	for (const sense of senses)
		for (const gloss of sense.glosses)
			if (startsAtWord(gloss.toLowerCase(), lower) && glossRudeMark({ ...sense, glossLanguage }, gloss) !== null)
				return gloss;
	return undefined;
}

/** offlineSearch: the hits as GET /api/search answers them (no levels: those need the server); null as above. */
export async function offlineSearch(db: OfflineDB, q: OfflineSearchQuery): Promise<SearchHit[] | null> {
	const ids = await offlineSearchIds(db, q);
	if (ids === null) return null;
	const dicts: Map<number, DictionaryRecord> = await keptDictionaries(db);
	const lower = q.text.trim().toLowerCase();
	const hits: SearchHit[] = [];
	for (const { id, source, mark } of ids) {
		const records = (await recordsOf(db, id)).filter((r) => dicts.has(r.dict));
		if (records.length === 0) continue;
		const glosses: SearchGloss[] = [];
		let firstSense;
		for (const r of records) {
			const senses = await db.sensesOf(r.dict, r.rev, id);
			firstSense ??= senses[0];
			// A hit found only by rude meanings shows the one it was found by (the server's rudeGlosses, #789).
			const glossLanguage = glossLanguageOf(dicts.get(r.dict));
			const gloss = mark
				? (rudeGlossOf(senses, lower, glossLanguage) ?? senses.flatMap((s) => s.glosses)[0])
				: senses.flatMap((s) => s.glosses)[0];
			if (gloss !== undefined)
				glosses.push(
					glossLanguage === undefined
						? { dictionaryId: r.dict, gloss }
						: { dictionaryId: r.dict, gloss, glossLanguage }
				);
		}
		if (q.dicts && q.dicts.length > 0) {
			const order = q.dicts;
			const place = (g: SearchGloss) => {
				const i = order.indexOf(g.dictionaryId);
				return i < 0 ? order.length : i;
			};
			glosses.sort((a, b) => place(a) - place(b));
		}
		const radical =
			(await Promise.all(records.map((r) => db.linksFrom(r.dict, r.rev, id))))
				.flat()
				.filter((l) => l.type === 'radical')
				.map((l) => l.toId)
				.sort((a, b) => a - b)[0] ?? null;
		hits.push({
			...baseOf(records, dicts.get(records[0].dict)?.language ?? q.lang, firstSense, radical),
			source,
			...(mark ? { mark } : {}),
			glosses,
			levels: []
		});
	}
	return hits;
}
