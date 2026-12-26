// The Reader popup's offline match (#455, owner ruling: a longest match from the tapped offset over the device's
// forms): the server's lookup (server/internal/lookup: lookup.go, rank.go) over the kept dictionaries. Every prefix
// of the window (and, with the language's lemmatizer table, every class-checked deinflection of it and the stem of a
// compound) is looked up by written form and, for text in the table's reading script, by plain reading; each entry
// keeps its best match, and the entries are ordered by the server's sort chain. What the device does not have is
// left out: frequency packs (every rank is 0, as on a server without one) and levels. The signed-in person's
// corrections overlay is applied to the readings and senses shown, as the server's lookup route does.
// Contract: docs/contracts/offline/longest-match.json.

import type { LookupResult, OfflineMarked } from '#lib/api/types.ts';
import { displayForm } from '#lib/entry/displayForm.ts';
import { overlayItemsOf, storedOverlay } from './corrections';
import type { DictionaryRecord, EntryRecord, OfflineDB, SenseRecord } from './db';
import { glossLanguageOf, keptDictionaries, layerOverlay } from './entry';
import { inScript, MAX_WORK, Work, type Hints, type LemmaTable } from './lemma';
import { normalizeReading } from './searchPlain';
import { folds, profileOf } from '#lib/languages/profiles.ts';

/** The server's lookup bounds (lookup.MaxWindowRunes, MaxEntries, MaxWindowWork, MaxCompoundWork, MaxProbes). */
export const MAX_WINDOW_RUNES = 12;
export const MAX_ENTRIES = 30;
export const MAX_WINDOW_WORK = 8192;
export const MAX_COMPOUND_WORK = 4096;
export const MAX_PROBES = 128;

/** A lookup result answered from the device. */
export type OfflineLookupResult = OfflineMarked<LookupResult>;

interface Probe {
	term: string;
	form: string;
	length: number;
	reasons: string[] | null;
	class: string;
	compound: boolean;
}

/** An entry as the lookup reads it: the entry line and its senses in every kept dictionary of the language. */
interface LoadedEntry {
	record: EntryRecord;
	senses: SenseRecord[];
}

interface Match {
	entry: LoadedEntry;
	probe: Probe;
	/** Index of the reading that matched, -1 for a form match. */
	reading: number;
}

interface Candidate {
	matchedLen: number;
	yields: boolean;
	expressionSense: boolean;
	weakKana: boolean;
	primary: boolean;
	chainLen: number;
	exactCount: number;
	dictOrder: number;
	ukPri: boolean;
	pri: number;
	headword: string;
	entryID: number;
	at: number;
}

/** wordStart: a letter, except a Latin letter in Chinese or Japanese text. */
function wordStart(language: string, ch: string): boolean {
	if (!/\p{L}/u.test(ch)) return false;
	return !((language === 'zh' || language === 'ja') && /\p{Script=Latin}/u.test(ch));
}

/** buildProbes: the probes of every prefix of the window, shortest first, within the window's budgets (lookup.go). */
function buildProbes(rules: LemmaTable | null, window: string[], elision = false): Probe[] {
	const probes: Probe[] = [];
	let work = 0;
	const deinflectMax = MAX_WINDOW_WORK;
	const compoundWork = new Work(MAX_COMPOUND_WORK);
	const seenCompound = new Set<string>();
	const add = (p: Probe): boolean => {
		if (probes.length >= MAX_PROBES) return false;
		probes.push(p);
		return true;
	};
	for (let n = 1; n <= window.length; n++) {
		// With elision (Italian, French, English) a typographic apostrophe is looked up as the dictionaries write it (l’ as l', words.go).
		const joined = window.slice(0, n).join('');
		const prefix = elision ? joined.replaceAll('\u2019', "'") : joined;
		if (!add({ term: prefix, form: prefix, length: n, reasons: null, class: '', compound: false })) break;
		if (rules === null || work >= deinflectMax) continue;
		const { candidates, work: spent } = rules.deinflectBudget(prefix, Math.min(MAX_WORK, deinflectMax - work));
		work += spent;
		for (const d of candidates) {
			const p: Probe = {
				term: d.form,
				form: d.form,
				length: n,
				reasons: d.reasons,
				class: d.class,
				compound: false
			};
			if (!add(p)) return probes;
			for (const c of rules.compounds) {
				if (!d.form.endsWith(c.suffix)) continue;
				const stem = d.form.slice(0, d.form.length - c.suffix.length);
				const key = `${stem}\u0000${c.class}\u0000${n}`;
				if (d.class !== c.class || seenCompound.has(key) || !rules.stemOK(c, stem, compoundWork)) continue;
				seenCompound.add(key);
				if (!add({ ...p, term: stem, compound: true })) return probes;
			}
		}
	}
	return probes;
}

function readingPlain(language: string, hints: Hints | undefined, text: string): string | null {
	if (!hints?.readingScript || !inScript(hints.readingScript, text)) return null;
	return normalizeReading(language, hints.readingType ?? '', text);
}

function hasClass(rules: LemmaTable | null, e: LoadedEntry, cls: string): boolean {
	if (cls === '') return true;
	return rules !== null && e.senses.some((s) => rules.classMatches(cls, s.pos));
}

function weakReading(m: Match): boolean {
	const e = m.entry.record;
	return m.reading >= 0 && (e.readings[m.reading].value !== m.probe.term || (e.forms.length > 0 && !e.uk));
}

const tagged = (s: SenseRecord, tags: readonly string[]) => s.pos.some((p) => tags.includes(p));

function headwordOf(e: LoadedEntry): string {
	return displayForm({
		forms: e.record.forms,
		readings: e.record.readings,
		senses: e.senses.slice(0, 1).map((s) => ({ tags: s.tags }))
	});
}

/** displayTerm: Japanese shows the written form that matched (unless search-only); otherwise the display form. */
function displayTerm(language: string, m: Match): string {
	if (
		language === 'ja' &&
		m.reading < 0 &&
		!m.entry.record.forms.some((f) => f.text === m.probe.term && f.flags.includes('sK'))
	)
		return m.probe.term;
	return headwordOf(m.entry);
}

function rankKeys(language: string, hints: Hints | undefined, m: Match): Candidate {
	const e = m.entry.record;
	const term = m.probe.term;
	const plain = readingPlain(language, hints, term);
	const readingIs = (r: { value: string; plain: string }) =>
		r.value === term || (plain !== null && plain !== '' && r.plain === plain);
	const c: Candidate = {
		matchedLen: m.probe.length,
		yields: false,
		expressionSense: false,
		weakKana: weakReading(m),
		primary: false,
		chainLen: m.probe.reasons?.length ?? 0,
		exactCount: 0,
		dictOrder: Number.MAX_SAFE_INTEGER,
		ukPri: e.uk && e.pri > 0,
		pri: e.pri,
		headword: displayTerm(language, m),
		entryID: e.id,
		at: 0
	};
	c.primary =
		(e.readings.length > 0 && readingIs(e.readings[0])) ||
		(e.forms.length > 0 && e.forms[0].text === term) ||
		e.forms.some((f) => f.text === term && f.flags.includes('trad'));
	for (const f of e.forms) if (f.text === term) c.exactCount++;
	const counted: string[] = [];
	for (const r of e.readings) {
		if (readingIs(r) && !counted.includes(r.plain)) {
			counted.push(r.plain);
			c.exactCount++;
		}
	}
	for (const s of m.entry.senses) c.dictOrder = Math.min(c.dictOrder, s.dict);
	return c;
}

const cmp = (a: number, b: number) => (a < b ? -1 : a > b ? 1 : 0);
const trueFirst = (a: boolean, b: boolean) => (a === b ? 0 : a ? -1 : 1);
// Go's strings.Compare: byte order of UTF-8, which is code-point order.
function compareStrings(a: string, b: string): number {
	const x = [...a].map((ch) => ch.codePointAt(0)!);
	const y = [...b].map((ch) => ch.codePointAt(0)!);
	for (let i = 0; i < Math.min(x.length, y.length); i++) if (x[i] !== y[i]) return cmp(x[i], y[i]);
	return cmp(x.length, y.length);
}

/** compareCandidates: the server's sort chain (rank.go) without the frequency key, which is 0 for every entry here. */
function compareCandidates(a: Candidate, b: Candidate): number {
	return (
		cmp(b.matchedLen, a.matchedLen) ||
		trueFirst(b.yields, a.yields) ||
		trueFirst(a.primary, b.primary) ||
		trueFirst(b.weakKana, a.weakKana) ||
		cmp(a.chainLen, b.chainLen) ||
		cmp(b.exactCount, a.exactCount) ||
		cmp(a.dictOrder, b.dictOrder) ||
		trueFirst(a.ukPri, b.ukPri) ||
		cmp(b.pri, a.pri) ||
		compareStrings(a.headword, b.headword) ||
		cmp(a.entryID, b.entryID)
	);
}

function markYields(cs: Candidate[], expression: boolean[]): void {
	for (let i = 0; i < cs.length; i++) {
		const c = cs[i];
		if (!expression[i] || c.chainLen !== 0) continue;
		c.yields = cs.some(
			(d) => d.matchedLen === c.matchedLen && d.chainLen > 0 && !d.expressionSense && d.pri > 0 && d.pri >= c.pri
		);
	}
}

/** The entries of the kept dictionaries of a language found by an index read, merged by id, ordered by id. */
async function load(
	db: OfflineDB,
	dicts: Map<number, DictionaryRecord>,
	language: string,
	records: EntryRecord[],
	kind?: string
): Promise<LoadedEntry[]> {
	const byId = new Map<number, EntryRecord[]>();
	for (const r of records) {
		if (dicts.get(r.dict)?.language !== language || (kind !== undefined && r.kind !== kind)) continue;
		const list = byId.get(r.id);
		if (list) list.push(r);
		else byId.set(r.id, [r]);
	}
	const out: LoadedEntry[] = [];
	for (const id of [...byId.keys()].sort((a, b) => a - b)) {
		const rs = byId.get(id)!.sort((a, b) => a.dict - b.dict);
		const senses: SenseRecord[] = [];
		for (const r of rs) senses.push(...(await db.sensesOf(r.dict, r.rev, r.id)));
		out.push({ record: rs[0], senses });
	}
	return out;
}

export interface OfflineLookupQuery {
	lang: string;
	text: string;
	offset: number;
	kinds?: readonly string[];
	/** The language's lemmatizer table (the kept lemma-rules package); null: surface forms only. */
	rules: LemmaTable | null;
	/** The signed-in person, whose corrections overlay is shown; null: none. */
	userId: number | null;
}

/**
 * offlineLookup: the results for the text at the code-point offset from the kept dictionaries of the language, best
 * first, at most MAX_ENTRIES, start and end as offsets into `text`; [] when nothing starts there.
 */
export async function offlineLookup(db: OfflineDB, q: OfflineLookupQuery): Promise<OfflineLookupResult[]> {
	const language = q.lang.toLowerCase();
	const runes = [...q.text];
	if (q.offset < 0 || q.offset >= runes.length || !wordStart(language, runes[q.offset])) return [];
	const window = runes.slice(q.offset, q.offset + MAX_WINDOW_RUNES);
	const rules = q.rules;
	const hints = rules?.hints;
	const probes = buildProbes(rules, window, profileOf(language).elision);
	const dicts = await keptDictionaries(db);
	const kinds = q.kinds ?? [];
	const exactForms = folds(language, 'hangul');

	const byForm = new Map<string, LoadedEntry[]>();
	const byReading = new Map<string, LoadedEntry[]>();
	const readingsWanted = kinds.length === 0 || kinds.includes('word');
	for (const p of probes) {
		if (!byForm.has(p.term)) {
			let hits = await db.entriesByForm(p.term);
			// Korean forms are also indexed by their search keys (initials ㅅㄹ, romanization saram; chunks.ts): a
			// lookup reads the text as written, as the server's does, so only a form spelled as the probe counts.
			if (exactForms) hits = hits.filter((r) => r.forms.some((f) => f.text === p.term));
			byForm.set(p.term, await load(db, dicts, language, hits));
		}
		const pl = readingPlain(language, hints, p.term);
		// Reading hits are words only: a character entry is found by its character.
		if (pl !== null && readingsWanted && !byReading.has(pl))
			byReading.set(pl, await load(db, dicts, language, await db.entriesByPlain(pl), 'word'));
	}

	const best = new Map<number, Match>();
	const order: number[] = [];
	const consider = (e: LoadedEntry, p: Probe, reading: number) => {
		if ((kinds.length > 0 && !kinds.includes(e.record.kind)) || !hasClass(rules, e, p.class)) return;
		const cur = best.get(e.record.id);
		if (cur === undefined) order.push(e.record.id);
		else if (
			p.length < cur.probe.length ||
			(p.length === cur.probe.length && (p.reasons?.length ?? 0) >= (cur.probe.reasons?.length ?? 0))
		)
			return;
		best.set(e.record.id, { entry: e, probe: p, reading });
	};
	for (const p of probes) {
		for (const e of byForm.get(p.term) ?? []) consider(e, p, -1);
		const pl = readingPlain(language, hints, p.term);
		if (pl === null) continue;
		for (const e of byReading.get(pl) ?? [])
			consider(
				e,
				p,
				e.record.readings.findIndex((r) => r.plain === pl)
			);
	}
	if (order.length === 0) return [];

	const matches = order.map((id) => best.get(id)!);
	const expressionPos = hints?.expressionPos ?? [];
	const cands = matches.map((m, i) => {
		const c = rankKeys(language, hints, m);
		c.at = i;
		c.expressionSense = m.entry.senses.some((s) => tagged(s, expressionPos));
		return c;
	});
	const expression = matches.map(
		(m) =>
			m.entry.record.forms.length === 0 &&
			expressionPos.length > 0 &&
			m.entry.senses.length > 0 &&
			m.entry.senses.every((s) => tagged(s, expressionPos))
	);
	markYields(cands, expression);
	cands.sort(compareCandidates);

	const overlay = q.userId === null ? [] : await storedOverlay(db, language, q.userId);
	return cands
		.slice(0, MAX_ENTRIES)
		.map((c) =>
			result(
				language,
				matches[c.at],
				dicts,
				window,
				q.offset,
				overlayItemsOf(overlay, matches[c.at].entry.record.id)
			)
		);
}

function result(
	language: string,
	m: Match,
	dicts: Map<number, DictionaryRecord>,
	window: string[],
	offset: number,
	overlay: Parameters<typeof layerOverlay>[2]
): OfflineLookupResult {
	const e = m.entry.record;
	// Ranking and the matched reading stay on the pack's values; the result shows the corrected readings and senses.
	const layered = layerOverlay(e.readings, m.entry.senses, overlay);
	const flagsOf = (type: string, value: string) =>
		e.readings.find((r) => r.type === type && r.value === value)?.flags ?? [];
	const reading = m.reading >= 0 ? e.readings[m.reading].value : (e.readings[0]?.value ?? '');
	const first = m.entry.senses[0];
	return {
		entryId: e.id,
		kind: e.kind === 'character' ? 'character' : 'word',
		term: displayTerm(language, m),
		reading,
		forms: e.forms.map((f) => ({ text: f.text, flags: [...f.flags] })),
		readings: layered.readings.map((r) => ({
			type: r.type,
			value: r.value,
			plain: r.plain,
			flags: [...flagsOf(r.type, r.value)]
		})),
		matched: window.slice(0, m.probe.length).join(''),
		start: offset,
		end: offset + m.probe.length,
		reasons: [...(m.probe.reasons ?? [])],
		tags: first !== undefined && first.tags.includes('uk') ? ['usually kana'] : [],
		frequencies: [],
		senses: layered.senses.map(({ sense: s, pack, mark }) => {
			const d = dicts.get(s.dictionaryId);
			const out: LookupResult['senses'][number] = {
				dictionaryId: s.dictionaryId,
				dictionaryName: d?.name || d?.packId || '',
				pos: [...s.pos],
				tags: pack ? [...pack.tags] : [],
				glosses: [...s.glosses],
				xrefs: pack ? [...pack.xrefs] : [],
				// '' when the kept record predates the meaning language: the popup then gives its glosses no `lang`.
				glossLanguage: glossLanguageOf(d) ?? ''
			};
			const rich = richOf(s.rich);
			if (rich !== undefined) out.rich = rich;
			// The labels the lookup route gives (#381), as the offline entry page.
			if (d?.scope === 'group' || d?.scope === 'personal') out.scope = d.scope;
			if (mark) out.corrected = mark.groupId === null ? 'server' : 'group';
			return out;
		}),
		pri: e.pri,
		levels: [],
		offline: true
	};
}

function richOf(text: string): unknown {
	if (text === '') return undefined;
	try {
		return JSON.parse(text) as unknown;
	} catch {
		return undefined;
	}
}
