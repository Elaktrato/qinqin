// Setup's server step (SetupServer.svelte): which languages start picked, which meaning languages apply to a choice,
// and what the choice takes on disk.
import { primaryLanguage } from '#lib/languages/primary.ts';
import type { SeedMeaning, ServerLanguages } from '#lib/api/adminSetup.ts';

/** The study languages picked at first when the server offers them (else the first one offered). */
const FIRST_PICKS = ['zh', 'ja'];

/**
 * The choice the step starts with: Chinese and Japanese where offered (else the first language), and the meaning
 * language that is the app's language, when a bundled dictionary gives it for one of those.
 */
export function defaultServerLanguages(
	offer: Pick<ServerLanguages, 'languages' | 'meanings'>,
	appLanguage: string
): { languages: string[]; meanings: string[] } {
	const offered = offer.languages.map((l) => l.code);
	let languages = FIRST_PICKS.filter((c) => offered.includes(c));
	if (languages.length === 0 && offered.length > 0) languages = [offered[0]];
	const app = primaryLanguage(appLanguage);
	const meanings = meaningsFor(offer, languages)
		.filter((m) => m.code === app)
		.map((m) => m.code);
	return { languages, meanings };
}

/** The meaning languages whose dictionaries are for at least one of the languages picked. */
export function meaningsFor(offer: Pick<ServerLanguages, 'meanings'>, languages: readonly string[]): SeedMeaning[] {
	return offer.meanings.filter((m) => m.languages.some((l) => languages.includes(l)));
}

/**
 * What a choice takes on disk: the languages' packs, and of each meaning language picked a share for the languages
 * picked (its size split evenly over the languages it is for; the server does not tell them apart).
 */
export function seedSize(
	offer: Pick<ServerLanguages, 'languages' | 'meanings'>,
	languages: readonly string[],
	meanings: readonly string[]
): number {
	let total = 0;
	for (const l of offer.languages) if (languages.includes(l.code)) total += l.bytes;
	for (const m of offer.meanings) {
		if (!meanings.includes(m.code) || m.languages.length === 0) continue;
		const share = m.languages.filter((l) => languages.includes(l)).length / m.languages.length;
		total += Math.round(m.bytes * share);
	}
	return total;
}

/** byLabel: the items sorted by their label in the interface language (Chinese, German, Japanese…), not by code. */
export function byLabel<T>(items: readonly T[], label: (item: T) => string, locale: string): T[] {
	return [...items].sort((a, b) => label(a).localeCompare(label(b), locale, { sensitivity: 'base' }));
}
