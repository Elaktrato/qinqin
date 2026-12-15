// What counts as progress towards an exam target (#226): the target's items, which of them are covered and on which
// learner day, the course units up to the target's level and their grammar points, and the reviews by day. Pure. Rule
// and fixture: docs/contracts/studyplan/ (progress.json); the counts are pace.ts's input.

import { isLearned } from '#lib/studycore/grammarReview.ts';

export interface ProgressLevel {
	ord: number;
	/** The level's items (words of a word list, characters of a character list), as `levelItems` keeps them. */
	entries: readonly number[];
}

export interface ProgressCourse {
	sections: readonly { level: number | null; units: readonly { id: string; grammar: readonly string[] }[] }[];
}

export interface ProgressInput {
	today: string;
	dayOf(ms: number): string;
	levels: readonly ProgressLevel[];
	/** The target level's `ord`. */
	target: number;
	/** The workspace's live cards. */
	cards: readonly { id: string; kind: string; entryId: number }[];
	/** The workspace's reviews. */
	reviews: readonly { cardId: string; grade: number; ts: string }[];
	/** The entries the learner marked known. */
	marks: readonly number[];
	/** The workspace's course, null without one. */
	course: ProgressCourse | null;
	/** The course units done: before today, or today (done now, not by the events before today's start). */
	unitsDone: Readonly<Record<string, 'before' | 'today'>>;
	grammarRuns: readonly { point: string; mode: string; score: number; total: number; ts: string }[];
}

export interface KindCount {
	total: number;
	remaining: number;
	/** Covered items by learner day (days with at least one). */
	byDay: Record<string, number>;
}

export interface PlanProgress {
	/** The target's 1-based position in its list (the course's section `level`). */
	position: number;
	words: KindCount;
	grammar: KindCount | null;
	units: KindCount | null;
	reviews: { byDay: Record<string, number> };
}

function validTime(ts: string): number | null {
	const ms = Date.parse(ts);
	return Number.isFinite(ms) ? ms : null;
}

function isValid(review: { cardId: string; grade: number; ts: string }): boolean {
	return (
		typeof review.cardId === 'string' &&
		review.cardId !== '' &&
		Number.isInteger(review.grade) &&
		review.grade >= 1 &&
		review.grade <= 4 &&
		validTime(review.ts) !== null
	);
}

function bump(byDay: Record<string, number>, day: string): void {
	byDay[day] = (byDay[day] ?? 0) + 1;
}

function sortedDays(byDay: Record<string, number>): Record<string, number> {
	return Object.fromEntries(Object.entries(byDay).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)));
}

/** count: an item set with its covered ones (`day` undefined = covered without a day). */
function count(items: readonly string[], covered: ReadonlyMap<string, string | null>): KindCount {
	const byDay: Record<string, number> = {};
	let done = 0;
	for (const item of items) {
		if (!covered.has(item)) continue;
		done++;
		const day = covered.get(item);
		if (day !== null && day !== undefined) bump(byDay, day);
	}
	return { total: items.length, remaining: items.length - done, byDay: sortedDays(byDay) };
}

/** planProgress: the counts of a target; null when the list has no level with the target's `ord`. */
export function planProgress(input: ProgressInput): PlanProgress | null {
	const levels = [...input.levels].sort((a, b) => a.ord - b.ord);
	const index = levels.findIndex((level) => level.ord === input.target);
	if (index < 0) return null;
	const position = index + 1;

	const items: string[] = [];
	const seen = new Set<number>();
	for (const level of levels.slice(0, position)) {
		for (const id of level.entries) {
			if (seen.has(id)) continue;
			seen.add(id);
			items.push(String(id));
		}
	}

	// The first valid review of an entry's live vocab card; and every valid review by day.
	const vocabEntry = new Map(
		input.cards.filter((card) => card.kind === 'vocab').map((card) => [card.id, card.entryId])
	);
	const firstReview = new Map<number, number>();
	const reviews: Record<string, number> = {};
	for (const review of input.reviews) {
		if (!isValid(review)) continue;
		const ms = validTime(review.ts)!;
		bump(reviews, input.dayOf(ms));
		const entry = vocabEntry.get(review.cardId);
		if (entry === undefined) continue;
		const first = firstReview.get(entry);
		if (first === undefined || ms < first) firstReview.set(entry, ms);
	}
	const coveredWords = new Map<string, string | null>();
	for (const [entry, ms] of firstReview) coveredWords.set(String(entry), input.dayOf(ms));
	for (const mark of input.marks) if (!coveredWords.has(String(mark))) coveredWords.set(String(mark), null);

	let grammar: KindCount | null = null;
	let units: KindCount | null = null;
	if (input.course !== null) {
		const unitIds: string[] = [];
		const points: string[] = [];
		const pointUnits = new Map<string, string[]>();
		for (const section of input.course.sections) {
			if (section.level !== null && section.level > position) continue;
			for (const unit of section.units) {
				unitIds.push(unit.id);
				for (const point of unit.grammar) {
					if (!pointUnits.has(point)) {
						pointUnits.set(point, []);
						points.push(point);
					}
					pointUnits.get(point)!.push(unit.id);
				}
			}
		}
		const coveredUnits = new Map<string, string | null>();
		for (const id of unitIds) {
			const done = input.unitsDone[id];
			if (done !== undefined) coveredUnits.set(id, done === 'today' ? input.today : null);
		}
		// A point's learned run: its first lesson run (in time order) with 100 · score >= 80 · total, total > 0.
		const learned = new Map<string, number>();
		const runs = input.grammarRuns
			.map((run) => ({ run, ms: validTime(run.ts) }))
			.filter((r): r is { run: ProgressInput['grammarRuns'][number]; ms: number } => r.ms !== null)
			.sort((a, b) => a.ms - b.ms);
		for (const { run, ms } of runs) {
			if (run.mode !== 'lesson' || learned.has(run.point) || !isLearned(run.score, run.total)) continue;
			learned.set(run.point, ms);
		}
		const coveredPoints = new Map<string, string | null>();
		for (const point of points) {
			const at = learned.get(point);
			if (at !== undefined) {
				coveredPoints.set(point, input.dayOf(at));
				continue;
			}
			const doneUnits = pointUnits.get(point)!.filter((id) => coveredUnits.has(id));
			if (doneUnits.length === 0) continue;
			coveredPoints.set(point, doneUnits.some((id) => coveredUnits.get(id) === null) ? null : input.today);
		}
		grammar = count(points, coveredPoints);
		units = count(unitIds, coveredUnits);
	}

	return { position, words: count(items, coveredWords), grammar, units, reviews: { byDay: sortedDays(reviews) } };
}
