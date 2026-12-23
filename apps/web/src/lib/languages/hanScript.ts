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

/** An entry's written form and its other forms (the dictionary flags a traditional one `trad`). */
export interface ScriptedEntry {
	written: string;
	forms?: readonly { text: string; flags?: readonly string[] }[];
}

/**
 * inHanScript: the entry as a learner who chose `script` sees it: with traditional, its written form is the
 * dictionary's traditional form where it has one (the simplified one then stands among the other forms, so an answer
 * in either still counts); otherwise the same entry. The stored form stays readable with storedWritten: a card made
 * from the shown entry keeps it, so cloze choices and a later switch back see what the dictionary stores.
 */
export function inHanScript<E extends ScriptedEntry>(entry: E, script: HanScript): E {
	if (script !== 'traditional') return entry;
	const trad = entry.forms?.find((f) => f.text !== entry.written && (f.flags ?? []).includes('trad'));
	if (trad === undefined) return entry;
	const others = (entry.forms ?? []).filter((f) => f !== trad);
	return {
		...entry,
		written: trad.text,
		storedWritten: entry.written,
		forms: [{ text: entry.written, flags: [] }, ...others]
	} as E;
}

/** storedWritten: the written form the dictionary stores, also of an entry inHanScript converted. */
export function storedWritten(entry: { written: string }): string {
	return (entry as { storedWritten?: string }).storedWritten ?? entry.written;
}
