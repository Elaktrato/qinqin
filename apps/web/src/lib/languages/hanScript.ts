// The Chinese script a learner wants (the beginner course's first choice): simplified or traditional characters,
// per workspace (the workspace-settings key `script`, docs/contracts/settings/workspace-settings.json). The course
// shows its characters, words and texts in it; the stored content stays simplified and is converted for display.
// A Chinese workspace only: other languages ignore it.

import { profileOf } from './profiles';

export const HAN_SCRIPTS = ['simplified', 'traditional'] as const;
export type HanScript = (typeof HAN_SCRIPTS)[number];

/** The workspace-settings key. */
export const SCRIPT_KEY = 'script';

/** readHanScript reads `settings.script`: `traditional` when so set, else `simplified` (the default). */
export function readHanScript(settings: Record<string, unknown> | null | undefined): HanScript {
	return settings?.[SCRIPT_KEY] === 'traditional' ? 'traditional' : 'simplified';
}

/** hasHanScript: the language has script variants to choose between (its profile's `variants`). */
export function hasHanScript(language: string): boolean {
	return profileOf(language).variants;
}

/** hanScriptPatch: the merge patch (settings contract) that sets the script. */
export function hanScriptPatch(script: HanScript): Record<string, unknown> {
	return { [SCRIPT_KEY]: script };
}
