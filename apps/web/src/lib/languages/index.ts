import { primaryLanguage } from './primary';
import { profileOf } from './profiles';
import type { Language, Workspace } from '#lib/api/types.ts';
import { getLanguage } from '#lib/i18n/index.ts';
import { languageName } from '#lib/i18n/format.ts';

/** A language the UI can offer: its code and a human label. */
export interface LanguageInfo {
	code: string;
	label: string;
	/** True when dictionary data is installed for the language. */
	hasDictionary: boolean;
}

/**
 * A hand-drawn flag, a letter badge (`ya`: Russian, plan ruling 8.8) or the globe of every other language. Portuguese
 * gets Portugal's flag (`pt`, #735, Portuguese plan ruling 8.8): the variety taught is the country's. Lithuanian gets
 * Lithuania's (`lt`, #206), Malay Malaysia's (`my`, #210), Korean South Korea's (`kr`, #209), Italian Italy's (`it`), French France's (`fr`).
 */
export type FlagKind = 'cn' | 'jp' | 'es' | 'de' | 'ya' | 'pt' | 'lt' | 'my' | 'kr' | 'en' | 'it' | 'fr' | 'globe';

/**
 * languageLabel names a language code for people (`ja` → "Japanese"),
 * via Intl.DisplayNames in `locale` (the interface language by default).
 * Codes the runtime does not know, or malformed ones, come back
 * unchanged, so the label is never empty for a non-empty code.
 */
export function languageLabel(code: string, locale: string = getLanguage()): string {
	return languageName(code, locale);
}

/**
 * flagFor picks the hand-drawn flag for a language code; Russian gets the letter Я, not a state flag (it is spoken
 * well beyond one state; #709, plan ruling 8.8), and English the letters EN for the same reason; anything unknown gets a
 * globe.
 */
export function flagFor(code: string): FlagKind {
	switch (primaryLanguage(code)) {
		case 'zh':
			return 'cn';
		case 'ja':
			return 'jp';
		case 'es':
			return 'es';
		case 'de':
			return 'de';
		case 'ru':
			return 'ya';
		case 'pt':
			return 'pt';
		case 'lt':
			return 'lt';
		case 'ms':
			return 'my';
		case 'ko':
			return 'kr';
		case 'en':
			return 'en';
		case 'it':
			return 'it';
		case 'fr':
			return 'fr';
		default:
			return 'globe';
	}
}

/**
 * usesHan is true for languages written with Han characters (the profile's script, #199): the Characters tab,
 * the character map, the parts search, the weekly characters and the han milestones follow it.
 */
export function usesHan(code: string): boolean {
	return profileOf(code).script === 'han';
}

/**
 * workspaceDisplay decides how a workspace appears next to its flag.
 * The single unnamed workspace of a language shows only the flag (and
 * the language label for screen readers). A name is shown when the
 * workspace has one, or when the user has two or more workspaces of
 * that language; unnamed ones are then called "<label>", "<label> 2", …
 * in list order.
 */
export function workspaceDisplay(
	list: readonly Workspace[],
	ws: Workspace
): { label: string; showName: boolean; name: string } {
	const label = languageLabel(ws.language);
	const own = ws.name.trim();
	const key = ws.language.toLowerCase();
	const sameLanguage = list.filter((other) => other.language.toLowerCase() === key);
	if (own) return { label, showName: true, name: own };
	if (sameLanguage.length < 2) return { label, showName: false, name: '' };

	const unnamed = sameLanguage.filter((other) => !other.name.trim());
	const position = unnamed.findIndex((other) => other.id === ws.id);
	const name = position <= 0 ? label : `${label} ${position + 1}`;
	return { label, showName: true, name };
}

/**
 * languageOptions lists the languages a new workspace may use: every
 * known language (GET /api/languages, flagged by whether a dictionary
 * is installed) plus the languages the user's workspaces already
 * use, deduplicated by code and sorted by label. Labels always come
 * from the code, never from the server's pack names.
 */
export function languageOptions(installed: readonly Language[], list: readonly Workspace[]): LanguageInfo[] {
	const codes = new Map<string, LanguageInfo>();
	const entries = [
		...installed.map((lang) => ({ code: lang.code, hasDictionary: lang.installed })),
		...list.map((ws) => ({ code: ws.language, hasDictionary: false }))
	];
	for (const { code, hasDictionary } of entries) {
		const normalized = code.trim().toLowerCase();
		if (!normalized || codes.has(normalized)) continue;
		codes.set(normalized, { code: normalized, label: languageLabel(normalized), hasDictionary });
	}
	return [...codes.values()].sort(
		(a, b) => a.label.localeCompare(b.label, getLanguage(), { sensitivity: 'base' }) || a.code.localeCompare(b.code)
	);
}
