// What the German noun drills (cases, plurals) read of a noun's entry: its one article line (`der Hund, die Hunde`,
// the `article` reading; aids/genders.ts), its gender and plural from that line, and, where the dictionary has it
// (the Croatian packs), its declension table (`declension` attr, cells with their article: `dem Hund`). A noun with
// no line, a line of two genders (der/die See) or of two meanings (Gehalt), or a line that does not name the entry's
// written form, is no German noun to the drills.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { articleLines, articlesOf, type Article } from '#lib/aids/genders.ts';
import { parseDeclension } from '#lib/entry/inflection.ts';
import type { GermanGender } from './german';

const GENDER_OF: Readonly<Record<Article, GermanGender>> = { der: 'm', die: 'f', das: 'n' };

/** The singular forms of a declension table (with their article: `dem Hund`), by case. */
export interface NounTable {
	singular: Partial<Record<'nominative' | 'accusative' | 'dative' | 'genitive', string[]>>;
	plural: Partial<Record<'nominative' | 'accusative' | 'dative' | 'genitive', string[]>>;
}

export interface GermanNoun {
	written: string;
	article: Article;
	gender: GermanGender;
	/** The article line as the dictionary writes it (der Hund, die Hunde). */
	line: string;
	/** The plural the line names (Hunde), or '' when it names none. */
	plural: string;
	/** The noun's declension table, or null where the dictionary has none. */
	table: NounTable | null;
}

const ONE_WORD = /^[^\s/,]+$/u;

function tableOf(raw: string | undefined): NounTable | null {
	const table = parseDeclension(raw);
	if (table === null) return null;
	const out: NounTable = { singular: {}, plural: {} };
	for (const [i, number] of table.numbers.entries()) {
		if (number !== 'singular' && number !== 'plural') continue;
		for (const row of table.rows) {
			if (
				row.case !== 'nominative' &&
				row.case !== 'accusative' &&
				row.case !== 'dative' &&
				row.case !== 'genitive'
			)
				continue;
			const forms = row.cells[i] ?? [];
			if (forms.length > 0) out[number][row.case] = forms;
		}
	}
	return out;
}

/**
 * fitsLine: whether a table is the line's own: its nominative singular names the line's singular and its nominative
 * plural the line's plural, where the table and the line have them. A table of a homograph of another gender (die
 * Band, die Bands beside das Band's table) is not used.
 */
function fitsLine(table: NounTable, singular: string, plural: string): boolean {
	const sing = table.singular.nominative;
	const plur = table.plural.nominative;
	if (sing !== undefined && !sing.includes(singular)) return false;
	return plural === '' || plur === undefined || plur.includes(`die ${plural}`);
}

/** germanNoun: the noun facts of a German entry, or null. */
export function germanNoun(base: Pick<EntryBaseRow, 'written' | 'readings' | 'attrs'>): GermanNoun | null {
	// A German noun is written with a capital (not the pronoun es, which a pack gives the line das es).
	if (!/^\p{Lu}/u.test(base.written)) return null;
	const lines = articleLines(base.readings);
	if (lines.length !== 1) return null;
	const line = lines[0];
	const articles = articlesOf(line);
	if (articles.length !== 1) return null;
	const article = articles[0];
	const [singular, rest, ...more] = line.split(',').map((s) => s.trim());
	if (more.length > 0 || singular !== `${article} ${base.written}` || !ONE_WORD.test(base.written)) return null;
	let plural = '';
	if (rest !== undefined) {
		const m = /^die (\S+)$/u.exec(rest);
		if (m === null || !ONE_WORD.test(m[1])) return null;
		plural = m[1];
	}
	// An adjectival noun written in its strong form (der Erwachsener, die Erwachsene; die Kriminelle, die Kriminelle)
	// changes with the article, and a feminine line whose plural is the word itself is one (or plural-only, die Shorts):
	// no rule gives their forms.
	if (article === 'der' && base.written.endsWith('er') && plural === base.written.slice(0, -1)) return null;
	if (article === 'die' && plural === base.written) return null;
	const table = tableOf(base.attrs?.declension);
	return {
		written: base.written,
		article,
		gender: GENDER_OF[article],
		line,
		plural,
		table: table !== null && fitsLine(table, `${article} ${base.written}`, plural) ? table : null
	};
}

/**
 * dativePlural: the dative plural of a plural by rule: an -n added after -e, -el or -er (Hunden, Vögeln, Kindern),
 * else the plural itself (Frauen, Autos, Praktika).
 */
export const dativePlural = (plural: string): string => (/(?:e|el|er)$/u.test(plural) ? `${plural}n` : plural);

/**
 * mayChangeInSingular: a masculine or neuter noun whose plural is the word plus -n or -en (Junge, Jungen; Student,
 * Studenten; Herz, Herzen): it may take -(e)n in the singular too (dem Jungen, den Studenten, dem Herzen), which only
 * a declension table tells. So may one in -e whose line names no plural (der Glaube, dem Glauben). Without a table
 * such a noun is asked in no singular case.
 */
export const mayChangeInSingular = (noun: GermanNoun): boolean =>
	noun.gender !== 'f' &&
	(noun.plural === ''
		? noun.written.endsWith('e')
		: noun.plural === `${noun.written}n` || noun.plural === `${noun.written}en`);
