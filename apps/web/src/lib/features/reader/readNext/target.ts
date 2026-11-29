// The read-next target (#183; docs/contracts/readnext/target.json): the share of known words a suggestion aims at,
// the workspace-settings key `readNext: {target}`. 95 % by default (owner decision), adjustable from 90 to 98.

/** The workspace-settings key (docs/contracts/settings/workspace-settings.json). */
export const READ_NEXT_KEY = 'readNext';
export const TARGET_DEFAULT = 95;
export const TARGET_MIN = 90;
export const TARGET_MAX = 98;
/** Every target the select offers. */
export const TARGETS: readonly number[] = Array.from({ length: TARGET_MAX - TARGET_MIN + 1 }, (_, i) => TARGET_MIN + i);

const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

/** clampTarget rounds (half up) and clamps a finite number; anything else is the default. */
export function clampTarget(value: unknown): number {
	if (typeof value !== 'number' || !Number.isFinite(value)) return TARGET_DEFAULT;
	return Math.min(TARGET_MAX, Math.max(TARGET_MIN, Math.round(value)));
}

/** readTarget reads `settings.readNext.target`. */
export function readTarget(settings: Record<string, unknown> | null | undefined): number {
	const stored = settings?.[READ_NEXT_KEY];
	return clampTarget(isObject(stored) ? stored.target : undefined);
}

/** targetPatch: the merge patch that stores a target (`PUT /api/workspaces/{id}` `{settings: patch}`). */
export function targetPatch(target: number): Record<string, unknown> {
	return { [READ_NEXT_KEY]: { target: clampTarget(target) } };
}

/** oneNewWordIn: at the target, about one running word in this many is new (the one-line reasoning). */
export function oneNewWordIn(target: number): number {
	return Math.round(100 / (100 - clampTarget(target)));
}
