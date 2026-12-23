// The start offer on Home (#225, #358 StartOffer board): a fresh workspace (no card, no known mark, no course
// event) is asked how it wants to start, from the ways that apply (startWays). "Not now" is remembered on this device
// only, per workspace; the keys of the older course-start, Starter and placement offers still count.
import { dismissKey, setDismissed } from '#lib/placement/offer.ts';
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
export type StartWay = 'course' | 'starter' | 'check' | 'known';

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
}

/**
 * startWays: the choices of Home's "How would you like to start?" for a fresh workspace, in the board's order. Where
 * a course applies it stands for the start (#225): follow it, add the Starter words too, find my place in it, or
 * declare levels; "Not now" on it hides the whole card. Without a course: the Starter words (#214) and the levels
 * (#74), each until its own "Not now" (the older offers' keys, so a choice made before #358 stays). Where Setup
 * already asked where the workspace starts, the ways that ask it again (find my place, declare levels) are left out.
 */
export function startWays(facts: StartFacts): StartWay[] {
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
