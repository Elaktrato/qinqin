// The start offer on Home (#225, #358 StartOffer board): a fresh workspace (no card, no known mark, no course
// event) is asked how it wants to start, from the ways that apply (startWays). "Not now" is remembered on this device
// only, per workspace; the keys of the older course-start, Starter and placement offers still count.
import type { Scheme } from '#lib/api/types.ts';
import { flashcardsHref } from '#lib/features/flashcards/route.ts';
import { declarableSchemes } from '#lib/placement/levels.ts';
import { dismissKey, setDismissed } from '#lib/placement/offer.ts';
import type { KnownBatch } from '#lib/studycore/knownMarks.ts';
import { setStarterDismissed, starterDismissKey } from './offer';

/**
 * The workspace-settings key Setup sets once it asked where the workspace starts (brand new, some known, find my
 * level): Home's offer then leaves out the ways that ask it again ("I know some already", "Find my level first").
 */
export const START_ASKED_KEY = 'setupStart';

/** The localStorage key of the older course-start offer's "Not now" for a workspace. */
export function courseStartDismissKey(workspaceId: number): string {
	return `qinqin.courseStart.dismissed.${workspaceId}`;
}

/** Whether the course-start offer was dismissed in this workspace on this device; false when storage cannot be read. */
export function isCourseStartDismissed(storage: Storage | null, workspaceId: number): boolean {
	try {
		return storage?.getItem(courseStartDismissKey(workspaceId)) === '1';
	} catch {
		return false;
	}
}

/** Remembers the course-start offer's "Not now" for the workspace; a storage failure is ignored. */
export function setCourseStartDismissed(storage: Storage | null, workspaceId: number): void {
	try {
		storage?.setItem(courseStartDismissKey(workspaceId), '1');
	} catch {
		// Private mode or denied storage: the card shows again next visit.
	}
}

/**
 * dismissStart is "Not now" on the whole offer (and its removal in Home's edit mode, #493): the Starter and placement
 * ways, and the course start where a course applies.
 */
export function dismissStart(storage: Storage | null, workspaceId: number, course: boolean): void {
	if (course) setCourseStartDismissed(storage, workspaceId);
	setStarterDismissed(storage, workspaceId);
	setDismissed(storage, workspaceId);
}

/** clearStartDismissed brings the offer back (Home's edit mode, #493): every "Not now" key of this workspace goes. */
export function clearStartDismissed(storage: Storage | null, workspaceId: number): void {
	for (const key of [courseStartDismissKey(workspaceId), starterDismissKey(workspaceId), dismissKey(workspaceId)]) {
		try {
			storage?.removeItem(key);
		} catch {
			// Private mode or denied storage: nothing was kept either.
		}
	}
}

/** A way to start a fresh workspace (the StartOffer board, #358). */
export type StartWay = 'course' | 'starter' | 'check' | 'known' | 'next';

/** The level deck after the levels a learner declared known (nextLevelDeck). */
export interface NextLevel {
	scheme: string;
	level: string;
	href: string;
}

/**
 * nextLevelDeck: the level deck after the highest level the learner declared known (the latest range declaration,
 * Setup's "I know up to N4" or Settings → What you already know), or null: nothing declared, the list is not
 * installed, or the declared level was its last.
 */
export function nextLevelDeck(
	declared: readonly { createdAt: string; batch: KnownBatch }[] | undefined,
	schemes: readonly Scheme[],
	language: string
): NextLevel | null {
	let latest: { createdAt: string; batch: KnownBatch } | null = null;
	for (const d of declared ?? []) {
		if (d.batch.source === 'range' && (latest === null || d.createdAt > latest.createdAt)) latest = d;
	}
	if (latest === null) return null;
	const cut = latest.batch.scope.lastIndexOf(' · ');
	if (cut < 0) return null;
	const name = latest.batch.scope.slice(0, cut);
	const level = latest.batch.scope.slice(cut + 3);
	const scheme = declarableSchemes(language, schemes).find((s) => s.name === name);
	if (scheme === undefined) return null;
	const levels = [...scheme.levels].sort((a, b) => a.ord - b.ord || a.id - b.id);
	const at = levels.findIndex((l) => l.name === level);
	const next = at < 0 ? undefined : levels[at + 1];
	if (next === undefined) return null;
	const packId = scheme.packId ?? `scheme-${scheme.id}`;
	return {
		scheme: scheme.name,
		level: next.name,
		href: flashcardsHref({ view: 'system-level', packId, level: next.name })
	};
}

export interface StartFacts {
	/** No card, no known mark, no course event yet. */
	fresh: boolean;
	/** The course start where a course applies (Courses on, a course for the language), else null. */
	course: { start: string; placement: string | null } | null;
	courseDismissed: boolean;
	/** The Starter words can be added (the server ships a set for the language, Starter mode is off). */
	starterSet: boolean;
	starterDismissed: boolean;
	/** Level schemes the learner can declare known (placement/levels.ts). */
	schemes: number;
	placementDismissed: boolean;
	/** Setup already asked where this workspace starts (START_ASKED_KEY). */
	askedInSetup?: boolean;
	/**
	 * Levels are declared known but nothing else is there (no card, no course event): the next level's deck, or null
	 * when the declared level was the last one. Absent: no such workspace.
	 */
	declared?: { next: NextLevel | null };
}

/**
 * startWays: the choices of Home's "How would you like to start?" for a fresh workspace, in the board's order. Where
 * a course applies it stands for the start (#225): follow it, add the Starter words too, find my place in it, or
 * declare levels; "Not now" on it hides the whole card. Without a course: the Starter words (#214) and the levels
 * (#74), each until its own "Not now" (the older offers' keys, so a choice made before #358 stays). Where Setup
 * already asked where the workspace starts, the ways that ask it again (find my place, declare levels) are left out.
 * A workspace with only declared levels (Setup's "I know up to N4") is offered the next level's deck and its place in
 * the course, never "from the first sounds" (usability run 2).
 */
export function startWays(facts: StartFacts): StartWay[] {
	if (facts.declared !== undefined) return declaredWays(facts, facts.declared.next);
	const ways = allWays(facts);
	return facts.askedInSetup === true ? ways.filter((w) => w !== 'check' && w !== 'known') : ways;
}

function allWays(facts: StartFacts): StartWay[] {
	if (!facts.fresh) return [];
	if (facts.course !== null) {
		if (facts.courseDismissed) return [];
		return [
			'course',
			...(facts.starterSet ? (['starter'] as const) : []),
			...(facts.course.placement !== null ? (['check'] as const) : []),
			'known'
		];
	}
	return [
		...(facts.starterSet && !facts.starterDismissed ? (['starter'] as const) : []),
		...(facts.schemes > 0 && !facts.placementDismissed ? (['known'] as const) : [])
	];
}

/** The ways of a workspace that has only declared levels: the next level's deck, then the course placement. */
function declaredWays(facts: StartFacts, next: NextLevel | null): StartWay[] {
	if (facts.placementDismissed || (facts.course !== null && facts.courseDismissed)) return [];
	return [
		...(next !== null ? (['next'] as const) : []),
		...((facts.course?.placement ?? null) !== null ? (['check'] as const) : [])
	];
}
