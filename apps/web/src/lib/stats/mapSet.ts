// The character map's set (#163, #363; docs/contracts/settings/mastery-map.json, docs/contracts/stats/): the grading
// the map goes by and the characters it shows, one function for the map (Progress → Characters) and the overview's
// donut, so both count the same characters. The Level focus of v0.10.0 is gone: the study set is the choice.
// Pure; the caller loads the universe, the schemes and the members of the resolved grading's scheme.

import type { CharRow, Scheme } from '#lib/api/types.ts';
import { formatList } from '#lib/i18n/format.ts';
import type { SchemeLevelMembers } from '#lib/studycore/charGroups.ts';
import { LEVEL_ALL } from '#lib/studycore/charLevels.ts';
import type { Stage } from '#lib/stages/stages.ts';
import { gradingOptions, resolveGrading, type GradingOption, type MasteryMapSettings } from '#lib/stats/mapGrading.ts';
import { mapChars, studyLevels, type StudyLevel } from '#lib/stats/mapView.ts';

export interface MapSetInput {
	language: string;
	/** The language's characters (the universe). */
	chars: readonly CharRow[];
	schemes: readonly Scheme[];
	settings: MasteryMapSettings;
	/** The level members of the resolved grading's scheme; null while they load (or for a built-in grading). */
	members: readonly SchemeLevelMembers[] | null;
}

export interface MapSet {
	/** The grading the map goes by (`resolveGrading`); null for a language without a map. */
	grading: string | null;
	option: GradingOption | null;
	/** The pack's scheme of a pack grading. */
	scheme: Scheme | null;
	/** The pack's levels and its study set, once its members are loaded. */
	levels: { all: StudyLevel[]; set: StudyLevel[] } | null;
	/** The characters the map shows; null while a pack's members load. */
	chars: CharRow[] | null;
	/** What the set is called: "HSK 1–3", the grading's name for a whole grading. */
	label: string;
}

/** mapSet: the grading, its study levels and the characters the map shows (every character for a built-in grading). */
export function mapSet(input: MapSetInput): MapSet {
	const { language, chars, schemes, settings, members } = input;
	const grading = resolveGrading(language, schemes, settings);
	const option = gradingOptions(language, schemes).find((o) => o.value === grading) ?? null;
	if (grading === null || option === null) {
		return { grading: null, option: null, scheme: null, levels: null, chars: [], label: '' };
	}
	const scheme = option.scheme;
	if (scheme === null) return { grading, option, scheme, levels: null, chars: [...chars], label: option.label };
	if (members === null) return { grading, option, scheme, levels: null, chars: null, label: option.label };
	const levels = studyLevels(scheme, members, settings);
	const ids = new Set(levels.set.map((level) => level.levelId));
	return {
		grading,
		option,
		scheme,
		levels,
		chars: mapChars(chars, members, ids, settings.includeOutside, LEVEL_ALL),
		label: setLabel(option.label, levels.all, levels.set)
	};
}

const NUMBERED = /^(.*?)(\d+)$/u;

/**
 * setLabel: the study set in a few words. The whole grading is its name, one level its name; a run of levels whose
 * names share a prefix ending in a space and then a number is "HSK 1–3", another run "N5–N4"; levels with a gap are listed.
 */
export function setLabel(
	grading: string,
	all: readonly StudyLevel[] | null,
	set: readonly StudyLevel[] | null
): string {
	if (all === null || set === null || set.length === 0 || set.length === all.length) return grading;
	if (set.length === 1) return set[0].name;
	const at = all.findIndex((level) => level.levelId === set[0].levelId);
	const run = set.every((level, i) => all[at + i]?.levelId === level.levelId);
	if (!run) return formatList(set.map((level) => level.name));
	const first = set[0].name;
	const last = set[set.length - 1].name;
	const a = NUMBERED.exec(first);
	const b = NUMBERED.exec(last);
	if (a !== null && b !== null && a[1] === b[1] && /\s$/u.test(a[1])) return `${a[1]}${a[2]}–${b[2]}`;
	return `${first}–${last}`;
}

/** downCount: the characters at Mature or better ("down"), the head of the map and the donut's number. */
export function downCount(byStage: Readonly<Record<Stage, number>>): number {
	return byStage.mature + byStage.mastered;
}
