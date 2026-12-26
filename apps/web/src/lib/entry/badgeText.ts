import { t } from '#lib/i18n/index.ts';
import shortNames from './schemeShortNames.json';

/** BadgeQualifier is a qualifier a badge keeps: shown short, spoken in full. */
export interface BadgeQualifier {
	shown: string;
	spoken: string;
}

const approximate = (): BadgeQualifier => ({
	shown: t('entry.badges.approxShown'),
	spoken: t('entry.badges.approxSpoken')
});

const SHORT: Readonly<Record<string, string>> = shortNames;

/**
 * shortScheme is a level scheme's name as a level chip shows it beside the level, on cards, in search rows, in the
 * popup and on the entry page: the short name of a pack whose manifest name is too long for a chip (ko-levels' "Korean
 * levels (Basic Korean Dictionary, not TOPIK)" is "Korean": "Korean Beginner"; schemeShortNames.json, by the
 * manifest's name, since a level row carries only that), else the name as it is. Lists of schemes and the Sources page
 * keep the full name.
 */
export function shortScheme(name: string): string {
	return SHORT[name.trim()] ?? name;
}

/**
 * badgeSchemeParts is a scheme name as the muted qualifier of a level badge
 * ("N5 · JLPT vocabulary"): a trailing parenthesised one-word qualifier, which
 * the map's Group by list needs ("JLPT (vocabulary)"), reads plainly here; a
 * longer one keeps its parentheses. An
 * "(approximate)" qualifier stays a qualifier, so the badge still says the
 * level is an estimate: shown shortened ("(approx.)"), spoken in full.
 */
export function badgeSchemeParts(name: string): { base: string; qualifier: BadgeQualifier | null } {
	const trimmed = shortScheme(name).trim();
	const match = /^(.*\S)\s*\(([^()]+)\)$/.exec(trimmed);
	if (!match) return { base: trimmed, qualifier: null };
	if (match[2].trim().toLowerCase() === 'approximate') return { base: match[1], qualifier: approximate() };
	// Only a one-word qualifier reads plainly without its parentheses; a longer note ("not official ТРКИ levels")
	// would run into the name.
	if (/\s/.test(match[2].trim())) return { base: trimmed, qualifier: null };
	return { base: `${match[1]} ${match[2]}`, qualifier: null };
}

/** badgeScheme is badgeSchemeParts as one visible string ("JLPT kanji (approx.)"). */
export function badgeScheme(name: string): string {
	const { base, qualifier } = badgeSchemeParts(name);
	return qualifier ? `${base} ${qualifier.shown}` : base;
}
