// Settings -> Features: one switch per core feature, then the AI switch (lib/features,
// docs/contracts/features/). Switching off hides the feature and deletes
// nothing. Two scopes: the current workspace (its own switch, the
// workspace-settings key `features`) and all workspaces (the account's
// switch, the default a workspace follows unless it sets its own).

import { coreFeatures, featureEnabled, switchOnlyFeatures } from '#lib/features/index.ts';
import type { FeatureSwitch as StoredSwitch, FeatureSwitches } from '#lib/features/switches.svelte.ts';
import { workspaceFeaturePatch, workspaceFeatures } from '#lib/features/workspaceSwitches.ts';

export interface FeatureSwitch {
	id: string;
	title: string;
	enabled: boolean;
	/** The workspace stores its own switch, so it does not follow the account's (only in the workspace scope). */
	own: boolean;
}

export type FeatureScope = 'workspace' | 'account';

/**
 * featureSwitches: the switches of a scope. `account` reads the account's rows (no row = on); `workspace` reads
 * what applies in the workspace whose settings are given, marking the ones it sets for itself.
 */
export function featureSwitches(
	states: readonly StoredSwitch[],
	scope: FeatureScope = 'account',
	settings: unknown = undefined
): FeatureSwitch[] {
	const own = scope === 'workspace' ? workspaceFeatures(settings) : {};
	return [...coreFeatures, ...switchOnlyFeatures].map((f) => {
		const account = featureEnabled(f.id, states);
		const set = typeof own[f.id] === 'boolean';
		return { id: f.id, title: f.title, enabled: set ? own[f.id] : account, own: set };
	});
}

/** saveFeatureSwitch stores one account switch and refreshes the shared switches (nav, widgets, pages). */
export async function saveFeatureSwitch(
	features: Pick<FeatureSwitches, 'save'>,
	id: string,
	enabled: boolean
): Promise<void> {
	await features.save(id, enabled);
}

/**
 * saveWorkspaceFeatureSwitch stores one workspace switch by merge patch: the same value as the account's switch
 * removes the workspace's own (it follows the account again). The workspace list holds the answer, so the
 * shared switches follow without a reload.
 */
export async function saveWorkspaceFeatureSwitch(
	workspaces: { setSettings(id: number, patch: Record<string, unknown>): Promise<unknown> },
	workspaceId: number,
	states: readonly StoredSwitch[],
	id: string,
	enabled: boolean
): Promise<void> {
	await workspaces.setSettings(workspaceId, workspaceFeaturePatch(id, enabled, featureEnabled(id, states)));
}
