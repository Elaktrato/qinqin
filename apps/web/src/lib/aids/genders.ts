// Gender colours (#429): a German noun is drawn in the colour of its grammatical gender, der, die or das, read from
// its dictionary's article line (`das Haus, die Häuser`; dewiktionary-hr's `article` reading). Colour is never the
// only cue: each gender also has its own underline (solid, dashed, dotted) and its name for screen readers and as a
// tooltip. The colours start from the Okabe-Ito set, as the tone colours do, made readable on the theme's panel
// (aids/tones.ts readableOn). Contract: docs/contracts/aids/README.md, "Gender colours".

import { t } from '#lib/i18n/index.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import type { ThemeColors } from '#lib/theme/types.ts';
import { readableOn } from './tones';

export type Article = 'der' | 'die' | 'das';
const ARTICLES: readonly Article[] = ['der', 'die', 'das'];

/** The starting hues of der, die and das: Okabe-Ito blue, vermillion, bluish green. */
export const GENDER_SPECTRUM: Readonly<Record<Article, string>> = { der: '#0072b2', die: '#d55e00', das: '#009e73' };

/**
 * nounArticles: the articles of a German noun from its `article` reading ("das Haus, die Häuser" gives das;
 * "der/die See, die Seen" both), none when it has no such reading.
 */
export function nounArticles(readings: readonly { type: string; value: string }[]): Article[] {
	const line = readings.find((r) => r.type === 'article')?.value.trim() ?? '';
	return articlesOf(line);
}

/** articlesOf: the articles that begin an article line ("der/die See, ..."). */
export function articlesOf(line: string): Article[] {
	const head = line.trim().split(/\s+/u)[0] ?? '';
	return head
		.split('/')
		.map((a) => a.toLowerCase())
		.filter((a): a is Article => (ARTICLES as readonly string[]).includes(a));
}

/**
 * genderOf: the one gender a noun is coloured by, or null (a language whose gender aid is not the article line, no
 * article line, or two genders: der/die See).
 */
export function genderOf(language: string, readings: readonly { type: string; value: string }[]): Article | null {
	if (profileOf(language).genderAid !== 'article') return null;
	const articles = nounArticles(readings);
	return articles.length === 1 ? articles[0] : null;
}

/** genderName: the gender's name in the interface language ("masculine (der)"), for screen readers and a tooltip. */
export function genderName(article: Article): string {
	switch (article) {
		case 'der':
			return t('study.aids.gender.masculine');
		case 'die':
			return t('study.aids.gender.feminine');
		default:
			return t('study.aids.gender.neuter');
	}
}

/** genderColors: der, die and das made readable on a theme's panel. */
export function genderColors(colors: Pick<ThemeColors, 'panel' | 'text'>): Record<Article, string> {
	return {
		der: readableOn(GENDER_SPECTRUM.der, colors),
		die: readableOn(GENDER_SPECTRUM.die, colors),
		das: readableOn(GENDER_SPECTRUM.das, colors)
	};
}

/** splitArticleLine: an article line cut after its singular ("das Haus" | ", die Häuser"), the part to colour first. */
export function splitArticleLine(line: string): { singular: string; rest: string } {
	const comma = line.indexOf(',');
	return comma < 0 ? { singular: line, rest: '' } : { singular: line.slice(0, comma), rest: line.slice(comma) };
}
