// The weekly coach: a short plan for next week at the end of your week, from the study plan's pace (or the days
// studied this week), the leeches, the mistake notebook and the journal's corrections of the week. Pure; works without
// AI (an AI key only writes the same points up as a note, loadCoach.ts). Rule: docs/contracts/weekly/ ("The coach").

import type { NotebookGroup, NotebookItem } from '#lib/studycore/notebook.ts';
import { NOTEBOOK_GROUPS } from '#lib/studycore/notebook.ts';
import { isLeech } from '#lib/studycore/leech.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import type { PlanStatus } from '#lib/studyplan/pace.ts';

/** The leeches a point names, at most. */
export const COACH_LEECH_WORDS = 3;
/** A leech's word is cut to this many code points (an own phrase can be long; a point stays short). */
export const COACH_WORD_LENGTH = 24;
/** The fewest study days the coach asks for. */
export const COACH_MIN_DAYS = 3;

export type CoachItem =
	/** The study plan's pace: new words a day to its date. */
	| { kind: 'plan'; status: 'behind' | 'on-track' | 'ahead'; perDay: number; level: string; date: string }
	/** Without a plan: the study days to aim for, from this week's. */
	| { kind: 'days'; active: number; target: number }
	| { kind: 'leeches'; count: number; words: string[] }
	| { kind: 'notebook'; count: number; group: NotebookGroup; inGroup: number }
	| { kind: 'journal'; category: string; count: number };

export interface CoachPlan {
	status: PlanStatus;
	/** New words a day to the date; null once it has passed. */
	perDay: number | null;
	level: string;
	date: string;
}

export interface CoachInput {
	/** The study plan with a target (a ready plan's pace); null without one. */
	plan: CoachPlan | null;
	/** The days studied this week (the weekly summary's daysActive.active). */
	active: number;
	/** The live cards of the workspace; none with flashcards off (no leeches point). */
	cards: readonly StudyCard[];
	/** The mistake notebook now. */
	notebook: readonly NotebookItem[];
	/** The week's journal mistakes by category; null when the journal is off or could not be read. */
	corrections: ReadonlyMap<string, number> | null;
}

function planItem(plan: CoachPlan | null): CoachItem | null {
	if (plan === null || plan.perDay === null || plan.perDay <= 0) return null;
	if (plan.status !== 'behind' && plan.status !== 'on-track' && plan.status !== 'ahead') return null;
	return { kind: 'plan', status: plan.status, perDay: plan.perDay, level: plan.level, date: plan.date };
}

function daysItem(active: number): CoachItem {
	const days = Math.max(0, Math.min(7, Math.floor(active)));
	return { kind: 'days', active: days, target: days >= 6 ? 7 : Math.max(COACH_MIN_DAYS, days + 1) };
}

function leechItem(cards: readonly StudyCard[]): CoachItem | null {
	const leeches = cards.filter(isLeech);
	if (leeches.length === 0) return null;
	const words: string[] = [];
	for (const card of leeches) {
		const full = [...(card.written?.trim() ?? '')];
		const word = full.length > COACH_WORD_LENGTH ? `${full.slice(0, COACH_WORD_LENGTH).join('')}…` : full.join('');
		if (word !== '' && !words.includes(word)) words.push(word);
		if (words.length === COACH_LEECH_WORDS) break;
	}
	return { kind: 'leeches', count: leeches.length, words };
}

function notebookItem(items: readonly NotebookItem[]): CoachItem | null {
	if (items.length === 0) return null;
	let group: NotebookGroup = NOTEBOOK_GROUPS[0];
	let inGroup = 0;
	for (const g of NOTEBOOK_GROUPS) {
		const n = items.filter((item) => item.group === g).length;
		if (n > inGroup) {
			group = g;
			inGroup = n;
		}
	}
	return { kind: 'notebook', count: items.length, group, inGroup };
}

function journalItem(corrections: ReadonlyMap<string, number> | null): CoachItem | null {
	if (corrections === null) return null;
	let best: { category: string; count: number } | null = null;
	for (const [category, count] of corrections) {
		if (count <= 0) continue;
		if (best === null || count > best.count || (count === best.count && category < best.category)) {
			best = { category, count };
		}
	}
	return best === null ? null : { kind: 'journal', ...best };
}

/**
 * weeklyCoach: next week's points, most important first. The pace comes first: the study plan's new words a day
 * while it has a target that is not reached or passed, otherwise the study days to aim for (one more than this week's,
 * at least three; every day from six). Then the leeches (named by up to three words), the mistake notebook (with its
 * biggest group) and the category with the most journal mistakes this week; each only when there is something.
 */
export function weeklyCoach(input: CoachInput): CoachItem[] {
	return [
		planItem(input.plan) ?? daysItem(input.active),
		leechItem(input.cards),
		notebookItem(input.notebook),
		journalItem(input.corrections)
	].filter((item): item is CoachItem => item !== null);
}

/** One annotation as the coach reads it. */
export interface CoachAnnotation {
	id: string;
	kind: 'mistake' | 'suggestion';
	category: string;
	quote: string;
}

/** A reviewed journal entry as the coach reads it: its text now, its review's annotations and the "not a mistake" marks. */
export interface CoachEntry {
	text: string;
	annotations: readonly CoachAnnotation[];
	notMistakes: readonly string[];
}

/**
 * correctionsByCategory: the mistakes of the week's reviewed entries by category, as the journal counts them: not the
 * suggestions, not one marked "not a mistake", not one whose quote is no longer in the entry's text. The category is
 * trimmed and lower-cased; an empty one counts as "other".
 */
export function correctionsByCategory(entries: readonly CoachEntry[]): Map<string, number> {
	const out = new Map<string, number>();
	for (const entry of entries) {
		const marked = new Set(entry.notMistakes);
		for (const a of entry.annotations) {
			if (a.kind !== 'mistake' || marked.has(a.id) || !entry.text.includes(a.quote)) continue;
			const category = a.category.trim().toLowerCase() || 'other';
			out.set(category, (out.get(category) ?? 0) + 1);
		}
	}
	return out;
}
