// Per-workspace feature switches: the workspace-settings key `features` (docs/contracts/features/README.md,
// "Per workspace"). A workspace may switch a core feature on or off for itself; a feature it does not name
// follows the account's switch (GET /api/features), so the account's switches are the default of every workspace.

import type { FeatureSwitch } from './switches.svelte.ts';

/** WORKSPACE_FEATURES_KEY: the workspace-settings key of the overrides. */
export const WORKSPACE_FEATURES_KEY = 'features';

/**
 * workspaceFeatures reads a workspace's overrides: feature id → boolean. Anything but an object reads as none; a
 * member whose value is not a boolean is ignored (it follows the account). Ids are not checked here: an id that
 * names no core feature changes nothing because no switch has it.
 */
export function workspaceFeatures(settings: unknown): Record<string, boolean> {
	if (typeof settings !== 'object' || settings === null) return {};
	const raw = (settings as Record<string, unknown>)[WORKSPACE_FEATURES_KEY];
	if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return {};
	const out: Record<string, boolean> = {};
	for (const [id, on] of Object.entries(raw)) if (typeof on === 'boolean') out[id] = on;
	return out;
}

/**
 * effectiveSwitches: the account's switches with the workspace's overrides applied, row by row. Only rows the
 * account list has change (a workspace never adds a row), so a list that has not loaded stays empty.
 */
export function effectiveSwitches(account: readonly FeatureSwitch[], settings: unknown): FeatureSwitch[] {
	const own = workspaceFeatures(settings);
	if (Object.keys(own).length === 0) return account as FeatureSwitch[];
	return account.map((s) => (s.id in own && own[s.id] !== s.enabled ? { ...s, enabled: own[s.id] } : s));
}

/**
 * workspaceFeaturePatch: the merge patch that sets a feature in a workspace. A value equal to the account's
 * switch removes the override (`null`), so the workspace follows the account again; any other is stored.
 */
export function workspaceFeaturePatch(id: string, enabled: boolean, accountEnabled: boolean): Record<string, unknown> {
	return { [WORKSPACE_FEATURES_KEY]: { [id]: enabled === accountEnabled ? null : enabled } };
}
