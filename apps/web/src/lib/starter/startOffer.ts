// The start offer on Home (#225, #358 StartOffer board): a fresh workspace (no card, no known mark, no course
// event) is asked how it wants to start, from the ways that apply (startWays). "Not now" is remembered on this device
// only, per workspace; the keys of the older course-start, Starter and placement offers still count.

export function courseStartDismissKey(workspaceId: number): string {
	return `qinqin.courseStart.dismissed.${workspaceId}`;
}

export function isCourseStartDismissed(storage: Storage | null, workspaceId: number): boolean {
	try {
		return storage?.getItem(courseStartDismissKey(workspaceId)) === '1';
	} catch {
		return false;
	}
}

export function setCourseStartDismissed(storage: Storage | null, workspaceId: number): void {
	try {
		storage?.setItem(courseStartDismissKey(workspaceId), '1');
	} catch {
		// Private mode or denied storage: the card shows again next visit.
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
}

/**
 * startWays: the choices of Home's "How would you like to start?" for a fresh workspace, in the board's order. Where
 * a course applies it stands for the start (#225): follow it, add the Starter words too, find my place in it, or
 * declare levels; "Not now" on it hides the whole card. Without a course: the Starter words (#214) and the levels
 * (#74), each until its own "Not now" (the older offers' keys, so a choice made before #358 stays).
 */
export function startWays(facts: StartFacts): StartWay[] {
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
