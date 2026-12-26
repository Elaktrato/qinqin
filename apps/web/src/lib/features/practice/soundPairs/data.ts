// The data of the sound-pair drill (drill id `sound-pairs`; docs/contracts/drills/README.md, "Sound pairs"): per study
// language, the contrasts a learner has to hear (Korean ㅂ ㅃ ㅍ, German long and short vowels, Spanish r and rr …),
// each with sets of two or three real words that differ only in that sound. Written for the project (CC BY-SA 4.0)
// and reviewed by agents acting as native teachers (REVIEW.md). A file with a problem is never used: the drill then
// has no items. Nothing is read from the learner's cards or the dictionary.

import { primaryLanguage } from '#lib/languages/primary.ts';

/** One word of a set: what is shown and, where the script hides the sound (Japanese kanji), the reading spoken. */
export interface SoundWord {
	text: string;
	/** The kana a voice speaks and the choice shows (Japanese); none: the text is both. */
	reading?: string;
}

/** One contrast: its item, its name in study-language notation and its sets (each 2 or 3 words). */
export interface SoundContrast {
	id: string;
	/** The sounds told apart, as the study language writes them (ㅂ · ㅃ · ㅍ, ы · и): the item's label. */
	name: string;
	sets: SoundWord[][];
	/** The regions whose variety makes the contrast (Spain's s · z); none: every variety. */
	regions?: string[];
}

export interface SoundPairData {
	language: string;
	contrasts: SoundContrast[];
}

const MAX_TEXT = 40;
const ID = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const REGION = /^([A-Z]{2}|\d{3})$/;
const isText = (v: unknown): v is string => typeof v === 'string' && v.trim() === v && v !== '' && v.length <= MAX_TEXT;
const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

/** spoken: what a voice says for a word (its reading where it has one). */
export const spoken = (w: SoundWord): string => w.reading ?? w.text;

function parseWord(v: unknown): SoundWord | null {
	if (isText(v)) return { text: v };
	if (!isObject(v) || !isText(v.text) || !isText(v.reading)) return null;
	return { text: v.text, reading: v.reading };
}

function parseContrast(v: unknown): SoundContrast | null {
	if (!isObject(v) || typeof v.id !== 'string' || !ID.test(v.id) || !isText(v.name)) return null;
	if (!Array.isArray(v.sets) || v.sets.length === 0) return null;
	const sets: SoundWord[][] = [];
	for (const raw of v.sets) {
		if (!Array.isArray(raw) || raw.length < 2 || raw.length > 3) return null;
		const words = raw.map(parseWord);
		if (words.some((w) => w === null)) return null;
		const set = words as SoundWord[];
		// Each word of a set must sound different, or the answer could not be heard.
		if (new Set(set.map(spoken)).size !== set.length) return null;
		sets.push(set);
	}
	if (v.regions === undefined) return { id: v.id, name: v.name, sets };
	if (
		!Array.isArray(v.regions) ||
		v.regions.length === 0 ||
		!v.regions.every((r) => typeof r === 'string' && REGION.test(r))
	)
		return null;
	return { id: v.id, name: v.name, sets, regions: [...v.regions] };
}

/**
 * askedIn: whether a workspace language asks a contrast: a contrast of some regions only is left out where the
 * language names another region (es-419, es-MX: seseo says casa and caza alike); a bare `es` takes the data's variety.
 */
export function askedIn(contrast: Pick<SoundContrast, 'regions'>, language: string): boolean {
	if (contrast.regions === undefined) return true;
	const region = language
		.split(/[-_]/)
		.slice(1)
		.find((p) => /^([A-Za-z]{2}|\d{3})$/.test(p));
	return region === undefined || contrast.regions.includes(region.toUpperCase());
}

/** parseSoundPairs: a file's data for `language`, or null when anything in it is wrong. */
export function parseSoundPairs(raw: unknown, language: string): SoundPairData | null {
	if (!isObject(raw) || raw.version !== 1 || raw.license !== 'CC-BY-SA-4.0' || raw.language !== language) return null;
	if (!Array.isArray(raw.contrasts) || raw.contrasts.length === 0) return null;
	const contrasts: SoundContrast[] = [];
	for (const c of raw.contrasts) {
		const parsed = parseContrast(c);
		if (parsed === null || contrasts.some((o) => o.id === parsed.id)) return null;
		contrasts.push(parsed);
	}
	return { language, contrasts };
}

/** The files, by primary language subtag (applies.ts lists the same languages; a test checks it). */
export const SOUND_PAIR_FILES: Readonly<Record<string, () => Promise<{ default: unknown }>>> = Object.freeze({
	de: () => import('./de.json'),
	es: () => import('./es.json'),
	ja: () => import('./ja.json'),
	ko: () => import('./ko.json'),
	pt: () => import('./pt.json'),
	ru: () => import('./ru.json')
});

/** loadSoundPairs: the sound pairs of a workspace language's primary subtag, or null (none, or a broken file). */
export async function loadSoundPairs(language: string): Promise<SoundPairData | null> {
	const primary = primaryLanguage(language);
	const file = SOUND_PAIR_FILES[primary];
	if (file === undefined) return null;
	return parseSoundPairs((await file()).default, primary);
}
