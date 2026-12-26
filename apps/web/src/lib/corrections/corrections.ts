// The rules of dictionary corrections (#333, docs/contracts/corrections/): the licence a suggestion is shared under,
// the senses a suggestion can correct or add to, the patch a suggest form makes and the text of a value in a diff.
import type { CorrectionBase, CorrectionKind, CorrectionPatch, ReadingValue } from '#lib/api/corrections.ts';
import type { SenseGroup } from '#lib/api/types.ts';

export const CORRECTION_LIMITS = {
	reason: 500,
	source: 500,
	note: 500
} as const;

/** The project's own licence: a correction of a dictionary that is not share-alike. */
export const PROJECT_LICENSE = 'CC BY-SA 4.0';

function shareAlike(license: string): boolean {
	const u = license.toUpperCase();
	return u.includes('BY-SA') || u.includes('SHARE-ALIKE') || u.includes('SHAREALIKE');
}

/** The licence of a correction of a dictionary under `license`: the same share-alike licence, else CC BY-SA 4.0. */
export function licenseFor(license: string): string {
	return shareAlike(license) ? license : PROJECT_LICENSE;
}

export interface SenseChoice {
	/** `dictionaryId:ord`; ord -1 adds a sense to the dictionary. */
	key: string;
	dictionaryId: number;
	dictionaryName: string;
	ord: number;
	pos: string[];
	glosses: string[];
	license: string;
	/** The dictionary is a group dictionary (#318): only a correction for its group may change it. */
	group: boolean;
}

/** Every sense the entry shows, by its dictionary's order, then one "add a sense" per dictionary; personal
 * dictionaries are never corrected. */
export function senseChoices(groups: readonly SenseGroup[]): SenseChoice[] {
	const out: SenseChoice[] = [];
	const count = new Map<number, number>();
	const dicts: SenseGroup[] = [];
	for (const g of groups) {
		if (g.scope === 'personal') continue;
		const ord = count.get(g.dictionaryId) ?? 0;
		count.set(g.dictionaryId, ord + 1);
		if (ord === 0) dicts.push(g);
		out.push({
			key: `${g.dictionaryId}:${ord}`,
			dictionaryId: g.dictionaryId,
			dictionaryName: g.dictionaryName,
			ord,
			pos: g.pos,
			glosses: g.glosses,
			license: g.license,
			group: g.scope === 'group'
		});
	}
	for (const g of dicts) {
		out.push({
			key: `${g.dictionaryId}:-1`,
			dictionaryId: g.dictionaryId,
			dictionaryName: g.dictionaryName,
			ord: -1,
			pos: [],
			glosses: [],
			license: g.license,
			group: g.scope === 'group'
		});
	}
	return out;
}

function isSenseKind(kind: CorrectionKind): boolean {
	return kind === 'meaning' || kind === 'partOfSpeech' || kind === 'measureWord';
}

/** The licence a suggestion is shared under: the corrected dictionary's for a sense, else the first share-alike
 * dictionary's among the entry's senses, else CC BY-SA 4.0 (the server decides; this is what the form says). */
export function entryLicense(kind: CorrectionKind, senseKey: string, groups: readonly SenseGroup[]): string {
	if (isSenseKind(kind)) {
		const id = Number(senseKey.split(':')[0]);
		const g = groups.find((x) => x.dictionaryId === id);
		return licenseFor(g?.license ?? '');
	}
	const sa = groups.find((g) => shareAlike(g.license));
	return sa ? sa.license : PROJECT_LICENSE;
}

export interface CorrectionForm {
	readings: ReadingValue[];
	/** A SenseChoice key. */
	sense: string;
	/** One gloss per line. */
	glosses: string;
	/** Parts of speech, comma-separated. */
	pos: string;
	exampleText: string;
	exampleTranslation: string;
}

const lines = (s: string) =>
	s
		.split('\n')
		.map((x) => x.trim())
		.filter((x) => x !== '');
const commas = (s: string) =>
	s
		.split(/[,、，]/)
		.map((x) => x.trim())
		.filter((x) => x !== '');

/** The patch of a kind from the form, trimmed (the server checks the limits). */
export function buildPatch(kind: CorrectionKind, form: CorrectionForm): CorrectionPatch {
	if (kind === 'reading') {
		return {
			readings: form.readings
				.map((r) => ({ type: r.type.trim(), value: r.value.trim() }))
				.filter((r) => r.value !== '')
		};
	}
	if (kind === 'example') {
		return {
			example: {
				text: form.exampleText.trim(),
				translation: form.exampleTranslation.trim()
			}
		};
	}
	const [dict, ord] = form.sense.split(':').map(Number);
	return {
		sense: {
			dictionaryId: dict,
			ord,
			pos: commas(form.pos),
			glosses: lines(form.glosses)
		}
	};
}

/** The text of a value in a diff; '' for none (an added sense's before, an example's before). */
export function valueText(kind: CorrectionKind, v: CorrectionBase | CorrectionPatch | undefined | null): string {
	if (!v) return '';
	if (kind === 'reading') return (v.readings ?? []).map((r) => r.value).join(' · ');
	if (kind === 'example') {
		const ex = (v as CorrectionPatch).example;
		if (!ex) return '';
		return ex.translation ? `${ex.text} — ${ex.translation}` : ex.text;
	}
	const s = v.sense;
	if (!s) return '';
	const glosses = s.glosses.join('; ');
	return s.pos.length > 0 ? `(${s.pos.join(', ')}) ${glosses}` : glosses;
}
