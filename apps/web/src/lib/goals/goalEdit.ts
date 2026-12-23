// Progress → Goals: the goal sheet's view model (the main goal and
// the other goals, #162; the sheet since #363). Pure but for newGoalId; the row rules are
// lib/goals/goals.ts (planGoalEdit, planGoalsEdit), the metric list goalText.ts.

import { t } from '#lib/i18n/index.ts';
import {
	MAX_COUNT_TARGET,
	MAX_GOALS,
	MAX_MINUTES_TARGET,
	PRIMARY_GOAL,
	activityType,
	goalOn,
	goalsOn,
	planGoalEdit,
	planGoalsEdit,
	type Goal,
	type GoalEdit,
	type GoalMetric,
	type GoalsEdit,
	type GoalsEditError,
	type GoalsRow
} from './goals';
import type { MetricOption } from './goalText';

export interface GoalFormState {
	/** '' = no daily goal. */
	metric: GoalMetric | '';
	target: string;
	showStreak: boolean;
}

/** One other goal's form (#162): what it counts and how many. */
export interface OtherGoalFormState {
	metric: GoalMetric | '';
	target: string;
}

/** formFrom: the goal in effect today and the streak switch. */
export function formFrom(row: GoalsRow | null, today: string): GoalFormState {
	const goal = goalOn(row, today);
	return {
		metric: goal?.metric ?? '',
		target: goal === null ? '' : String(goal.target),
		showStreak: row?.showStreak ?? true
	};
}

/** The error for a goal target out of range, with the maximum for the unit. */
export function rangeError(unit: 'count' | 'minutes'): string {
	return unit === 'minutes'
		? t('settings.goal.rangeMinutes', { max: MAX_MINUTES_TARGET })
		: t('settings.goal.range', { max: MAX_COUNT_TARGET });
}

function wholeNumber(text: string): number | null {
	const trimmed = text.trim();
	return /^\d+$/.test(trimmed) ? Number(trimmed) : null;
}

/** The goal edit a form describes (null: no goal), or the error to show. */
export function validateForm(
	s: GoalFormState | OtherGoalFormState,
	options: readonly MetricOption[]
): { edit: GoalEdit } | { error: string } {
	if (s.metric === '') return { edit: null };
	const option = options.find((o) => o.metric === s.metric);
	if (option === undefined) return { error: t('settings.goal.chooseMetric') };
	const max = option.unit === 'minutes' ? MAX_MINUTES_TARGET : MAX_COUNT_TARGET;
	const target = wholeNumber(s.target);
	if (target === null || target < 1 || target > max) return { error: rangeError(option.unit) };
	return { edit: { metric: s.metric, target } };
}

/** limitHint: a new-card target the workspace's daily limit cannot admit. */
export function limitHint(s: GoalFormState | OtherGoalFormState, newLimit: number | null): string | null {
	if (s.metric !== 'flashcards:new' || newLimit === null) return null;
	const target = wholeNumber(s.target);
	if (target === null || target <= newLimit) return null;
	return t('settings.goal.limitHint', { limit: newLimit });
}

/** editError: the words of a refused goal edit. */
export function editError(error: GoalsEditError): string {
	if (error === 'duplicate') return t('settings.goal.duplicate');
	if (error === 'full') return t('settings.goal.full', { max: MAX_GOALS });
	return t('settings.goal.gone');
}

/**
 * optionsFor: the metric choices of one goal's form: every option no other
 * goal of today counts, plus the form's own metric when it is no longer a
 * source (so the form can still be saved or removed).
 */
export function optionsFor(
	options: readonly MetricOption[],
	row: GoalsRow | null,
	today: string,
	own: string | null,
	metric: GoalMetric | ''
): MetricOption[] {
	const taken = new Set(goalsOn(row, today).flatMap((g) => (g.id === own ? [] : [g.metric])));
	const list = options.filter((o) => !taken.has(o.metric) || o.metric === metric);
	if (metric !== '' && !list.some((o) => o.metric === metric)) {
		const type = activityType(metric) ?? metric;
		list.push({ metric, label: t('settings.goal.noLongerCounted', { type }), unit: 'count' });
	}
	return list;
}

/**
 * planForm: the one row Save of the main goal writes (goal and streak switch
 * together), null when nothing changes, or the error. Removing the main goal
 * while other goals exist promotes the first of them (`promoted`).
 */
export function planForm(
	row: GoalsRow | null,
	s: GoalFormState,
	options: readonly MetricOption[],
	today: string
): { row: GoalsRow | null; promoted?: Goal } | { error: string } {
	const checked = validateForm(s, options);
	if ('error' in checked) return checked;
	const edit: GoalsEdit =
		checked.edit === null ? { remove: PRIMARY_GOAL } : { set: checked.edit as Goal, id: PRIMARY_GOAL };
	const planned = planGoalsEdit(row, edit, today);
	if ('error' in planned) return { error: editError(planned.error) };
	const withGoal = planned.row;
	const withStreak = planGoalEdit(withGoal ?? row, { showStreak: s.showStreak }, today);
	const next = withStreak ?? withGoal;
	const promoted = checked.edit === null && withGoal !== null ? goalOn(withGoal, today) : null;
	return promoted === null ? { row: next } : { row: next, promoted };
}

/** otherFormFrom: the form of one other goal (empty for a new one). */
export function otherFormFrom(goal: Goal | null): OtherGoalFormState {
	return { metric: goal?.metric ?? '', target: goal === null ? '' : String(goal.target) };
}

/** planOther: the row Save of another goal writes (`id` null: a new goal under `newId`). */
export function planOther(
	row: GoalsRow | null,
	s: OtherGoalFormState,
	options: readonly MetricOption[],
	today: string,
	id: string | null,
	newId: string
): { row: GoalsRow | null } | { error: string } {
	const checked = validateForm(s, options);
	if ('error' in checked) return checked;
	if (checked.edit === null) return { error: t('settings.goal.chooseMetric') };
	const goal = checked.edit as Goal;
	const planned = planGoalsEdit(row, id === null ? { add: goal, id: newId } : { set: goal, id }, today);
	return 'error' in planned ? { error: editError(planned.error) } : planned;
}

/** planOtherAction: removing another goal or making it the main goal. */
export function planOtherAction(
	row: GoalsRow | null,
	edit: { remove: string } | { makePrimary: string },
	today: string
): { row: GoalsRow | null } | { error: string } {
	const planned = planGoalsEdit(row, edit, today);
	return 'error' in planned ? { error: editError(planned.error) } : planned;
}

/** newGoalId: a random slot id (8 base-32 characters, 40 bits; unique in one row is enough). */
export function newGoalId(): string {
	const bytes = crypto.getRandomValues(new Uint8Array(8));
	return [...bytes].map((b) => (b & 31).toString(32)).join('');
}
