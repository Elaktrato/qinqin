// An entry's senses as the views show them: the entry answer's sense groups
// (or its flat glosses from an older answer) put through the sense display
// rule (senseDisplay.ts, docs/contracts/senses), with each unit's sense and
// dictionary kept. Cards, the entry page and the lookup popup all use it.

import type { Entry } from '#lib/api/types.ts';
import { t } from '#lib/i18n/index.ts';
import { partitionSenses } from '#lib/workspace/dictionaryVisibility.ts';
import { strongerRude, type RudeMark } from './glossLabels';
import { displaySenses, rudeMark, type SenseLike, type SenseMark, type SenseUnit } from './senseDisplay';

/** One sense of an entry with the dictionary that gives it (the answer's SenseGroup). */
export interface EntrySense {
	dictionaryId: number;
	dictionaryName: string;
	license: string;
	attribution: string;
	pos: string[];
	tags: string[];
	glosses: string[];
	xrefs: string[];
	/** A Yomitan sense's structured content, tag notes and kanji info (richGloss.ts); absent otherwise. */
	rich?: unknown;
	/** The language of the glosses (the dictionary's gloss language); absent in an answer saved before contract 191. */
	glossLanguage?: string;
	/** A group or personal dictionary's sense (#318); absent for a server dictionary. */
	scope?: DictionaryScope;
	/** An approved dictionary correction changed or added this sense (#333); absent otherwise. */
	corrected?: 'server' | 'group';
}

/** The scope a dictionary is installed in (#318, docs/contracts/yomitan/README.md "Scopes"). */
export type DictionaryScope = 'server' | 'group' | 'personal';

/** The label key of a group or personal dictionary, null for a server one (the page shows no label). */
export function scopeLabelKey(
	scope: DictionaryScope | undefined
): 'entry.page.scopePersonal' | 'entry.page.scopeGroup' | null {
	if (scope === 'personal') return 'entry.page.scopePersonal';
	if (scope === 'group') return 'entry.page.scopeGroup';
	return null;
}

/**
 * entrySenses: the answer's sense groups; an answer without them (an older
 * cached one) gives one sense per flat gloss, untagged.
 */
export function entrySenses(entry: Pick<Entry, 'senses' | 'senseGroups'>): EntrySense[] {
	if (entry.senseGroups !== undefined && entry.senseGroups.length > 0) return entry.senseGroups;
	return entry.senses.map((s) => ({
		dictionaryId: s.dictionaryId,
		dictionaryName: s.dictionaryName,
		license: s.license,
		attribution: s.attribution,
		pos: [],
		tags: [],
		glosses: [s.gloss],
		xrefs: [],
		...(s.glossLanguage ? { glossLanguage: s.glossLanguage } : {})
	}));
}

/**
 * senseGlossLanguage: the language of a sense's glosses, its `lang`: the answer's own `glossLanguage`; for an answer
 * without it (one saved before contract 191, an offline record that predates it: `''`), the dictionary's meaning
 * language from `known` (the installed list); undefined when neither knows (the glosses then carry no `lang`).
 */
export function senseGlossLanguage(
	sense: { dictionaryId: number; glossLanguage?: string },
	known?: (dictionaryId: number) => string | undefined
): string | undefined {
	const own = sense.glossLanguage?.trim();
	return own ? own : known?.(sense.dictionaryId);
}

/** A display unit with the sense it comes from; firstOfSense: the sense's first unit (it carries the xrefs). */
export interface UnitOf<T> extends SenseUnit {
	of: T;
	firstOfSense: boolean;
}

/** unitsOf: the display units of senses (display order, pinned to a reading when given), each with its sense. */
export function unitsOf<T extends SenseLike>(senses: readonly T[], pinned?: string): UnitOf<T>[] {
	const seen = new Set<number>();
	return displaySenses(senses, pinned).map((unit) => {
		const firstOfSense = !seen.has(unit.sense);
		seen.add(unit.sense);
		return { ...unit, of: senses[unit.sense], firstOfSense };
	});
}

/** shownGlosses: the glosses of the unfolded units in display order, at most max. */
export function shownGlosses(units: readonly SenseUnit[], max: number): string[] {
	return units
		.filter((u) => !u.folded)
		.flatMap((u) => u.glosses)
		.slice(0, max);
}

/** One dictionary's units, in display order. */
export interface DictionaryUnits<T> {
	dictionaryId: number;
	dictionaryName: string;
	license: string;
	attribution: string;
	units: UnitOf<T>[];
}

/**
 * dictionaryGroups: units grouped by dictionary, units in display order, dictionaries in the order of their first
 * sense in the input (the person's order, #503): a dictionary whose only units are sensitive keeps its place.
 */
export function dictionaryGroups<T extends EntrySense>(units: readonly UnitOf<T>[]): DictionaryUnits<T>[] {
	const byId = new Map<number, { group: DictionaryUnits<T>; first: number }>();
	for (const unit of units) {
		const { dictionaryId, dictionaryName, license, attribution } = unit.of;
		let entry = byId.get(dictionaryId);
		if (entry === undefined) {
			entry = { group: { dictionaryId, dictionaryName, license, attribution, units: [] }, first: unit.sense };
			byId.set(dictionaryId, entry);
		}
		entry.first = Math.min(entry.first, unit.sense);
		entry.group.units.push(unit);
	}
	return [...byId.values()].sort((a, b) => a.first - b.first).map((e) => e.group);
}

/** markLabel: the chip of a marked unit ("slur", "vulgar", "derogatory"; "slang" on a slang sense in place). */
export function markLabel(mark: SenseMark): string {
	switch (mark) {
		case 'slur':
			return t('entry.senses.mark.slur');
		case 'vulg':
			return t('entry.senses.mark.vulg');
		case 'derog':
			return t('entry.senses.mark.derog');
		case 'sl':
			return t('entry.senses.mark.sl');
	}
}

/**
 * foldedMark: the strongest rude mark of the folded meanings among `units` (#789: the fold says what it hides, "Show 1
 * more meaning · vulgar"); null when none of them is folded and rude.
 */
export function foldedMark(units: readonly { folded: boolean; mark: SenseMark | null }[]): RudeMark | null {
	let out: RudeMark | null = null;
	for (const u of units) if (u.folded && rudeMark(u.mark)) out = strongerRude(out, u.mark);
	return out;
}

/** MARK_TAGS: JMdict tags a mark chip already says; their raw chips are left out. */
export const MARK_TAGS: readonly string[] = ['vulg', 'derog', 'sl', 'net-sl', 'm-sl'];

/** The entry page's senses: dictionary groups of every unit (none folded), and the hidden-dictionary state. */
export interface PageGroups {
	groups: DictionaryUnits<EntrySense>[];
	/** Glosses of hidden dictionaries left out (0 once revealed). */
	hiddenCount: number;
	/** Every dictionary is hidden: all are shown, with a note. */
	allHidden: boolean;
}

/**
 * pageGroups: the full entry keeps every unit in display order, the
 * sensitive ones unfolded (they show marked); dictionaries the workspace
 * hides are left out until revealed, unless all of them are hidden.
 */
export function pageGroups(senses: readonly EntrySense[], hidden: ReadonlySet<number>, revealed: boolean): PageGroups {
	const units = unitsOf(senses).map((u) => ({ ...u, folded: false, dictionaryId: u.of.dictionaryId }));
	const partition = partitionSenses(units, hidden);
	const shown = revealed ? units : partition.shown;
	return {
		groups: dictionaryGroups(shown),
		hiddenCount: revealed ? 0 : partition.hidden.reduce((n, u) => n + u.glosses.length, 0),
		allHidden: partition.allHidden
	};
}
