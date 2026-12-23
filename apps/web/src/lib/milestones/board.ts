// The full achievement list (Progress → Milestones): every milestone of the workspace's enabled families, reached
// or not, one row per family (one per installed level), grouped by area, each with its tiers lowest first and the
// progress toward the first tier not reached. Derived, nothing stored. Pure. Rule and fixture:
// docs/contracts/milestones/ "The full list" (board.json).

import {
	FAMILIES,
	courseMilestoneId,
	milestoneId,
	type CourseFamily,
	type MilestoneFamily,
	type ThresholdFamily
} from './catalogue';

export type BoardArea = 'study' | 'words' | 'skills' | 'reading' | 'badges' | 'community' | 'levels' | 'course';

/** Areas in display order. */
export const BOARD_AREAS: readonly BoardArea[] = [
	'study',
	'words',
	'skills',
	'reading',
	'badges',
	'community',
	'levels',
	'course'
];

const AREA: Readonly<Record<MilestoneFamily, BoardArea>> = {
	reviews: 'study',
	streak: 'study',
	'days-active': 'study',
	'words-studied': 'words',
	'words-mature': 'words',
	'characters-learned': 'words',
	'reading-hours': 'reading',
	'journal-entries': 'reading',
	'level-complete': 'levels',
	'course-started': 'course',
	'course-unit': 'course',
	'course-section': 'course',
	'course-script': 'course',
	'course-characters': 'course',
	'course-words': 'course',
	'course-graduated': 'course',
	'grammar-lessons': 'study',
	'drill-answers': 'study',
	'perfect-weeks': 'study',
	'card-kinds': 'skills',
	'listening-reviews': 'skills',
	'speaking-reviews': 'skills',
	'dictation-reviews': 'skills',
	'writing-reviews': 'skills',
	'texts-read': 'reading',
	'reading-days': 'reading',
	'weekend-warrior': 'badges',
	'day-reviews': 'badges',
	'early-bird': 'badges',
	'night-owl': 'badges',
	comeback: 'badges',
	'friends-made': 'community',
	'claps-received': 'community',
	'deck-importers': 'community',
	'challenges-joined': 'community',
	'challenges-completed': 'community'
};

/** Row order within an area (areas come in BOARD_AREAS order). */
const ORDER: readonly MilestoneFamily[] = [
	'reviews',
	'streak',
	'days-active',
	'perfect-weeks',
	'grammar-lessons',
	'drill-answers',
	'words-studied',
	'words-mature',
	'characters-learned',
	'card-kinds',
	'listening-reviews',
	'speaking-reviews',
	'dictation-reviews',
	'writing-reviews',
	'reading-hours',
	'texts-read',
	'reading-days',
	'journal-entries',
	'day-reviews',
	'weekend-warrior',
	'early-bird',
	'night-owl',
	'comeback',
	'friends-made',
	'claps-received',
	'deck-importers',
	'challenges-joined',
	'challenges-completed',
	'level-complete',
	'course-started',
	'course-unit',
	'course-section',
	'course-script',
	'course-characters',
	'course-words',
	'course-graduated'
];

export interface BoardTier {
	id: string;
	/** The tier's threshold in the family's measure (seconds for reading hours); null for a named part. */
	threshold: number | null;
	/** The learner day it was reached, null while locked. */
	day: string | null;
}

export interface BoardRow {
	/** The family, or the level's id for a level row. */
	key: string;
	/** A level row's name ("HSK Words · HSK 1"), set by the load; other rows are named by their family. */
	name?: string;
	family: MilestoneFamily;
	tiers: BoardTier[];
	reached: number;
	/** The running value in the family's measure; null when this device cannot compute it (offline, no copy). */
	value: number | null;
	/** The first tier not reached, null when every tier is. */
	next: BoardTier | null;
	/** Progress toward `next` 0–1 (tiers reached of all for named parts); 1 when all are reached. */
	share: number;
}

export interface Board {
	areas: { area: BoardArea; rows: BoardRow[] }[];
	reached: number;
	total: number;
}

export interface BoardCourse {
	id: string;
	units: readonly string[];
	sections: readonly string[];
	scripts: readonly string[];
	characters: number | null;
	words: number | null;
}

export interface BoardInputs {
	families: ReadonlySet<MilestoneFamily>;
	/** Every reached milestone with its day (the history: seen rows and derived ones). */
	reached: readonly { id: string; day: string }[];
	/** Running values of the threshold families (reading in seconds); a missing one is unknown. */
	totals: Partial<Record<ThresholdFamily, number | null>>;
	/** The installed levels of the workspace language (id: the level's milestone id): members learned of its size. */
	levels: readonly { id: string; value: number; size: number }[];
	/** The workspace's course, null when it has none or this device holds no copy. */
	course: BoardCourse | null;
}

const scaleOf = (family: MilestoneFamily): number => (family === 'reading-hours' ? 3600 : 1);

function row(
	key: string,
	family: MilestoneFamily,
	ids: readonly { id: string; threshold: number | null }[],
	value: number | null,
	days: ReadonlyMap<string, string>
): BoardRow {
	const tiers = ids.map(({ id, threshold }) => ({ id, threshold, day: days.get(id) ?? null }));
	const reached = tiers.filter((t) => t.day !== null).length;
	const next = tiers.find((t) => t.day === null) ?? null;
	let share = 1;
	if (next !== null) {
		share =
			next.threshold !== null && value !== null
				? Math.max(0, Math.min(1, value / next.threshold))
				: tiers.length === 0
					? 0
					: reached / tiers.length;
	}
	return { key, family, tiers, reached, value, next, share };
}

/** board: the full list of the enabled families, areas in order, rows in family order; empty rows and areas left out. */
export function board(input: BoardInputs): Board {
	const days = new Map(input.reached.map((r) => [r.id, r.day]));
	const byArea = new Map<BoardArea, BoardRow[]>();
	const add = (r: BoardRow): void => {
		if (r.tiers.length === 0) return;
		const area = AREA[r.family];
		byArea.set(area, [...(byArea.get(area) ?? []), r]);
	};
	const course = input.course;
	for (const family of ORDER) {
		if (!input.families.has(family)) continue;
		const def = FAMILIES.find((f) => f.family === family);
		if (def === undefined) continue;
		if (family === 'level-complete') {
			for (const level of input.levels) {
				if (level.size === 0) continue;
				add(row(level.id, family, [{ id: level.id, threshold: level.size }], level.value, days));
			}
			continue;
		}
		if (def.source === 'course') {
			if (course === null) continue;
			add(courseRow(family as CourseFamily, course, days));
			continue;
		}
		const threshold = family as ThresholdFamily;
		const scale = scaleOf(family);
		const ids = def.thresholds.map((n) => ({ id: milestoneId(threshold, n), threshold: n * scale }));
		add(row(family, family, ids, input.totals[threshold] ?? null, days));
	}
	const areas = BOARD_AREAS.filter((a) => byArea.has(a)).map((area) => ({ area, rows: byArea.get(area) ?? [] }));
	let reached = 0;
	let total = 0;
	for (const { rows } of areas) {
		for (const r of rows) {
			reached += r.reached;
			total += r.tiers.length;
		}
	}
	return { areas, reached, total };
}

function courseRow(family: CourseFamily, course: BoardCourse, days: ReadonlyMap<string, string>): BoardRow {
	const id = (part?: string | number): string => courseMilestoneId(family, course.id, part);
	const parts = (list: readonly string[]): { id: string; threshold: null }[] =>
		list.map((p) => ({ id: id(p), threshold: null }));
	switch (family) {
		case 'course-unit':
			return row(family, family, parts(course.units), null, days);
		case 'course-section':
			return row(family, family, parts(course.sections), null, days);
		case 'course-script':
			return row(family, family, parts(course.scripts), null, days);
		case 'course-characters':
		case 'course-words': {
			const thresholds = FAMILIES.find((f) => f.family === family)?.thresholds ?? [];
			const value = family === 'course-words' ? course.words : course.characters;
			return row(
				family,
				family,
				thresholds.map((n) => ({ id: id(n), threshold: n })),
				value,
				days
			);
		}
		default:
			return row(family, family, [{ id: id(), threshold: null }], null, days);
	}
}
