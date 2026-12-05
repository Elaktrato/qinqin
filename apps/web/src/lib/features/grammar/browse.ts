// The Grammar page's list: the installed grammar packs of a language shown as
// one list per level (OpenJLPT plan, Task B).

import type { Level, LessonSummary, PackInfo, Progress } from './types';
import { progressKey } from './progress';
import { pointStatus, type PointStatus } from './review/review';
import type { GrammarPointState } from '#lib/studycore/grammarReview.ts';

export interface BrowseLesson extends LessonSummary {
	packId: string;
	progress: Progress | null;
	/** A learned lesson's review (#181): due or when, and the last review; null before it is learned. */
	review: PointStatus | null;
}

/** A point of a later pack that teaches the same as a row of the same level, shown inside that row. */
export interface AlsoLesson extends BrowseLesson {
	packName: string;
}

export interface BrowseRow extends BrowseLesson {
	/** Lessons of later packs that teach this point and sit in the same level. */
	also: AlsoLesson[];
	/** The installed lesson of another pack (another level) that teaches the same point; null when none. */
	samePoint: { title: string; level: string } | null;
}

/** One pack's rows in a level. */
export interface BrowseGroup {
	packId: string;
	packName: string;
	lessons: BrowseRow[];
}

export interface BrowseLevel {
	id: string;
	name: string;
	badges: string[];
	/** In pack order; the Grammar page names the packs only when a level has more than one group. */
	groups: BrowseGroup[];
}

export interface PackCredit {
	packId: string;
	packName: string;
	license: string;
	attribution: string;
	version: string;
}

export interface BrowseView {
	levels: BrowseLevel[];
	credits: PackCredit[];
}

interface SchemeRef {
	packId?: string;
	levels: { name: string }[];
}

function badgesFor(level: Level, schemes: SchemeRef[]): string[] {
	const badges: string[] = [];
	for (const ref of level.schemeLevels) {
		const found = schemes.some((s) => s.packId === ref.scheme && s.levels.some((l) => l.name === ref.level));
		if (found) badges.push(`≈ ${ref.level}`);
	}
	return badges;
}

const point = (packId: string, lessonId: string) => `${packId}:${lessonId}`;

/**
 * orderPacks keeps the server's order (pack id) but puts a pack whose lessons name another installed pack's lessons
 * (sameAs) after the packs it does not: the pack that is pointed at is the main one (qinqin's own lessons first).
 */
export function orderPacks(packs: readonly PackInfo[]): PackInfo[] {
	const ids = new Set(packs.map((p) => p.packId));
	const points = (p: PackInfo) =>
		(p.lessons ?? []).some((l) => (l.sameAs ?? []).some((s) => ids.has(s.slice(0, s.indexOf(':'))) && !s.startsWith(`${p.packId}:`)));
	return [...packs.filter((p) => !points(p)), ...packs.filter(points)];
}

/**
 * browseView shows every installed pack (#198: a pack has no switch) as one list per level: levels with the same id
 * are merged, in the order they first appear; within a level each pack's lessons follow the pack order (orderPacks).
 * A lesson whose sameAs names a row of an earlier pack in the same level is shown inside that row (`also`), not as a
 * row of its own; one that names a lesson elsewhere keeps its row and says so (`samePoint`). Progress rows of lessons
 * that no longer exist are ignored; empty levels are omitted; a scheme badge appears only when that scheme's level
 * is installed. Each lesson carries its review status at `now` (#181). With a `topic` (#373), only the rows whose
 * tags hold it stay (a row's points nested in it stay with it; the server gives a lesson the tags of the points it
 * shares), and levels left empty are omitted.
 */
export function browseView(
	packs: readonly PackInfo[],
	schemes: SchemeRef[],
	progress: Map<string, Progress>,
	reviews: ReadonlyMap<string, GrammarPointState> = new Map(),
	now: number = Date.now(),
	topic: string = ''
): BrowseView {
	const ordered = orderPacks(packs);
	const levelNames = new Map<string, Map<string, string>>(); // packId -> level id -> name
	const located = new Map<string, { title: string; level: string; levelId: string }>();
	for (const p of ordered) {
		levelNames.set(p.packId, new Map(p.levels.map((l) => [l.id, l.name])));
		for (const l of p.lessons ?? []) {
			located.set(point(p.packId, l.id), { title: l.title, level: levelNames.get(p.packId)!.get(l.level) ?? l.level, levelId: l.level });
		}
	}

	const levels: BrowseLevel[] = [];
	const byId = new Map<string, BrowseLevel>();
	for (const p of ordered) {
		for (const level of p.levels) {
			if (byId.has(level.id)) continue;
			const entry = { id: level.id, name: level.name, badges: badgesFor(level, schemes), groups: [] };
			byId.set(level.id, entry);
			levels.push(entry);
		}
	}

	const rows = new Map<string, BrowseRow>(); // point -> row, for the rows already placed
	for (const p of ordered) {
		for (const level of p.levels) {
			const target = byId.get(level.id)!;
			const group: BrowseGroup = { packId: p.packId, packName: p.name, lessons: [] };
			for (const l of (p.lessons ?? []).filter((x) => x.level === level.id)) {
				const key = point(p.packId, l.id);
				const lesson: BrowseLesson = {
					...l,
					packId: p.packId,
					progress: progress.get(progressKey(p.packId, l.id)) ?? null,
					review: pointStatus(reviews.get(key), now)
				};
				const names = (l.sameAs ?? []).filter((s) => !s.startsWith(`${p.packId}:`));
				const host = names.map((s) => rows.get(s)).find((r) => r !== undefined && r.level === level.id);
				if (host) {
					host.also.push({ ...lesson, packName: p.name });
					continue;
				}
				const elsewhere = names.map((s) => located.get(s)).find((x) => x !== undefined);
				const row: BrowseRow = {
					...lesson,
					also: [],
					samePoint: elsewhere ? { title: elsewhere.title, level: elsewhere.level } : null
				};
				rows.set(key, row);
				group.lessons.push(row);
			}
			if (group.lessons.length > 0) target.groups.push(group);
		}
	}

	if (topic !== '') {
		for (const level of levels) {
			for (const group of level.groups) group.lessons = group.lessons.filter((r) => (r.tags ?? []).includes(topic));
			level.groups = level.groups.filter((g) => g.lessons.length > 0);
		}
	}

	return {
		levels: levels.filter((l) => l.groups.length > 0),
		credits: ordered.map((p) => ({ packId: p.packId, packName: p.name, license: p.license, attribution: p.attribution, version: p.version }))
	};
}

/** shortLevelName: a level's name before its " · " subtitle ("Level N5 · First sentences" → "Level N5"), for the jump links. */
export function shortLevelName(name: string): string {
	const at = name.indexOf(' · ');
	return at > 0 ? name.slice(0, at) : name;
}

/** topicsOf: the topic tags the packs' lessons carry (#373), each once, in id order (the page sorts by label). */
export function topicsOf(packs: readonly PackInfo[]): string[] {
	const out = new Set<string>();
	for (const p of packs) for (const l of p.lessons ?? []) for (const tag of l.tags ?? []) out.add(tag);
	return [...out].sort();
}
