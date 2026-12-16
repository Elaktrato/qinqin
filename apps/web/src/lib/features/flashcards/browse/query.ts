// The card browser's filter query (#305): the browser's address and the stored
// form of a saved filter. Parsing, the canonical form, matching and sorting.
// Every filter is one entry of FILTERS (its parameter, how it is read and
// written, and its test), so a new filter (#66's leeches) is one entry
// and one member of BrowseQuery. Pure; rule:
// docs/contracts/study/card-browser.json ("Card browser" in study/README.md).

import { daysBetweenDates } from '#lib/time/studyDay.ts';
import { CARD_KINDS, type StudyCardKind } from '#lib/studycore/types.ts';
import { normalizeTag, tagKey, hasTag } from '#lib/studycore/tags.ts';
import { isLeech } from '#lib/studycore/leech.ts';
import { fold, type BrowseRow } from './browseRows';

/** The card states the state filter offers, in their canonical order. */
export const BROWSE_STATES = ['new', 'learning', 'review', 'due', 'suspended', 'buried'] as const;
export type BrowseState = (typeof BROWSE_STATES)[number];

/** The sort columns. */
export const SORT_KEYS = [
	'added',
	'written',
	'reading',
	'kind',
	'deck',
	'due',
	'interval',
	'lapses',
	'last',
	'level',
	'tags'
] as const;
export type SortKey = (typeof SORT_KEYS)[number];
export type SortDir = 'asc' | 'desc';

export interface DueRange {
	/** Whole learner days from today (negative: overdue); null: open. */
	from: number | null;
	to: number | null;
}

/** The due choice of the card filters (#360 CardFilters board): no range, or a range from no limit to a day. */
export const DUE_PRESETS = ['any', 'overdue', 'today', 'week', 'custom'] as const;
export type DuePreset = (typeof DUE_PRESETS)[number];
const PRESET_TO: Record<Exclude<DuePreset, 'any' | 'custom'>, number> = { overdue: -1, today: 0, week: 7 };

/** dueOfPreset: the range a preset stands for; Any (and Custom, which keeps its own) is none. */
export function dueOfPreset(preset: DuePreset): DueRange | null {
	return preset === 'any' || preset === 'custom' ? null : { from: null, to: PRESET_TO[preset] };
}

/** duePreset: the preset a range is, or custom. */
export function duePreset(due: DueRange | null): DuePreset {
	if (due === null) return 'any';
	if (due.from === null) for (const [p, to] of Object.entries(PRESET_TO)) if (due.to === to) return p as DuePreset;
	return 'custom';
}

export interface BrowseQuery {
	q: string;
	decks: string[];
	kinds: StudyCardKind[];
	states: BrowseState[];
	due: DueRange | null;
	lapses: number | null;
	/** Only leeches (#66, study/leeches.json): tagged `leech` or suspended as one. */
	leech: boolean;
	levels: string[];
	tags: string[];
	sort: SortKey;
	dir: SortDir;
}

export const DEFAULT_SORT: SortKey = 'added';
export const DEFAULT_DIR: SortDir = 'desc';

/** The card browser's query with no filter, in the default order. */
export function emptyQuery(): BrowseQuery {
	return {
		q: '',
		decks: [],
		kinds: [],
		states: [],
		due: null,
		lapses: null,
		leech: false,
		levels: [],
		tags: [],
		sort: DEFAULT_SORT,
		dir: DEFAULT_DIR
	};
}

/** What matching needs beyond the rows: the moment, the learner's day and the deck names. */
export interface QueryEnv {
	now: number;
	today: string;
	dayOf: (ms: number) => string;
	vacationToday: boolean;
	deckName: (deckId: string) => string;
}

// ---- the filters ----------------------------------------------------------------------------------

/** One filter: its address parameter, how it is read and written, whether it is set, and its test. */
interface FilterDef {
	param: string;
	read(values: readonly string[], q: BrowseQuery): void;
	write(q: BrowseQuery, out: URLSearchParams): void;
	active(q: BrowseQuery): boolean;
	/** Cheap tests first: the table order is the test order. */
	test(row: BrowseRow, q: BrowseQuery, env: QueryEnv, folded: string): boolean;
}

const byCodePoint = (a: string, b: string): number => (a < b ? -1 : a > b ? 1 : 0);

function uniqueSorted(values: readonly string[], order: (a: string, b: string) => number = byCodePoint): string[] {
	return [...new Set(values)].sort(order);
}

function inOrder<T extends string>(all: readonly T[], values: readonly string[]): T[] {
	return all.filter((v) => values.includes(v));
}

function isDueNow(row: BrowseRow, env: QueryEnv): boolean {
	return row.dueMs !== null && !env.vacationToday && row.dueMs <= env.now;
}

/** stateOf tests one state (study/card-browser.json "Matching"). */
function hasState(row: BrowseRow, state: BrowseState, env: QueryEnv): boolean {
	if (state === 'suspended') return row.suspended;
	if (row.suspended) return false;
	switch (state) {
		case 'new':
			return row.schedule === null;
		case 'learning':
			return row.schedule !== null && (row.schedule.state === 1 || row.schedule.state === 3);
		case 'review':
			return row.schedule !== null && row.schedule.state === 2 && !isDueNow(row, env);
		case 'due':
			return isDueNow(row, env);
		case 'buried':
			return row.buried;
	}
}

/** rowState: the one state the card panel names (suspended first, then buried, due, learning, review, new). */
export function rowState(row: BrowseRow, env: QueryEnv): BrowseState {
	for (const state of ['suspended', 'buried', 'due', 'learning', 'review'] as const)
		if (hasState(row, state, env)) return state;
	return 'new';
}

const dueDays = new WeakMap<BrowseRow, { today: string; off: number }>();

/** The learner day of the row's due time minus today (memoised per row and today). */
function dueOffset(row: BrowseRow, env: QueryEnv): number | null {
	if (row.dueMs === null) return null;
	const held = dueDays.get(row);
	if (held !== undefined && held.today === env.today) return held.off;
	const off = daysBetweenDates(env.today, env.dayOf(row.dueMs));
	dueDays.set(row, { today: env.today, off });
	return off;
}

const INT = /^-?\d{1,6}$/;

function parseRange(value: string): DueRange | null {
	const parts = value.split('..');
	if (parts.length !== 2) return null;
	const [a, b] = parts.map((p) => p.trim());
	if ((a !== '' && !INT.test(a)) || (b !== '' && !INT.test(b)) || (a === '' && b === '')) return null;
	return { from: a === '' ? null : Number(a), to: b === '' ? null : Number(b) };
}

/** The filters in test order. */
export const FILTERS: readonly FilterDef[] = [
	{
		param: 'deck',
		read: (values, q) => void (q.decks = uniqueSorted(values.filter((v) => v !== ''))),
		write: (q, out) => q.decks.forEach((v) => out.append('deck', v)),
		active: (q) => q.decks.length > 0,
		test: (row, q) => row.card.deckIds.some((id) => q.decks.includes(id))
	},
	{
		param: 'kind',
		read: (values, q) => void (q.kinds = inOrder(CARD_KINDS, values)),
		write: (q, out) => q.kinds.forEach((v) => out.append('kind', v)),
		active: (q) => q.kinds.length > 0,
		test: (row, q) => q.kinds.includes(row.card.kind)
	},
	{
		param: 'state',
		read: (values, q) => void (q.states = inOrder(BROWSE_STATES, values)),
		write: (q, out) => q.states.forEach((v) => out.append('state', v)),
		active: (q) => q.states.length > 0,
		test: (row, q, env) => q.states.some((state) => hasState(row, state, env))
	},
	{
		param: 'due',
		read: (values, q) => {
			const range = values.length > 0 ? parseRange(values[0]) : null;
			if (range !== null) q.due = range;
		},
		write: (q, out) => {
			if (q.due !== null) out.append('due', `${q.due.from ?? ''}..${q.due.to ?? ''}`);
		},
		active: (q) => q.due !== null,
		test: (row, q, env) => {
			const off = dueOffset(row, env);
			const range = q.due!;
			return off !== null && (range.from === null || off >= range.from) && (range.to === null || off <= range.to);
		}
	},
	{
		param: 'lapses',
		read: (values, q) => {
			const v = values[0];
			if (v !== undefined && /^\d{1,6}$/.test(v) && Number(v) >= 1) q.lapses = Number(v);
		},
		write: (q, out) => {
			if (q.lapses !== null) out.append('lapses', String(q.lapses));
		},
		active: (q) => q.lapses !== null,
		test: (row, q) => row.lapses >= q.lapses!
	},
	{
		param: 'leech',
		read: (values, q) => void (q.leech = values.includes('1')),
		write: (q, out) => {
			if (q.leech) out.append('leech', '1');
		},
		active: (q) => q.leech,
		test: (row) => isLeech(row.card)
	},
	{
		param: 'level',
		read: (values, q) => void (q.levels = uniqueSorted(values.filter((v) => v.includes(':')))),
		write: (q, out) => q.levels.forEach((v) => out.append('level', v)),
		active: (q) => q.levels.length > 0,
		test: (row, q) => row.levels.some((l) => q.levels.includes(l))
	},
	{
		param: 'tag',
		read: (values, q) => {
			const tags: string[] = [];
			for (const v of values) {
				const tag = normalizeTag(v);
				if (tag !== null && !hasTag(tags, tag)) tags.push(tag);
			}
			q.tags = tags.sort((a, b) => byCodePoint(tagKey(a), tagKey(b)));
		},
		write: (q, out) => q.tags.forEach((v) => out.append('tag', v)),
		active: (q) => q.tags.length > 0,
		test: (row, q) => q.tags.every((tag) => hasTag(row.card.tags, tag))
	},
	{
		param: 'q',
		read: (values, q) => void (q.q = (values[0] ?? '').trim()),
		write: (q, out) => {
			if (q.q !== '') out.append('q', q.q);
		},
		active: (q) => q.q !== '',
		test: (row, _q, _env, folded) => row.text.includes(folded)
	}
];

/** The order parameters are written in (study/card-browser.json "canonical form"). */
const WRITE_ORDER = ['q', 'deck', 'kind', 'state', 'due', 'lapses', 'leech', 'level', 'tag'];

/** parseQuery reads an address query (with or without '?'); unknown parameters and values are dropped. */
export function parseQuery(search: string | Pick<URLSearchParams, 'get' | 'getAll'>): BrowseQuery {
	const params =
		typeof search === 'string' ? new URLSearchParams(search.startsWith('?') ? search.slice(1) : search) : search;
	const q = emptyQuery();
	for (const filter of FILTERS) filter.read(params.getAll(filter.param), q);
	const sort = params.get('sort');
	if (sort !== null && (SORT_KEYS as readonly string[]).includes(sort)) q.sort = sort as SortKey;
	const dir = params.get('dir');
	if (dir === 'asc' || dir === 'desc') q.dir = dir;
	return q;
}

/** writeQuery: the canonical form, without '?'; defaults are left out. */
export function writeQuery(q: BrowseQuery): string {
	const out = new URLSearchParams();
	for (const param of WRITE_ORDER) FILTERS.find((f) => f.param === param)!.write(q, out);
	if (q.sort !== DEFAULT_SORT) out.append('sort', q.sort);
	if (q.dir !== DEFAULT_DIR) out.append('dir', q.dir);
	return out.toString();
}

/** activeFilters: how many filters (text aside) are set: the count on the phone's Filters button. */
export function activeFilters(q: BrowseQuery): number {
	return FILTERS.filter((f) => f.param !== 'q' && f.active(q)).length;
}

/** matches: the row passes every set filter. */
export function matches(row: BrowseRow, q: BrowseQuery, env: QueryEnv): boolean {
	const folded = fold(q.q);
	return FILTERS.every((f) => !f.active(q) || f.test(row, q, env, folded));
}

// ---- sorting --------------------------------------------------------------------------------------

type Key = number | string | null;

function kindIndex(kind: StudyCardKind): number {
	return CARD_KINDS.indexOf(kind);
}

function deckKey(row: BrowseRow, env: QueryEnv): string | null {
	let best: string | null = null;
	for (const id of row.card.deckIds) {
		const name = env.deckName(id);
		if (best === null || name < best) best = name;
	}
	return best;
}

function keyOf(sort: SortKey, row: BrowseRow, env: QueryEnv): Key {
	switch (sort) {
		case 'added':
			return row.createdMs;
		case 'written':
			return row.written === '' ? null : row.written;
		case 'reading':
			return row.reading;
		case 'kind':
			return kindIndex(row.card.kind);
		case 'deck':
			return deckKey(row, env);
		case 'due':
			return row.dueMs;
		case 'interval':
			return row.intervalDays;
		case 'lapses':
			return row.lapses;
		case 'last':
			return row.lastMs;
		case 'level':
			return row.levels[0] ?? null;
		case 'tags':
			return row.tagText;
	}
}

/** sortRows: a sorted copy; a missing value comes last either way, ties by card id. */
export function sortRows(rows: readonly BrowseRow[], q: Pick<BrowseQuery, 'sort' | 'dir'>, env: QueryEnv): BrowseRow[] {
	const sign = q.dir === 'asc' ? 1 : -1;
	const keyed = rows.map((row) => ({ row, key: keyOf(q.sort, row, env) }));
	keyed.sort((a, b) => {
		if (a.key === null || b.key === null) {
			if (a.key !== b.key) return a.key === null ? 1 : -1;
		} else if (a.key !== b.key) {
			return (a.key < b.key ? -1 : 1) * sign;
		}
		return byCodePoint(a.row.card.id, b.row.card.id);
	});
	return keyed.map((k) => k.row);
}

/** filterRows: the matching rows in the query's sort order. */
export function filterRows(rows: readonly BrowseRow[], q: BrowseQuery, env: QueryEnv): BrowseRow[] {
	const folded = fold(q.q);
	const active = FILTERS.filter((f) => f.active(q));
	const kept = active.length === 0 ? rows : rows.filter((row) => active.every((f) => f.test(row, q, env, folded)));
	return sortRows(kept, q, env);
}
