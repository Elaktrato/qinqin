// The daily goal row `goals:workspace` (a keyed row,
// workspace-scoped): parse, the goal in effect on a learner day, and the
// row an edit writes. Pure. Rule and fixtures: docs/contracts/goals/.

import { addDays, isDay } from '../time/studyDay';

export const GOALS_KEY = 'goals:workspace';
export const MAX_GOAL_ENTRIES = 400;
export const MAX_COUNT_TARGET = 9999;
export const MAX_MINUTES_TARGET = 1440;
const MAX_TYPE_LENGTH = 64;
const ACTIVITY_PREFIX = 'activity:';

export type GoalMetric = `activity:${string}` | 'flashcards:new' | 'flashcards:studyTime';

export interface GoalEntry {
	from: string;
	metric: GoalMetric | null;
	target: number | null;
	[key: string]: unknown;
}

export interface GoalsRow {
	version: 1;
	showStreak: boolean;
	history: GoalEntry[];
	[key: string]: unknown;
}

/** A row, a row of a newer client ('newer': never overwritten), or none. */
export type ParsedGoals = GoalsRow | 'newer' | null;

export interface Goal {
	metric: GoalMetric;
	target: number;
}

export type GoalEdit = Goal | null | { showStreak: boolean };

function isRecord(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}

/** Whether a value names a goal metric: a flashcards metric or a well-formed `activity:` type. */
export function isGoalMetric(value: unknown): value is GoalMetric {
	if (value === 'flashcards:new' || value === 'flashcards:studyTime') return true;
	if (typeof value !== 'string' || !value.startsWith(ACTIVITY_PREFIX)) return false;
	const type = value.slice(ACTIVITY_PREFIX.length);
	return type.length > 0 && type.length <= MAX_TYPE_LENGTH;
}

/** activityType: the type of an `activity:<type>` metric, else null. */
export function activityType(metric: GoalMetric): string | null {
	return metric.startsWith(ACTIVITY_PREFIX) ? metric.slice(ACTIVITY_PREFIX.length) : null;
}

/** targetRange: the allowed target in display units; `unit` is the activity source's unit (null: unknown). */
export function targetRange(
	metric: GoalMetric,
	unit: 'count' | 'seconds' | null
): { min: 1; max: number; unit: 'count' | 'minutes' } {
	const minutes = metric === 'flashcards:studyTime' || (activityType(metric) !== null && unit === 'seconds');
	return minutes
		? { min: 1, max: MAX_MINUTES_TARGET, unit: 'minutes' }
		: { min: 1, max: MAX_COUNT_TARGET, unit: 'count' };
}

function validTarget(metric: GoalMetric, target: unknown): target is number {
	// The source's unit is unknown when parsing, so an activity target may be
	// up to the count maximum; Settings offers the unit's own range.
	const max = metric === 'flashcards:studyTime' ? MAX_MINUTES_TARGET : MAX_COUNT_TARGET;
	return typeof target === 'number' && Number.isInteger(target) && target >= 1 && target <= max;
}

function parseEntry(raw: unknown): GoalEntry | null {
	if (!isRecord(raw) || !isDay(raw.from)) return null;
	if (raw.metric === null) return raw.target === null ? (raw as GoalEntry) : null;
	if (!isGoalMetric(raw.metric) || !validTarget(raw.metric, raw.target)) return null;
	return raw as GoalEntry;
}

/** sortEntries: by `from`; of equal `from` the later position wins. */
function sortEntries(entries: readonly GoalEntry[]): GoalEntry[] {
	const byFrom = new Map<string, GoalEntry>();
	for (const entry of entries) byFrom.set(entry.from, entry);
	return [...byFrom.values()].sort((a, b) => (a.from < b.from ? -1 : a.from > b.from ? 1 : 0));
}

// Entries a row holds that this client does not understand (another
// client's metric, a bad date): left out of the parsed history, so goalOn
// never sees them, and written back verbatim after the understood ones.
const foreignEntries = new WeakMap<GoalsRow, readonly unknown[]>();

/**
 * Reads the `goals:workspace` row; 'newer' for a version this app cannot read, null when it is missing or malformed.
 */
export function parseGoalsRow(raw: unknown): ParsedGoals {
	if (!isRecord(raw)) return null;
	const { version } = raw;
	if (typeof version !== 'number' || !Number.isInteger(version)) return null;
	if (version > 1) return 'newer';
	if (version !== 1) return null;
	const entries: GoalEntry[] = [];
	const foreign: unknown[] = [];
	for (const value of Array.isArray(raw.history) ? raw.history : []) {
		const entry = parseEntry(value);
		if (entry === null) foreign.push(value);
		else entries.push({ ...entry });
	}
	const row: GoalsRow = {
		...raw,
		version: 1,
		showStreak: typeof raw.showStreak === 'boolean' ? raw.showStreak : true,
		history: sortEntries(entries)
	};
	if (foreign.length > 0) foreignEntries.set(row, foreign);
	return row;
}

/** withForeign is the row to write: the understood history plus the entries kept verbatim. */
function withForeign(source: GoalsRow | null, next: GoalsRow): GoalsRow {
	const foreign = source === null ? undefined : foreignEntries.get(source);
	if (foreign === undefined) return next;
	return { ...next, history: [...next.history, ...(foreign as GoalEntry[])] };
}

function entryOn(row: GoalsRow | null, day: string): GoalEntry | null {
	if (row === null) return null;
	let found: GoalEntry | null = null;
	for (const entry of row.history) {
		if (entry.from <= day) found = entry;
		else break;
	}
	return found;
}

/** goalOn: the goal in effect on `day`, null for none. */
export function goalOn(row: GoalsRow | null, day: string): Goal | null {
	const entry = entryOn(row, day);
	if (entry === null || entry.metric === null || entry.target === null) return null;
	return { metric: entry.metric, target: entry.target };
}

/** metricsBetween: the metrics of every goal in effect on some day of from..to. */
export function metricsBetween(row: GoalsRow | null, from: string, to: string): GoalMetric[] {
	if (row === null) return [];
	const first = entryOn(row, from);
	const entries = [...(first === null ? [] : [first]), ...row.history.filter((e) => e.from > from && e.from <= to)];
	return [...new Set(entries.flatMap((e) => (e.metric === null ? [] : [e.metric])))];
}

function sameGoal(a: Goal | null, b: Goal | null): boolean {
	if (a === null || b === null) return a === b;
	return a.metric === b.metric && a.target === b.target;
}

/** The row to write, or null when nothing changes. Throws on a 'newer' row. */
export function planGoalEdit(row: ParsedGoals, edit: GoalEdit, today: string): GoalsRow | null {
	if (row === 'newer') throw new Error('the goal row was written by a newer version of qinqin');
	if (!isDay(today)) throw new RangeError(`not a day: ${today}`);
	if (edit !== null && 'showStreak' in edit) {
		const current = row?.showStreak ?? true;
		if (edit.showStreak === current) return null;
		return row === null
			? { version: 1, showStreak: edit.showStreak, history: [] }
			: withForeign(row, { ...row, showStreak: edit.showStreak });
	}
	const goal = edit === null ? null : checkGoal(edit);
	const base: GoalsRow = row ?? { version: 1, showStreak: true, history: [] };
	const history = editHistory(base.history, goal, today, MAX_GOAL_ENTRIES);
	if (history === null) return null;
	return withForeign(row, { ...base, history });
}

function checkGoal(goal: Goal): Goal {
	if (!isGoalMetric(goal.metric) || !validTarget(goal.metric, goal.target)) throw new RangeError('invalid goal');
	return { metric: goal.metric, target: goal.target };
}

/**
 * editHistory: one goal history (understood entries, sorted) with `goal` in
 * effect from `today`, or null when that is already so. The contract's
 * same-day rules: a `today` entry is replaced, and removed when it would
 * equal the goal of the day before; at most `max` entries (oldest dropped).
 */
function editHistory(history: readonly GoalEntry[], goal: Goal | null, today: string, max: number): GoalEntry[] | null {
	const asRow = (entries: GoalEntry[]): GoalsRow => ({ version: 1, showStreak: true, history: entries });
	if (sameGoal(goalOn(asRow([...history]), today), goal)) return null;
	const next = [...history];
	const index = next.findIndex((entry) => entry.from === today);
	const values = { from: today, metric: goal?.metric ?? null, target: goal?.target ?? null };
	if (index >= 0) {
		const before = goalOn(asRow(next.filter((e) => e.from < today)), addDays(today, -1));
		if (sameGoal(before, goal)) next.splice(index, 1);
		else next[index] = { ...next[index], ...values };
	} else {
		next.push(values);
	}
	const sorted = sortEntries(next);
	return sorted.slice(Math.max(0, sorted.length - max));
}

// ---- Other goals (#162): the member `others`, one slot per goal ----------
// The primary goal stays `history` (every v1 reader keeps working); each
// other goal is a slot {id, history} read with the same history rules.
// `others` is kept as written: readers derive the slots, an edit rewrites
// only the slot it changes. Rule and fixtures: docs/contracts/goals/
// (goal-others.json).

/** The id of the primary goal in goalsOn and planGoalsEdit (never a slot id). */
export const PRIMARY_GOAL = 'primary';
/** Goals in effect on one day, the primary included (owner, #162). */
export const MAX_GOALS = 5;
export const MAX_SLOT_ENTRIES = 100;
export const MAX_SLOTS = 20;
const MAX_ID_LENGTH = 64;

export interface GoalSlot {
	id: string;
	/** Understood entries, sorted as the primary history. */
	history: GoalEntry[];
}

/** A goal in effect on a day: the primary (`id: 'primary'`) or a slot. */
export interface DayGoal extends Goal {
	id: string;
}

export type GoalsEdit =
	{ add: Goal; id: string } | { set: Goal; id: string } | { remove: string } | { makePrimary: string };

export type GoalsEditError = 'full' | 'duplicate' | 'unknown';

interface ReadSlot extends GoalSlot {
	/** Position in the row's `others` array. */
	index: number;
	raw: Record<string, unknown>;
	/** Entries this client does not understand, written back after the understood ones. */
	foreign: unknown[];
}

function isSlotId(value: unknown): value is string {
	return typeof value === 'string' && value.length >= 1 && value.length <= MAX_ID_LENGTH && value !== PRIMARY_GOAL;
}

function rawOthers(row: GoalsRow | null): unknown[] {
	return row !== null && Array.isArray(row.others) ? row.others : [];
}

function readSlots(row: GoalsRow | null): ReadSlot[] {
	const seen = new Set<string>();
	const out: ReadSlot[] = [];
	rawOthers(row).forEach((raw, index) => {
		if (!isRecord(raw) || !isSlotId(raw.id) || seen.has(raw.id)) return;
		seen.add(raw.id);
		const entries: GoalEntry[] = [];
		const foreign: unknown[] = [];
		for (const value of Array.isArray(raw.history) ? raw.history : []) {
			const entry = parseEntry(value);
			if (entry === null) foreign.push(value);
			else entries.push({ ...entry });
		}
		out.push({ id: raw.id, history: sortEntries(entries), index, raw, foreign });
	});
	return out;
}

/** otherSlots: the readable slots of `others`, in array order (of a repeated id the first). */
export function otherSlots(row: GoalsRow | null): GoalSlot[] {
	return readSlots(row).map(({ id, history }) => ({ id, history }));
}

/** slotRow: a slot as a goal row, so goalDay and goalDays read it as they read the primary. */
export function slotRow(slot: GoalSlot): GoalsRow {
	return { version: 1, showStreak: false, history: slot.history };
}

/** goalsOn: the primary goal of `day`, then each slot's goal of `day`, in array order. */
export function goalsOn(row: GoalsRow | null, day: string): DayGoal[] {
	const out: DayGoal[] = [];
	const primary = goalOn(row, day);
	if (primary !== null) out.push({ id: PRIMARY_GOAL, ...primary });
	for (const slot of readSlots(row)) {
		const goal = goalOn(slotRow(slot), day);
		if (goal !== null) out.push({ id: slot.id, ...goal });
	}
	return out;
}

/** withSlot: `base` with one slot's understood history replaced (the slot dropped when nothing is left). */
function withSlot(base: GoalsRow, slot: ReadSlot, history: GoalEntry[]): GoalsRow {
	const others = [...rawOthers(base)];
	if (history.length === 0 && slot.foreign.length === 0) others.splice(slot.index, 1);
	else others[slot.index] = { ...slot.raw, history: [...history, ...slot.foreign] };
	return { ...base, others };
}

/** trimSlots: at most MAX_SLOTS readable slots; retired ones (no goal today or later), oldest last change first, go. */
function trimSlots(row: GoalsRow, today: string): GoalsRow {
	let next = row;
	for (;;) {
		const slots = readSlots(next);
		if (slots.length <= MAX_SLOTS) return next;
		const retired = slots.filter(
			(s) => goalOn(slotRow(s), today) === null && !s.history.some((e) => e.from > today && e.metric !== null)
		);
		if (retired.length === 0) return next;
		const last = (s: ReadSlot) => s.history.at(-1)?.from ?? '';
		const oldest = retired.reduce((a, b) => (last(b) < last(a) ? b : a));
		const others = [...rawOthers(next)];
		others.splice(oldest.index, 1);
		next = { ...next, others };
	}
}

/** swap: the primary takes the slot's goal of today, the slot takes `toSlot`, both from today. */
function swap(row: GoalsRow, slot: ReadSlot, toSlot: Goal | null, today: string): GoalsRow {
	const goal = goalOn(slotRow(slot), today)!;
	const base = planGoalEdit(row, goal, today) ?? row;
	const history = editHistory(slot.history, toSlot, today, MAX_SLOT_ENTRIES);
	return history === null ? base : withSlot(base, slot, history);
}

/**
 * planGoalsEdit: the row an edit of one goal writes (null: nothing changes),
 * or why it is refused. `add` without a primary goal today sets the primary;
 * removing the primary promotes the first other goal of today. Throws on a
 * 'newer' row, an invalid goal or a new slot id that is not free.
 */
export function planGoalsEdit(
	row: ParsedGoals,
	edit: GoalsEdit,
	today: string
): { row: GoalsRow | null } | { error: GoalsEditError } {
	if (row === 'newer') throw new Error('the goal row was written by a newer version of qinqin');
	if (!isDay(today)) throw new RangeError(`not a day: ${today}`);
	const goals = goalsOn(row, today);
	const primary = goalOn(row, today);
	const slotToday = (id: string): ReadSlot | null =>
		readSlots(row).find((s) => s.id === id && goalOn(slotRow(s), today) !== null) ?? null;
	const taken = (metric: GoalMetric, except: string | null): boolean =>
		goals.some((g) => g.metric === metric && g.id !== except);

	if ('add' in edit) {
		const goal = checkGoal(edit.add);
		if (taken(goal.metric, null)) return { error: 'duplicate' };
		if (goals.length >= MAX_GOALS) return { error: 'full' };
		if (row === null || primary === null) return { row: planGoalEdit(row, goal, today) };
		if (!isSlotId(edit.id) || rawOthers(row).some((s) => isRecord(s) && s.id === edit.id)) {
			throw new RangeError(`not a free goal id: ${String(edit.id)}`);
		}
		const slot = { id: edit.id, history: [{ from: today, metric: goal.metric, target: goal.target }] };
		return { row: trimSlots({ ...row, others: [...rawOthers(row), slot] }, today) };
	}
	if ('set' in edit) {
		const goal = checkGoal(edit.set);
		if (edit.id === PRIMARY_GOAL) {
			if (primary === null && goals.length >= MAX_GOALS) return { error: 'full' };
			if (taken(goal.metric, PRIMARY_GOAL)) return { error: 'duplicate' };
			return { row: planGoalEdit(row, goal, today) };
		}
		const slot = slotToday(edit.id);
		if (row === null || slot === null) return { error: 'unknown' };
		if (taken(goal.metric, slot.id)) return { error: 'duplicate' };
		const history = editHistory(slot.history, goal, today, MAX_SLOT_ENTRIES);
		return { row: history === null ? null : withSlot(row, slot, history) };
	}
	if ('remove' in edit) {
		if (edit.remove === PRIMARY_GOAL) {
			if (row === null || primary === null) return { row: null };
			const next = goals.find((g) => g.id !== PRIMARY_GOAL);
			if (next === undefined) return { row: planGoalEdit(row, null, today) };
			return { row: swap(row, slotToday(next.id)!, null, today) };
		}
		const slot = slotToday(edit.remove);
		if (row === null || slot === null) return { error: 'unknown' };
		return { row: withSlot(row, slot, editHistory(slot.history, null, today, MAX_SLOT_ENTRIES)!) };
	}
	const slot = slotToday(edit.makePrimary);
	if (row === null || slot === null) return { error: 'unknown' };
	return { row: swap(row, slot, primary, today) };
}
