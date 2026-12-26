// Gender colours (#429): a German noun is drawn in the colour of its grammatical gender, der, die or das, read from
// its dictionary's article line (`das Haus, die Häuser`; dewiktionary-hr's `article` reading); a Russian noun (#721)
// in the same three colours, masculine, feminine and neuter, read from its entry's `grammar` attr (ru-words). Colour is
// never the only cue: each gender also has its own underline (solid, dashed, dotted) and its name for screen readers and as a
// tooltip. The colours start from the Okabe-Ito set, as the tone colours do, made readable on the theme's panel
// (aids/tones.ts readableOn). Contract: docs/contracts/aids/README.md, "Gender colours".

import { t } from '#lib/i18n/index.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import { wordGrammarOf, type WordGender } from '#lib/entry/wordGrammar.ts';
import type { ThemeColors } from '#lib/theme/types.ts';
import { readableOn } from './tones';

export type Article = 'der' | 'die' | 'das';
const ARTICLES: readonly Article[] = ['der', 'die', 'das'];

/** The starting hues of der, die and das: Okabe-Ito blue, vermillion, bluish green. */
export const GENDER_SPECTRUM: Readonly<Record<Article, string>> = { der: '#0072b2', die: '#d55e00', das: '#009e73' };

/**
 * nounArticles: the articles of a German noun from its `article` readings ("das Haus, die Häuser" gives das;
 * "der/die See, die Seen" both), none when it has no such reading. A noun whose meanings differ in gender has an
 * article line per noun entry (der Gehalt, die Gehalte: the content; das Gehalt, die Gehälter: the salary): the
 * articles of every line, unless `pinned` (a card's pinned reading) names one of them, which alone counts.
 */
export function nounArticles(readings: readonly { type: string; value: string }[], pinned?: string): Article[] {
	return [...new Set(articleLines(readings, pinned).flatMap(articlesOf))];
}

/**
 * articleLines: a German noun's article lines, in order; only the pinned one when `pinned` (a card's pinned reading)
 * is one of them.
 */
export function articleLines(readings: readonly { type: string; value: string }[], pinned?: string): string[] {
	const lines = [...new Set(readings.filter((r) => r.type === 'article').map((r) => r.value.trim()))].filter(
		(l) => l !== ''
	);
	const pin = pinned?.trim();
	return pin && lines.includes(pin) ? [pin] : lines;
}

/** articlesOf: the articles that begin an article line ("der/die See, ..."). */
export function articlesOf(line: string): Article[] {
	const head = line.trim().split(/\s+/u)[0] ?? '';
	return head
		.split('/')
		.map((a) => a.toLowerCase())
		.filter((a): a is Article => (ARTICLES as readonly string[]).includes(a));
}

/** The colour slot of a gender a `grammar` attr names: masculine, feminine and neuter take der's, die's and das's. */
const GRAMMAR_SLOT: Partial<Record<WordGender, Article>> = { m: 'der', f: 'die', n: 'das' };

/**
 * genderOf: the one gender a noun is coloured by, or null. German (`article`): the article line's one article (none
 * without the line, or with two genders: der/die See, or Gehalt's der and das lines unless `pinned` names one). Russian (`grammar`, #721): the gender of a noun's `grammar` attr
 * (none for common gender, a plural-only noun, whose gender a learner never sees, or another part of speech).
 */
export function genderOf(
	language: string,
	readings: readonly { type: string; value: string }[],
	attrs?: Readonly<Record<string, string>>,
	pinned?: string
): Article | null {
	const aid = profileOf(language).genderAid;
	if (aid === 'grammar') {
		const grammar = wordGrammarOf(attrs);
		if (grammar === null || grammar.pos !== 'noun' || grammar.number === 'plural-only') return null;
		return grammar.gender === null ? null : (GRAMMAR_SLOT[grammar.gender] ?? null);
	}
	if (aid !== 'article') return null;
	const articles = nounArticles(readings, pinned);
	return articles.length === 1 ? articles[0] : null;
}

/**
 * genderName: the gender's name in the interface language, for screen readers and a tooltip: German's with its article
 * ("masculine (der)"), another language's plain ("masculine", #721).
 */
export function genderName(article: Article, language = 'de'): string {
	if (profileOf(language).genderAid === 'grammar') {
		switch (article) {
			case 'der':
				return t('entry.word.gender.masculine');
			case 'die':
				return t('entry.word.gender.feminine');
			default:
				return t('entry.word.gender.neuter');
		}
	}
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
