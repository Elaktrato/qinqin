// What an entry card in the lookup popup shows, derived from one lookup
// result. Pure, so the display rules are tested without rendering.
import { t } from '#lib/i18n/index.ts';
import { shortScheme } from '#lib/entry/badgeText.ts';
import { parseSenseRich, richGlossesFor, type RichInfo, type RichNode } from '#lib/entry/richGloss.ts';
import { formatNumber } from '#lib/i18n/format.ts';
import type { LookupResult } from '#lib/api/types.ts';
import { articleLines } from '#lib/aids/genders.ts';
import { formatReading } from '#lib/languages/format.ts';
import { hasInWordReadings, isBracketReading, profileOf, soundsAsWritten } from '#lib/languages/profiles.ts';
import { stressedSpellings, stressedVowels } from '#lib/languages/stress.ts';
import { MARK_TAGS, scopeLabelKey, unitsOf } from '#lib/entry/entrySenses.ts';
import { TAG_ANTONYM, TAG_READING, TAG_LABELLED, TAG_SHORT, type SenseMark } from '#lib/entry/senseDisplay.ts';
import { dialectLabel } from '#lib/entry/dialect.ts';
import { SENSES_VISIBLE } from './showMore';

type Sense = LookupResult['senses'][number];
type Frequency = LookupResult['frequencies'][number];

const MAX_OTHER_FORMS = 4;

/** rubyReading is the furigana over a Japanese word written differently from its reading. */
export function rubyReading(r: LookupResult, lang: string): string {
	if (lang !== 'ja' || r.kind !== 'word' || !r.reading || r.reading === r.term) return '';
	return r.reading;
}

/**
 * readingLine is the plain-text reading shown beside the term: every
 * pinyin reading of a Chinese entry joined with " · " (Chinese keeps one
 * entry per written form), or the on/kun readings of a Japanese character
 * grouped by type. Empty for a Japanese word, whose reading is ruby. A
 * Korean word shows its standard pronunciation in brackets only where the
 * sound differs from the spelling (학교 [학꾜], nothing for 나무; plan K7).
 * `shows` is the hidden-romanisation rule (#284, useRomanisation().shows):
 * a hidden type is left out, and so is the untyped fallback of a Chinese
 * entry (its pinyin); with pinyin hidden a Chinese entry shows its bopomofo.
 */
export function readingLine(r: LookupResult, lang: string, shows: (type: string) => boolean = () => true): string {
	if (lang === 'zh') {
		// With pinyin hidden, bopomofo (when shown) stands in for it.
		const type = shows('pinyin') ? 'pinyin' : shows('bopomofo') ? 'bopomofo' : null;
		if (type === null) return '';
		const values = [...new Set(r.readings.filter((x) => x.type === type).map((x) => x.value))];
		return values.length > 0 ? values.join(' · ') : type === 'pinyin' ? r.reading : '';
	}
	const pron = [
		...new Set(
			r.readings.filter((x) => isBracketReading(x.type) && !soundsAsWritten(x, r.term)).map((x) => `[${x.value}]`)
		)
	];
	if (pron.length > 0) return pron.join(' ');
	if (r.kind !== 'character') return '';
	const byType = new Map<string, string[]>();
	for (const reading of r.readings) {
		if (!shows(reading.type)) continue;
		byType.set(reading.type, [...(byType.get(reading.type) ?? []), reading.value]);
	}
	return [...byType].map(([type, values]) => formatReading(type, values.join(', '))).join(' · ');
}

/**
 * popupIpa: the IPA reading the popup shows beside a word of a language whose profile has `ipa` (Portuguese, #745; P12
 * ruling P12.5): the entry's first, as Wiktionary orders them; null in another language or without one.
 */
export function popupIpa(r: LookupResult, lang: string): string | null {
	if (!profileOf(lang).ipa) return null;
	return r.readings.find((x) => x.type.trim().toLowerCase() === 'ipa')?.value ?? null;
}

/** What the popup shows of a Russian entry's stress (#719). */
export interface PopupStress {
	/** The headword's one stressed spelling, drawn in the word; null when it has none or several. */
	head: string | null;
	/** Several stressed spellings of the headword (variants, homographs in one entry): each shown, none drawn. */
	spellings: string[];
	/** An inflected match's stressed spellings, each with the forms it is (the lookup's `stressed`). */
	forms: { text: string; reason: string }[];
}

/**
 * popupStress: the stress of a result in a language whose reading is written in the word (Russian stress, #719);
 * null in any other. A stressed form that does not spell the matched text is left out.
 */
export function popupStress(
	r: Pick<LookupResult, 'term' | 'readings' | 'matched' | 'stressed'>,
	lang: string
): PopupStress | null {
	if (!hasInWordReadings(lang)) return null;
	const all = stressedSpellings(r.term, r.readings);
	return {
		head: all.length === 1 ? all[0] : null,
		spellings: all.length > 1 ? all : [],
		forms: (r.stressed ?? []).filter((f) => stressedVowels(r.matched, f.text) !== null)
	};
}

// SEARCH_ONLY is JMdict's sK flag: a form kept for searching, never shown.
const SEARCH_ONLY = 'sK';

/**
 * otherForms lists other written forms of the entry (traditional
 * characters, kanji variants; 事 for an entry shown as こと); JMdict's
 * search-only (sK) forms are hidden, irregular (iK) and rare (rK) ones
 * stay. The popup shows at most four, the entry page all of them.
 */
export function otherForms(
	r: { forms: readonly { text: string; flags?: readonly string[] }[]; term: string },
	max = MAX_OTHER_FORMS
): string[] {
	return r.forms
		.filter((f) => !f.flags?.includes(SEARCH_ONLY))
		.map((f) => f.text)
		.filter((text) => text !== r.term)
		.slice(0, max);
}

/** joinForms lists written forms: with 、 in Japanese, with " · " in Chinese. */
export function joinForms(forms: string[], lang: string): string {
	return forms.join(lang === 'ja' ? '、' : ' · ');
}

/** frequencyLabel is a pack's display value, else its rank with thousands separators. */
export function frequencyLabel(f: Frequency): string {
	return f.display || formatNumber(f.rank);
}

/** dictionaryNames lists each source dictionary of the senses once, in order. */
export function dictionaryNames(r: LookupResult): string[] {
	return [...new Set(r.senses.map((s) => s.dictionaryName))];
}

/**
 * One sense as the popup lists it: a display unit of the sense display rule
 * (docs/contracts/senses) with its sense's dictionary, part of speech and
 * tags; xrefs only on the first unit of a sense.
 */
export interface PopupSense extends Sense {
	mark: SenseMark | null;
	folded: boolean;
	/** The rich tree of each shown gloss of a Yomitan sense (#299), null for a plain one. */
	richGlosses: (RichNode[] | null)[];
	/** A Yomitan kanji sense's info lines, on its first unit only. */
	info: RichInfo[];
	/** The first unit of its dictionary in the list (#503: the popup names the dictionary there when several show). */
	dictionaryStart: boolean;
	/** On the first unit of a group or personal dictionary: its label (#381); null otherwise. */
	scopeKey: ReturnType<typeof scopeLabelKey>;
	/** On the first unit of a corrected sense: its label (#381); null otherwise. */
	correctedKey: 'entry.corrections.server' | 'entry.corrections.correctedGroup' | null;
	/** The article line of the sense's noun entry when the word has several (Gehalt: der Gehalt, die Gehalte for the
	 * content, das Gehalt, die Gehälter for the salary); null otherwise. */
	article: string | null;
}

/** senseArticle: the article line a sense is tagged with (`reading:das Gehalt, die Gehälter`) among `lines`, or null. */
function senseArticle(tags: readonly string[], lines: readonly string[]): string | null {
	if (lines.length < 2) return null;
	for (const t of tags) {
		const v = t.startsWith(TAG_READING) ? t.slice(TAG_READING.length).trim() : '';
		if (lines.includes(v)) return v;
	}
	return null;
}

/** articleShown: whether a sense starts with its article line: it has one and the sense before it another. */
export function articleShown(shown: readonly PopupSense[], index: number): boolean {
	const sense = shown[index];
	return sense !== undefined && sense.article !== null && (index === 0 || shown[index - 1].article !== sense.article);
}

function correctedKeyOf(corrected: Sense['corrected']): PopupSense['correctedKey'] {
	if (corrected === 'group') return 'entry.corrections.correctedGroup';
	return corrected === 'server' ? 'entry.corrections.server' : null;
}

/**
 * shownSenses are the senses with something to show, in display order: dictionary by dictionary in the order given
 * (the person's, #503; a short meaning sits where its dictionary is), vulgar and derogatory units last (slang keeps its place, #789).
 */
export function shownSenses(r: LookupResult): PopupSense[] {
	const lines = articleLines(r.readings);
	return unitsOf(r.senses).map((u, i, all) => {
		const dictionaryStart = i === 0 || all[i - 1].of.dictionaryId !== u.of.dictionaryId;
		return {
			...u.of,
			glosses: u.glosses,
			xrefs: u.firstOfSense ? u.of.xrefs : [],
			mark: u.mark,
			folded: u.folded,
			richGlosses: richGlossesFor(u.of, u.glosses),
			info: u.firstOfSense ? parseSenseRich(u.of.rich).info : [],
			dictionaryStart,
			scopeKey: dictionaryStart ? scopeLabelKey(u.of.scope) : null,
			correctedKey: u.firstOfSense ? correctedKeyOf(u.of.corrected) : null,
			article: senseArticle(u.of.tags, lines)
		};
	});
}

/**
 * firstVisible is how many senses show before "Show more senses" (#503): the top dictionary's, at most
 * SENSES_VISIBLE, never a folded one; the lower dictionaries follow, in order, behind the button. An entry whose
 * units are all folded does not occur (the rule then folds none).
 */
export function firstVisible(senses: readonly PopupSense[]): number {
	const first = senses[0];
	if (first === undefined) return 0;
	let n = 0;
	while (
		n < senses.length &&
		n < SENSES_VISIBLE &&
		!senses[n].folded &&
		senses[n].dictionaryId === first.dictionaryId
	)
		n++;
	return n;
}

/** dictionaryLabelShown: whether a sense starts with its dictionary's name — its first one, once those shown span several dictionaries. */
export function dictionaryLabelShown(shown: readonly PopupSense[], index: number): boolean {
	const sense = shown[index];
	return sense !== undefined && sense.dictionaryStart && shown.some((s) => s.dictionaryId !== sense.dictionaryId);
}

/**
 * senseChips are a sense's part-of-speech and other tags; "usually kana"
 * shows per entry, the vulgar, derogatory and slang tags as the unit's
 * mark chip, a dialect tag (`dial:ksb`, #1041) as its label ("Kansai dialect"), and reading tags (`reading:hē`),
 * antonym tags (`ant:暑い`, the word map's) the short tag (#373) and the labelled tag (#799) not at all.
 */
export function senseChips(s: Sense): string[] {
	return [
		...s.pos,
		...s.tags
			.filter(
				(t) =>
					t !== 'uk' &&
					t !== TAG_SHORT &&
					t !== TAG_LABELLED &&
					!MARK_TAGS.includes(t) &&
					!t.startsWith(TAG_READING) &&
					!t.startsWith(TAG_ANTONYM)
			)
			.map((t) => dialectLabel(t) ?? t)
	];
}

const CJK = /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}]/u;

/** hasCjk reports Han or kana in a gloss: such text can be scanned with Shift+hover. */
export function hasCjk(text: string): boolean {
	return CJK.test(text);
}

export interface Xref {
	headword: string;
	reading?: string;
	senseNo?: number;
}

/**
 * parseXref splits a JMdict cross-reference, `headword[・reading][・senseNo]`.
 * Only the headword is worth a lookup; the rest is shown as plain text.
 */
export function parseXref(text: string): Xref {
	const parts = text.split('・');
	const xref: Xref = { headword: parts[0] };
	let rest = parts.slice(1);
	const last = rest.at(-1);
	if (last !== undefined && /^\d+$/.test(last)) {
		xref.senseNo = Number(last);
		rest = rest.slice(0, -1);
	}
	if (rest.length > 0) xref.reading = rest.join('・');
	return xref;
}

/** moreLabel words a "show more" button of hidden senses or entries. */
export function moreLabel(hidden: number, kind: 'sense' | 'entry'): string {
	return kind === 'sense'
		? t('reader.entry.moreSenses', { count: hidden })
		: t('reader.entry.moreEntries', { count: hidden });
}

/**
 * levelChips are the result's level chips ("HSK 3"): one per scheme, in result
 * order. A level already named with its scheme's first word (the bundled
 * "HSK 3.0 (words)" scheme names its levels "HSK 1"…) is shown alone.
 */
export function levelChips(r: LookupResult): string[] {
	return (r.levels ?? []).map((l) => {
		const scheme = shortScheme(l.scheme);
		const word = scheme.trim().split(/\s+/)[0] ?? '';
		return word && l.level.startsWith(word) ? l.level : t('reader.entry.level', { scheme, level: l.level });
	});
}
