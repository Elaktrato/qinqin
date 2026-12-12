// The target form's choices (#226): the workspace language's real level lists (the bundled samples left out, as
// Settings → Study's "levels you know") and their levels by `ord`. Pure.

import type { Scheme } from '#lib/api/types.ts';
import { declarableSchemes } from '#lib/placement/levels.ts';
import type { StudyPlanRow } from './row';

export interface FormChoice {
	scheme: string;
	level: string;
	date: string;
}

/** listOptions: the lists a target can name, by pack id. */
export function listOptions(schemes: readonly Scheme[], language: string): { value: string; label: string }[] {
	return declarableSchemes(language, schemes)
		.filter((scheme) => scheme.packId !== undefined)
		.map((scheme) => ({ value: scheme.packId!, label: scheme.name }));
}

/** levelOptions: a list's levels in level order, by `ord`. */
export function levelOptions(schemes: readonly Scheme[], packId: string): { value: string; label: string }[] {
	const scheme = schemes.find((s) => s.packId === packId);
	if (scheme === undefined) return [];
	return [...scheme.levels]
		.sort((a, b) => a.ord - b.ord || a.id - b.id)
		.map((level) => ({ value: String(level.ord), label: level.name }));
}

/** initialChoice: the stored target when its list is offered, else the first list and its first level; no date. */
export function initialChoice(schemes: readonly Scheme[], language: string, row: StudyPlanRow | null): FormChoice {
	const lists = listOptions(schemes, language);
	if (row !== null && lists.some((l) => l.value === row.scheme)) {
		const levels = levelOptions(schemes, row.scheme);
		const level = levels.some((l) => l.value === String(row.level)) ? String(row.level) : (levels[0]?.value ?? '');
		return { scheme: row.scheme, level, date: row.date };
	}
	const scheme = lists[0]?.value ?? '';
	return { scheme, level: levelOptions(schemes, scheme)[0]?.value ?? '', date: '' };
}
